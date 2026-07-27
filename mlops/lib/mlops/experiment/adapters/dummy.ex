defmodule MLOps.Experiment.Adapters.Dummy do
  @moduledoc """
  Dummy adapter — always returns a stub experiment run.

  Useful for testing the pipeline end-to-end without real ML dependencies.
  """
  @behaviour MLOps.Experiment.Contract

  @impl true
  def run(_dataset, config) do
    {:ok, %{
      id: "dummy-#{timestamp()}",
      model_type: "dummy",
      model_binary: nil,
      params: %{"dummy" => true}
    }}
  end

  @impl true
  def evaluate(_run_data, _dataset, _config) do
    {:ok, %{"accuracy" => 1.0, "precision" => 1.0, "recall" => 1.0, "f1" => 1.0}}
  end

  defp timestamp, do: DateTime.utc_now() |> DateTime.to_unix(:millisecond) |> Integer.to_string()
end
