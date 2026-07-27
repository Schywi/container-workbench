defmodule Mix.Tasks.Simulate do
  @moduledoc """
  Simulates ESP32 sensor nodes sending telemetry through the pipeline.

  No hardware needed. Pushes raw sensor readings through Calibration →
  SensorStore → PubSub. Useful for demos, testing, and proving the
  pipeline works end-to-end without an ESP32.

  Usage:
      mix simulate                  # One reading per sensor
      mix simulate --stream 100     # Stream 100 readings with 2s interval
      mix simulate --fault soil_01  # Inject a sensor fault
  """

  use Mix.Task

  @shortdoc "Simulate sensor telemetry without hardware"

  alias SensorApp.{Calibration, SensorStore, Reading}

  @sensors [
    %{id: "soil_01", raw_min: 0,    raw_max: 4095, type: "soil moisture"},
    %{id: "temp_01", raw_min: 1000, raw_max: 5000, type: "temperature"},
    %{id: "hum_01",  raw_min: 1500, raw_max: 4500, type: "humidity"},
    %{id: "tank_01", raw_min: 2000, raw_max: 4500, type: "tank level"}
  ]

  @impl true
  def run(args) do
    Application.ensure_all_started(:sensor_app)

    cond do
      args == [] ->
        simulate_once()

      "--stream" in args ->
        count = args |> Enum.drop_while(&(&1 != "--stream")) |> tl() |> hd() |> String.to_integer()
        simulate_stream(count)

      "--fault" in args ->
        sensor = args |> List.last()
        inject_fault(sensor)
    end
  end

  # ── Single-shot ──────────────────────────────────────────

  defp simulate_once do
    IO.puts("=== Simulating sensor readings ===\n")

    for sensor <- @sensors do
      raw = random_raw(sensor)
      process(sensor.id, raw)
    end

    Process.sleep(100)
    print_store()
  end

  # ── Stream mode ──────────────────────────────────────────

  defp simulate_stream(count) do
    IO.puts("=== Streaming #{count} readings (Ctrl+C to stop) ===\n")

    for i <- 1..count do
      sensor = Enum.random(@sensors)
      raw = random_raw(sensor)
      process(sensor.id, raw)

      if rem(i, 10) == 0 do
        print_store()
      end

      Process.sleep(2000)
    end

    print_store()
  end

  # ── Fault injection ──────────────────────────────────────

  defp inject_fault(sensor_id) do
    IO.puts("=== Injecting 0xFFFF fault on #{sensor_id} ===\n")
    process(sensor_id, 0xFFFF)
    Process.sleep(100)
    print_store()
  end

  # ── Pipeline ─────────────────────────────────────────────

  defp process(sensor_id, raw) do
    msg = %{
      "sensor_id" => sensor_id,
      "raw_value" => raw,
      "firmware_vsn" => "sim-0.1.0",
      "recorded_at" => DateTime.utc_now() |> DateTime.to_iso8601()
    }

    case Calibration.calibrate(msg) do
      {:ok, %Reading{} = reading} ->
        SensorStore.push(reading)
        client = Reading.to_client_json(reading)

        icon = case reading.status do
          :ok -> "✓"
          :out_of_range -> "⚠"
          :sensor_fault -> "✗"
        end

        IO.puts(
          " #{icon} #{String.pad_trailing(reading.sensor_id, 10)} " <>
          "raw=#{String.pad_leading("#{raw}", 5)}  " <>
          "→  #{String.pad_leading("#{reading.value}", 8)}#{reading.unit}  " <>
          "[#{reading.status}]"
        )

        Phoenix.PubSub.broadcast(
          SensorApp.PubSub,
          "sensors",
          {:new_reading, client}
        )

      {:error, reason} ->
        IO.puts(" ✗ #{sensor_id}: ERROR #{reason}")
    end
  end

  defp print_store do
    IO.puts("\n── Ring Buffer ──")

    for sensor <- @sensors do
      readings = SensorStore.list(sensor.id)
      latest = List.first(readings)
      count = length(readings)

      if latest do
        IO.puts(
          "  #{String.pad_trailing(sensor.id, 10)} " <>
          "#{count}/#{SensorStore.max_readings()} readings  " <>
          "latest: #{latest.value}#{latest.unit} [#{latest.status}]"
        )
      else
        IO.puts("  #{String.pad_trailing(sensor.id, 10)} (empty)")
      end
    end
    IO.puts("")
  end

  defp random_raw(sensor) do
    sensor.raw_min + :rand.uniform(sensor.raw_max - sensor.raw_min)
  end
end
