import Config

config :mlops, MLOps.Repo,
  username: "mlops",
  password: "mlops",
  hostname: "localhost",
  database: "mlops_test",
  pool: Ecto.Adapters.SQL.Sandbox,
  pool_size: System.schedulers_online() * 2

config :mlops, Oban,
  engine: Oban.Engines.Basic,
  repo: MLOps.Repo,
  plugins: [],
  queues: [experiments: 5],
  testing: :manual

config :mlops,
  ingestion_adapter: MLOps.Ingestion.Adapters.Seeded,
  experiment_adapter: MLOps.Experiment.Adapters.Nx,
  sink_adapters: [MLOps.Sinking.Adapters.Postgres]

config :logger, level: :warning
