defmodule MLOps.Experiment.DummyAdapterTest do
  use ExUnit.Case, async: true

  alias MLOps.Experiment.Adapters.Dummy

  describe "run/2" do
    test "returns a dummy run map" do
      dataset = %{features: Nx.tensor([[1.0, 2.0]]), labels: Nx.tensor([1]), metadata: %{}}

      {:ok, run} = Dummy.run(dataset, %{})

      assert run.id =~ "dummy-"
      assert run.model_type == "dummy"
      assert run.params["dummy"] == true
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
