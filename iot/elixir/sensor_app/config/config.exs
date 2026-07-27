import Config

config :sensor_app, SensorAppWeb.Endpoint,
  url: [host: "localhost"],
  adapter: Bandit.PhoenixAdapter,
  http: [port: 4000],
  secret_key_base: "dev",
  pubsub_server: SensorApp.PubSub,
  server: true

config :logger, :default_formatter, format: "[$level] $message\n"
config :phoenix, :json_library, Jason
