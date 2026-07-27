defmodule SensorApp.Reading do
  @moduledoc """
  Plain struct for a calibrated sensor reading.
  raw_value is stored but never sent to clients.
  """

  @type t :: %__MODULE__{
          id: pos_integer(),
          sensor_id: String.t(),
          sensor_type: atom(),
          raw_value: integer(),
          value: float(),
          unit: String.t(),
          status: :ok | :out_of_range | :sensor_fault,
          firmware_vsn: String.t(),
          recorded_at: DateTime.t(),
          received_at: DateTime.t()
        }

  defstruct [
    :id,
    :sensor_id,
    :sensor_type,
    :raw_value,
    :value,
    :unit,
    :status,
    :firmware_vsn,
    :recorded_at,
    :received_at
  ]

  @sensor_fault_sentinel 0xFFFF

  @doc "Returns true if the raw value indicates a sensor hardware fault."
  def sensor_fault?(raw_value), do: raw_value == @sensor_fault_sentinel

  @doc "Renders a Reading as a client-safe map. raw_value is NEVER included."
  def to_client_json(%__MODULE__{} = r) do
    %{
      id: r.id,
      sensor_id: r.sensor_id,
      sensor_type: Atom.to_string(r.sensor_type),
      value: r.value,
      unit: r.unit,
      status: Atom.to_string(r.status),
      firmware_vsn: r.firmware_vsn,
      recorded_at: DateTime.to_iso8601(r.recorded_at),
      received_at: DateTime.to_iso8601(r.received_at)
    }
  end
end
