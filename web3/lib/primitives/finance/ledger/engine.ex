defmodule PolarLedger.Finance.Ledger.Engine do
  @moduledoc """
  The "RAM" Engine.
  Responsible for atomic, double-entry value movement between Accounts.
  """
  alias Ecto.Multi
  import Ecto.Query
  alias PolarLedger.Repo
  alias PolarLedger.Finance.Ledger.{Account, Entry}

  @doc """
  Executes a balanced transfer between two accounts.

  ## Invariants Enforced:
  1. Atomicity: Both balance updates and the log entry happen or fail together.
  2. Conservation: Money is not created/destroyed, only moved.
  3. Consistency: Database locks prevent race conditions (double spend).
  """
  def internal_transfer(from_account_id, to_account_id, amount, currency, metadata) do
    Multi.new()
    # 1. Lock and Fetch Accounts to prevent race conditions
    |> Multi.run(:accounts, fn repo, _ ->
      lock_and_fetch_accounts(repo, from_account_id, to_account_id, currency)
    end)
    # 2. Validate Solvency (You can't spend what you don't have, unless you are Liability/Equity)
    |> Multi.run(:validate, fn _repo, %{accounts: {from, _to}} ->
      validate_balance(from, amount)
    end)
    # 3. Create the Immutable Ledger Entry (The "Log")
    |> Multi.insert(:entry, fn %{accounts: {from, to}} ->
      transaction_id = Ecto.UUID.generate()

      Entry.changeset(%Entry{}, %{
        transaction_id: transaction_id,
        debit_account_id: to.id,
        credit_account_id: from.id,
        amount: amount,
        currency: currency,
        metadata: metadata
      })
    end)
    # 4. Update Balances (The "State")
    |> Multi.update(:update_sender, fn %{accounts: {from, _}} ->
      Account.changeset(from, %{balance: from.balance - amount})
    end)
    |> Multi.update(:update_recipient, fn %{accounts: {_, to}} ->
      Account.changeset(to, %{balance: to.balance + amount})
    end)
    |> Repo.transaction()
    |> handle_transaction_result()
  end

  @doc """
  Executes multiple transfer legs atomically under a single transaction_id.

  All legs succeed or all are rolled back. Each leg is validated sequentially
  within the transaction, so cumulative balance deductions are enforced correctly
  (e.g., two 60k legs from an account with 100k balance will fail on the second).

  ## Params map
      %{
        legs: [
          %{from_account_id: uuid, to_account_id: uuid, amount: integer, currency: binary},
          ...
        ],
        metadata: %{}   # merged into every entry's metadata
      }

  Returns `{:ok, [%Entry{}]}` on success or `{:error, reason}` on failure.
  """
  def execute_split_payout(%{legs: legs, metadata: metadata}) do
    transaction_id = Ecto.UUID.generate()

    # Collect all unique account IDs; sort for deterministic FOR UPDATE ordering
    all_ids =
      legs
      |> Enum.flat_map(&[&1.from_account_id, &1.to_account_id])
      |> Enum.uniq()
      |> Enum.sort()

    # Build an Ecto.Multi that:
    # 1. Locks all accounts upfront (deadlock-safe)
    # 2. Processes each leg sequentially within the same DB transaction
    multi =
      Multi.new()
      |> Multi.run(:lock_all, fn repo, _ ->
        accounts =
          from(a in Account, where: a.id in ^all_ids, lock: "FOR UPDATE")
          |> repo.all()

        if length(accounts) == length(all_ids) do
          {:ok, Map.new(accounts, &{&1.id, &1})}
        else
          {:error, :account_not_found}
        end
      end)

    multi =
      legs
      |> Enum.with_index()
      |> Enum.reduce(multi, fn {leg, idx}, acc_multi ->
        acc_multi
        |> Multi.run({:leg, idx}, fn repo, _ ->
          # Re-fetch both accounts within this transaction to see uncommitted writes
          # from previous legs. The FOR UPDATE lock from :lock_all ensures exclusivity.
          from_acc = repo.get(Account, leg.from_account_id)
          to_acc = repo.get(Account, leg.to_account_id)

          with :ok <- validate_leg_accounts(from_acc, to_acc, leg.currency),
               :ok <- check_balance(from_acc, leg.amount),
               {:ok, entry} <-
                 repo.insert(
                   Entry.changeset(%Entry{}, %{
                     transaction_id: transaction_id,
                     debit_account_id: to_acc.id,
                     credit_account_id: from_acc.id,
                     amount: leg.amount,
                     currency: leg.currency,
                     metadata: metadata
                   })
                 ),
               {:ok, _} <-
                 repo.update(
                   Account.changeset(from_acc, %{balance: from_acc.balance - leg.amount})
                 ),
               {:ok, _} <-
                 repo.update(Account.changeset(to_acc, %{balance: to_acc.balance + leg.amount})) do
            {:ok, entry}
          end
        end)
      end)

    case Repo.transaction(multi) do
      {:ok, results} ->
        entries = Enum.map(0..(length(legs) - 1), &results[{:leg, &1}])
        {:ok, entries}

      {:error, _step, reason, _changes} ->
        {:error, reason}
    end
  end

  # --- Private helpers ---

  defp lock_and_fetch_accounts(repo, from_id, to_id, currency) do
    # Deterministic ordering prevents deadlocks
    ids = Enum.sort([from_id, to_id])

    accounts =
      from(a in Account, where: a.id in ^ids, lock: "FOR UPDATE")
      |> repo.all()
      |> Map.new(&{&1.id, &1})

    case {accounts[from_id], accounts[to_id]} do
      {nil, _} ->
        {:error, :sender_account_not_found}

      {_, nil} ->
        {:error, :recipient_account_not_found}

      {from, to} ->
        cond do
          from.currency != currency -> {:error, :sender_currency_mismatch}
          to.currency != currency -> {:error, :recipient_currency_mismatch}
          true -> {:ok, {from, to}}
        end
    end
  end

  # Returns {:ok, :valid} for Multi.run compatibility.
  defp validate_balance(%Account{type: type, balance: balance}, amount)
       when type in [:asset, :expense] do
    if balance >= amount, do: {:ok, :valid}, else: {:error, :insufficient_funds}
  end

  defp validate_balance(_, _), do: {:ok, :valid}

  # Returns plain :ok / {:error, reason} for `with` chain in execute_split_payout.
  defp validate_leg_accounts(nil, _to, _currency), do: {:error, :account_not_found}
  defp validate_leg_accounts(_from, nil, _currency), do: {:error, :account_not_found}

  defp validate_leg_accounts(%Account{currency: fc}, %Account{currency: tc}, currency) do
    cond do
      fc != currency -> {:error, :currency_mismatch}
      tc != currency -> {:error, :currency_mismatch}
      true -> :ok
    end
  end

  defp check_balance(%Account{type: type, balance: balance}, amount)
       when type in [:asset, :expense] do
    if balance >= amount, do: :ok, else: {:error, :insufficient_funds}
  end

  defp check_balance(_account, _amount), do: :ok

  defp handle_transaction_result({:ok, %{entry: entry}}), do: {:ok, entry}
  defp handle_transaction_result({:error, _step, reason, _changes}), do: {:error, reason}
end
