defmodule MLOps.Usecases.RiskAnomaly do
  @moduledoc """
  **Transaction Anomaly Detection** — the risk/insurance use case.

  Classifies transactions as normal or anomalous based on amount, frequency,
  counterparty risk score, and geographic indicators.

  ## Experiment
  - **Source**: synthetic classification data (gaussian clusters)
  - **Model**: logistic regression
  - **Output**: anomaly probability, precision/recall, DEFCON-style confidence tier

  ## Tags
  `risk`, `anomaly_detection`, `fraud`, `insurance`, `defcon`

  ## Example
      MLOps.run(usecase: :risk_anomaly)
      mix mlops.run --usecase risk_anomaly
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/classification",
      model: "logistic_regression",
      tags: [
        "risk",
        "anomaly_detection",
        "fraud",
        "insurance",
        "defcon"
      ]
    }
  end

  @impl true
  def description do
    """
    Risk — Transaction Anomaly Detection.
    Logistic regression on synthetic transaction patterns (amount, frequency,
    counterparty score, geo-indicators). High recall critical for fraud
    detection. Precision/recall/F1 metrics → DEFCON-style confidence tagging.
    """
  end
end
