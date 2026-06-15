defmodule MLOps.Ingestion.Adapters.Seeded do
  @moduledoc """
  Generates synthetic data for development and testing.

  Produces reproducible pseudo-random data using Nx.Random with a fixed key.
  Useful for demoing the pipeline without external data sources.

  ## Supported sources:
  - `"classification"` — two-class problem with gaussian clusters (default)
  - `"regression"` — noisy sine wave
  - `"clustering"` — three gaussian blobs
  """
  @behaviour MLOps.Ingestion.Contract

  @impl true
  def receive(source \\ "classification", _config) do
    case source do
      "classification" -> classification_data(500)
      "regression" -> regression_data(500)
      "clustering" -> clustering_data(300)
      _ -> classification_data(500)
    end
  end

  # Two gaussian clusters, separable — good for logistic regression / SVM demos
  defp classification_data(n) do
    key = Nx.Random.key(42)
    n2 = div(n, 2)

    # Class 0: centered at (-2, -2)
    {key1, key} = Nx.Random.split(key)
    c0 = Nx.Random.normal(key1, shape: {n2, 2}, mean: -2.0, standard_deviation: 1.0)

    # Class 1: centered at (2, 2)
    {key2, _key} = Nx.Random.split(key)
    c1 = Nx.Random.normal(key2, shape: {n - n2, 2}, mean: 2.0, standard_deviation: 1.0)

    features = Nx.concatenate([c0, c1])
    labels = Nx.concatenate([Nx.broadcast(0, {n2}), Nx.broadcast(1, {n - n2})])

    %{
      features: features,
      labels: labels,
      metadata: %{source: "seeded/classification", samples: n, features: 2, classes: 2}
    }
  end

  # Noisy sine wave: y = sin(x) + noise — good for regression demos
  defp regression_data(n) do
    key = Nx.Random.key(42)

    x = Nx.linspace(0, 4 * :math.pi(), n: n) |> Nx.reshape({n, 1})
    {key, _key} = Nx.Random.split(key)
    noise = Nx.Random.normal(key, shape: {n, 1}, mean: 0.0, standard_deviation: 0.15)
    y = Nx.sin(x) |> Nx.add(noise) |> Nx.squeeze()

    %{
      features: x,
      labels: y,
      metadata: %{source: "seeded/regression", samples: n, features: 1}
    }
  end

  # Three gaussian blobs — good for KMeans demos
  defp clustering_data(n) do
    key = Nx.Random.key(42)
    n3 = div(n, 3)

    {k1, key} = Nx.Random.split(key)
    c0 = Nx.Random.normal(k1, shape: {n3, 2}, mean: 0.0, standard_deviation: 1.0)

    {k2, key} = Nx.Random.split(key)
    c1 = Nx.Random.normal(k2, shape: {n3, 2}, mean: 5.0, standard_deviation: 0.8)

    {k3, _key} = Nx.Random.split(key)
    c2 = Nx.Random.normal(k3, shape: {n - 2 * n3, 2}, mean: -4.0, standard_deviation: 0.6)

    features = Nx.concatenate([c0, c1, c2])

    %{
      features: features,
      labels: nil,
      metadata: %{source: "seeded/clustering", samples: n, features: 2, clusters: 3}
    }
  end
end
