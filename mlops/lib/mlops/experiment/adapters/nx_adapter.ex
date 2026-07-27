defmodule MLOps.Experiment.Adapters.Nx do
  @moduledoc """
  Nx/Scholar training adapter — the default experiment runner.

  Uses pure Elixir Nx.BinaryBackend (zero native compilation).
  Supports:
  - Logistic Regression (classification) — 2 classes
  - Linear Regression (continuous targets)
  - KMeans (unsupervised clustering)

  Returns plain maps. No database, no state.
  """
  @behaviour MLOps.Experiment.Contract

  @impl true
  def run(dataset, config) do
    model_type = Map.get(config, :model) || infer_model(dataset)

    case train_model(model_type, dataset, config) do
      {:ok, model_state, params} ->
        model_binary = :erlang.term_to_binary(model_state)
        run_id = "run-#{model_type}-#{timestamp()}"

        {:ok, %{
          id: run_id,
          model_type: model_type,
          model_binary: model_binary,
          params: Map.put(params, "__model_state__", model_state)
        }}

      {:error, reason} ->
        {:error, reason}
    end
  end

  @impl true
  def evaluate(run_data, dataset, config) do
    model_type = Map.get(config, :model, run_data[:model_type] || "logistic_regression")
    model_state = run_data[:params]["__model_state__"]

    predictions = predict(model_type, model_state, dataset.features)
    metrics = MLOps.Metrics.Evaluator.compute(predictions, dataset.labels, model_type)

    {:ok, metrics}
  end

  # ── Training dispatch ──────────────────────────────────────────────

  defp train_model("logistic_regression", dataset, config) do
    {x_train, y_train} = split_data(dataset, config)
    y = y_train |> Nx.as_type(:s64)

    model = Scholar.Linear.LogisticRegression.fit(x_train, y, num_classes: 2)
    {:ok, model, %{}}
  end

  defp train_model("linear_regression", dataset, config) do
    {x_train, y_train} = split_data(dataset, config)
    y = Nx.reshape(y_train, {Nx.axis_size(y_train, 0), 1})

    model = Scholar.Linear.LinearRegression.fit(x_train, y)
    {:ok, model, %{}}
  end

  defp train_model("kmeans", dataset, config) do
    k = Map.get(config, :k, 3)
    x_train = dataset.features

    model = Scholar.Cluster.KMeans.fit(x_train, num_clusters: k, key: Nx.Random.key(42))
    {:ok, model, %{}}
  end

  # ── Prediction ─────────────────────────────────────────────────────

  defp predict("logistic_regression", model, features) do
    scores = Scholar.Linear.LogisticRegression.predict(model, features)
    Nx.greater(scores, Nx.tensor(0.5)) |> Nx.as_type(:s64)
  end

  defp predict("linear_regression", model, features) do
    Scholar.Linear.LinearRegression.predict(model, features) |> Nx.squeeze()
  end

  defp predict("kmeans", model, features) do
    Scholar.Cluster.KMeans.predict(model, features)
  end

  # ── Helpers ────────────────────────────────────────────────────────

  defp infer_model(dataset) do
    cond do
      is_nil(dataset.labels) -> "kmeans"
      is_classification?(dataset.labels) -> "logistic_regression"
      true -> "linear_regression"
    end
  end

  defp is_classification?(labels) do
    # Count unique labels — manual implementation compatible with all Nx versions
    flat = labels |> Nx.as_type(:s64) |> Nx.reshape({:auto}) |> Nx.sort()
    n = Nx.axis_size(flat, 0)
    shifted = Nx.concatenate([Nx.tensor([-1], type: :s64), Nx.slice_along_axis(flat, 0, n - 1)])
    unique = Nx.not_equal(flat, shifted) |> Nx.sum() |> Nx.to_number()
    unique <= 10
  end

  defp split_data(dataset, config) do
    holdout = Map.get(config, :holdout, 0.2)
    n = Nx.axis_size(dataset.features, 0)
    split_idx = round(n * (1 - holdout))

    x_train = dataset.features[0..(split_idx - 1)]
    y_train = dataset.labels[0..(split_idx - 1)]

    {x_train, y_train}
  end

  defp timestamp do
    DateTime.utc_now() |> DateTime.to_unix(:millisecond) |> Integer.to_string()
  end
end
