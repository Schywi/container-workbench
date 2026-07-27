defmodule SensorAppWeb.Endpoint do
  use Phoenix.Endpoint, otp_app: :sensor_app

  socket "/socket", SensorAppWeb.UserSocket,
    websocket: true,
    longpoll: false

  plug Plug.RequestId
  plug Plug.Telemetry, event_prefix: [:phoenix, :endpoint]
  plug Plug.Parsers, parsers: [:json], json_decoder: Jason
  plug SensorAppWeb.Router
end
