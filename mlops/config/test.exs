import Config

# Test configuration — no database needed.
# Uses dummy adapter + file sink by default.
# Override in individual tests via Application.put_env/3.

config :mlops,
  ingestion_adapter: MLOps.Ingestion.Adapters.Seeded,
  experiment_adapter: MLOps.Experiment.Adapters.Nx,
  sink_adapters: [MLOps.Sinking.Adapters.File],
  sink_output_dir: "/tmp/mlops_test"

config :logger, level: :warning
