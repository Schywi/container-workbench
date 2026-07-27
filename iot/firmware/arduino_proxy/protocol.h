#ifndef PROTOCOL_H
#define PROTOCOL_H

#include "sensor.h"

#define FIRMWARE_VSN "proxy-0.1.0"

// Serialize a SensorReading to wire protocol JSON
// Returns a heap-allocated String — caller must manage lifetime
String serialize_reading(const SensorReading& reading);

// Build a fault injection message for a given sensor_id
String serialize_fault(const char* sensor_id);

#endif
