#ifndef NETWORK_H
#define NETWORK_H

#include <Arduino.h>

void network_init();
bool network_connected();
void network_loop();
void network_send(const String& json);

#endif
