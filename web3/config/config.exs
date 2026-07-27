import Config

# Ecto repository
config :polar_ledger, ecto_repos: [PolarLedger.Repo]

# Default payment gateway — swap to StripeClient for fiat
config :polar_ledger, :payment_gateway, PolarLedger.Infra.LNDClient

# Default ledger backend — swap to TigerBeetleAdapter for financial-grade guarantees
# PostgresAdapter: flexible SQL, ad-hoc queries, good for development
# TigerBeetleAdapter: append-only, idempotent, <1ms latency, good for production
config :polar_ledger, :ledger_adapter, PolarLedger.Infra.Ledger.PostgresAdapter

# Import environment specific config
import_config "#{config_env()}.exs"
