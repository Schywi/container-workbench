defmodule MLOps.Usecases.MLOpsRunTest do
  use ExUnit.Case, async: true

  # Test the `MLOps.run(usecase: ...)` dispatch path.
  # Uses dummy adapter + file sink for speed.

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

  test "MLOps.run/1 dispatches use case correctly" do
    {:ok, result} = MLOps.run(usecase: :game_analytics)
    assert "game_analytics" in result.tags
    assert "churn_prediction" in result.tags
    assert result.metrics["accuracy"] == 1.0
  end

  test "MLOps.run/1 merges extra tags with use case tags" do
    {:ok, result} = MLOps.run(usecase: :shop_forecast, tags: ["demo", "recruiter"])
    assert "shop" in result.tags
    assert "demo" in result.tags
    assert "recruiter" in result.tags
  end

  test "MLOps.run/1 falls back to raw mode when no usecase" do
    {:ok, result} = MLOps.run(source: "seeded/classification", model: "logistic_regression")
    assert result.model_type == "dummy"
  end

  test "MLOps.list_usecases/0 returns all use cases" do
    usecases = MLOps.list_usecases()
    assert map_size(usecases) == 5
    assert is_binary(usecases[:game_analytics])
  end
end
