#include "network.h"
#include <WiFi.h>
#include <WebSocketsClient.h>

// Wokwi WiFi credentials (simulator gateway)
static const char* WIFI_SSID     = "Wokwi-GUEST";
static const char* WIFI_PASSWORD = "";

// Phoenix backend WebSocket
static const char* WS_HOST = "localhost";
static const int   WS_PORT = 4000;
static const char* WS_PATH = "/socket/websocket?vsn=2.0.0";

static WebSocketsClient ws;
static bool ws_connected = false;

// Phoenix channel join message (sensor:lobby)
static const char* JOIN_MSG = "[\"1\",\"1\",\"sensor:lobby\",\"phx_join\",{}]";

static void ws_event(WStype_t type, uint8_t* payload, size_t length) {
  switch (type) {
    case WStype_DISCONNECTED:
      Serial.println("[network] WS disconnected");
      ws_connected = false;
      break;

    case WStype_CONNECTED:
      Serial.println("[network] WS connected");
      ws_connected = true;
      // Join the sensor:lobby channel
      ws.sendTXT(JOIN_MSG);
      Serial.println("[network] Sent channel join");
      break;

    case WStype_TEXT:
      Serial.printf("[network] Received: %s\n", payload);
      break;

    case WStype_ERROR:
      Serial.println("[network] WS error");
      ws_connected = false;
      break;

    default:
      break;
  }
}

void network_init() {
  Serial.println("[network] Connecting to WiFi...");
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

  int attempts = 0;
  while (WiFi.status() != WL_CONNECTED && attempts < 20) {
    delay(500);
    Serial.print(".");
    attempts++;
  }

  if (WiFi.status() == WL_CONNECTED) {
    Serial.println("\n[network] WiFi connected: " + WiFi.localIP().toString());
  } else {
    Serial.println("\n[network] WiFi connection failed!");
    return;
  }

  ws.begin(WS_HOST, WS_PORT, WS_PATH);
  ws.onEvent(ws_event);
  ws.setReconnectInterval(3000);
  Serial.println("[network] WebSocket client initialized");
}

bool network_connected() {
  return ws_connected;
}

void network_loop() {
  ws.loop();
}

void network_send(const String& json) {
  if (!ws_connected) {
    Serial.println("[network] Not connected, dropping message");
    return;
  }

  // Phoenix channel message format: [join_ref, ref, topic, event, payload]
  static unsigned long msg_ref = 100;
  msg_ref++;

  String msg = "[null,\"" + String(msg_ref) + "\",\"sensor:lobby\",\"reading\"," + json + "]";
  ws.sendTXT(msg);
  Serial.println("[network] Sent: " + msg);
}
