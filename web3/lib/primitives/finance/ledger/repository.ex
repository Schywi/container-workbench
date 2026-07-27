defmodule PolarLedger.Finance.Ledger.Repository do
  @moduledoc """
  Read-only helper for the PolarLedger.Finance Ledger.
  Decoupled from Commerce/Orders.
  """
  import Ecto.Query
  alias PolarLedger.Repo
  alias PolarLedger.Finance.Ledger.{Account, Entry}

  @doc """
  Creates a new account.
  """
  def create_account(attrs) do
    %Account{}
    |> Account.changeset(attrs)
    |> Repo.insert()
  end

  def get_account_by_name(name) do
    Repo.get_by(Account, name: name)
  end

  def get_accounts_sum_for_entity(legal_entity_id, type) do
    Account
    |> where(legal_entity_id: ^legal_entity_id, type: ^type)
    |> select([a], sum(a.balance))
    |> Repo.one()
  end

  # New Helper for Reconciler
  def list_externally_mapped_accounts do
    # external_mapping defaults to %{} — filter for non-empty JSONB objects only
    Account
    |> where([a], fragment("? != '{}'::jsonb", a.external_mapping))
    |> Repo.all()
  end

  # New Helper for Reporting
  def list_entries_by_date_range(start_date, end_date) do
    Entry
    |> where([e], e.inserted_at >= ^start_date and e.inserted_at <= ^end_date)
    |> Repo.all()
  end

  @doc "Returns credit entries on :revenue accounts for a given entity and date range."
  def list_revenue_credit_entries(legal_entity_id, start_date, end_date) do
    from(e in Entry,
      join: a in Account,
      on: a.id == e.credit_account_id,
      where: a.legal_entity_id == ^legal_entity_id,
      where: a.type == :revenue,
      where: e.inserted_at >= ^start_date,
      where: e.inserted_at <= ^end_date
    )
    |> Repo.all()
  end

  @doc "Returns all accounts."
  def list_accounts do
    Repo.all(Account)
  end

  # --- READ-ONLY QUERY FUNCTIONS ---

  @doc "Efficiently fetches only the balance for a single account."
  def get_account_balance(account_id) do
    from(a in Account, where: a.id == ^account_id, select: a.balance)
    |> Repo.one()
  end

  @doc "Builds a dynamic query to filter ledger entries."
  def list_account_transactions(account_id, filters) do
    # Start with base query: find all entries related to this account
    base_query =
      from(l in Entry,
        where: l.debit_account_id == ^account_id or l.credit_account_id == ^account_id,
        order_by: [desc: l.inserted_at, desc: l.id]
      )

    # Dynamically apply filters
    Enum.reduce(filters, base_query, fn filter, query ->
      apply_transaction_filter(filter, query, account_id)
    end)
    |> Repo.all()
  end

  # Private helper to apply individual filters
  defp apply_transaction_filter({:date_range, {start_date, end_date}}, query, _account_id) do
    from(q in query, where: q.inserted_at >= ^start_date and q.inserted_at <= ^end_date)
  end

  defp apply_transaction_filter({:metadata_contains, metadata_map}, query, _account_id) do
    # PostgreSQL JSONB containment operator for efficient searching
    from(q in query, where: fragment("? @> ?", q.metadata, ^metadata_map))
  end

  defp apply_transaction_filter({:type, :credit}, query, account_id) do
    from(q in query, where: q.credit_account_id == ^account_id)
  end

  defp apply_transaction_filter({:type, :debit}, query, account_id) do
    from(q in query, where: q.debit_account_id == ^account_id)
  end

  # Ignore unknown filters
  defp apply_transaction_filter(_, query, _account_id), do: query
end
