defmodule SensorApp.SensorStoreTest do
  use ExUnit.Case, async: false

  alias SensorApp.{SensorStore, Reading}

  setup do
    SensorStore.clear()
    :ok
  end

  defp make_reading(sensor_id, opts \\ []) do
    %Reading{
      id: :erlang.unique_integer([:positive]),
      sensor_id: sensor_id,
      sensor_type: :moisture,
      raw_value: 2048,
      value: Keyword.get(opts, :value, 50.0),
      unit: "%",
      status: Keyword.get(opts, :status, :ok),
      firmware_vsn: "proxy-0.1.0",
      recorded_at: Keyword.get(opts, :recorded_at, DateTime.utc_now()),
      received_at: DateTime.utc_now()
    }
  end

  @tag :invariant
  test "ring buffer never exceeds MAX_READINGS" do
    max = SensorStore.max_readings()

    for i <- 1..(max + 20) do
      reading = make_reading("soil_01", value: i * 1.0)
      SensorStore.push(reading)
    end

    readings = SensorStore.list("soil_01")
    assert length(readings) <= max
  end

  @tag :invariant
  test "ring buffer trims oldest readings" do
    max = SensorStore.max_readings()

    for i <- 1..(max + 5) do
      reading = make_reading("temp_01", value: i * 1.0)
      SensorStore.push(reading)
    end

    readings = SensorStore.list("temp_01")
    assert length(readings) == max

    [newest | _] = readings
    assert newest.value == (max + 5) * 1.0
  end

  test "separate sensor_ids have independent buffers" do
    SensorStore.push(make_reading("soil_01"))
    SensorStore.push(make_reading("temp_01"))

    assert length(SensorStore.list("soil_01")) == 1
    assert length(SensorStore.list("temp_01")) == 1
  end

  test "list returns empty for unknown sensor_id" do
    assert SensorStore.list("unknown") == []
  end

  test "clear removes all readings" do
    SensorStore.push(make_reading("soil_01"))
    SensorStore.push(make_reading("temp_01"))
    SensorStore.clear()

    assert SensorStore.list("soil_01") == []
    assert SensorStore.list("temp_01") == []
  end

  test "TTL sweep evicts readings older than 60 seconds" do
    old = %Reading{
      id: :erlang.unique_integer([:positive]),
      sensor_id: "soil_01",
      sensor_type: :moisture,
      raw_value: 2048,
      value: 50.0,
      unit: "%",
      status: :ok,
      firmware_vsn: "proxy-0.1.0",
      recorded_at: DateTime.add(DateTime.utc_now(), -120, :second),
      received_at: DateTime.add(DateTime.utc_now(), -120, :second)
    }

    SensorStore.push(old)
    assert length(SensorStore.list("soil_01")) == 1

    send(Process.whereis(SensorApp.SensorStore), :sweep_stale)
    Process.sleep(50)

    assert SensorStore.list("soil_01") == []
  end
end
