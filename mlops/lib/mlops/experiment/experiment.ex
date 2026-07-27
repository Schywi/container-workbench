defmodule MLOps.Experiment do
  @moduledoc """
  Experiment facade — delegates to the configured adapter.

  Config key: `:mlops, :experiment_adapter`
  Default: `MLOps.Experiment.Adapters.Nx`
  """

  @adapter Application.compile_env(:mlops, :experiment_adapter, MLOps.Experiment.Adapters.Nx)

  @doc """
  Run an experiment (train) via the configured adapter.

  Returns `{:ok, run_data_map}` where run_data_map has keys:
    :id, :model_type, :model_binary, :params
  """
  def run(dataset, config \\ %{}) do
    MLOps.Telemetry.with_span("experiment.run", %{adapter: inspect(@adapter)}, fn ->
      @adapter.run(dataset, config)
    end)
  end

  @doc """
  Evaluate a trained run via the configured adapter.

  Returns `{:ok, %{"accuracy" => 0.95, ...}}`
  """
  def evaluate(run_data, dataset, config \\ %{}) do
    MLOps.Telemetry.with_span("experiment.evaluate", %{}, fn ->
      @adapter.evaluate(run_data, dataset, config)
    end)
  end
end
