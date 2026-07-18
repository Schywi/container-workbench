import Config

# ── Adapter selection ──────────────────────────────────────────────────
# Swap implementations via config. No database, no state in-process.

config :mlops,
  ingestion_adapter: MLOps.Ingestion.Adapters.Seeded,
  experiment_adapter: MLOps.Experiment.Adapters.Nx,
  sink_adapters: [MLOps.Sinking.Adapters.File]

# ── MinIO / S3 ────────────────────────────────────────────────────────
config :ex_aws,
  access_key_id: "minioadmin",
  secret_access_key: "minioadmin",
  region: "us-east-1",
  s3: [
    scheme: "http://",
    host: "localhost",
    port: 9000
  ]

config :mlops,
  minio_bucket: "mlops-artifacts",
  minio_endpoint: "http://localhost:9000",
  mlflow_uri: "http://localhost:5000",
  sink_output_dir: "/tmp/mlops"

# ── HTTP endpoint ─────────────────────────────────────────────────────
config :mlops, MLOps.Endpoint,
  port: 4000

# ── Logging ───────────────────────────────────────────────────────────
config :logger, :console, format: "[$level] $message\n"
