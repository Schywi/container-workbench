defmodule MLOps.Experiment.Contract do
  @moduledoc """
  Behaviour for experiment/training adapters.

  Each adapter consumes an Nx tensor dataset and produces a trained model
  artifact plus metadata about the training run.
  """

  @doc """
  Train a model on the given dataset.

  Returns `{:ok, %ExperimentRun{}}` on success, `{:error, reason}` on failure.
  """
  @callback run(dataset :: map(), config :: map()) ::
              {:ok, MLOps.Experiment.Run.t()} | {:error, term()}

  @doc """
  Evaluate a trained model on a holdout dataset.

  Returns `{:ok, %{metrics_map}}` on success.
  """
  @callback evaluate(run :: MLOps.Experiment.Run.t(), dataset :: map(), config :: map()) ::
              {:ok, map()} | {:error, term()}
end
