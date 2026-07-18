defmodule MLOps.Sinking do
  @moduledoc """
  Sinking facade — persists results to all configured sink adapters.

  Config key: `:mlops, :sink_adapters` (list of adapter modules)
  Default: `[MLOps.Sinking.Adapters.File]`

  Each adapter is called in sequence. Failures are collected but
  do not prevent other adapters from running.
  """

  @adapters Application.compile_env(:mlops, :sink_adapters, [MLOps.Sinking.Adapters.File])

  @doc """
  Sink experiment results to all configured adapters.

  Returns a flat list of artifact references from all sinks.
  """
  def sink(run_data, metrics, tags) do
    MLOps.Telemetry.with_span("sinking.sink", %{adapters: inspect(@adapters)}, fn ->
      @adapters
      |> Enum.flat_map(fn adapter ->
        case adapter.sink(run_data, metrics, tags) do
          {:ok, refs} -> refs
          {:error, _reason} -> []
        end
      end)
    end)
  end
end
