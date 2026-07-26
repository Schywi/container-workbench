defmodule SensorApp.Application do
  use Application

  @impl true
  def start(_type, _args) do
    children = [
      {Phoenix.PubSub, name: SensorApp.PubSub},
      SensorApp.SensorStore,
      SensorAppWeb.Endpoint
    ]

    Supervisor.start_link(children, strategy: :one_for_one, name: SensorApp.Supervisor)
  end

  @impl true
  def config_change(changed, _new, removed) do
    SensorAppWeb.Endpoint.config_change(changed, removed)
    :ok
  end
end
