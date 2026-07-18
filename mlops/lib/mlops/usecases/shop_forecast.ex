defmodule MLOps.Usecases.ShopForecast do
  @moduledoc """
  **Daily Sales Forecast** — the shop use case.

  Predicts daily order volume based on historical trend data.
  Uses a noisy sine wave to simulate weekly seasonality.

  ## Experiment
  - **Source**: synthetic regression data (noisy sine wave)
  - **Model**: linear regression (Scholar)
  - **Output**: forecasted order volume, RMSE, confidence tier

  ## Tags
  `shop`, `sales_forecast`, `demand_planning`, `time_series`

  ## Example
      MLOps.run(usecase: :shop_forecast)
      mix mlops.run --usecase shop_forecast
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/regression",
      model: "linear_regression",
      tags: [
        "shop",
        "sales_forecast",
        "demand_planning",
        "time_series"
      ]
    }
  end

  @impl true
  def description do
    """
    Shop — Daily Sales Forecast.
    Fits linear regression to synthetic order-volume data (noisy sine wave
    simulating weekly seasonality). RMSE and MAE metrics determine forecast
    reliability. Low RMSE → high_confidence auto-tag.
    """
  end
end
