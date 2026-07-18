defmodule MLOps.Experiment.NxAdapterTest do
  use ExUnit.Case, async: true

  @moduletag :slow
  @moduletag timeout: 120_000

  alias MLOps.Experiment.Adapters.Nx

  setup do
    dataset = MLOps.Ingestion.Adapters.Seeded.receive("classification")
    {:ok, dataset: dataset}
  end

  describe "run/2 logistic_regression" do
    test "returns a run map with correct fields", %{dataset: dataset} do
      config = %{model: "logistic_regression", holdout: 0.2}

      {:ok, run} = Nx.run(dataset, config)

      assert run.id =~ "run-logistic_regression-"
      assert run.model_type == "logistic_regression"
      assert is_binary(run.model_binary)
      assert is_map(run.params)
    end
  end

  describe "run/2 kmeans" do
    test "clusters unlabeled data" do
      data = MLOps.Ingestion.Adapters.Seeded.receive("clustering")
      config = %{model: "kmeans", k: 3}

      {:ok, run} = Nx.run(data, config)

      assert run.model_type == "kmeans"
      assert is_binary(run.model_binary)
    end
  end

  describe "evaluate/2" do
    test "returns classification metrics", %{dataset: dataset} do
      config = %{model: "logistic_regression"}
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
      {:ok, run} = Nx.run(dataset, %{})
      assert run.model_type == "logistic_regression"
    end

    test "selects kmeans for unlabeled data" do
      data = MLOps.Ingestion.Adapters.Seeded.receive("clustering")
      {:ok, run} = Nx.run(data, %{})
      assert run.model_type == "kmeans"
    end
  end
end
