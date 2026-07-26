/*
 * Farm IoT Sales Demo — ESP32 Firmware Proxy
 *
 * This is an Arduino C++ proxy for what runs as pure Elixir/AtomVM
 * on bare-metal ESP32 in production. The wire protocol is identical.
 *
 * Sensors:
 *   - Potentiometer on GPIO34 → soil moisture (soil_01)
 *   - DHT22 on GPIO4 → temperature (temp_01) + humidity (hum_01)
 *   - HC-SR04 on GPIO5/18 → tank level (tank_01)
 *   - Relay on GPIO26 → solenoid valve
 *   - LED on GPIO2 → heartbeat
 */

#include "sensor.h"
#include "protocol.h"
#include "network.h"

#define SEND_INTERVAL_MS 2000
#define LED_BLINK_MS     500

static unsigned long last_send = 0;
static unsigned long last_blink = 0;
static bool led_state = false;

void setup() {
  Serial.begin(115200);
  delay(1000);
  Serial.println("=== Farm IoT Sensor Node (AtomVM Proxy) ===");
  Serial.println("Firmware: " FIRMWARE_VSN);

  sensors_init();
  network_init();

  Serial.println("[main] Setup complete, entering loop");
}

void loop() {
  network_loop();

  unsigned long now = millis();

  // Heartbeat LED blink
  if (now - last_blink >= LED_BLINK_MS) {
    last_blink = now;
    led_state = !led_state;
    digitalWrite(LED_PIN, led_state ? HIGH : LOW);
  }

  // Send sensor readings at interval
  if (now - last_send >= SEND_INTERVAL_MS && network_connected()) {
    last_send = now;

    // Read all sensors
    SensorReading soil = read_soil_moisture();
    SensorReading temp = read_temperature();
    SensorReading hum  = read_humidity();
    SensorReading tank = read_tank_level();

    // Serialize and send
    network_send(serialize_reading(soil));
    network_send(serialize_reading(temp));
    network_send(serialize_reading(hum));
    network_send(serialize_reading(tank));

    Serial.printf("[main] Sent 4 readings (soil=%d, temp=%d, hum=%d, tank=%d)\n",
                  soil.raw_value, temp.raw_value, hum.raw_value, tank.raw_value);
  }
}
