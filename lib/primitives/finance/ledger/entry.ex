defmodule PolarLedger.Finance.Ledger.Entry do
  @moduledoc """
  Represents an immutable, single entry (a debit or a credit) in the double-entry ledger.

  ## The Invariant
  A complete "Business Transaction" consists of at least two LedgerEntry records
  that share the same `transaction_id`.
  - Sum(Amount) where direction=debit MUST EQUAL Sum(Amount) where direction=credit.

  ## Attribution (The "Why")
  The `metadata` field replaces the coupled columns like `order_id` or `purchase_order_id`.
  We store the "Source of Truth" references here.
  Example: `%{source: "commerce_order", source_id: "order_123", sku: "keychain"}`
  """
  use Ecto.Schema
  import Ecto.Changeset

  alias PolarLedger.Finance.Ledger.Account

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id

  schema "finance_ledger_entries" do
    # Groups the debit/credit pair together
    field(:transaction_id, :binary_id)

    belongs_to(:debit_account, Account, foreign_key: :debit_account_id)
    belongs_to(:credit_account, Account, foreign_key: :credit_account_id)

    field(:amount, :integer)
    field(:currency, :string)

    # Decoupled attribution. 
    # Instead of `field :order_id`, we put `order_id` inside this map.
    field(:metadata, :map, default: %{})

    timestamps(updated_at: false, type: :utc_datetime)
  end

  @doc false
  def changeset(entry, attrs) do
    entry
    |> cast(attrs, [
      :transaction_id,
      :debit_account_id,
      :credit_account_id,
      :amount,
      :currency,
      :metadata
    ])
    |> validate_required([
      :transaction_id,
      :debit_account_id,
      :credit_account_id,
      :amount,
      :currency
    ])
    |> validate_number(:amount, greater_than: 0, message: "amount must be positive")
    |> foreign_key_constraint(:debit_account_id)
    |> foreign_key_constraint(:credit_account_id)
  end
end
