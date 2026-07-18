import Config

# ── Adapter selection ──────────────────────────────────────────────────
# Swap implementations via config. No database, no state in-process.

config :mlops,
  ingestion_adapter: MLOps.Ingestion.Adapters.Seeded,
  experiment_adapter: MLOps.Experiment.Adapters.Nx,
  sink_adapters: [MLOps.Sinking.Adapters.File]

# ── MinIO / S3 ────────────────────────────────────────────────────────
config :ex_aws,
  access_key_id: {:system, "MINIO_ACCESS_KEY", "minioadmin"},
  secret_access_key: {:system, "MINIO_SECRET_KEY", "minioadmin"},
  region: {:system, "MINIO_REGION", "us-east-1"},
  s3: [
    scheme: {:system, "MINIO_SCHEME", "http://"},
    host: {:system, "MINIO_HOST", "localhost"},
    port: {:system, "MINIO_PORT", "9000"}
  ]

config :mlops,
  minio_bucket: {:system, "MINIO_BUCKET", "mlops-artifacts"},
  minio_endpoint: {:system, "MINIO_ENDPOINT", "http://localhost:9000"},
  mlflow_uri: {:system, "MLFLOW_TRACKING_URI", "http://localhost:5000"},
  sink_output_dir: {:system, "MLOPS_OUTPUT_DIR", "/tmp/mlops"}

# ── HTTP endpoint ─────────────────────────────────────────────────────
config :mlops, MLOps.Endpoint,
  port: {:system, "PORT", "4000"}

# ── Logging ───────────────────────────────────────────────────────────
config :logger, :console, format: "[$level] $message\n"
