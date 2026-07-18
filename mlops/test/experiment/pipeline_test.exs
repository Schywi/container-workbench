defmodule MLOps.PipelineTest do
  use ExUnit.Case, async: true

  describe "run/3 with dummy adapter" do
    setup do
      old_adapter = Application.get_env(:mlops, :experiment_adapter)
      old_sinks = Application.get_env(:mlops, :sink_adapters)

      Application.put_env(:mlops, :experiment_adapter, MLOps.Experiment.Adapters.Dummy)
      Application.put_env(:mlops, :sink_adapters, [MLOps.Sinking.Adapters.File])

      on_exit(fn ->
        Application.put_env(:mlops, :experiment_adapter, old_adapter)
        Application.put_env(:mlops, :sink_adapters, old_sinks)
      end)
    end

    test "full pipeline returns expected result map" do
      {:ok, result} = MLOps.Pipeline.run("seeded/classification", %{}, ["test"])

      assert is_binary(result.run_id)
      assert result.model_type == "dummy"
      assert result.metrics["accuracy"] == 1.0
      assert "test" in result.tags
      assert "dummy" in result.tags
      assert is_list(result.artifacts)
      # File sink should produce a file:// artifact
      assert Enum.any?(result.artifacts, &String.starts_with?(&1, "file://"))
    end
  end
end
