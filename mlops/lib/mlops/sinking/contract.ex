defmodule MLOps.Sinking.Contract do
  @moduledoc """
  Behaviour for data/model sinking adapters.

  Each adapter persists experiment results (model binaries, metrics, tags)
  to a destination: Postgres, MinIO/S3, or MLflow tracking server.
  """
  alias MLOps.Experiment.Run

  @doc """
  Persist experiment run results.

  Receives the run struct, computed metrics, and auto-generated tags.
  Returns `:ok` or `{:error, reason}`.
  """
  @callback sink(run :: Run.t(), metrics :: map(), tags :: [String.t()]) ::
              :ok | {:error, term()}
end
