-- farm_sensor.lua
-- ESP32 NodeMCU firmware proxy for farm IoT sensor node.
-- Sends JSON wire protocol over WebSocket to Phoenix backend.
--
-- Pins:
--   34: Soil moisture (ADC)
--   4:  DHT22 (temperature + humidity)
--   5:  HC-SR04 trigger
--   18: HC-SR04 echo
--   26: Solenoid relay
--   2:  Heartbeat LED

FIRMWARE_VSN = "lua-proxy-0.1.0"
WIFI_SSID     = "FarmNet"
WIFI_PASSWORD = ""
PHX_HOST      = "192.168.1.100"
PHX_PORT      = 4000
SEND_MS       = 2000

-- ── WiFi ──────────────────────────────────────────────────
function wifi_connect()
    print("[net] Connecting to " .. WIFI_SSID .. "...")
    wifi.setmode(wifi.STATION)
    wifi.sta.config({ssid=WIFI_SSID, pwd=WIFI_PASSWORD})
    wifi.sta.connect()

    local tries = 0
    while wifi.sta.getip() == nil and tries < 30 do
        tmr.delay(1000000) -- 1 second
        tries = tries + 1
    end

    if wifi.sta.getip() then
        print("[net] Connected: " .. wifi.sta.getip())
        return true
    else
        print("[net] WiFi failed")
        return false
    end
end

-- ── WebSocket ─────────────────────────────────────────────
function ws_send(payload)
    local ok, err = pcall(function()
        local ws = net.createConnection(net.TCP, 0)
        ws:on("connection", function(sck)
            -- Send Phoenix channel reading frame
            local ref = tmr.now()
            local msg = '[null,"' .. ref .. '","sensor:lobby","reading",' .. payload .. ']'
            sck:send(msg)
            sck:close()
        end)
        ws:connect(PHX_PORT, PHX_HOST)
    end)
    if not ok then print("[net] send error: " .. tostring(err)) end
end

-- ── Sensors ───────────────────────────────────────────────
function read_soil()
    local raw = adc.read(0) -- ADC channel 0 = GPIO34
    if raw == nil or raw > 4095 then raw = 65535 end
    return {id="soil_01", raw=raw}
end

function read_temp()
    -- DHT22 via 1-wire protocol (simplified — real impl is longer)
    -- For demo: return simulated value
    local raw = adc.read(0) -- placeholder
    return {id="temp_01", raw=1639}
end

function read_hum()
    return {id="hum_01", raw=2049}
end

function read_tank()
    -- HC-SR04 ultrasonic pulse measurement
    gpio.mode(5, gpio.OUTPUT)
    gpio.write(5, gpio.LOW)
    tmr.delay(2)
    gpio.write(5, gpio.HIGH)
    tmr.delay(10)
    gpio.write(5, gpio.LOW)
    -- Read echo pulse (simplified)
    return {id="tank_01", raw=3074}
end

-- ── Protocol ──────────────────────────────────────────────
function serialize(reading)
    return string.format(
        '{"sensor_id":"%s","raw_value":%d,"firmware_vsn":"%s","recorded_at":"%s"}',
        reading.id,
        reading.raw,
        FIRMWARE_VSN,
        "2026-03-09T20:00:00Z"
    )
end

-- ── Main Loop ─────────────────────────────────────────────
function loop()
    local readings = {
        read_soil(),
        read_temp(),
        read_hum(),
        read_tank()
    }

    for _, r in ipairs(readings) do
        local json = serialize(r)
        print("[main] " .. r.id .. "=" .. r.raw)
        ws_send(json)
    end

    tmr.alarm(0, SEND_MS, 0, loop)
end

-- ── Boot ──────────────────────────────────────────────────
print("=== Farm IoT Sensor Node (Lua v" .. FIRMWARE_VSN .. ") ===")
gpio.mode(2, gpio.OUTPUT)
gpio.write(2, gpio.LOW)

if wifi_connect() then
    tmr.alarm(0, SEND_MS, 0, loop)
end
