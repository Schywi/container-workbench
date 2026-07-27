# MLOps Primitive

A lean, stateless Elixir MLOps pipeline. Three contracts, three adapter families, one function — and five named use cases for real-world demo scenarios.

```elixir
MLOps.run(usecase: :game_analytics)
# => {:ok, %{run_id: "run-logistic_regression-...", model_type: "logistic_regression",
#            metrics: %{"accuracy" => 0.98, "precision" => 0.98, ...},
#            tags: ["game_analytics", "churn_prediction", "high_confidence", ...],
#            artifacts: ["file:///tmp/mlops/run-..."]}}
```

No database. No Phoenix. No UI. No state in-process.
Just data in, experiment out.

---

## Table of Contents

- [Stack](#stack)
- [Quick Start](#quick-start)
- [Use Cases](#use-cases)
- [Architecture](#architecture)
- [Contracts & Adapters](#contracts--adapters)
- [Auto-Tagging](#auto-tagging)
- [Configuration](#configuration)
- [CLI Reference](#cli-reference)
- [HTTP API](#http-api)
- [Programmatic API](#programmatic-api)
- [Extracted From](#extracted-from)
- [Tests](#tests)

---

## Stack

| Layer | Choice | Notes |
|---|---|---|
| ML runtime | Nx.BinaryBackend | Pure Elixir, zero native deps |
| Models | Scholar (LogisticRegression, KMeans, LinearRegression) | Pure Nx |
| HTTP | Bandit + Plug | `GET /health`, `GET /usecases`, `POST /run` |
| Object store | ExAws.S3 → MinIO | Optional sink |
| Tracking | MLflow REST API | Optional sink |
| File output | Local filesystem | Default sink (`/tmp/mlops/`) |
| Observability | Telemetry | Span per pipeline step |

---

## Quick Start

```bash
# Start optional infra (MinIO + MLflow for artifact/tracking sinks)
docker compose up -d

# List available use cases
mix mlops.run --list

# Run a use case
mix mlops.run --usecase game_analytics
mix mlops.run -u shop_forecast
mix mlops.run -u logistics_route

# Run an ad-hoc experiment
mix mlops.run --source seeded/classification --model logistic_regression --tags demo

# Or via HTTP
mix run --no-halt &
curl -X POST :4000/run -H "Content-Type: application/json" -d '{"usecase":"game_analytics"}'
curl :4000/usecases  # list available use cases as JSON
```

---

## Use Cases

Five predefined experiments covering real consulting/demo scenarios.
Each use case defines a data source, model, and domain-specific tags.

### `game_analytics` — Player Churn Prediction

| Field | Value |
|---|---|
| Source | `seeded/classification` (synthetic player engagement data) |
| Model | Logistic Regression |
| Domain Tags | `game_analytics`, `churn_prediction`, `player_retention`, `engagement` |
| Business Question | "Which players are about to churn?" |

Classifies players into churn-risk tiers using logistic regression on
engagement signals (sessions/week, avg session minutes, days since last login).

```bash
mix mlops.run -u game_analytics
curl -X POST :4000/run -d '{"usecase":"game_analytics"}'
```

### `shop_forecast` — Daily Sales Forecast

| Field | Value |
|---|---|
| Source | `seeded/regression` (noisy sine wave — weekly seasonality) |
| Model | Linear Regression |
| Domain Tags | `shop`, `sales_forecast`, `demand_planning`, `time_series` |
| Business Question | "What will tomorrow's order volume be?" |

Fits linear regression to synthetic order-volume data with weekly seasonality.
RMSE and MAE determine forecast reliability.

```bash
mix mlops.run -u shop_forecast
curl -X POST :4000/run -d '{"usecase":"shop_forecast"}'
```

### `logistics_route` — Delivery Route Clustering

| Field | Value |
|---|---|
| Source | `seeded/clustering` (3 gaussian blobs — GPS + time windows) |
| Model | KMeans (k=3, unsupervised) |
| Domain Tags | `logistics`, `route_optimization`, `clustering`, `last_mile` |
| Business Question | "How should we group 300 deliveries into optimal routes?" |

Clusters synthetic delivery points (GPS coordinates, time windows)
into 3 optimal route groups. Unsupervised — no labels needed.

```bash
mix mlops.run -u logistics_route
curl -X POST :4000/run -d '{"usecase":"logistics_route"}'
```

### `risk_anomaly` — Transaction Anomaly Detection

| Field | Value |
|---|---|
| Source | `seeded/classification` (transaction patterns) |
| Model | Logistic Regression |
| Domain Tags | `risk`, `anomaly_detection`, `fraud`, `insurance`, `defcon` |
| Business Question | "Is this transaction fraudulent?" |

Classifies transactions as normal or anomalous based on amount, frequency,
and counterparty indicators. High recall is prioritized for fraud detection.

```bash
mix mlops.run -u risk_anomaly
curl -X POST :4000/run -d '{"usecase":"risk_anomaly"}'
```

### `sentiment_intent` — Customer Intent Classification

| Field | Value |
|---|---|
| Source | `seeded/classification` (message feature vectors) |
| Model | Logistic Regression |
| Domain Tags | `sales`, `intent_classification`, `nlp`, `customer_service`, `hermes` |
| Business Question | "What does this customer want — purchase, support, or inquiry?" |

Classifies incoming messages by intent. Mirrors the Hermes agent pipeline
from `game_analytics` but as a pure Nx pipeline — no LLM dependency.

```bash
mix mlops.run -u sentiment_intent
curl -X POST :4000/run -d '{"usecase":"sentiment_intent"}'
```

### Adding a new use case

```elixir
# lib/mlops/usecases/your_domain.ex
defmodule MLOps.Usecases.YourDomain do
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "seeded/classification",
      model: "logistic_regression",
      tags: ["your_domain", "your_experiment"]
    }
  end

  @impl true
  def description do
    "Your Domain — what this does and why it matters."
  end
end
```

Then register it in `lib/mlops/usecases/registry.ex` — add the module to
the `@usecases` list. No other wiring needed.

---

## Architecture

### The Pipeline

```
MLOps.run(usecase: :name)   or   MLOps.run(source:, model:, tags:)
  │
  ├─ 1. Ingestion.receive(source)      → %{features, labels, metadata}
  ├─ 2. Experiment.run(dataset, config) → %{id, model_type, model_binary}
  ├─ 3. Experiment.evaluate(run, data)  → %{accuracy, precision, ...}
  ├─ 4. Auto-tag                         → ["high_confidence", "small_dataset", ...]
  └─ 5. Sinking.sink(run, metrics, tags) → ["file://...", "s3://..."]
```

### Execution model

All runs are **synchronous and sequential**. Each `MLOps.run/1` call
completes before the next begins. Nx.BinaryBackend operations are
CPU-bound within the same BEAM scheduler — parallel execution within
a single Elixir process offers no performance benefit.

For bulk execution across multiple use cases, call `MLOps.run/1` once
per use case from an external orchestrator (Dagster, CI pipeline, cron).

---

## Contracts & Adapters

### Contracts (Behaviour-based, swappable)

| Contract | Callback | Returns |
|---|---|---|
| `Ingestion.Contract` | `receive(source, config)` | `%{features, labels, metadata}` |
| `Experiment.Contract` | `run(data, config)` | `%{id, model_type, model_binary}` |
| `Experiment.Contract` | `evaluate(run, data, config)` | `%{"accuracy" => 0.95, ...}` |
| `Sinking.Contract` | `sink(run, metrics, tags)` | `["artifact_ref", ...]` |
| `Usecase` | `config()` | `%{source, model, tags}` |
| `Usecase` | `description()` | human-readable string |

### Adapters

| Layer | Adapter | Use case |
|---|---|---|
| Ingestion | `Seeded` | Synthetic data (classification, regression, clustering) |
| Ingestion | `CsvFile` | Read CSV from disk |
| Experiment | `Nx` | Scholar models: LogisticRegression, LinearRegression, KMeans |
| Experiment | `Dummy` | Pipeline testing without ML |
| Sinking | `File` | Write results to local disk (default) |
| Sinking | `Minio` | Model binary → S3/MinIO |
| Sinking | `MLflow` | Experiment tracking server |
| Dispatch | `Usecase.Registry` | Named use case → `MLOps.run/1` |

---

## Auto-Tagging

Tags are generated automatically from the pipeline:

- **Model type**: `logistic_regression`, `kmeans`, `linear_regression`
- **Confidence tier**: `high_confidence`, `medium_confidence`, `low_confidence`, `unreliable`
- **Dataset profile**: `small_dataset`, `medium_dataset`, `large_dataset`, `low_dimensional`, `high_dimensional`
- **Source marker**: `seeded/classification`, `csv_file`
- **Domain tags**: from the use case config (e.g. `game_analytics`, `churn_prediction`)
- **Custom tags**: passed via `MLOps.run(tags: ["demo", "v2"])`

---

## Configuration

Copy `.env.example` to `.env` and adjust. Adapters are set in `config/config.exs`:

```elixir
config :mlops,
  ingestion_adapter: MLOps.Ingestion.Adapters.Seeded,
  experiment_adapter: MLOps.Experiment.Adapters.Nx,
  sink_adapters: [MLOps.Sinking.Adapters.File, MLOps.Sinking.Adapters.Minio]
```

Environment variables:

```bash
MINIO_ENDPOINT=http://localhost:9000
MINIO_BUCKET=mlops-artifacts
MLFLOW_TRACKING_URI=http://localhost:5000
MLOPS_OUTPUT_DIR=/tmp/mlops
PORT=4000
```

---

## CLI Reference

### `mix mlops.run`

```
mix mlops.run --usecase <name>    Run a named use case
mix mlops.run -u <name>           Short form
mix mlops.run --list              List all available use cases
mix mlops.run -l                  Short form

# Ad-hoc mode
mix mlops.run --source <src>      Ingestion source
mix mlops.run --model <model>     Model type (logistic_regression, kmeans, etc.)
mix mlops.run --tags <t1,t2>      Comma-separated extra tags
```

---

## HTTP API

### `GET /health`

```json
{"status":"ok"}
```

### `GET /usecases`

```json
{
  "usecases": [
    {"name":"game_analytics","description":"Game Analytics — Player Churn Prediction..."},
    {"name":"shop_forecast","description":"Shop — Daily Sales Forecast..."},
    ...
  ]
}
```

### `POST /run`

Named use case:
```bash
curl -X POST :4000/run -H "Content-Type: application/json" \
  -d '{"usecase":"game_analytics"}'
```

Ad-hoc:
```bash
curl -X POST :4000/run -H "Content-Type: application/json" \
  -d '{"source":"seeded/classification","model":"logistic_regression","tags":["demo"]}'
```

Response:
```json
{
  "run_id": "run-logistic_regression-1756845678",
  "model_type": "logistic_regression",
  "metrics": {"accuracy": 0.987, "precision": 0.985, "recall": 0.988, "f1": 0.986, "samples": 400},
  "tags": ["game_analytics", "churn_prediction", "high_confidence", "small_dataset", ...],
  "artifacts": ["file:///tmp/mlops/run-logistic_regression-1756845678"]
}
```

---

## Programmatic API

```elixir
# Via use case
MLOps.run(usecase: :game_analytics)
MLOps.run(usecase: :shop_forecast, tags: ["demo", "v2"])

# Ad-hoc
MLOps.run(source: "seeded/classification", model: "logistic_regression")
MLOps.run(source: "seeded/regression", model: "linear_regression", tags: ["custom"])

# List use cases
MLOps.list_usecases()
# => %{game_analytics: "Game Analytics — ...", shop_forecast: "Shop — ...", ...}
```

---

## Extracted From

The architecture and adapter implementations are extracted from production patterns in:

- `game_analytics` — Contract/Facade/Adapter pattern, MLflow REST client, MinIO artifact store
- `shop` — OpenTelemetry instrumentation wrapping pattern
- `consul_risk` — Scholar model usage (LogisticRegression, KMeans, Nx.Random)

---

## Tests

```bash
mix test
```

No database required. All tests are pure unit tests. Use case tests verify
config validity, registry dispatch, and end-to-end pipeline execution with
the dummy adapter.

```bash
mix test test/usecases/   # Use case tests only
mix test test/experiment/  # Experiment adapter tests only
```

---

## License

MIT
