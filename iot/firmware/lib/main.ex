defmodule FarmFirmware do
  @moduledoc """
  Entry point for the ESP32 farm sensor node firmware.

  This module runs on bare-metal ESP32 via AtomVM (no Linux, no OTP).
  It reads DHT22, soil moisture (ADC), and HC-SR04 ultrasonic sensors,
  serializes readings to the sacred wire protocol, and sends them
  over WiFi/WebSocket to the Phoenix backend.

  In production this is cross-compiled with `mix atomvm.esp32.burn`
  and flashed directly to the ESP32. The `arduino_proxy/` directory
  contains a Wokwi-compatible Arduino C++ proxy using identical
  wire protocol for simulation purposes.
  """

  alias FarmFirmware.{Sensor, Protocol, Network}

  @version "0.1.0"
  @send_interval_ms 2_000

  # ── Entry Point ──────────────────────────────────────────

  @doc """
  Called by AtomVM on boot. Initializes sensors, connects to WiFi,
  then enters the main read-send-sleep loop.
  """
  @spec start(any(), any()) :: {:ok, pid()} | {:error, any()}
  def start(_type, _args) do
    :io.format("=== Farm IoT Sensor Node (AtomVM v~s) ===~n", [@version])
    :io.format("Target: ESP32 bare-metal~n")

    Sensor.init()

    case Network.connect() do
      :ok ->
        :io.format("[main] WiFi connected, entering sensor loop~n")
        loop()

      {:error, reason} ->
        :io.format("[main] WiFi failed: ~p, retrying in 5s...~n", [reason])
        :timer.sleep(5_000)
        start(nil, nil)
    end
  end

  # ── Main Loop ────────────────────────────────────────────

  defp loop do
    :timer.sleep(@send_interval_ms)

    readings =
      [
        Sensor.read_soil_moisture(),
        Sensor.read_temperature(),
        Sensor.read_humidity(),
        Sensor.read_tank_level()
      ]
      |> Enum.reject(&is_nil/1)

    unless readings == [] do
      for reading <- readings do
        json = Protocol.serialize(reading)

        case Network.send(json) do
          :ok -> :ok
          {:error, reason} ->
            :io.format("[main] send failed for ~s: ~p~n", [reading.sensor_id, reason])
        end
      end
    end

    loop()
  end
end
