defmodule MLOps.Repo.Migrations.CreateExperimentRuns do
  use Ecto.Migration

  def change do
    create table(:experiment_runs, primary_key: false) do
      add :id, :binary_id, primary_key: true

      add :name, :string, null: false
      add :status, :string, null: false, default: "pending"
      add :adapter, :string, null: false
      add :ingestion_source, :string
      add :params, :map
      add :metrics, :map
      add :tags, {:array, :string}
      add :model_binary, :binary
      add :model_binary_path, :string
      add :artifact_uri, :string
      add :error_message, :text
      add :completed_at, :utc_datetime

      timestamps()
    end

    create unique_index(:experiment_runs, [:name])
    create index(:experiment_runs, [:status])
    create index(:experiment_runs, [:inserted_at])
  end
end
