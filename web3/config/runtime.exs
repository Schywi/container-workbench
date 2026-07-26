import Config

# Database URL override (production/CI)
if database_url = System.get_env("DATABASE_URL") do
  config :polar_ledger, PolarLedger.Repo,
    url: database_url,
    pool_size: String.to_integer(System.get_env("POOL_SIZE") || "10")
end

# Stripe (Payment Gateway)
config :polar_ledger, :stripe,
  api_key: System.get_env("STRIPE_SECRET_KEY"),
  webhook_secret: System.get_env("STRIPE_WEBHOOK_SECRET")
