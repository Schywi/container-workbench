defmodule MLOps do
  @moduledoc """
  MLOps — a lean Elixir MLOps primitive.

  Three contracts, three adapter families, one Oban worker:

      Ingestion.receive(source)        → %Nx.Tensor{}
        ↓
      Experiment.run(dataset, config)  → %ExperimentRun{}
        ↓
      Experiment.evaluate(run, data)   → %Metrics{}
        ↓
      Sinking.sink(run, metrics, tags) → :ok

  No Phoenix. No UI. No business rules. Just data in, experiment out.
  """
end
