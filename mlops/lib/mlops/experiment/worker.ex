defmodule MLOps.Experiment.Worker do
  @moduledoc """
  Oban worker that chains the full MLOps pipeline:

      Ingestion.receive(source)
        → Experiment.run(dataset, config)
        → Experiment.evaluate(run, holdout)
        → auto-tag
        → Sinking.sink(run, metrics, tags)

  This is the heart of the primitive. Everything else is infrastructure.

  ## Job args
  - `experiment_id` — a unique identifier for this experiment run
  - `source` — ingestion source: "seeded/classification", "seeded/regression", "csv_file", etc.
  - `config` — optional map: %{model: "logistic_regression", tags: [...], holdout: 0.2}
  """
  use Oban.Worker,
    queue: :experiments,
    max_attempts: 3

  alias MLOps.Experiment.Run
  alias MLOps.Repo

  @impl true
  def perform(%Oban.Job{args: args}) do
    experiment_id = Map.get(args, "experiment_id", "default")
    source = Map.get(args, "source", "seeded/classification")
    config = Map.get(args, "config", %{})

    MLOps.Telemetry.with_span("experiment.worker", %{
      experiment_id: experiment_id,
      source: source
    }, fn ->
      # 1. RECEIVE
      dataset =
        MLOps.Telemetry.with_span("worker.ingestion", %{source: source}, fn ->
          MLOps.Ingestion.receive(source, config)
        end)

      # 2. TRAIN
      {:ok, run} =
        MLOps.Telemetry.with_span("worker.training", %{}, fn ->
          MLOps.Experiment.run(dataset, config)
        end)

      # 3. EVALUATE
      {:ok, metrics} =
        MLOps.Telemetry.with_span("worker.evaluation", %{}, fn ->
          MLOps.Experiment.evaluate(run, dataset, config)
        end)

      # 4. TAG
      tags = build_tags(run, metrics, dataset, config)

      # 5. SINK
      MLOps.Telemetry.with_span("worker.sinking", %{tags: tags}, fn ->
        MLOps.Sinking.sink(%{run | tags: tags}, metrics, tags)
      end)

      :ok
    end)
  end

  # ── Auto-tagging ────────────────────────────────────────────────────

  defp build_tags(run, metrics, dataset, config) do
    base = (run.tags || []) ++ Map.get(config, :tags, [])

    # Confidence tier from metrics
    confidence = confidence_tier(metrics, run.params["__model_type__"])

    # Data characteristics
    data_tags = data_characteristics(dataset)

    (base ++ data_tags ++ [confidence]) |> Enum.uniq()
  end

  defp confidence_tier(metrics, "logistic_regression") do
    acc = Map.get(metrics, "accuracy", 0.0)
    cond do
      acc >= 0.95 -> "high_confidence"
      acc >= 0.80 -> "medium_confidence"
      acc >= 0.60 -> "low_confidence"
      true -> "unreliable"
    end
  end

  defp confidence_tier(metrics, "linear_regression") do
    rmse = Map.get(metrics, "rmse", 999.0)
    cond do
      rmse <= 0.1 -> "high_confidence"
      rmse <= 0.5 -> "medium_confidence"
      rmse <= 1.0 -> "low_confidence"
      true -> "unreliable"
    end
  end

  defp confidence_tier(_metrics, _model_type), do: "unlabeled"

  defp data_characteristics(dataset) do
    samples = dataset.metadata[:samples] || Nx.axis_size(dataset.features, 0)
    features = dataset.metadata[:features] || Nx.axis_size(dataset.features, 1)

    size_tag =
      cond do
        samples >= 10_000 -> "large_dataset"
        samples >= 1_000 -> "medium_dataset"
        true -> "small_dataset"
      end

    dim_tag =
      cond do
        features >= 50 -> "high_dimensional"
        features >= 10 -> "medium_dimensional"
        true -> "low_dimensional"
      end

    [size_tag, dim_tag]
  end
end
