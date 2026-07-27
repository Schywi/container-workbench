defmodule PolarLedger.Repo.Migrations.CreateSchemas do
  use Ecto.Migration

  def change do
    execute "CREATE SCHEMA IF NOT EXISTS finance", "DROP SCHEMA IF EXISTS finance CASCADE"
    execute "CREATE SCHEMA IF NOT EXISTS monetization", "DROP SCHEMA IF EXISTS monetization CASCADE"
    execute "CREATE EXTENSION IF NOT EXISTS pgcrypto", "SELECT 1"
  end
end
