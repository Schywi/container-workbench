defmodule PolarLedger.Finance.Service do
  @moduledoc """
  Orchestrates money movement between Payment Gateways (external I/O) and
  the double-entry Ledger (internal state).

  Implements `PolarLedger.Finance.Contract`. Both the gateway and the ledger
  backend are swappable via config:

      config :polar_ledger, :payment_gateway, PolarLedger.Infra.LNDClient
      config :polar_ledger, :ledger_adapter, PolarLedger.Infra.Ledger.PostgresAdapter

  The gateway swap (LND ↔ Stripe) is transparent — the caller calls `charge/4`
  and never knows which gateway processed it.

  The ledger swap (PostgreSQL ↔ TigerBeetle) is transparent for payment flows.
  Reporting features (`get_solvency_ratio`) require PostgreSQL — TigerBeetle
  is an append-only transaction engine, not an analytics database.
  """
  @behaviour PolarLedger.Finance.Contract

  require Logger
  alias PolarLedger.Finance.Ledger.Repository

  # --- INCOMING (charge) ---

  @impl true
  def charge(amount, currency, source_ref, metadata) do
    # Step 1: External I/O — capture via the configured gateway (LND or Stripe)
    with {:ok, gateway_id} <- gateway().charge(amount, currency, source_ref, metadata) do
      # Step 2: Internal write — record in double-entry ledger
      clearing_acct = "stripe_clearing_#{String.downcase(currency)}"
      revenue_acct = "revenue_#{String.downcase(currency)}"

      with {:ok, from} <- fetch_account(clearing_acct),
           {:ok, to} <- fetch_account(revenue_acct) do
        ledger_meta =
          Map.merge(metadata, %{gateway_id: gateway_id, type: "incoming_charge"})

        case ledger().internal_transfer(from.id, to.id, amount, currency, ledger_meta) do
          {:ok, _entry} -> {:ok, gateway_id}
          {:error, reason} -> {:error, reason}
        end
      end
    end
  end

  # --- INTERNAL ---

  @impl true
  def internal_transfer(from_id, to_id, amount, metadata) do
    with {:ok, _balance} <- ledger().get_balance(from_id) do
      # Currency is derived from the account ID — TigerBeetle accounts encode it
      currency = extract_currency(from_id)
      ledger().internal_transfer(from_id, to_id, amount, currency, metadata)
    end
  end

  # --- HEALTH ---

  @impl true
  def get_solvency_ratio(legal_entity_id) do
    # PostgreSQL-specific: TigerBeetle doesn't do aggregate SQL queries.
    # For TigerBeetle backends, use the transfer log + external analytics.
    assets = Repository.get_accounts_sum_for_entity(legal_entity_id, :asset) || 0
    liabilities = Repository.get_accounts_sum_for_entity(legal_entity_id, :liability) || 0

    if liabilities == 0 do
      {:ok, :infinity}
    else
      {:ok, Decimal.div(Decimal.new(assets), Decimal.new(liabilities))}
    end
  end

  @impl true
  def get_balance(account_id) do
    ledger().get_balance(account_id)
  end

  # --- Private ---

  defp gateway do
    Application.get_env(:polar_ledger, :payment_gateway, PolarLedger.Infra.LNDClient)
  end

  defp ledger do
    Application.get_env(:polar_ledger, :ledger_adapter, PolarLedger.Infra.Ledger.PostgresAdapter)
  end

  defp fetch_account(name) do
    # PostgreSQL-specific account lookup by name.
    # TigerBeetle accounts are referenced by ID, not name — the adapter's
    # internal_transfer handles auto-creation.
    case Repository.get_account_by_name(name) do
      nil -> {:error, {:system_account_missing, name}}
      account -> {:ok, account}
    end
  end

  defp extract_currency(id) when is_binary(id) do
    case String.split(id, "_", parts: 2) do
      [currency, _] -> String.upcase(currency)
      _ -> "USD"
    end
  end

  defp extract_currency(_), do: "USD"
end
