defmodule MLOps.Sinking do
  @moduledoc """
  Sinking facade — persists results to all configured sink adapters.

  Config key: `:mlops, :sink_adapters` (list of adapter modules)
  Default: `[MLOps.Sinking.Adapters.Postgres]`

  Each adapter is called in sequence. Failures in one adapter do not
  prevent other adapters from running.
  """
  alias MLOps.Experiment.Run

  @adapters Application.compile_env(:mlops, :sink_adapters, [MLOps.Sinking.Adapters.Postgres])

  @doc """
  Sink experiment results to all configured adapters.
  """
  def sink(%Run{} = run, metrics, tags) do
    MLOps.Telemetry.with_span("sinking.sink", %{adapters: inspect(@adapters)}, fn ->
      results =
        Enum.map(@adapters, fn adapter ->
          MLOps.Telemetry.with_span("sinking.#{adapter_name(adapter)}", %{}, fn ->
            adapter.sink(run, metrics, tags)
          end)
        end)

      errors = Enum.filter(results, &match?({:error, _}, &1))

      if errors == [] do
        :ok
      else
        {:error, errors}
      end
    end)
  end

  defp adapter_name(module) do
    module |> Module.split() |> List.last() |> String.downcase()
  end
end
