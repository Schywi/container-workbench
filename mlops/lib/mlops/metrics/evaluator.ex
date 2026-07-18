defmodule MLOps.Metrics.Evaluator do
  @moduledoc """
  Compute standard ML metrics from predictions vs ground truth.

  All computations use pure Nx (Nx.BinaryBackend compatible).
  No external metric library needed.
  """

  @doc """
  Compute metrics for the given model type.

  Returns a map of metric_name => float_value.
  """
  def compute(predictions, labels, model_type \\ "logistic_regression")

  # Classification metrics
  def compute(predictions, labels, model_type)
      when model_type in ["logistic_regression"] do
    pred_flat = Nx.as_type(predictions, :s64) |> Nx.squeeze()
    true_flat = Nx.as_type(labels, :s64) |> Nx.reshape(pred_flat.shape)

    %{
      "accuracy" => accuracy(pred_flat, true_flat),
      "precision" => precision(pred_flat, true_flat),
      "recall" => recall(pred_flat, true_flat),
      "f1" => f1(pred_flat, true_flat),
      "samples" => Nx.axis_size(true_flat, 0)
    }
  end

  # Regression metrics
  def compute(predictions, labels, "linear_regression") do
    pred_flat = Nx.as_type(predictions, :f32) |> Nx.squeeze()
    true_flat = Nx.as_type(labels, :f32) |> Nx.reshape(pred_flat.shape)

    mse = mse(pred_flat, true_flat)

    %{
      "mse" => mse,
      "rmse" => :math.sqrt(mse),
      "mae" => mae(pred_flat, true_flat),
      "samples" => Nx.axis_size(true_flat, 0)
    }
  end

  # Clustering metrics
  def compute(predictions, _labels, "kmeans") do
    flat = predictions |> Nx.as_type(:s64) |> Nx.sort()
    n = Nx.axis_size(flat, 0)
    shifted = Nx.concatenate([Nx.tensor([-1], type: :s64), Nx.slice_along_axis(flat, 0, n - 1)])
    clusters = Nx.not_equal(flat, shifted) |> Nx.sum() |> Nx.to_number()
    %{
      "samples" => Nx.axis_size(predictions, 0),
      "clusters_found" => clusters
    }
  end

  # Generic fallback
  def compute(_predictions, _labels, _model_type) do
    %{"note" => "no_metrics_for_this_model_type"}
  end

  # ── Metric implementations ─────────────────────────────────────────

  defp accuracy(pred, actual) do
    correct = Nx.equal(pred, actual) |> Nx.sum() |> Nx.to_number()
    total = Nx.axis_size(actual, 0)
    correct / total
  end

  defp precision(pred, actual) do
    tp = Nx.logical_and(Nx.equal(pred, 1), Nx.equal(actual, 1)) |> Nx.sum() |> Nx.to_number()
    fp = Nx.logical_and(Nx.equal(pred, 1), Nx.equal(actual, 0)) |> Nx.sum() |> Nx.to_number()
    denom = tp + fp
    if denom == 0, do: 0.0, else: tp / denom
  end

  defp recall(pred, actual) do
    tp = Nx.logical_and(Nx.equal(pred, 1), Nx.equal(actual, 1)) |> Nx.sum() |> Nx.to_number()
    fn_count = Nx.logical_and(Nx.equal(pred, 0), Nx.equal(actual, 1)) |> Nx.sum() |> Nx.to_number()
    denom = tp + fn_count
    if denom == 0, do: 0.0, else: tp / denom
  end

  defp f1(pred, actual) do
    p = precision(pred, actual)
    r = recall(pred, actual)
    denom = p + r
    if denom == 0, do: 0.0, else: 2 * p * r / denom
  end

  defp mse(pred, actual) do
    Nx.subtract(pred, actual)
    |> Nx.pow(2)
    |> Nx.mean()
    |> Nx.to_number()
  end

  defp mae(pred, actual) do
    Nx.subtract(pred, actual)
    |> Nx.abs()
    |> Nx.mean()
    |> Nx.to_number()
  end
end
