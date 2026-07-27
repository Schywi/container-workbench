defmodule MLOps.Usecases.IotCalibrationDrift do
  @moduledoc """
  **Sensor Calibration Drift Detection** — the precision agriculture use case.

  Predicts expected sensor error at N days of deployment using
  calibration history (original slope/offset, observed error, days deployed).
  Triggers recalibration workflow when predicted error exceeds threshold.

  ## Experiment
  - **Source**: synthetic regression data (error vs. deployment days)
  - **Model**: linear regression
  - **Output**: predicted error rate, RMSE, drift confidence tier

  ## Tags
  `iot`, `calibration_drift`, `sensor_lifecycle`, `maintenance_schedule`, `farm`

  ## Example
      MLOps.run(usecase: :iot_calibration_drift)
      mix mlops.run --usecase iot_calibration_drift
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/regression",
      model: "linear_regression",
      tags: [
        "iot",
        "calibration_drift",
        "sensor_lifecycle",
        "maintenance_schedule",
        "farm"
      ]
    }
  end

  @impl true
  def description do
    """
    IoT Farm — Calibration Drift Detection.
    Linear regression on synthetic calibration-history data (days deployed vs.
    observed error) to predict when a sensor will drift beyond acceptable limits.
    Low RMSE → high_confidence auto-tag → sensor still reliable.
    """
  end
end
