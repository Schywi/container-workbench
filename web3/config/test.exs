import Config

# Logger: reduce noise in tests
config :logger, level: :warning

# Database
config :polar_ledger, PolarLedger.Repo,
  username: System.get_env("POSTGRES_USER") || "postgres",
  password: System.get_env("POSTGRES_PASSWORD") || "postgres",
  database: "polar_ledger_test",
  hostname: System.get_env("POSTGRES_HOST") || "localhost",
  pool: Ecto.Adapters.SQL.Sandbox,
  pool_size: 10,
  ownership_timeout: 60_000

# Mox: verify expectations automatically
config :mox, :verify_on_exit!, true

# Start Repo for integration tests
config :polar_ledger, :start_repo, true
