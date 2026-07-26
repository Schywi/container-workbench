defmodule SensorAppWeb.SensorChannelTest do
  use SensorAppWeb.ChannelCase

  alias SensorApp.SensorStore

  setup do
    SensorStore.clear()
    {:ok, _, socket} =
      SensorAppWeb.UserSocket
      |> socket()
      |> subscribe_and_join(SensorAppWeb.SensorChannel, "sensor:lobby")

    %{socket: socket}
  end

  @tag :invariant
  test "raw ADC value is never included in the broadcast to clients", %{socket: socket} do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 1842,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => DateTime.to_iso8601(DateTime.utc_now())
    }

    push(socket, "reading", raw_msg)

    assert_broadcast "new_reading", payload
    refute Map.has_key?(payload, :raw_value)
    refute Map.has_key?(payload, "raw_value")

    encoded = Jason.encode!(payload)
    refute String.contains?(encoded, "raw_value")
    refute String.contains?(encoded, "1842")
  end

  test "calibrated reading is broadcast with correct fields", %{socket: socket} do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 2048,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => DateTime.to_iso8601(DateTime.utc_now())
    }

    push(socket, "reading", raw_msg)

    assert_broadcast "new_reading", payload
    assert payload.sensor_id == "soil_01"
    assert payload.sensor_type == "moisture"
    assert payload.status == "ok"
    assert is_number(payload.value)
    assert payload.value == 49.97
    assert payload.unit == "%"
    assert payload.firmware_vsn == "proxy-0.1.0"
  end

  test "sensor fault is broadcast correctly", %{socket: socket} do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 0xFFFF,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => DateTime.to_iso8601(DateTime.utc_now())
    }

    push(socket, "reading", raw_msg)

    assert_broadcast "new_reading", payload
    assert payload.status == "sensor_fault"
    assert payload.value == 0.0
  end

  test "reading is stored in SensorStore after broadcast", %{socket: socket} do
    raw_msg = %{
      "sensor_id" => "soil_01",
      "raw_value" => 2048,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => DateTime.to_iso8601(DateTime.utc_now())
    }

    push(socket, "reading", raw_msg)
    assert_broadcast "new_reading", _payload

    Process.sleep(50)
    readings = SensorStore.list("soil_01")
    assert length(readings) >= 1
  end

  test "error returned for unknown sensor", %{socket: socket} do
    raw_msg = %{
      "sensor_id" => "unknown_99",
      "raw_value" => 1000,
      "firmware_vsn" => "proxy-0.1.0",
      "recorded_at" => DateTime.to_iso8601(DateTime.utc_now())
    }

    push(socket, "reading", raw_msg)
    refute_broadcast "new_reading", _
    assert_push "error", %{reason: "unknown_sensor"}
  end

  test "multi-sensor stream broadcasts all sensor types", %{socket: socket} do
    sensors = [
      {"soil_01", "moisture"},
      {"temp_01", "temperature"},
      {"hum_01", "humidity"},
      {"tank_01", "tank_level"}
    ]

    for {sensor_id, _type} <- sensors do
      raw_msg = %{
        "sensor_id" => sensor_id,
        "raw_value" => 2048,
        "firmware_vsn" => "proxy-0.1.0",
        "recorded_at" => DateTime.to_iso8601(DateTime.utc_now())
      }

      push(socket, "reading", raw_msg)
    end

    for {sensor_id, expected_type} <- sensors do
      assert_broadcast "new_reading", payload
      assert payload.sensor_id == sensor_id
      assert payload.sensor_type == expected_type
    end

    Process.sleep(100)

    for {sensor_id, _type} <- sensors do
      readings = SensorStore.list(sensor_id)
      assert length(readings) >= 1, "Expected at least 1 reading for #{sensor_id}"
    end
  end
end
