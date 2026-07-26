defmodule PolarLedger.Application do
  @moduledoc false
  use Application

  @impl true
  def start(_type, _args) do
    children =
      if Application.get_env(:polar_ledger, :start_repo, true) do
        [PolarLedger.Repo]
      else
        []
      end

    opts = [strategy: :one_for_one, name: PolarLedger.Supervisor]
    Supervisor.start_link(children, opts)
  end
end
