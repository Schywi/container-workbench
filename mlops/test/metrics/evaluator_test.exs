defmodule MLOps.Metrics.EvaluatorTest do
  use ExUnit.Case, async: true

  describe "compute/3 classification" do
    test "perfect predictions yield 1.0 across all metrics" do
      pred = Nx.tensor([1, 1, 0, 0, 1, 0], type: :s64)
      true_labels = Nx.tensor([1, 1, 0, 0, 1, 0], type: :s64)

      metrics = MLOps.Metrics.Evaluator.compute(pred, true_labels, "logistic_regression")

      assert metrics["accuracy"] == 1.0
      assert metrics["precision"] == 1.0
      assert metrics["recall"] == 1.0
      assert metrics["f1"] == 1.0
      assert metrics["samples"] == 6
    end

    test "all wrong predictions yield 0.0 across all metrics" do
      pred = Nx.tensor([0, 0, 1, 1, 0, 1], type: :s64)
      true_labels = Nx.tensor([1, 1, 0, 0, 1, 0], type: :s64)

      metrics = MLOps.Metrics.Evaluator.compute(pred, true_labels, "logistic_regression")

      assert metrics["accuracy"] == 0.0
      assert metrics["precision"] == 0.0
      assert metrics["recall"] == 0.0
      assert metrics["f1"] == 0.0
    end
  end

  describe "compute/3 regression" do
    test "perfect predictions yield zero error" do
      pred = Nx.tensor([1.0, 2.0, 3.0], type: :f32)
      true_labels = Nx.tensor([1.0, 2.0, 3.0], type: :f32)

      metrics = MLOps.Metrics.Evaluator.compute(pred, true_labels, "linear_regression")

      assert metrics["mse"] == 0.0
      assert metrics["rmse"] == 0.0
      assert metrics["mae"] == 0.0
    end
  end

  describe "compute/3 clustering" do
    test "returns cluster count" do
      pred = Nx.tensor([0, 0, 1, 1, 2, 2], type: :s64)

      metrics = MLOps.Metrics.Evaluator.compute(pred, nil, "kmeans")

      assert metrics["clusters_found"] == 3
    end
  end
end
