defmodule MLOps.Usecases.IotTankForecast do
  @moduledoc """
  **Irrigation Tank Depletion Forecast** — the water management use case.

  Predicts hours until a 500L reservoir runs dry based on:
  current level, flow rate, hour of day, and day of week (seasonal patterns).

  ## Experiment
  - **Source**: synthetic regression data (noisy sine wave — simulating daily/weekly cycles)
  - **Model**: linear regression
  - **Output**: hours-to-empty estimate, RMSE, forecast confidence tier

  ## Tags
  `iot`, `time_series`, `resource_forecast`, `irrigation`, `farm`

  ## Example
      MLOps.run(usecase: :iot_tank_forecast)
      mix mlops.run --usecase iot_tank_forecast
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/regression",
      model: "linear_regression",
      tags: [
        "iot",
        "time_series",
        "resource_forecast",
        "irrigation",
        "farm"
      ]
    }
  end

  @impl true
  def description do
    """
    IoT Farm — Tank Depletion Forecast.
    Linear regression on synthetic tank-level data (hour of day, flow rate,
    daily/weekly patterns) to predict hours until reservoir empty. RMSE and
    MAE determine forecast reliability for irrigation scheduling.
    """
  end
end
