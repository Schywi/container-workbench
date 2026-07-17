defmodule MLOps.Experiment.DummyAdapterTest do
  use ExUnit.Case, async: true

  alias MLOps.Experiment.Adapters.Dummy

  describe "run/2" do
    test "returns a completed dummy run" do
      dataset = %{features: Nx.tensor([[1.0, 2.0]]), labels: Nx.tensor([1]), metadata: %{}}

      {:ok, run} = Dummy.run(dataset, %{name: "dummy-test"})

      assert run.name =~ "dummy-test"
      assert run.status == "completed"
      assert run.adapter == "dummy"
      assert run.params["dummy"] == true
      assert run.metrics["accuracy"] == 1.0
    end
  end

  describe "evaluate/2" do
    test "always returns perfect metrics" do
      {:ok, run} = Dummy.run(%{}, %{})

      {:ok, metrics} = Dummy.evaluate(run, %{}, %{})

      assert metrics["accuracy"] == 1.0
      assert metrics["precision"] == 1.0
      assert metrics["recall"] == 1.0
    end
  end
end
