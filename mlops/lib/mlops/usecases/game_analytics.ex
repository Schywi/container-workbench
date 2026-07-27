defmodule MLOps.Usecases.GameAnalytics do
  @moduledoc """
  **Player Churn Prediction** — the game_analytics use case.

  Predicts which players are about to churn based on engagement signals:
  sessions per week, average session duration, days since last login.

  ## Experiment
  - **Source**: synthetic two-class player data (gaussian clusters)
  - **Model**: logistic regression
  - **Output**: churn probability per player, confidence tier

  ## Tags
  `game_analytics`, `churn_prediction`, `player_retention`, `engagement`

  ## Example
      MLOps.run(usecase: :game_analytics)
      mix mlops.run --usecase game_analytics
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/classification",
      model: "logistic_regression",
      tags: [
        "game_analytics",
        "churn_prediction",
        "player_retention",
        "engagement"
      ]
    }
  end

  @impl true
  def description do
    """
    Game Analytics — Player Churn Prediction.
    Classifies players into churn-risk tiers using logistic regression
    on synthetic engagement data (sessions/week, avg session min, days since last login).
    High accuracy on separable clusters → high_confidence auto-tag.
    """
  end
end
