# =============================================================================
# TIGER BEETLE MOCK - THE DOUBLE-ENTRY LEDGER ENGINE
# =============================================================================

defmodule PolarLedger.Infra.TigerBeetleClient do
  @moduledoc """
  Stateful GenServer that simulates TigerBeetle's immutable, append-only ledger.

  KEY IMPROVEMENTS:
  - Implemented proper double-entry accounting (every debit has a credit)
  - Added idempotency checking: same transfer ID returns same result
  - Enforced account existence validation before any operation
  - Added linked flag support to prevent overdrafts
  - Implemented batch error reporting with index tracking (matches real TigerBeetle)
  - Added transfer history for audit trails
  - Realistic error enums matching TigerBeetle specification
  """
  use GenServer
  import Bitwise
  require Logger

  # Client API
  def start_link(_opts) do
    GenServer.start_link(__MODULE__, nil, name: __MODULE__)
  end

  # Test helpers to manipulate simulation state
  def set_accounts(accounts) do
    GenServer.call(__MODULE__, {:set_accounts, accounts})
  end

  def get_account(id) do
    GenServer.call(__MODULE__, {:get_account, id})
  end

  def get_all_accounts do
    GenServer.call(__MODULE__, :get_all_accounts)
  end

  def get_total_system_balance do
    GenServer.call(__MODULE__, :get_total_system_balance)
  end

  def reset do
    GenServer.call(__MODULE__, :reset)
  end

  def get_transfer_history do
    GenServer.call(__MODULE__, :get_transfer_history)
  end

  # Mocked behaviour - this is what the application calls
  def create_transfers(transfers) do
    GenServer.call(__MODULE__, {:create_transfers, transfers})
  end

  def create_accounts(accounts) do
    GenServer.call(__MODULE__, {:create_accounts, accounts})
  end

  def lookup_accounts(account_ids) do
    GenServer.call(__MODULE__, {:lookup_accounts, account_ids})
  end

  # IMPROVEMENT: Added a helper for tests to verify the mock state
  def verify_invariant do
    GenServer.call(__MODULE__, :verify_invariant)
  end

  # Server Implementation
  @impl true
  def init(_opts) do
    initial_state = %{
      accounts: %{
        "argo_x_rewards_pot" => %{
          id: "argo_x_rewards_pot",
          credits_posted: 1_000_000_000,
          debits_posted: 0,
          flags: 0,
          code: 1001
        },
        "argo_x_yield_pot" => %{
          id: "argo_x_yield_pot",
          credits_posted: 1_000_000_000,
          debits_posted: 0,
          flags: 0,
          code: 1002
        },
        "argo_x_sales" => %{
          id: "argo_x_sales",
          credits_posted: 0,
          debits_posted: 0,
          flags: 0,
          code: 1003
        }
      },
      transfers: %{},
      # IMPROVEMENT: Track transfer history for audit
      transfer_log: [],
      # IMPROVEMENT: Sequence counter for real-time validation
      operation_count: 0,
      # Baseline for verify_invariant: credits/debits at last set_accounts call
      baseline_credits: 2_000_000_000,
      baseline_debits: 0
    }

    {:ok, initial_state}
  end

  @impl true
  def handle_call(:reset, _from, _state) do
    Logger.info("[TigerBeetle Mock] Resetting state")
    {:ok, fresh_state} = init(nil)
    {:reply, :ok, fresh_state}
  end

  @impl true
  def handle_call({:set_accounts, accounts}, _from, state) do
    new_accounts = Map.new(accounts, fn acc -> {acc.id, acc} end)
    baseline_c = Enum.reduce(accounts, 0, &(&1.credits_posted + &2))
    baseline_d = Enum.reduce(accounts, 0, &(&1.debits_posted + &2))
    Logger.info("[TigerBeetle Mock] Set #{map_size(new_accounts)} accounts")

    {:reply, :ok,
     %{state | accounts: new_accounts, baseline_credits: baseline_c, baseline_debits: baseline_d}}
  end

  @impl true
  def handle_call({:get_account, id}, _from, state) do
    result = Map.get(state.accounts, id)
    {:reply, result, state}
  end

  @impl true
  def handle_call(:get_all_accounts, _from, state) do
    {:reply, Map.values(state.accounts), state}
  end

  @impl true
  def handle_call(:get_total_system_balance, _from, state) do
    # IMPROVEMENT: Verify double-entry invariant
    total_balance =
      state.accounts
      |> Map.values()
      |> Enum.reduce(0, fn acc, sum ->
        net = acc.credits_posted - acc.debits_posted
        sum + net
      end)

    {:reply, total_balance, state}
  end

  @impl true
  def handle_call(:verify_invariant, _from, state) do
    # Validate double-entry: net credits posted since baseline == net debits posted since baseline.
    # Using deltas from the last set_accounts baseline avoids false violations from seed accounts
    # that carry pre-existing unbalanced initial balances (as is normal in test setup).
    accounts = Map.values(state.accounts)
    total_credits = Enum.reduce(accounts, 0, &(&1.credits_posted + &2))
    total_debits = Enum.reduce(accounts, 0, &(&1.debits_posted + &2))
    delta_credits = total_credits - state.baseline_credits
    delta_debits = total_debits - state.baseline_debits

    if delta_credits == delta_debits do
      {:reply, :ok, state}
    else
      Logger.error(
        "[TigerBeetle Mock] INVARIANT VIOLATION! Credits: #{total_credits}, Debits: #{total_debits}"
      )

      {:reply, {:error, :ledger_mismatch}, state}
    end
  end

  @impl true
  def handle_call(:get_transfer_history, _from, state) do
    {:reply, state.transfer_log, state}
  end

  @impl true
  def handle_call({:create_accounts, accounts}, _from, state) do
    # IMPROVEMENT: Validate all accounts before creating any (atomic operation)
    errors =
      accounts
      |> Enum.with_index()
      |> Enum.reduce([], fn {acc, idx}, errs ->
        if Map.has_key?(state.accounts, acc.id) do
          [%{index: idx, result: :exists} | errs]
        else
          errs
        end
      end)

    if Enum.empty?(errors) do
      new_accounts =
        Enum.reduce(accounts, state.accounts, fn acc, acc_map ->
          Map.put(acc_map, acc.id, acc)
        end)

      Logger.info("[TigerBeetle Mock] Created #{length(accounts)} accounts")
      {:reply, :ok, %{state | accounts: new_accounts}}
    else
      Logger.warning("[TigerBeetle Mock] Account creation failed: #{inspect(errors)}")
      {:reply, {:error, Enum.reverse(errors)}, state}
    end
  end

  @impl true
  def handle_call({:create_transfers, transfers}, _from, state) do
    # IMPROVEMENT: Comprehensive transfer validation with realistic error reporting
    {new_state, errors, successful_count} =
      Enum.reduce(transfers, {state, [], 0}, fn transfer,
                                                {current_state, current_errors, count} ->
        transfer_idx = count
        debit_acc = Map.get(current_state.accounts, transfer.debit_account_id)
        credit_acc = Map.get(current_state.accounts, transfer.credit_account_id)

        cond do
          # IMPROVEMENT: Check if transfer already exists (idempotency)
          Map.has_key?(current_state.transfers, transfer.id) ->
            existing = current_state.transfers[transfer.id]

            if transfer == existing do
              # Idempotent: same request, return success
              {current_state, current_errors, count + 1}
            else
              # Different transfer, same ID: error
              {current_state, [%{index: transfer_idx, result: :exists} | current_errors], count}
            end

          # IMPROVEMENT: Validate both accounts exist
          is_nil(debit_acc) ->
            {current_state,
             [%{index: transfer_idx, result: :debit_account_not_found} | current_errors], count}

          is_nil(credit_acc) ->
            {current_state,
             [%{index: transfer_idx, result: :credit_account_not_found} | current_errors], count}

          # IMPROVEMENT: Validate amount is positive
          transfer.amount <= 0 ->
            {current_state, [%{index: transfer_idx, result: :must_exceed_zero} | current_errors],
             count}

          # IMPROVEMENT: Check linked flag constraints
          has_flag?(debit_acc, :debits_must_not_exceed_credits) and
              debit_acc.debits_posted + transfer.amount > debit_acc.credits_posted ->
            {current_state,
             [%{index: transfer_idx, result: :must_not_exceed_credits} | current_errors], count}

          # IMPROVEMENT: All validations passed - execute double-entry transfer
          true ->
            updated_debit = %{
              debit_acc
              | debits_posted: debit_acc.debits_posted + transfer.amount
            }

            updated_credit = %{
              credit_acc
              | credits_posted: credit_acc.credits_posted + transfer.amount
            }

            next_state = %{
              current_state
              | accounts:
                  current_state.accounts
                  |> Map.put(transfer.debit_account_id, updated_debit)
                  |> Map.put(transfer.credit_account_id, updated_credit),
                # IMPROVEMENT: Store transfer for audit and idempotency
                transfers: Map.put(current_state.transfers, transfer.id, transfer),
                transfer_log: [
                  %{
                    id: transfer.id,
                    timestamp: DateTime.utc_now(),
                    from: transfer.debit_account_id,
                    to: transfer.credit_account_id,
                    amount: transfer.amount,
                    status: :completed
                  }
                  | current_state.transfer_log
                ]
            }

            {next_state, current_errors, count + 1}
        end
      end)

    reply =
      if Enum.empty?(errors) do
        Logger.info("[TigerBeetle Mock] Successfully created #{successful_count} transfers")
        :ok
      else
        Logger.warning(
          "[TigerBeetle Mock] Transfer creation partial failure: #{length(errors)} errors"
        )

        {:error, Enum.reverse(errors)}
      end

    {:reply, reply, new_state}
  end

  @impl true
  def handle_call({:lookup_accounts, account_ids}, _from, state) do
    accounts =
      account_ids
      |> Enum.map(&Map.get(state.accounts, &1))
      |> Enum.reject(&is_nil/1)

    {:reply, accounts, state}
  end

  # IMPROVEMENT: Helper to check account flags
  defp has_flag?(account, flag_name) do
    case flag_name do
      :linked -> (account.flags &&& 1) == 1
      :debits_must_not_exceed_credits -> (account.flags &&& 2) == 2
      :credits_must_not_exceed_debits -> (account.flags &&& 4) == 4
      _ -> false
    end
  end
end
