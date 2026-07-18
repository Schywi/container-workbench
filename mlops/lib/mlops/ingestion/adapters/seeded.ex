defmodule MLOps.Ingestion.Adapters.Seeded do
  @moduledoc """
  Generates synthetic data for development and testing.

  Uses deterministic formulas (no loops, no Nx.Random) — runs in milliseconds.
  Produces reproducible results: same source + same config = same tensors.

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

  # Two gaussian clusters via sin/cos pattern — always separable
  defp classification_data(n) do
    n2 = div(n, 2)

    # Use sin/cos on a linspace to create separable 2D clusters
    # sin(0..pi) gives values [-1, 1]; cos gives [-1, 1]
    # Scale and offset to separate the two classes
    t = Nx.linspace(0, :math.pi(), n: n2)

    # Class 0: sin pattern around (-2, -2) with noise
    x0 = Nx.sin(Nx.multiply(t, 3.0)) |> Nx.reshape({n2, 1})
    y0 = Nx.cos(Nx.multiply(t, 5.0)) |> Nx.reshape({n2, 1})
    c0 = Nx.concatenate([Nx.subtract(x0, 2.0), Nx.subtract(y0, 2.0)], axis: 1)

    # Class 1: different phase, centered at (2, 2)
    t2 = Nx.linspace(0, :math.pi(), n: n - n2)
    x1 = Nx.sin(Nx.add(Nx.multiply(t2, 3.0), 0.5)) |> Nx.reshape({n - n2, 1})
    y1 = Nx.cos(Nx.add(Nx.multiply(t2, 5.0), 0.7)) |> Nx.reshape({n - n2, 1})
    c1 = Nx.concatenate([Nx.add(x1, 2.0), Nx.add(y1, 2.0)], axis: 1)

    features = Nx.concatenate([c0, c1])
    labels = Nx.concatenate([Nx.broadcast(0, {n2}), Nx.broadcast(1, {n - n2})])

    %{
      features: features,
      labels: labels,
      metadata: %{source: "seeded/classification", samples: n, features: 2, classes: 2}
    }
  end

  # Noisy sine wave — sin(x) + small perturbation
  defp regression_data(n) do
    x = Nx.linspace(0, 4 * :math.pi(), n: n) |> Nx.reshape({n, 1})
    # Add a deterministic "noise" pattern: small sin/cos at different frequency
    noise = Nx.linspace(0, 100 * :math.pi(), n: n) |> Nx.sin() |> Nx.multiply(0.15) |> Nx.reshape({n, 1})
    y = Nx.add(Nx.sin(x), noise) |> Nx.squeeze()

    %{
      features: x,
      labels: y,
      metadata: %{source: "seeded/regression", samples: n, features: 1}
    }
  end

  # Three distinct clusters via sin/cos with different offsets
  defp clustering_data(n) do
    n3 = div(n, 3)

    t = Nx.linspace(0, :math.pi(), n: n3)

    # Cluster 0: centered near (0, 0)
    c0 = Nx.concatenate([
      Nx.sin(Nx.multiply(t, 7.0)) |> Nx.reshape({n3, 1}),
      Nx.cos(Nx.multiply(t, 4.0)) |> Nx.reshape({n3, 1})
    ], axis: 1)

    # Cluster 1: centered near (5, 5), tighter spread
    c1 = Nx.concatenate([
      Nx.sin(Nx.multiply(t, 7.0)) |> Nx.multiply(0.5) |> Nx.add(5.0) |> Nx.reshape({n3, 1}),
      Nx.cos(Nx.multiply(t, 4.0)) |> Nx.multiply(0.5) |> Nx.add(5.0) |> Nx.reshape({n3, 1})
    ], axis: 1)

    # Cluster 2: centered near (-4, -4)
    t2 = Nx.linspace(0, :math.pi(), n: n - 2 * n3)
    c2 = Nx.concatenate([
      Nx.sin(Nx.multiply(t2, 7.0)) |> Nx.multiply(0.8) |> Nx.subtract(4.0) |> Nx.reshape({n - 2 * n3, 1}),
      Nx.cos(Nx.multiply(t2, 4.0)) |> Nx.multiply(0.8) |> Nx.subtract(4.0) |> Nx.reshape({n - 2 * n3, 1})
    ], axis: 1)

    features = Nx.concatenate([c0, c1, c2])

    %{
      features: features,
      labels: nil,
      metadata: %{source: "seeded/clustering", samples: n, features: 2, clusters: 3}
    }
  end
end
