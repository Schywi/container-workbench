defmodule SensorApp.WireProtocolTest do
  use SensorAppWeb.ChannelCase

  alias SensorApp.SensorStore

  setup do
    SensorStore.clear()
    {:ok, _, socket} =
      SensorAppWeb.UserSocket
      |> socket()
      |> subscribe_and_join(SensorAppWeb.SensorChannel, "sensor:lobby")
    Phoenix.PubSub.subscribe(SensorApp.PubSub, "sensors")
    %{socket: socket}
  end

  @tag :invariant
  test "I13: full wire→calibrate→store→broadcast round trip", %{socket: socket} do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 2048,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => "2026-03-09T20:00:00Z"
    }

    push(socket, "reading", raw_msg)

    # Assert broadcast payload
    assert_broadcast "new_reading", payload

    # raw_value MUST NOT leak to client
    refute Map.has_key?(payload, :raw_value)
    refute Map.has_key?(payload, "raw_value")

    # Calibrated: 2048 * 0.0244 + 0 = 49.97
    assert payload.value == 49.97
    assert payload.sensor_id == "soil_01"
    assert payload.sensor_type == "moisture"
    assert payload.status == "ok"
    assert payload.unit == "%"
    assert payload.firmware_vsn == "proxy-0.1.0"

    # Allow async store
    Process.sleep(50)

    # Verify ring buffer
    readings = SensorStore.list("soil_01")
    assert length(readings) >= 1
    stored = List.first(readings)
    assert stored.sensor_id == "soil_01"
    assert stored.value == 49.97

    # Verify PubSub
    assert_receive {:new_reading, client_data}
    assert client_data.sensor_id == "soil_01"
    refute Map.has_key?(client_data, :raw_value)
  end

  @tag :invariant
  test "raw_value is NEVER in client JSON" do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 2048,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => "2026-03-09T20:00:00Z"
    }

    {:ok, reading} = SensorApp.Calibration.calibrate(raw_msg)
    json = SensorApp.Reading.to_client_json(reading)
    refute Map.has_key?(json, :raw_value)
    refute Map.has_key?(json, "raw_value")
  end

  @tag :invariant
  test "0xFFFF raw_value becomes sensor_fault status" do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 0xFFFF,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => "2026-03-09T20:00:00Z"
    }

    {:ok, reading} = SensorApp.Calibration.calibrate(raw_msg)
    assert reading.status == :sensor_fault
    assert reading.value == 0.0
  end

  @tag :invariant
  test "out_of_range when calibrated value exceeds max" do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 5000,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => "2026-03-09T20:00:00Z"
    }

    {:ok, reading} = SensorApp.Calibration.calibrate(raw_msg)
    assert reading.status == :out_of_range
  end
end
