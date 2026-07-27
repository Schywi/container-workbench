import Config

# Database
config :polar_ledger, PolarLedger.Repo,
  username: "postgres",
  password: "postgres",
  hostname: "localhost",
  database: "polar_ledger_dev",
  stacktrace: true,
  show_sensitive_data_on_connection_error: true,
  pool_size: 10

config :polar_ledger, :start_repo, true
