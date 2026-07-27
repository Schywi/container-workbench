defmodule MLOps.Application do
  @moduledoc """
  OTP Application — starts the optional HTTP endpoint for triggering experiments.

  No database. No job queue. No state in-process.
  The pipeline itself is a pure function: MLOps.run(source, config).
  """
  use Application

  @impl true
  def start(_type, _args) do
    endpoint_config = Application.get_env(:mlops, MLOps.Endpoint, [])
    port = Keyword.get(endpoint_config, :port, 4000)

    children = [
      {Bandit, plug: MLOps.Endpoint, port: port}
    ]

    opts = [strategy: :one_for_one, name: MLOps.Supervisor]
    Supervisor.start_link(children, opts)
  end
end
