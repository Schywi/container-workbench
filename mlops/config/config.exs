import Config

config :mlops, MLOps.Repo,
  migration_primary_key: [type: :binary_id],
  migration_foreign_key: [type: :binary_id]

config :mlops, :ingestion_adapter, MLOps.Ingestion.Adapters.Seeded
config :mlops, :experiment_adapter, MLOps.Experiment.Adapters.Nx
config :mlops, :sink_adapter, MLOps.Sinking.Adapters.Postgres

config :mlops, Oban,
  engine: Oban.Engines.Basic,
  repo: MLOps.Repo,
  plugins: [
    {Oban.Plugins.Cron,
     crontab: [
       {"0 * * * *", MLOps.Experiment.Worker,
        args: %{"experiment_id" => "default", "source" => "seeded", "config" => %{}}}
     ]},
    {Oban.Plugins.Pruner, max_age: 604_800}
  ],
  queues: [experiments: 5]

config :logger, :console, format: "[$level] $message\n"
