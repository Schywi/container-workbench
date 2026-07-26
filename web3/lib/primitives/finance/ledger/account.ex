defmodule PolarLedger.Finance.Ledger.Account do
  @moduledoc """
  Represents a "Financial Node" or a distinct bucket of value in the system.

  This is the core schema for the double-entry ledger. Every financial event
  is a transfer of value between two or more of these accounts.

  ## Fields
  - `name`: Human-readable identifier (e.g., "User:123 USD Wallet", "Stripe Clearing USD").
  - `type`: Accounting classification (:asset, :liability, :equity, :revenue, :expense).
  - `balance`: Current value in smallest currency unit (e.g., cents).
  - `legal_entity_id`: CRITICAL for multi-jurisdiction support ("argox_cayman", "argox_dubai").
  - `external_mapping`: Links to real-world IDs (e.g., `%{provider: "stripe", id: "acct_123"}`).
  """
  use Ecto.Schema
  import Ecto.Changeset

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id
  @types [:asset, :liability, :equity, :revenue, :expense]

  schema "finance_accounts" do
    field(:name, :string)
    field(:type, Ecto.Enum, values: @types)
    field(:currency, :string)
    field(:balance, :integer, default: 0)

    # The "Wall" between jurisdictions.
    # Assets in "dubai" cannot cover liabilities in "cayman".
    field(:legal_entity_id, :string)

    # The "Sink" Link.
    # If this is "Stripe Clearing", this map might hold `%{provider: "stripe"}`.
    field(:external_mapping, :map, default: %{})

    timestamps(type: :utc_datetime)
  end

  @doc false
  def changeset(account, attrs) do
    account
    |> cast(attrs, [:name, :type, :currency, :balance, :legal_entity_id, :external_mapping])
    |> validate_required([:name, :type, :currency, :balance, :legal_entity_id])
    |> validate_length(:currency, min: 3, max: 10)
    # Ensure account names are unique per entity/currency to prevent duplicates
    |> unique_constraint(:name, name: :finance_accounts_name_entity_currency_index)
  end
end
