defmodule FarmFirmware.Sensor do
  @moduledoc """
  Hardware sensor abstraction layer for ESP32.

  Reads physical sensors via GPIO, ADC, and I2C/DHT protocols.
  All readings are raw ADC-equivalent uint16 values.
  Calibration (slope/offset → Decimal value) happens on the Phoenix backend,
  never on the edge node.

  Sensor pin assignments:
    - GPIO34: Soil moisture (ADC, potentiometer in simulation)
    - GPIO4:  DHT22 data (temperature + humidity)
    - GPIO5:  HC-SR04 ultrasonic trigger
    - GPIO18: HC-SR04 ultrasonic echo
    - GPIO26: Solenoid relay (output)
    - GPIO2:  Heartbeat LED (built-in)
  """

  # ── Constants ────────────────────────────────────────────

  @soil_moisture_pin 34
  @dht_pin 4
  @trig_pin 5
  @echo_pin 18
  @relay_pin 26
  @led_pin 2

  @sensor_fault_sentinel 0xFFFF

  # DHT22 calibration inverts:
  # temp: slope=0.0122, offset=-20 → raw = (temp + 20) / 0.0122
  # hum:  slope=0.0244, offset=0   → raw = hum / 0.0244
  # soil: slope=0.0244, offset=0   → raw = adc_value (already 0-4095)
  # tank: slope=0.122,  offset=0   → raw = cm_level / 0.122

  @type reading :: %{
          sensor_id: String.t(),
          raw_value: non_neg_integer()
        }

  # ── Initialization ───────────────────────────────────────

  @doc "Initialize all GPIO pins and sensor peripherals."
  @spec init() :: :ok
  def init do
    # Configure GPIO directions
    :gpio.set_direction(@led_pin, :output)
    :gpio.set_direction(@relay_pin, :output)
    :gpio.set_direction(@trig_pin, :output)
    :gpio.set_direction(@echo_pin, :input)

    # Start with relay off, LED off
    :gpio.digital_write(@relay_pin, 0)
    :gpio.digital_write(@led_pin, 0)

    :io.format("[sensor] GPIO initialized~n")
    :ok
  end

  # ── Sensor Readings ──────────────────────────────────────

  @doc """
  Read soil moisture from ADC pin.
  Returns raw 0-4095 ADC value or `nil` on fault.
  """
  @spec read_soil_moisture() :: reading() | nil
  def read_soil_moisture do
    case :adc.read(@soil_moisture_pin) do
      {:ok, raw} when raw >= 0 and raw <= 4095 ->
        %{sensor_id: "soil_01", raw_value: raw}

      {:ok, _} ->
        %{sensor_id: "soil_01", raw_value: @sensor_fault_sentinel}

      {:error, _} ->
        %{sensor_id: "soil_01", raw_value: @sensor_fault_sentinel}
    end
  end

  @doc """
  Read temperature from DHT22.
  Returns raw ADC-equivalent value (mapped through calibration inverse)
  or `nil` on fault.
  """
  @spec read_temperature() :: reading() | nil
  def read_temperature do
    case dht_read_temperature(@dht_pin) do
      {:ok, temp_c} when is_number(temp_c) ->
        # Invert calibration: raw = (temp + 20) / 0.0122
        raw = trunc((temp_c + 20.0) / 0.0122)
        %{sensor_id: "temp_01", raw_value: clamp_uint16(raw)}

      _ ->
        %{sensor_id: "temp_01", raw_value: @sensor_fault_sentinel}
    end
  end

  @doc """
  Read humidity from DHT22.
  Returns raw ADC-equivalent value or `nil` on fault.
  """
  @spec read_humidity() :: reading() | nil
  def read_humidity do
    case dht_read_humidity(@dht_pin) do
      {:ok, hum_pct} when is_number(hum_pct) ->
        # Invert calibration: raw = hum / 0.0244
        raw = trunc(hum_pct / 0.0244)
        %{sensor_id: "hum_01", raw_value: clamp_uint16(raw)}

      _ ->
        %{sensor_id: "hum_01", raw_value: @sensor_fault_sentinel}
    end
  end

  @doc """
  Read tank water level from HC-SR04 ultrasonic sensor.
  Measures distance to water surface, converts to estimated liters.
  """
  @spec read_tank_level() :: reading() | nil
  def read_tank_level do
    case ultrasonic_measure(@trig_pin, @echo_pin) do
      {:ok, distance_cm} when distance_cm > 0 ->
        # Tank height ≈ 100cm, full = 500L
        # Level = (100 - distance) / 100 * 500
        water_level_cm = max(0, 100.0 - distance_cm)
        liters = water_level_cm / 100.0 * 500.0
        # Invert calibration: raw = liters / 0.122
        raw = trunc(liters / 0.122)
        %{sensor_id: "tank_01", raw_value: clamp_uint16(raw)}

      _ ->
        %{sensor_id: "tank_01", raw_value: @sensor_fault_sentinel}
    end
  end

  @doc "Toggle the solenoid relay."
  @spec set_relay(boolean()) :: :ok
  def set_relay(true), do: :gpio.digital_write(@relay_pin, 1)
  def set_relay(false), do: :gpio.digital_write(@relay_pin, 0)

  # ── Private ──────────────────────────────────────────────

  # DHT22 reading via bit-banged GPIO protocol.
  # On real AtomVM/ESP32 this uses the `dht` module.
  # Falls back gracefully if the DHT module is unavailable.
  defp dht_read_temperature(pin) do
    try do
      :dht.read(pin, :dht22)
      |> case do
        {:ok, temp, _hum} -> {:ok, temp}
        error -> error
      end
    rescue
      _ -> {:error, :dht_unavailable}
    catch
      _ -> {:error, :dht_unavailable}
    end
  end

  defp dht_read_humidity(pin) do
    try do
      :dht.read(pin, :dht22)
      |> case do
        {:ok, _temp, hum} -> {:ok, hum}
        error -> error
      end
    rescue
      _ -> {:error, :dht_unavailable}
    catch
      _ -> {:error, :dht_unavailable}
    end
  end

  # HC-SR04 ultrasonic distance measurement.
  # Sends 10µs trigger pulse, measures echo pulse width.
  # Returns distance in centimeters.
  defp ultrasonic_measure(trig, echo) do
    # Send trigger pulse
    :gpio.digital_write(trig, 0)
    :timer.sleep(0.002)
    :gpio.digital_write(trig, 1)
    :timer.sleep(0.010)
    :gpio.digital_write(trig, 0)

    # Measure echo pulse width (simplified — real impl uses interrupts)
    # Speed of sound: 0.034 cm/µs, divide by 2 for round-trip
    start_us = :erlang.monotonic_time(:microsecond)

    # Wait for echo to go HIGH (timeout ~30ms = 30000µs)
    pulse_start = wait_for_edge(echo, 1, 30_000)
    # Wait for echo to go LOW
    pulse_end = wait_for_edge(echo, 0, 30_000)

    if pulse_start && pulse_end do
      duration_us = pulse_end - pulse_start
      distance_cm = (duration_us * 0.034) / 2.0
      {:ok, distance_cm}
    else
      {:error, :timeout}
    end
  end

  # Busy-wait for GPIO pin to reach target value.
  # Returns elapsed microseconds since `start_us` or nil on timeout.
  defp wait_for_edge(_pin, _target, timeout_us) when timeout_us <= 0, do: nil

  defp wait_for_edge(pin, target, timeout_us) do
    val = :gpio.digital_read(pin)

    if val == target do
      :erlang.monotonic_time(:microsecond)
    else
      :timer.sleep(0.001)
      wait_for_edge(pin, target, timeout_us - 1000)
    end
  end

  defp clamp_uint16(n) when n < 0, do: 0
  defp clamp_uint16(n) when n > 65535, do: 65535
  defp clamp_uint16(n), do: n
end
