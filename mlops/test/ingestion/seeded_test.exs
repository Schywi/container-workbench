defmodule MLOps.Ingestion.SeededTest do
  use ExUnit.Case, async: true

  describe "receive/2 classification" do
    test "returns features and labels with correct shapes" do
      result = MLOps.Ingestion.Adapters.Seeded.receive("classification")

      assert %{features: features, labels: labels, metadata: meta} = result
      assert Nx.axis_size(features, 0) == 500
      assert Nx.axis_size(features, 1) == 2
      assert Nx.axis_size(labels, 0) == 500
      assert meta.source == "seeded/classification"
      assert meta.classes == 2
    end

    test "labels are binary (0 or 1)" do
      result = MLOps.Ingestion.Adapters.Seeded.receive("classification")
      unique_labels = result.labels |> Nx.unique() |> Nx.to_flat_list()
      assert Enum.sort(unique_labels) == [0, 1]
    end
  end

  describe "receive/2 regression" do
    test "returns features and continuous labels" do
      result = MLOps.Ingestion.Adapters.Seeded.receive("regression")

      assert %{features: features, labels: labels, metadata: meta} = result
      assert Nx.axis_size(features, 0) == 500
      assert Nx.axis_size(features, 1) == 1
      assert Nx.axis_size(labels, 0) == 500
      assert meta.source == "seeded/regression"
    end

    test "labels are roughly in sin range [-1, 1] with noise" do
      result = MLOps.Ingestion.Adapters.Seeded.receive("regression")
      values = result.labels |> Nx.to_flat_list()
      # sin(x) + noise(0.15) should be roughly in [-1.3, 1.3]
      assert Enum.all?(values, &(&1 >= -1.5 and &1 <= 1.5))
    end
  end

  describe "receive/2 clustering" do
    test "returns features with no labels" do
      result = MLOps.Ingestion.Adapters.Seeded.receive("clustering")

      assert %{features: features, labels: nil, metadata: meta} = result
      assert Nx.axis_size(features, 0) == 300
      assert Nx.axis_size(features, 1) == 2
      assert meta.clusters == 3
    end
  end
end
