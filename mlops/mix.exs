defmodule MLOps.MixProject do
  use Mix.Project

  def project do
    [
      app: :mlops,
      version: "0.1.0",
      elixir: "~> 1.16",
      start_permanent: Mix.env() == :prod,
      deps: deps(),
      aliases: aliases()
    ]
  end

  def application do
    [
      mod: {MLOps.Application, []},
      extra_applications: [:logger]
    ]
  end

  defp deps do
    [
      # ML core — ALL pure Elixir, zero native compilation
      {:nx, "~> 0.9"},
      {:scholar, "~> 0.3"},
      {:axon, "~> 0.7"},

      # Data persistence
      {:ecto_sql, "~> 3.11"},
      {:postgrex, "~> 0.19"},

      # Job processing
      {:oban, "~> 2.17"},

      # Object store (MinIO / S3)
      {:ex_aws, "~> 2.5"},
      {:ex_aws_s3, "~> 2.5"},
      {:sweet_xml, "~> 0.7"},

      # HTTP client (MLflow REST API)
      {:req, "~> 0.5"},

      # Observability
      {:telemetry, "~> 1.2"},

      # Minimal health endpoint (no Phoenix!)
      {:bandit, "~> 1.5"},
      {:plug, "~> 1.16"},

      # Optional: uncomment for GPU acceleration
      # {:exla, "~> 0.9"},
      # {:torchx, "~> 0.7"},

      # Dev / test
      {:credo, "~> 1.7", only: [:dev, :test], runtime: false}
    ]
  end

  defp aliases do
    [
      setup: ["ecto.create", "ecto.migrate"],
      test: ["ecto.create --quiet", "ecto.migrate --quiet", "test"]
    ]
  end
end
