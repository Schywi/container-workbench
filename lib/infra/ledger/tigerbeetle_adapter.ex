defmodule PolarLedger.Infra.Ledger.TigerBeetleAdapter do
  @moduledoc """
  TigerBeetle-backed ledger adapter. Wraps the `TigerBeetleClient` GenServer
  (an in-memory simulator of TigerBeetle's append-only financial ledger).

  Use this when:
  - You need financial-grade double-entry with idempotency guarantees
  - Transaction volume is high (> 10k tx/s) and latency must be < 1ms
  - You need immutable, append-only audit trails at the database level
  - Debit/credit matching must be enforced by the storage engine, not app code
  - You're building a system that could pass a SOC 2 / GAAP audit

  The TigerBeetle data model maps directly to accounting primitives:
  - Accounts have `credits_posted` and `debits_posted` (no mutable balance)
  - Transfers are append-only with built-in idempotency
  - Double-entry invariant is enforced at the engine level
  """
  @behaviour PolarLedger.Contracts.LedgerAdapter

  alias PolarLedger.Infra.TigerBeetleClient
  require Logger

  @impl true
  def internal_transfer(from_id, to_id, amount, currency, metadata) do
    from_str = to_account_id(from_id, currency)
    to_str = to_account_id(to_id, currency)

    # Ensure both accounts exist (lazy creation)
    ensure_accounts(from_str, to_str, currency)

    transfer = %{
      id: transfer_id(from_str, to_str, amount, metadata),
      debit_account_id: from_str,
      credit_account_id: to_str,
      amount: amount,
      ledger: 1,
      code: 1,
      flags: 0,
      user_data: encode_metadata(metadata),
      timestamp: 0
    }

    case TigerBeetleClient.create_transfers([transfer]) do
      :ok ->
        Logger.info("[TigerBeetleAdapter] Transfer: #{from_str} → #{to_str} (#{amount} #{currency})")
        {:ok, transfer}

      {:error, [%{result: :exists} | _]} ->
        # Idempotent — same transfer already processed
        Logger.info("[TigerBeetleAdapter] Idempotent transfer: #{transfer.id}")
        {:ok, transfer}

      {:error, errors} ->
        Logger.error("[TigerBeetleAdapter] Transfer failed: #{inspect(errors)}")
        {:error, errors}
    end
  end

  @impl true
  def get_balance(account_id) do
    account_str = "account_#{account_id}"

    case TigerBeetleClient.get_account(account_str) do
      nil -> {:error, :account_not_found}
      account -> {:ok, account.credits_posted - account.debits_posted}
    end
  end

  @impl true
  def list_accounts(_opts) do
    accounts =
      TigerBeetleClient.get_all_accounts()
      |> Enum.map(fn acc ->
        %{
          id: acc.id,
          credits_posted: acc.credits_posted,
          debits_posted: acc.debits_posted,
          net_balance: acc.credits_posted - acc.debits_posted
        }
      end)

    {:ok, accounts}
  end

  # --- Private ---

  defp to_account_id(id, currency) when is_integer(id), do: "#{currency}_#{id}"
  defp to_account_id(id, _currency) when is_binary(id), do: id

  defp transfer_id(from_str, to_str, amount, metadata) do
    hash_input = "#{from_str}:#{to_str}:#{amount}:#{inspect(metadata)}"
    :crypto.hash(:sha256, hash_input) |> Base.encode16(case: :lower)
  end

  defp encode_metadata(metadata) when is_map(metadata) do
    metadata
    |> Jason.encode!()
    |> then(&String.slice(&1, 0, 128))
    |> String.pad_trailing(128, <<0>>)
  end

  defp encode_metadata(_), do: String.duplicate(<<0>>, 128)

  defp ensure_accounts(from_str, to_str, currency) do
    existing = TigerBeetleClient.lookup_accounts([from_str, to_str])

    missing =
      [from_str, to_str]
      |> Enum.reject(fn id -> Enum.any?(existing, &(&1.id == id)) end)
      |> Enum.map(fn id ->
        %{
          id: id,
          credits_posted: 0,
          debits_posted: 0,
          flags: 0,
          code: account_code(id, currency)
        }
      end)

    if missing != [] do
      TigerBeetleClient.create_accounts(missing)
    end
  end

  defp account_code(id, _currency) do
    # Derive a deterministic account code from the ID
    :erlang.phash2(id, 65535) + 1
  end
end
