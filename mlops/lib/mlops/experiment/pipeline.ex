defmodule MLOps.Pipeline do
  @moduledoc """
  The full MLOps pipeline as a plain synchronous function.

  No job queue. No database. No state. Just:

      receive → train → evaluate → tag → sink

  This is the heart of the primitive. Everything else is infrastructure.
  """

  @doc """
  Run the pipeline end-to-end.

  Returns `{:ok, %{metrics: map(), tags: [String.t()], artifacts: [String.t()]}}`
  """
  def run(source, config \\ %{}, extra_tags \\ []) do
    MLOps.Telemetry.with_span("pipeline.run", %{source: source}, fn ->
      # 1. RECEIVE
      dataset =
        MLOps.Telemetry.with_span("pipeline.ingestion", %{source: source}, fn ->
          MLOps.Ingestion.receive(source, config)
        end)

      # 2. TRAIN
      {:ok, run_data} =
        MLOps.Telemetry.with_span("pipeline.training", %{}, fn ->
          MLOps.Experiment.run(dataset, config)
        end)

      # 3. EVALUATE
      {:ok, metrics} =
        MLOps.Telemetry.with_span("pipeline.evaluation", %{}, fn ->
          MLOps.Experiment.evaluate(run_data, dataset, config)
        end)

      # 4. TAG
      tags = build_tags(run_data, metrics, dataset, config, extra_tags)

      # 5. SINK
      artifacts =
        MLOps.Telemetry.with_span("pipeline.sinking", %{tags: tags}, fn ->
          MLOps.Sinking.sink(run_data, metrics, tags)
        end)

      {:ok, %{
        run_id: run_data[:id] || run_data["id"],
        model_type: run_data[:model_type] || run_data["model_type"],
        metrics: metrics,
        tags: tags,
        artifacts: artifacts
      }}
    end)
  end

  # ── Auto-tagging ────────────────────────────────────────────────────

  defp build_tags(run_data, metrics, dataset, config, extra_tags) do
    model_type = run_data[:model_type] || run_data["model_type"] || "unknown"

    base =
      ["mlops", model_type, dataset.metadata[:source] |> to_string()] ++
        confidence_tier(metrics, model_type) ++
        data_characteristics(dataset) ++
        extra_tags ++
        Map.get(config, :tags, [])

    base |> Enum.uniq()
  end

  defp confidence_tier(metrics, "logistic_regression") do
    acc = Map.get(metrics, "accuracy", 0.0)
    [cond do
      acc >= 0.95 -> "high_confidence"
      acc >= 0.80 -> "medium_confidence"
      acc >= 0.60 -> "low_confidence"
      true -> "unreliable"
    end]
  end

  defp confidence_tier(metrics, "linear_regression") do
    rmse = Map.get(metrics, "rmse", 999.0)
    [cond do
      rmse <= 0.1 -> "high_confidence"
      rmse <= 0.5 -> "medium_confidence"
      rmse <= 1.0 -> "low_confidence"
      true -> "unreliable"
    end]
  end

  defp confidence_tier(_metrics, _model_type), do: ["unlabeled"]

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
