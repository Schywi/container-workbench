defmodule MLOps.Experiment.Contract do
  @moduledoc """
  Behaviour for experiment/training adapters.

  Each adapter consumes an Nx tensor dataset and produces a trained model
  plus metadata. Returns plain maps — no Ecto, no database.
  """

  @type run_data :: %{
          required(:id) => String.t(),
          required(:model_type) => String.t(),
          optional(:model_binary) => binary() | nil,
          optional(:params) => map()
        }

  @doc """
  Train a model on the given dataset.

  Returns `{:ok, run_data}` on success, `{:error, reason}` on failure.
  """
  @callback run(dataset :: map(), config :: map()) ::
              {:ok, run_data()} | {:error, term()}

  @doc """
  Evaluate a trained model on a holdout dataset.

  Returns `{:ok, %{metrics_map}}` on success.
  """
  @callback evaluate(run_data :: run_data(), dataset :: map(), config :: map()) ::
              {:ok, map()} | {:error, term()}
end
