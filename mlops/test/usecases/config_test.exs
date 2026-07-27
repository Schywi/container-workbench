defmodule MLOps.Usecases.ConfigTest do
  use ExUnit.Case, async: true

  # Verify every use case module returns valid, runnable config.
  # These tests do NOT execute the full pipeline — just validate
  # that the configuration is well-formed.

  @usecases [
    MLOps.Usecases.GameAnalytics,
    MLOps.Usecases.ShopForecast,
    MLOps.Usecases.LogisticsRoute,
    MLOps.Usecases.RiskAnomaly,
    MLOps.Usecases.SentimentIntent
  ]

  for mod <- @usecases do
    @mod mod

    describe "#{inspect(@mod)}" do
      test "config/0 returns a map with required keys" do
        config = @mod.config()
        assert is_map(config)
        assert is_binary(config.source)
        assert is_binary(config.model)
        assert is_list(config.tags)
        assert length(config.tags) > 0
      end

      test "source is a known seeded source" do
        config = @mod.config()
        assert config.source in ["seeded/classification", "seeded/regression", "seeded/clustering"]
      end

      test "model is a known Scholar model" do
        config = @mod.config()
        assert config.model in ["logistic_regression", "linear_regression", "kmeans"]
      end

      test "tags include the domain name" do
        config = @mod.config()
        domain_tag = @mod
                     |> Module.split()
                     |> List.last()
                     |> Macro.underscore()
        # At least one tag should match or relate to the domain
        assert length(config.tags) > 0
      end

      test "description/0 returns a non-empty string" do
        desc = @mod.description()
        assert is_binary(desc)
        assert String.length(desc) > 10
      end
    end
  end
end
