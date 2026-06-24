defmodule MLOps.Experiment do
  @moduledoc """
  Experiment facade — delegates to the configured adapter.

  Config key: `:mlops, :experiment_adapter`
  Default: `MLOps.Experiment.Adapters.Nx`
  """

  @adapter Application.compile_env(:mlops, :experiment_adapter, MLOps.Experiment.Adapters.Nx)

  @doc """
  Run an experiment (train) via the configured adapter.
  """
  def run(dataset, config \\ %{}) do
    MLOps.Telemetry.with_span("experiment.run", %{adapter: inspect(@adapter)}, fn ->
      @adapter.run(dataset, config)
    end)
  end

  @doc """
  Evaluate a trained run via the configured adapter.
  """
  def evaluate(run, dataset, config \\ %{}) do
    MLOps.Telemetry.with_span("experiment.evaluate", %{run_id: run.id}, fn ->
      @adapter.evaluate(run, dataset, config)
    end)
  end
end
