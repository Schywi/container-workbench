# MLOps Primitive

A lean Elixir MLOps pipeline. Three contracts, three adapter families, one Oban worker.

```
Ingestion.receive(source)   →  %Nx.Tensor{}
       ↓
Experiment.run(data, config)  →  %ExperimentRun{}
       ↓
Experiment.evaluate(run, data) →  %Metrics{}
       ↓
Sinking.sink(run, metrics, tags) →  :ok
```

No Phoenix. No UI. No business rules. Just data in, experiment out.

## Stack

| Layer | Choice | Notes |
|---|---|---|
| ML runtime | Nx.BinaryBackend | Pure Elixir, zero native deps |
| Models | Scholar (LogisticRegression, KMeans, etc.) | Pure Nx |
| Jobs | Oban | Postgres-backed queue |
| DB | Ecto + Postgres | One table: `experiment_runs` |
| Object store | ExAws.S3 → MinIO | Model artifacts |
| Tracking | MLflow REST API | Optional |
| Observability | Telemetry + OpenTelemetry | Span per pipeline step |
| HTTP | Bandit + Plug | Health endpoint only |

## Quick Start

```bash
# Start infrastructure
docker compose up -d

# Setup
mix setup

# Run an experiment manually
iex -S mix
> MLOps.Ingestion.receive("seeded/classification")
> MLOps.Experiment.run(dataset, %{model: "logistic_regression"})

# Or let Oban cron handle it (hourly, seeded classification)
mix run --no-halt
```

## Architecture

### Contracts (Behaviour-based, swappable)

| Contract | Callback | Purpose |
|---|---|---|
| `Ingestion.Contract` | `receive(source, config)` → `%{features, labels}` | Data intake |
| `Experiment.Contract` | `run(data, config)` → `ExperimentRun` | Training |
| `Experiment.Contract` | `evaluate(run, data, config)` → `Metrics` | Evaluation |
| `Sinking.Contract` | `sink(run, metrics, tags)` → `:ok` | Persistence |

### Adapters

| Layer | Adapter | Use case |
|---|---|---|
| Ingestion | `Seeded` | Synthetic data for demos (classification, regression, clustering) |
| Ingestion | `CsvFile` | Read CSV from disk |
| Experiment | `Nx` | Scholar models: LogisticRegression, LinearRegression, KMeans |
| Experiment | `Dummy` | Pipeline testing without ML |
| Sinking | `Postgres` | Ecto persistence (always on) |
| Sinking | `Minio` | Model binary → S3/MinIO |
| Sinking | `MLflow` | Experiment tracking server |

### Auto-tagging

Tags are generated automatically from the pipeline:

- **Model type**: `logistic_regression`, `kmeans`, etc.
- **Confidence tier**: `high_confidence`, `medium_confidence`, `low_confidence`, `unreliable`
- **Dataset profile**: `small_dataset`, `high_dimensional`, etc.
- **Source marker**: `seeded/classification`, `csv_file`, etc.
- **Custom tags**: from `config.tags`

## Configuration

Copy `.env.example` to `.env` and adjust. All adapters are selectable via env vars:

```bash
MLOPS_INGESTION_ADAPTER=seeded       # seeded | csv_file
MLOPS_EXPERIMENT_ADAPTER=nx_adapter  # nx_adapter | dummy
MLOPS_SINK_ADAPTER=postgres          # postgres | minio | mlflow | all
```

## Extracted From

The architecture and several adapter implementations are extracted from production patterns in:

- `game_analytics` — Contract/Facade/Adapter pattern, MLflow REST client, MinIO artifact store
- `shop` — OpenTelemetry instrumentation wrapping, Oban training worker with persistence
- `consul_risk` — Scholar model usage patterns (LogisticRegression, KMeans, Nx.Random)

## Tests

```bash
mix test                                      # unit + adapter tests
MIX_ENV=test mix test --only integration      # full pipeline (requires PG)
```

## License

MIT
