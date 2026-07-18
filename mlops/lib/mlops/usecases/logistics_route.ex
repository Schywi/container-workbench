defmodule MLOps.Usecases.LogisticsRoute do
  @moduledoc """
  **Delivery Route Clustering** — the logistics use case.

  Groups delivery points into optimal route clusters based on GPS coordinates,
  distance from depot, and delivery time windows.

  ## Experiment
  - **Source**: synthetic clustering data (3 gaussian blobs)
  - **Model**: KMeans (unsupervised, k=3)
  - **Output**: cluster assignments, cluster count, tag tier

  ## Tags
  `logistics`, `route_optimization`, `clustering`, `last_mile`

  ## Example
      MLOps.run(usecase: :logistics_route)
      mix mlops.run --usecase logistics_route
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/clustering",
      model: "kmeans",
      tags: [
        "logistics",
        "route_optimization",
        "clustering",
        "last_mile"
      ]
    }
  end

  @impl true
  def description do
    """
    Logistics — Delivery Route Clustering.
    Clusters 300 synthetic delivery points (GPS + time-window features)
    into 3 optimal route groups using KMeans. Unsupervised — no labels needed.
    Auto-infers cluster count from data structure.
    """
  end
end
