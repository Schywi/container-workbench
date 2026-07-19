defmodule MLOps.Usecases.IotAnomaly do
  @moduledoc """
  **IoT Sensor Anomaly Detection** — the farm/agriculture use case.

  Classifies sensor readings as normal or anomalous based on:
  soil moisture, temperature, humidity, tank level, and derived features
  (rolling mean/std, hour of day, days since deployment).

  ## Experiment
  - **Source**: synthetic classification data (simulates sensor fault patterns)
  - **Model**: logistic regression
  - **Output**: anomaly probability, precision/recall, confidence tier

  ## Tags
  `iot`, `anomaly_detection`, `sensor_health`, `predictive_maintenance`, `farm`

  ## Example
      MLOps.run(usecase: :iot_anomaly)
      mix mlops.run --usecase iot_anomaly
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/classification",
      model: "logistic_regression",
      tags: [
        "iot",
        "anomaly_detection",
        "sensor_health",
        "predictive_maintenance",
        "farm"
      ]
    }
  end

  @impl true
  def description do
    """
    IoT Farm — Sensor Anomaly Detection.
    Logistic regression on synthetic sensor-feature vectors (soil moisture,
    temperature, rolling mean/std, deployment days) to classify readings as
    normal vs. anomalous. High recall → fewer missed sensor faults in the field.
    """
  end
end
