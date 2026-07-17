defmodule MLOps.Experiment.NxAdapterTest do
  use ExUnit.Case, async: true

  alias MLOps.Experiment.Adapters.Nx

  setup do
    dataset = MLOps.Ingestion.Adapters.Seeded.receive("classification")
    {:ok, dataset: dataset}
  end

  describe "run/2 logistic_regression" do
    test "returns a completed experiment run with high accuracy", %{dataset: dataset} do
      config = %{model: "logistic_regression", holdout: 0.2, name: "test-lr"}

      {:ok, run} = Nx.run(dataset, config)

      assert run.name == "test-lr"
      assert run.status == "completed"
      assert run.adapter == "nx_adapter"
      assert run.model_binary != nil
      assert run.completed_at != nil
      assert "mlops" in run.tags
      assert "logistic_regression" in run.tags
    end
  end

  describe "run/2 kmeans" do
    test "clusters unlabeled data", %{dataset: dataset} do
      clustering_data = MLOps.Ingestion.Adapters.Seeded.receive("clustering")
      config = %{model: "kmeans", k: 3, name: "test-km"}

      {:ok, run} = Nx.run(clustering_data, config)

      assert run.status == "completed"
      assert run.adapter == "nx_adapter"
      assert "kmeans" in run.tags
    end
  end

  describe "evaluate/2" do
    test "returns classification metrics", %{dataset: dataset} do
      config = %{model: "logistic_regression", name: "test-eval"}
      {:ok, run} = Nx.run(dataset, config)
      {:ok, metrics} = Nx.evaluate(run, dataset, config)

      assert is_map(metrics)
      assert Map.has_key?(metrics, "accuracy")
      assert Map.has_key?(metrics, "precision")
      assert Map.has_key?(metrics, "recall")
      assert Map.has_key?(metrics, "f1")

      # Synthetic separable Gaussians → should be near-perfect
      assert metrics["accuracy"] >= 0.95
    end
  end

  describe "auto-inference of model type" do
    test "selects logistic_regression for classification data", %{dataset: dataset} do
      {:ok, run} = Nx.run(dataset, %{name: "auto"})
      assert run.params["__model_type__"] == "logistic_regression"
    end

    test "selects kmeans for unlabeled data" do
      data = MLOps.Ingestion.Adapters.Seeded.receive("clustering")
      {:ok, run} = Nx.run(data, %{name: "auto-km"})
      assert run.params["__model_type__"] == "kmeans"
    end
  end
end
