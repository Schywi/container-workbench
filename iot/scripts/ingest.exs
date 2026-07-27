#!/usr/bin/env elixir
# scripts/ingest.exs — Bulk sensor data ingestion
#
# Ingests CSV or JSON-lines files through the calibration pipeline,
# validating every reading against the wire protocol and invariants.
#
# Usage:
#   mix run scripts/ingest.exs data.csv
#   mix run scripts/ingest.exs data.jsonl
#   mix run scripts/ingest.exs --stdin < data.jsonl
#
# CSV format (header row required):
#   sensor_id,raw_value,firmware_vsn,recorded_at
#
# JSON-lines format (one per line):
#   {"sensor_id":"soil_01","raw_value":2048,"firmware_vsn":"0.1.0","recorded_at":"2026-03-09T20:00:00Z"}

Mix.install([
  {:jason, "~> 1.4"},
  {:nimble_csv, "~> 1.2"}
])

defmodule Ingest do
  @moduledoc false

  @stats %{total: 0, ok: 0, fault: 0, out_of_range: 0, errors: 0}

  def run(["--stdin"]) do
    IO.stream(:stdio, :line)
    |> Stream.map(&String.trim/1)
    |> process_stream()
  end

  def run([file]) do
    cond do
      String.ends_with?(file, ".csv") -> ingest_csv(file)
      String.ends_with?(file, ".jsonl") -> ingest_jsonl(file)
      true -> IO.puts(:stderr, "Unsupported format. Use .csv or .jsonl")
    end
  end

  def run([]) do
    IO.puts("""
    Usage: mix run scripts/ingest.exs <file.csv|file.jsonl>
           mix run scripts/ingest.exs --stdin < data.jsonl

    CSV format: sensor_id,raw_value,firmware_vsn,recorded_at
    JSONL format: {"sensor_id":"soil_01","raw_value":2048,...}
    """)
  end

  # ── CSV Ingestion ────────────────────────────────────────

  defp ingest_csv(file) do
    file
    |> File.stream!()
    |> NimbleCSV.RFC4180.parse_stream(skip_headers: false)
    |> Stream.map(fn [sensor_id, raw_value, firmware_vsn, recorded_at] ->
      %{
        "sensor_id" => sensor_id,
        "raw_value" => String.to_integer(raw_value),
        "firmware_vsn" => firmware_vsn,
        "recorded_at" => recorded_at
      }
    end)
    |> process_stream()
  end

  # ── JSONL Ingestion ──────────────────────────────────────

  defp ingest_jsonl(file) do
    file
    |> File.stream!()
    |> Stream.map(&String.trim/1)
    |> Stream.reject(&(&1 == ""))
    |> Stream.map(&Jason.decode!/1)
    |> process_stream()
  end

  # ── Processing ───────────────────────────────────────────

  defp process_stream(stream) do
    stats =
      stream
      |> Enum.reduce(@stats, fn reading, acc ->
        acc = %{acc | total: acc.total + 1}
        process_reading(reading, acc)
      end)

    print_summary(stats)
  end

  defp process_reading(raw_msg, stats) do
    case validate_wire_protocol(raw_msg) do
      :ok ->
        simulate_calibration(raw_msg, stats)

      {:error, reason} ->
        IO.puts(:stderr, "VALIDATION ERROR: #{reason} | #{inspect(raw_msg)}")
        %{stats | errors: stats.errors + 1}
    end
  end

  # ── Wire Protocol Validation ─────────────────────────────

  defp validate_wire_protocol(msg) do
    with {:ok, _} <- required_key(msg, "sensor_id"),
         {:ok, _} <- required_key(msg, "raw_value"),
         {:ok, _} <- required_key(msg, "firmware_vsn"),
         {:ok, raw} <- validate_raw_value(msg["raw_value"]) do
      :ok
    end
  end

  defp required_key(msg, key) do
    case Map.get(msg, key) do
      nil -> {:error, "missing required key: #{key}"}
      val -> {:ok, val}
    end
  end

  defp validate_raw_value(raw) when is_integer(raw) and raw >= 0 and raw <= 65535,
    do: {:ok, raw}

  defp validate_raw_value(_), do: {:error, "raw_value must be integer 0-65535"}

  # ── Simulated Calibration ────────────────────────────────

  # Uses the same calibration parameters as CalibrationServer
  # for offline validation without a running Phoenix server.

  @calibrations %{
    "soil_01" => %{slope: 0.0244, offset: 0.0, min: 0.0, max: 100.0, unit: "%", type: "moisture"},
    "temp_01" => %{slope: 0.0122, offset: -20.0, min: -10.0, max: 60.0, unit: "°C", type: "temperature"},
    "hum_01" => %{slope: 0.0244, offset: 0.0, min: 0.0, max: 100.0, unit: "%RH", type: "humidity"},
    "tank_01" => %{slope: 0.122, offset: 0.0, min: 0.0, max: 500.0, unit: "L", type: "tank_level"}
  }

  @sensor_fault 0xFFFF

  defp simulate_calibration(%{"raw_value" => @sensor_fault} = msg, stats) do
    IO.puts("[FAULT] #{msg["sensor_id"]}: 0xFFFF sensor fault detected")
    %{stats | fault: stats.fault + 1}
  end

  defp simulate_calibration(msg, stats) do
    sensor_id = msg["sensor_id"]
    raw = msg["raw_value"]

    case Map.get(@calibrations, sensor_id) do
      nil ->
        IO.puts(:stderr, "WARNING: unknown sensor_id #{sensor_id}, skipping calibration")
        %{stats | errors: stats.errors + 1}

      cal ->
        value = raw * cal.slope + cal.offset

        status =
          cond do
            value > cal.max -> :out_of_range
            value < cal.min -> :out_of_range
            true -> :ok
          end

        case status do
          :ok ->
            IO.puts("[OK] #{sensor_id}: #{Float.round(value, 2)}#{cal.unit} (#{cal.type})")
            %{stats | ok: stats.ok + 1}

          :out_of_range ->
            IO.puts("[OUT_OF_RANGE] #{sensor_id}: #{Float.round(value, 2)}#{cal.unit} (range: #{cal.min}-#{cal.max})")
            %{stats | out_of_range: stats.out_of_range + 1}
        end
    end
  end

  # ── Summary ──────────────────────────────────────────────

  defp print_summary(stats) do
    IO.puts("""

    ========================================
    Ingestion Complete
    ========================================
    Total readings:     #{stats.total}
    OK:                 #{stats.ok}
    Out of range:       #{stats.out_of_range}
    Sensor faults:      #{stats.fault}
    Validation errors:  #{stats.errors}
    ========================================
    """)
  end
end

# ── Entry Point ────────────────────────────────────────────

Ingest.run(System.argv())
