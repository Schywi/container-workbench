import Config

database_url =
  System.get_env("DATABASE_URL", "postgres://mlops:mlops@localhost:5432/mlops_dev")

config :mlops, MLOps.Repo,
  url: database_url,
  pool_size: String.to_integer(System.get_env("POOL_SIZE", "10"))

config :mlops, Oban,
  engine: Oban.Engines.Basic,
  repo: MLOps.Repo

# Adapter selection from environment
ingestion_adapter =
  case System.get_env("MLOPS_INGESTION_ADAPTER", "seeded") do
    "csv_file" -> MLOps.Ingestion.Adapters.CsvFile
    _ -> MLOps.Ingestion.Adapters.Seeded
  end

experiment_adapter =
  case System.get_env("MLOPS_EXPERIMENT_ADAPTER", "nx_adapter") do
    "dummy" -> MLOps.Experiment.Adapters.Dummy
    _ -> MLOps.Experiment.Adapters.Nx
  end

sink_adapter =
  case System.get_env("MLOPS_SINK_ADAPTER", "postgres") do
    "minio" -> [MLOps.Sinking.Adapters.Minio]
    "mlflow" -> [MLOps.Sinking.Adapters.MLflow]
    "all" -> [MLOps.Sinking.Adapters.Postgres, MLOps.Sinking.Adapters.Minio, MLOps.Sinking.Adapters.MLflow]
    _ -> [MLOps.Sinking.Adapters.Postgres]
  end

config :mlops, :ingestion_adapter, ingestion_adapter
config :mlops, :experiment_adapter, experiment_adapter
config :mlops, :sink_adapters, sink_adapter

# MinIO
config :ex_aws,
  access_key_id: System.get_env("MINIO_ACCESS_KEY", "minioadmin"),
  secret_access_key: System.get_env("MINIO_SECRET_KEY", "minioadmin"),
  region: System.get_env("MINIO_REGION", "us-east-1"),
  s3: [
    scheme: System.get_env("MINIO_SCHEME", "http://") |> String.replace_suffix("://", ""),
    host: System.get_env("MINIO_ENDPOINT", "localhost:9000") |> String.replace(~r{^https?://}, ""),
    port: 9000
  ]

config :mlops, :minio_bucket, System.get_env("MINIO_BUCKET", "mlops-artifacts")
config :mlops, :mlflow_uri, System.get_env("MLFLOW_TRACKING_URI", "http://localhost:5000")
