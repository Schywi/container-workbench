defmodule MLOps.Application do
  @moduledoc """
  OTP Application entry point for the MLOps pipeline.

  Starts:
  - Ecto Repo (Postgres — experiment runs, Oban jobs)
  - Oban (job processing — experiment workers)
  - Optional: Bandit + Plug health endpoint
  """
  use Application

  @impl true
  def start(_type, _args) do
    children = [
      MLOps.Repo,
      {Oban, Application.get_env(:mlops, Oban)}
    ]

    opts = [strategy: :one_for_one, name: MLOps.Supervisor]
    Supervisor.start_link(children, opts)
  end
end
