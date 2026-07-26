#include "sensor.h"
#include <DHT.h>

#define DHT_TYPE DHT22

static DHT dht(DHT_PIN, DHT_TYPE);

void sensors_init() {
  pinMode(SOIL_MOISTURE_PIN, INPUT);
  pinMode(RELAY_PIN, OUTPUT);
  pinMode(TRIG_PIN, OUTPUT);
  pinMode(ECHO_PIN, INPUT);
  pinMode(LED_PIN, OUTPUT);
  digitalWrite(RELAY_PIN, LOW);

  dht.begin();
  Serial.println("[sensor] Sensors initialized");
}

SensorReading read_soil_moisture() {
  SensorReading r;
  r.sensor_id = "soil_01";
  int val = analogRead(SOIL_MOISTURE_PIN);
  if (val < 0 || val > 4095) {
    r.raw_value = SENSOR_FAULT_VALUE;
  } else {
    r.raw_value = (uint16_t)val;
  }
  return r;
}

SensorReading read_temperature() {
  SensorReading r;
  r.sensor_id = "temp_01";
  float t = dht.readTemperature();
  if (isnan(t)) {
    r.raw_value = SENSOR_FAULT_VALUE;
  } else {
    // Map float back to raw ADC-like value for wire protocol
    // CalibrationServer will re-calibrate: slope=0.0122, offset=-20
    // So raw = (temp + 20) / 0.0122
    r.raw_value = (uint16_t)((t + 20.0) / 0.0122);
  }
  return r;
}

SensorReading read_humidity() {
  SensorReading r;
  r.sensor_id = "hum_01";
  float h = dht.readHumidity();
  if (isnan(h)) {
    r.raw_value = SENSOR_FAULT_VALUE;
  } else {
    // CalibrationServer: slope=0.0244, offset=0 → raw = h / 0.0244
    r.raw_value = (uint16_t)(h / 0.0244);
  }
  return r;
}

SensorReading read_tank_level() {
  SensorReading r;
  r.sensor_id = "tank_01";

  // HC-SR04 ultrasonic: measure distance to water surface
  digitalWrite(TRIG_PIN, LOW);
  delayMicroseconds(2);
  digitalWrite(TRIG_PIN, HIGH);
  delayMicroseconds(10);
  digitalWrite(TRIG_PIN, LOW);

  long duration = pulseIn(ECHO_PIN, HIGH, 30000);
  if (duration == 0) {
    r.raw_value = SENSOR_FAULT_VALUE;
  } else {
    // Convert to cm, then to raw ADC-like value
    // CalibrationServer: slope=0.122, offset=0 → raw = liters / 0.122
    float distance_cm = (duration * 0.034) / 2.0;
    // Assume tank height 100cm, full=500L. Level = (100-distance)/100 * 500
    float liters = ((100.0 - distance_cm) / 100.0) * 500.0;
    if (liters < 0) liters = 0;
    r.raw_value = (uint16_t)(liters / 0.122);
  }
  return r;
}
