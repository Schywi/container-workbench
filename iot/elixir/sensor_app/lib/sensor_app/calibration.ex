defmodule SensorApp.Calibration do
  @moduledoc """
  Hardcoded calibration parameters. No GenServer. No hot-reload.
  This is a demo — calibrations don't change at runtime.
  """

  alias SensorApp.Reading

  @sensor_fault 0xFFFF

  # Sensor → {slope, offset, min, max, unit, type}
  @params %{
    "soil_01" => {0.0244, 0.0, 0.0, 100.0, "%", :moisture},
    "temp_01" => {0.0122, -20.0, -10.0, 60.0, "°C", :temperature},
    "hum_01"  => {0.0244, 0.0, 0.0, 100.0, "%RH", :humidity},
    "tank_01" => {0.122, 0.0, 0.0, 500.0, "L", :tank_level}
  }

  @doc """
  Calibrate a raw wire-protocol map into a Reading struct.
  Returns {:ok, Reading.t()} or {:error, reason}.
  """
  def calibrate(%{"sensor_id" => sensor_id, "raw_value" => raw} = msg) do
    case Map.get(@params, sensor_id) do
      nil -> {:error, :unknown_sensor}
      {slope, offset, min, max, unit, type} -> do_calibrate(msg, sensor_id, raw, slope, offset, min, max, unit, type)
    end
  end

  defp do_calibrate(msg, sensor_id, raw, slope, offset, min, max, unit, type) do
    cond do
      raw == @sensor_fault ->
        {:ok, build(sensor_id, type, raw, 0.0, unit, :sensor_fault, msg)}

      true ->
        value = raw * slope + offset
        status = if value >= min and value <= max, do: :ok, else: :out_of_range
        {:ok, build(sensor_id, type, raw, value, unit, status, msg)}
    end
  end

  defp build(sensor_id, type, raw, value, unit, status, msg) do
    recorded_at =
      case Map.get(msg, "recorded_at") do
        nil -> DateTime.utc_now()
        str -> case DateTime.from_iso8601(str) do
          {:ok, dt, _} -> dt
          _ -> DateTime.utc_now()
        end
      end

    %Reading{
      id: :erlang.unique_integer([:positive]),
      sensor_id: sensor_id,
      sensor_type: type,
      raw_value: raw,
      value: Float.round(value, 2),
      unit: unit,
      status: status,
      firmware_vsn: Map.get(msg, "firmware_vsn", "unknown"),
      recorded_at: recorded_at,
      received_at: DateTime.utc_now()
    }
  end
end
