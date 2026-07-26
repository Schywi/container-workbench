#ifndef SENSOR_H
#define SENSOR_H

#include <Arduino.h>

// Sensor pin assignments
#define SOIL_MOISTURE_PIN 34   // Potentiometer (ADC)
#define DHT_PIN           4    // DHT22 data pin
#define RELAY_PIN         26   // Solenoid relay
#define TRIG_PIN          5    // Ultrasonic trigger
#define ECHO_PIN          18   // Ultrasonic echo
#define LED_PIN           2    // Built-in LED

// Sensor fault sentinel
#define SENSOR_FAULT_VALUE 0xFFFF

struct SensorReading {
  const char* sensor_id;
  uint16_t raw_value;
};

void sensors_init();
SensorReading read_soil_moisture();
SensorReading read_temperature();
SensorReading read_humidity();
SensorReading read_tank_level();

#endif
