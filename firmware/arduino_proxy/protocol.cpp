#include "protocol.h"
#include <Arduino.h>

// ISO8601 UTC timestamp
static String iso8601_now() {
  // Wokwi millis-based approximation (no NTP in simulator)
  // The backend uses received_at for TTL, so this is acceptable
  unsigned long ms = millis();
  unsigned long secs = ms / 1000;
  unsigned long mins = secs / 60;
  unsigned long hrs = mins / 60;

  char buf[32];
  snprintf(buf, sizeof(buf), "2026-03-09T%02lu:%02lu:%02luZ",
           hrs % 24, mins % 60, secs % 60);
  return String(buf);
}

String serialize_reading(const SensorReading& reading) {
  String json = "{";
  json += "\"sensor_id\":\"" + String(reading.sensor_id) + "\",";
  json += "\"raw_value\":" + String(reading.raw_value) + ",";
  json += "\"firmware_vsn\":\"" + String(FIRMWARE_VSN) + "\",";
  json += "\"recorded_at\":\"" + iso8601_now() + "\"";
  json += "}";
  return json;
}

String serialize_fault(const char* sensor_id) {
  SensorReading fault;
  fault.sensor_id = sensor_id;
  fault.raw_value = SENSOR_FAULT_VALUE;
  return serialize_reading(fault);
}
