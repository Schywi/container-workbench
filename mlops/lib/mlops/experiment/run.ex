defmodule MLOps.Experiment.Run do
  @moduledoc """
  Ecto schema for a single experiment run.

  Captures everything needed to reproduce or inspect a completed pipeline run:
  what adapter was used, what parameters, the model binary, metrics, and tags.
  """
  use Ecto.Schema
  import Ecto.Changeset

  @type t :: %__MODULE__{
          id: Ecto.UUID.t(),
          name: String.t(),
          status: String.t(),
          adapter: String.t(),
          ingestion_source: String.t() | nil,
          params: map() | nil,
          metrics: map() | nil,
          tags: [String.t()] | nil,
          model_binary: binary() | nil,
          model_binary_path: String.t() | nil,
          artifact_uri: String.t() | nil,
          error_message: String.t() | nil,
          completed_at: DateTime.t() | nil,
          inserted_at: DateTime.t(),
          updated_at: DateTime.t()
        }

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id
  schema "experiment_runs" do
    field :name, :string
    field :status, :string, default: "pending"
    field :adapter, :string
    field :ingestion_source, :string
    field :params, :map
    field :metrics, :map
    field :tags, {:array, :string}
    field :model_binary, :binary
    field :model_binary_path, :string
    field :artifact_uri, :string
    field :error_message, :string
    field :completed_at, :utc_datetime

    timestamps()
  end

  def changeset(run, attrs) do
    run
    |> cast(attrs, [
      :name,
      :status,
      :adapter,
      :ingestion_source,
      :params,
      :metrics,
      :tags,
      :model_binary,
      :model_binary_path,
      :artifact_uri,
      :error_message,
      :completed_at
    ])
    |> validate_required([:name, :adapter])
    |> unique_constraint(:name)
  end
end
