# AtomVM ESP32 Firmware

Production firmware for the farm sensor mesh edge nodes. Runs on bare-metal
ESP32 via [AtomVM](https://github.com/atomvm/AtomVM) — no Linux, no Arduino runtime.

## Architecture

```
FarmFirmware (main.ex)
├── Sensor (sensor.ex)
│   ├── Soil moisture (ADC GPIO34)
│   ├── DHT22 temperature (GPIO4)
│   ├── DHT22 humidity (GPIO4)
│   └── HC-SR04 tank level (GPIO5/18)
├── Protocol (protocol.ex)
│   └── JSON wire protocol serializer
└── Network (network.ex)
    ├── WiFi connection
    ├── WebSocket client (RFC 6455)
    └── Phoenix Channel protocol
```

## Build & Flash

```bash
# Install AtomVM toolchain
mix deps.get

# Cross-compile for ESP32
mix atomvm.esp32.compile

# Flash to device
mix atomvm.esp32.burn --port /dev/ttyUSB0
```

## Arduino Proxy

The `arduino_proxy/` directory contains an Arduino C++ proxy that implements
the identical wire protocol for Wokwi simulation. Use it when you don't have
physical hardware:

```bash
# Open in Wokwi VS Code extension or wokwi.com
code arduino_proxy/
```

## Wire Protocol

Identical to the backend contract. See root README for schema.
