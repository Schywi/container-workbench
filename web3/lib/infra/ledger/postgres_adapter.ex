defmodule PolarLedger.Infra.Ledger.PostgresAdapter do
  @moduledoc """
  PostgreSQL-backed ledger adapter. Wraps the existing `Ledger.Engine` and
  `Ledger.Repository` — the default, battle-tested implementation.

  Use this when:
  - You need flexible SQL queries, joins, and reporting
  - You're already running PostgreSQL
  - Transaction volume is moderate (< 10k tx/s)
  - You need ad-hoc analytics without an ETL pipeline
  """
  @behaviour PolarLedger.Contracts.LedgerAdapter

  alias PolarLedger.Finance.Ledger.{Engine, Repository}

  @impl true
  def internal_transfer(from_id, to_id, amount, currency, metadata) do
    Engine.internal_transfer(from_id, to_id, amount, currency, metadata)
  end

  @impl true
  def get_balance(account_id) do
    case Repository.get_account_balance(account_id) do
      nil -> {:error, :account_not_found}
      balance -> {:ok, balance}
    end
  end

  @impl true
  def list_accounts(_opts) do
    # Delegates to Ecto query — flexible filtering via SQL
    {:ok, Repository.list_accounts()}
  end
end
