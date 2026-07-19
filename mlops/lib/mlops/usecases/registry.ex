defmodule MLOps.Usecases.Registry do
  @moduledoc """
  Auto-discovers all `MLOps.Usecases.*` modules at compile time.

  Provides `list/0`, `find/1`, and `run/1` for dispatching experiments
  by their short name (atom).

      iex> MLOps.Usecases.Registry.list()
      [:game_analytics, :shop_forecast, :logistics_route, :risk_anomaly, :sentiment_intent]

      iex> MLOps.Usecases.Registry.run(:game_analytics)
      {:ok, %{run_id: "...", model_type: "logistic_regression", metrics: %{...}, ...}}

  All use cases run **sequentially** in the calling process (synchronous).
  Nx.BinaryBackend operations are CPU-bound — no benefit to parallelizing
  within the same BEAM scheduler. If you need bulk execution, call `run/1`
  once per use case from an external orchestrator (Dagster, cron, CI).
  """

  # Discovered at compile time — avoids runtime module scanning
  @usecases [
    MLOps.Usecases.GameAnalytics,
    MLOps.Usecases.ShopForecast,
    MLOps.Usecases.LogisticsRoute,
    MLOps.Usecases.RiskAnomaly,
    MLOps.Usecases.SentimentIntent,
    MLOps.Usecases.IotAnomaly,
    MLOps.Usecases.IotCalibrationDrift,
    MLOps.Usecases.IotTankForecast
  ]

  @doc "Returns the list of available use case atoms."
  @spec list() :: [atom()]
  def list do
    @usecases |> Enum.map(&short_name/1)
  end

  @doc """
  Finds a use case module by its short name atom.

      iex> find(:game_analytics)
      MLOps.Usecases.GameAnalytics
  """
  @spec find(atom()) :: module() | nil
  def find(name) when is_atom(name) do
    Enum.find(@usecases, fn mod -> short_name(mod) == name end)
  end

  @doc """
  Runs a use case by its short name atom.

  Delegates to `MLOps.run/1` with the use case's config.
  All calls are synchronous — use cases run one at a time.
  """
  @spec run(atom(), keyword()) :: {:ok, map()} | {:error, term()}
  def run(name, extra_opts \\ []) when is_atom(name) do
    case find(name) do
      nil ->
        {:error, "unknown use case: #{name}. Available: #{inspect(list())}"}

      mod ->
        config = mod.config()
        extra_tags = Keyword.get(extra_opts, :tags, [])
        merged_tags = (Map.get(config, :tags, []) ++ extra_tags) |> Enum.uniq()

        MLOps.run(
          source: config.source,
          model: config[:model] || config.model,
          tags: merged_tags,
          config: config
        )
    end
  end

  @doc "Returns a map of use_case_name => description for listing."
  @spec descriptions() :: %{atom() => String.t()}
  def descriptions do
    Map.new(@usecases, fn mod ->
      {short_name(mod), mod.description()}
    end)
  end

  defp short_name(mod) do
    mod
    |> Module.split()
    |> List.last()
    |> Macro.underscore()
    |> String.to_atom()
  end
end
