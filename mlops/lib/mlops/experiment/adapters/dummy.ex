defmodule MLOps.Experiment.Adapters.Dummy do
  @moduledoc """
  Dummy adapter — always returns a stub experiment run.

  Useful for testing the pipeline end-to-end without real ML dependencies,
  and for validating that the Oban worker, telemetry, and sinking
  contracts all wire together correctly.
  """
  @behaviour MLOps.Experiment.Contract

  alias MLOps.Experiment.Run

  @impl true
  def run(_dataset, config) do
    run = %Run{
      name: Map.get(config, :name, "dummy-run-#{timestamp()}"),
      status: "completed",
      adapter: "dummy",
      ingestion_source: config[:source],
      params: %{"dummy" => true},
      metrics: %{"accuracy" => 1.0},
      tags: ["dummy", "test"],
      completed_at: DateTime.utc_now()
    }

    {:ok, run}
  end

  @impl true
  def evaluate(_run, _dataset, _config) do
    {:ok, %{"accuracy" => 1.0, "precision" => 1.0, "recall" => 1.0, "f1" => 1.0}}
  end

  defp timestamp, do: DateTime.utc_now() |> DateTime.to_unix(:millisecond) |> Integer.to_string()
end
