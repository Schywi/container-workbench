defmodule FarmFirmware.Protocol do
  @moduledoc """
  Wire protocol serializer for sensor readings.

  The protocol is a sacred contract between firmware and backend.
  Any change to the JSON shape requires updating BOTH firmware AND
  the Phoenix backend's `SensorAppWeb.SensorChannel` in the same commit.

  Schema:
    {
      "sensor_id":    string,   # e.g. "soil_01", "temp_01"
      "raw_value":    integer,  # 0-4095 ADC or 0xFFFF for fault
      "firmware_vsn": string,   # semver, e.g. "0.1.0"
      "recorded_at":  string    # ISO8601 UTC timestamp
    }
  """

  @firmware_vsn "0.1.0"
  @sensor_fault 0xFFFF

  # ── Serialization ────────────────────────────────────────

  @doc """
  Serialize a sensor reading map to JSON wire protocol string.
  """
  @spec serialize(map()) :: String.t()
  def serialize(%{sensor_id: sensor_id, raw_value: raw_value}) do
    timestamp = iso8601_now()

    # Manual JSON construction — no Jason/Poison on AtomVM
    "{\"sensor_id\":\"" <>
      escape(sensor_id) <>
      "\",\"raw_value\":" <>
      Integer.to_string(raw_value) <>
      ",\"firmware_vsn\":\"" <>
      @firmware_vsn <>
      "\",\"recorded_at\":\"" <>
      timestamp <>
      "\"}"
  end

  @doc """
  Serialize a fault injection for a given sensor_id.
  Used for testing sensor fault detection on the backend.
  """
  @spec serialize_fault(String.t()) :: String.t()
  def serialize_fault(sensor_id) do
    serialize(%{sensor_id: sensor_id, raw_value: @sensor_fault})
  end

  # ── Private ──────────────────────────────────────────────

  # Simple ISO8601 timestamp builder.
  # On real ESP32 this would use NTP-synced time.
  # For now we use a monotonic counter as a substitute.
  defp iso8601_now do
    # AtomVM provides :erlang.universaltime/0
    {{y, mo, d}, {h, mi, s}} =
      try do
        :erlang.universaltime()
      rescue
        _ -> {{2026, 3, 9}, {0, 0, 0}}
      end

    :io_lib.format(
      '~4..0w-~2..0w-~2..0wT~2..0w:~2..0w:~2..0wZ',
      [y, mo, d, h, mi, s]
    )
    |> List.to_string()
  end

  # Minimal JSON string escaping (only " and \ are critical)
  defp escape(str) do
    str
    |> String.replace("\\", "\\\\")
    |> String.replace("\"", "\\\"")
  end
end
