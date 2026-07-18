# MLOps Primitive

A lean, stateless Elixir MLOps pipeline. Three contracts, three adapter families, one function.

```elixir
MLOps.run(source: "seeded/classification", model: "logistic_regression")
# => {:ok, %{run_id: "...", model_type: "logistic_regression",
#            metrics: %{"accuracy" => 0.98, ...}, tags: [...], artifacts: [...]}}
```

No database. No Phoenix. No UI. No state in-process.
Just data in, experiment out.

## Stack

| Layer | Choice | Notes |
|---|---|---|
| ML runtime | Nx.BinaryBackend | Pure Elixir, zero native deps |
| Models | Scholar (LogisticRegression, KMeans, etc.) | Pure Nx |
| HTTP | Bandit + Plug | `GET /health`, `POST /run` |
| Object store | ExAws.S3 → MinIO | Optional sink |
| Tracking | MLflow REST API | Optional sink |
| File output | Local filesystem | Default sink |
| Observability | Telemetry | Span per pipeline step |

## Quick Start

```bash
# Start optional infra (MinIO + MLflow for artifact/tracking sinks)
docker compose up -d

# Run an experiment via CLI
mix mlops.run --source seeded/classification --model logistic_regression

# Or via HTTP
mix run --no-halt &
curl -X POST localhost:4000/run \
  -H "Content-Type: application/json" \
  -d '{"source":"seeded/classification","model":"logistic_regression","tags":["demo"]}'

# Or programmatically
iex -S mix
> MLOps.run(source: "seeded/classification", model: "logistic_regression")
```

## Architecture

### The Pipeline

```
MLOps.run(source, config)
  │
  ├─ 1. Ingestion.receive(source)      → %{features, labels, metadata}
  ├─ 2. Experiment.run(dataset, config) → %{id, model_type, model_binary}
  ├─ 3. Experiment.evaluate(run, data)  → %{accuracy, precision, ...}
  ├─ 4. Auto-tag                         → ["high_confidence", "small_dataset", ...]
  └─ 5. Sinking.sink(run, metrics, tags) → ["file://...", "s3://..."]
```

### Contracts (Behaviour-based, swappable)

| Contract | Callback | Returns |
|---|---|---|
| `Ingestion.Contract` | `receive(source, config)` | `%{features, labels, metadata}` |
| `Experiment.Contract` | `run(data, config)` | `%{id, model_type, model_binary}` |
| `Experiment.Contract` | `evaluate(run, data, config)` | `%{"accuracy" => 0.95, ...}` |
| `Sinking.Contract` | `sink(run, metrics, tags)` | `["artifact_ref", ...]` |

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

### Auto-tagging

Tags are generated automatically from the pipeline:

- **Model type**: `logistic_regression`, `kmeans`, etc.
- **Confidence tier**: `high_confidence`, `medium_confidence`, `low_confidence`, `unreliable`
- **Dataset profile**: `small_dataset`, `high_dimensional`, etc.
- **Source marker**: `seeded/classification`, `csv_file`
- **Custom tags**: passed via `MLOps.run(tags: ["demo", "v2"])`

## Configuration

Copy `.env.example` to `.env` and adjust. Adapters are set in `config/config.exs`:

```elixir
config :mlops,
  ingestion_adapter: MLOps.Ingestion.Adapters.Seeded,
  experiment_adapter: MLOps.Experiment.Adapters.Nx,
  sink_adapters: [MLOps.Sinking.Adapters.File, MLOps.Sinking.Adapters.Minio]
```

## Extracted From

The architecture and adapter implementations are extracted from production patterns in:

- `game_analytics` — Contract/Facade/Adapter pattern, MLflow REST client, MinIO artifact store
- `shop` — OpenTelemetry instrumentation wrapping pattern
- `consul_risk` — Scholar model usage (LogisticRegression, KMeans, Nx.Random)

## Tests

```bash
mix test
```

No database required. All tests are pure unit tests with no external dependencies.

## License

MIT
