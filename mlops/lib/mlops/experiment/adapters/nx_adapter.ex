defmodule MLOps.Experiment.Adapters.Nx do
  @moduledoc """
  Nx/Scholar training adapter — the default experiment runner.

  Uses pure Elixir Nx.BinaryBackend (zero native compilation).
  Supports:
  - Logistic Regression (classification)
  - Linear Regression (regression)
  - KMeans (unsupervised clustering)

  Model selection is driven by the config map:
    %{model: "logistic_regression"}  (default when labels present)
    %{model: "linear_regression"}    (default when labels present and regression)
    %{model: "kmeans"}              (default when no labels)
  """
  @behaviour MLOps.Experiment.Contract

  alias MLOps.Experiment.Run

  @impl true
  def run(dataset, config) do
    model_type = Map.get(config, :model) || infer_model(dataset)

    case train_model(model_type, dataset, config) do
      {:ok, model_state, params} ->
        run = build_run(model_type, dataset, model_state, params, config)
        {:ok, run}

      {:error, reason} ->
        {:error, reason}
    end
  end

  @impl true
  def evaluate(%Run{params: params} = run, dataset, config) do
    model_type = Map.get(config, :model, "logistic_regression")

    # Deserialize model from binary
    model_state = params["__model_state__"]

    predictions = predict(model_type, model_state, dataset.features)
    metrics = MLOps.Metrics.Evaluator.compute(predictions, dataset.labels, model_type)

    {:ok, metrics}
  end

  # ── Training dispatch ──────────────────────────────────────────────

  defp train_model("logistic_regression", dataset, config) do
    {x_train, y_train} = split_data(dataset, config)

    # Convert labels to 0/1 integers for Scholar
    y = y_train |> Nx.as_type(:s64)

    model = Scholar.Linear.LogisticRegression.fit(x_train, y, num_classes: 2)
    params = %{"coefficients" => model.coefficients, "intercept" => model.intercept}

    {:ok, model, params}
  end

  defp train_model("linear_regression", dataset, config) do
    {x_train, y_train} = split_data(dataset, config)

    y = Nx.reshape(y_train, {Nx.axis_size(y_train, 0), 1})
    model = Scholar.Linear.LinearRegression.fit(x_train, y)
    params = %{"coefficients" => model.coefficients, "intercept" => model.intercept}

    {:ok, model, params}
  end

  defp train_model("kmeans", dataset, config) do
    k = Map.get(config, :k, 3)
    x_train = dataset.features

    model = Scholar.Cluster.KMeans.fit(x_train, num_clusters: k, seed: 42)
    params = %{"cluster_centers" => model.cluster_centers, "k" => k}

    {:ok, model, params}
  end

  # ── Prediction ─────────────────────────────────────────────────────

  defp predict("logistic_regression", model, features) do
    scores = Scholar.Linear.LogisticRegression.predict(model, features)
    # Threshold at 0.5 for binary classification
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
    unique = labels |> Nx.as_type(:s64) |> Nx.unique() |> Nx.size() |> Nx.to_number()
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

  defp build_run(model_type, dataset, model_state, params, config) do
    model_binary = :erlang.term_to_binary(model_state)

    %Run{
      name: Map.get(config, :name, "run-#{model_type}-#{timestamp()}"),
      status: "completed",
      adapter: "nx_adapter",
      ingestion_source: dataset.metadata[:source],
      params: Map.put(params, "__model_type__", model_type) |> Map.put("__model_state__", model_state),
      model_binary: model_binary,
      tags: build_tags(model_type, dataset, config),
      completed_at: DateTime.utc_now()
    }
  end

  defp build_tags(model_type, dataset, config) do
    base = [
      "mlops",
      model_type,
      dataset.metadata[:source] |> to_string(),
      "nx_binary_backend"
    ]

    custom = Map.get(config, :tags, [])
    base ++ custom
  end

  defp timestamp do
    DateTime.utc_now() |> DateTime.to_unix(:millisecond) |> Integer.to_string()
  end
end
