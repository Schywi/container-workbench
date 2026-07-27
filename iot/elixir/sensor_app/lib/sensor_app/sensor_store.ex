defmodule SensorApp.SensorStore do
  @moduledoc """
  ETS-backed ring buffer for sensor readings.
  Enforces MAX_READINGS per sensor_id and evicts stale readings (>60s).
  """

  use GenServer
  require Logger

  alias SensorApp.Reading

  @max_readings 60
  @max_age_ms 60_000
  @sweep_interval_ms 5_000

  # --- Public API ---

  @spec start_link(keyword()) :: GenServer.on_start()
  def start_link(opts \\ []) do
    GenServer.start_link(__MODULE__, opts, name: __MODULE__)
  end

  @doc "Returns the maximum number of readings kept per sensor."
  @spec max_readings() :: pos_integer()
  def max_readings, do: @max_readings

  @doc "Push a reading into the ring buffer for its sensor_id."
  @spec push(Reading.t()) :: :ok
  def push(%Reading{} = reading) do
    GenServer.call(__MODULE__, {:push, reading})
  end

  @doc "List all readings for a sensor_id, newest first."
  @spec list(String.t()) :: [Reading.t()]
  def list(sensor_id) do
    GenServer.call(__MODULE__, {:list, sensor_id})
  end

  @doc "Clear all readings (useful for tests)."
  @spec clear() :: :ok
  def clear do
    GenServer.call(__MODULE__, :clear)
  end

  # --- Callbacks ---

  @impl true
  def init(_opts) do
    table = :ets.new(:sensor_store, [:set, :private])
    schedule_sweep()
    Logger.info("[SensorStore] Started with max_readings=#{@max_readings}, max_age=#{@max_age_ms}ms")
    {:ok, %{table: table}}
  end

  @impl true
  def handle_call({:push, %Reading{} = reading}, _from, %{table: table} = state) do
    sensor_id = reading.sensor_id
    current = get_readings(table, sensor_id)

    # Prepend new reading and trim to max
    updated =
      [reading | current]
      |> Enum.take(@max_readings)

    :ets.insert(table, {sensor_id, updated})
    {:reply, :ok, state}
  end

  @impl true
  def handle_call({:list, sensor_id}, _from, %{table: table} = state) do
    readings = get_readings(table, sensor_id)
    {:reply, readings, state}
  end

  @impl true
  def handle_call(:clear, _from, %{table: table} = state) do
    :ets.delete_all_objects(table)
    {:reply, :ok, state}
  end

  @impl true
  def handle_info(:sweep_stale, %{table: table} = state) do
    now = DateTime.utc_now()

    :ets.foldl(
      fn {sensor_id, readings}, _acc ->
        fresh =
          Enum.filter(readings, fn r ->
            diff = DateTime.diff(now, r.received_at, :millisecond)
            diff < @max_age_ms
          end)

        if length(fresh) != length(readings) do
          :ets.insert(table, {sensor_id, fresh})
        end

        :ok
      end,
      :ok,
      table
    )

    schedule_sweep()
    {:noreply, state}
  end

  # --- Private ---

  defp get_readings(table, sensor_id) do
    case :ets.lookup(table, sensor_id) do
      [{^sensor_id, readings}] -> readings
      [] -> []
    end
  end

  defp schedule_sweep do
    Process.send_after(self(), :sweep_stale, @sweep_interval_ms)
  end
end
