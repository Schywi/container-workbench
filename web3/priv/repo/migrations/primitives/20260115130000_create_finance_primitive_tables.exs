defmodule PolarLedger.Repo.Migrations.CreateFinancePrimitiveTables do
  use Ecto.Migration

  def change do
    # 1. Finance Accounts (Ledger)
    create_if_not_exists table(:finance_accounts, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :name, :string, null: false
      add :type, :string, null: false # asset, liability, equity, revenue, expense
      add :currency, :string, null: false
      add :balance, :integer, default: 0, null: false
      add :legal_entity_id, :string, null: false
      add :external_mapping, :map, default: %{}

      timestamps(type: :utc_datetime)
    end

    create_if_not_exists unique_index(:finance_accounts, [:name, :legal_entity_id, :currency], name: :finance_accounts_name_entity_currency_index)

    # 2. Finance Ledger Entries
    create_if_not_exists table(:finance_ledger_entries, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :transaction_id, :binary_id, null: false
      add :debit_account_id, references(:finance_accounts, type: :binary_id, on_delete: :nothing), null: false
      add :credit_account_id, references(:finance_accounts, type: :binary_id, on_delete: :nothing), null: false
      add :amount, :integer, null: false
      add :currency, :string, null: false
      add :metadata, :map, default: %{}

      timestamps(updated_at: false, type: :utc_datetime)
    end

    create_if_not_exists index(:finance_ledger_entries, [:transaction_id])
    create_if_not_exists index(:finance_ledger_entries, [:debit_account_id])
    create_if_not_exists index(:finance_ledger_entries, [:credit_account_id])

    # 3. Finance Bills (Accounts Payable)
    create_if_not_exists table(:finance_bills, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :vendor, :string, null: false
      add :category, :string, null: false
      add :entity_id, :string, null: false
      add :amount, :integer, null: false
      add :currency, :string, null: false
      add :due_date, :date, null: false
      add :status, :string, default: "pending", null: false
      add :payment_transaction_id, :string
      add :external_accounting_id, :string

      timestamps()
    end

    create_if_not_exists index(:finance_bills, [:status])
    create_if_not_exists index(:finance_bills, [:due_date])
    create_if_not_exists index(:finance_bills, [:vendor])
  end
end
