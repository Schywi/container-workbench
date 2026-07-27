defmodule MLOps.Sinking.Contract do
  @moduledoc """
  Behaviour for data/model sinking adapters.

  Each adapter persists experiment results (model binaries, metrics, tags)
  to a destination: MinIO/S3, MLflow tracking server, local filesystem.

  All data is passed as plain maps. No Ecto, no database.
  """

  @doc """
  Persist experiment run results.

  Receives run_data map, computed metrics, and tags.
  Returns `{:ok, [artifact_references]}` or `{:error, reason}`.
  """
  @callback sink(run_data :: map(), metrics :: map(), tags :: [String.t()]) ::
              {:ok, [String.t()]} | {:error, term()}
end
