defmodule MLOps.Usecases.RegistryTest do
  use ExUnit.Case, async: true

  alias MLOps.Usecases.Registry

  describe "list/0" do
    test "returns all 5 use cases" do
      usecases = Registry.list()
      assert :game_analytics in usecases
      assert :shop_forecast in usecases
      assert :logistics_route in usecases
      assert :risk_anomaly in usecases
      assert :sentiment_intent in usecases
      assert length(usecases) == 5
    end
  end

  describe "find/1" do
    test "returns the correct module for each use case" do
      assert Registry.find(:game_analytics) == MLOps.Usecases.GameAnalytics
      assert Registry.find(:shop_forecast) == MLOps.Usecases.ShopForecast
      assert Registry.find(:logistics_route) == MLOps.Usecases.LogisticsRoute
      assert Registry.find(:risk_anomaly) == MLOps.Usecases.RiskAnomaly
      assert Registry.find(:sentiment_intent) == MLOps.Usecases.SentimentIntent
    end

    test "returns nil for unknown use case" do
      assert Registry.find(:nonexistent) == nil
    end
  end

  describe "run/1" do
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

    test "runs game_analytics use case successfully" do
      {:ok, result} = Registry.run(:game_analytics)
      assert result.model_type == "dummy"
      assert result.metrics["accuracy"] == 1.0
      assert "game_analytics" in result.tags
      assert "churn_prediction" in result.tags
    end

    test "runs shop_forecast use case successfully" do
      {:ok, result} = Registry.run(:shop_forecast)
      assert "shop" in result.tags
      assert "sales_forecast" in result.tags
    end

    test "runs logistics_route use case successfully" do
      {:ok, result} = Registry.run(:logistics_route)
      assert "logistics" in result.tags
      assert "clustering" in result.tags
    end

    test "runs risk_anomaly use case successfully" do
      {:ok, result} = Registry.run(:risk_anomaly)
      assert "risk" in result.tags
      assert "anomaly_detection" in result.tags
    end

    test "runs sentiment_intent use case successfully" do
      {:ok, result} = Registry.run(:sentiment_intent)
      assert "sales" in result.tags
      assert "intent_classification" in result.tags
    end

    test "returns error for unknown use case" do
      {:error, reason} = Registry.run(:nonexistent)
      assert reason =~ "unknown use case"
    end
  end

  describe "descriptions/0" do
    test "returns descriptions for all use cases" do
      descs = Registry.descriptions()
      assert map_size(descs) == 5
      assert is_binary(descs[:game_analytics])
      assert is_binary(descs[:shop_forecast])
    end
  end
end
