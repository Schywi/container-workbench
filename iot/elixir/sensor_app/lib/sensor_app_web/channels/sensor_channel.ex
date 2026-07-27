defmodule SensorAppWeb.SensorChannel do
  @moduledoc """
  Receives raw sensor telemetry over WebSocket, calibrates it,
  pushes to the ETS ring buffer, and broadcasts to subscribers.
  """

  use SensorAppWeb, :channel

  alias SensorApp.{Calibration, SensorStore, Reading}

  @impl true
  def join("sensor:lobby", _payload, socket) do
    {:ok, socket}
  end

  @impl true
  def handle_in("reading", payload, socket) do
    case Calibration.calibrate(payload) do
      {:ok, %Reading{} = reading} ->
        SensorStore.push(reading)
        client_data = Reading.to_client_json(reading)

        broadcast!(socket, "new_reading", client_data)

        Phoenix.PubSub.broadcast(
          SensorApp.PubSub,
          "sensors",
          {:new_reading, client_data}
        )

        {:noreply, socket}

      {:error, reason} ->
        push(socket, "error", %{reason: to_string(reason)})
        {:noreply, socket}
    end
  end
end
