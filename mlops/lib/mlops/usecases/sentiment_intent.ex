defmodule MLOps.Usecases.SentimentIntent do
  @moduledoc """
  **Customer Intent Classification** — the sales/chat use case.

  Classifies incoming customer messages (WhatsApp, chat, email) into
  intent categories: purchase_request, support_ticket, general_inquiry.

  Mirrors the Hermes agent intent-classification pipeline from game_analytics,
  but as a lean, pure Nx pipeline (no Gemini API dependency).

  ## Experiment
  - **Source**: synthetic classification data (gaussian clusters)
  - **Model**: logistic regression
  - **Output**: intent label, confidence score, human-handoff threshold check

  ## Tags
  `sales`, `intent_classification`, `nlp`, `customer_service`, `hermes`

  ## Example
      MLOps.run(usecase: :sentiment_intent)
      mix mlops.run --usecase sentiment_intent
  """
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/classification",
      model: "logistic_regression",
      tags: [
        "sales",
        "intent_classification",
        "nlp",
        "customer_service",
        "hermes"
      ]
    }
  end

  @impl true
  def description do
    """
    Sales — Customer Intent Classification.
    Logistic regression on synthetic message-feature vectors (word-count,
    sentiment-score, urgency-indicator) to classify intent. Mirrors the
    game_analytics Hermes pipeline — but pure Nx, no LLM dependency.
    Accuracy ≥ 0.95 triggers high_confidence auto-tag.
    """
  end
end
