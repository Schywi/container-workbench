# IoT Sensor Mesh — MVP Demo

A minimal Elixir/Phoenix WebSocket backend for ingesting, calibrating,
and broadcasting sensor telemetry from ESP32 edge nodes.

**This is a demo, not production.** In-memory ETS ring buffer. No database.
No Docker. No SSL. Plain floats. ~300 lines of logic.

## Architecture

```
ESP32 Edge Node                Phoenix Backend (in-memory)
  ├── DHT22                       SensorChannel (WebSocket)
  ├── Soil moisture (ADC)    →    Calibration (hardcoded)
  ├── HC-SR04 ultrasonic          SensorStore (ETS ring buffer)
  └── Relay                       PubSub broadcast
```

## Quick Start

```bash
make setup   # mix deps.get (one time)
make test    # 8 tests including wire protocol invariants
make run     # http://localhost:4000
make sim     # Simulate sensors — no hardware needed
```

## Simulate Without Hardware

```bash
mix simulate                 # One reading per sensor
mix simulate --stream 100    # Stream 100 readings at 2s interval
mix simulate --fault soil_01 # Inject a sensor fault (0xFFFF)
```

## Wire Protocol (Sacred Contract)

```
Firmware → Phoenix:
{"sensor_id":"soil_01","raw_value":1842,"firmware_vsn":"0.1.0","recorded_at":"2026-03-09T20:00:00Z"}

Phoenix → Client:
{"sensor_id":"soil_01","sensor_type":"moisture","value":44.94,"unit":"%","status":"ok"}
```

## Hard Invariants

1. **Raw ADC values never leave the backend.**
2. **Ring buffer max 60 readings per sensor.** Oldest evicted.
3. **Readings older than 60s are swept** every 5 seconds.
4. **0xFFFF sentinel = sensor_fault.**
5. **No database. No Docker. No SSL.**

## OTP Supervision Tree

```
SensorApp.Supervisor (one_for_one)
  ├── Phoenix.PubSub
  ├── SensorApp.SensorStore (GenServer, ETS-backed)
  └── SensorAppWeb.Endpoint (Phoenix, WebSocket)
```

## Modules 

| File | Lines | What it proves |
|------|-------|---------------|
| `calibration.ex` | 65 | Contract-driven sensor math |
| `sensor_channel.ex` | 38 | Phoenix WebSocket + PubSub |
| `sensor_store.ex` | 119 | ETS ring buffer + TTL sweep |
| `reading.ex` | 52 | raw_value isolation |
| `simulate.ex` | 130 | Pipeline proven without hardware |
| `wire_protocol_test.exs` | 99 | End-to-end invariant tests |

## Firmware

Three paths, same wire protocol:

| Path | Language | Target | Use |
|------|----------|--------|-----|
| `firmware/lib/` | Elixir (.beam) | ESP32 via AtomVM | Production |
| `firmware/arduino_proxy/` | C++ (.ino) | ESP32 via Arduino IDE | Wokwi sim |
| `firmware/lua_proxy/` | Lua (.lua) | ESP32 via NodeMCU | Alternative |

## License

MIT
