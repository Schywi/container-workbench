defmodule FarmFirmware.Network do
  @moduledoc """
  WiFi and WebSocket client for ESP32 AtomVM.

  Connects to WiFi using the AtomVM `network` module, then opens
  a TCP socket to the Phoenix backend and sends Phoenix Channel
  protocol messages (join, then readings) over WebSocket frames.

  On real AtomVM/ESP32, this uses the `network` and `socket` modules.
  The WebSocket framing (RFC 6455) is implemented manually since
  AtomVM has no WebSocket client library.
  """

  @wifi_ssid "FarmNet"
  @wifi_password ""
  @phx_host "192.168.1.100"
  @phx_port 4000
  @phx_path "/socket/websocket?vsn=2.0.0"

  # ── Public API ───────────────────────────────────────────

  @doc "Connect to WiFi and open WebSocket to Phoenix backend."
  @spec connect() :: :ok | {:error, atom()}
  def connect do
    with :ok <- connect_wifi(),
         :ok <- connect_ws() do
      :io.format("[network] Connected to Phoenix at ~s:~w~n", [@phx_host, @phx_port])
      join_lobby()
    end
  end

  @doc "Send a JSON payload as a Phoenix channel `reading` event."
  @spec send(String.t()) :: :ok | {:error, atom()}
  def send(json_payload) do
    # Phoenix Channel protocol frame:
    # [join_ref, ref, topic, event, payload]
    ref = :erlang.unique_integer([:positive]) |> Integer.to_string()
    msg = "[null,\"#{ref}\",\"sensor:lobby\",\"reading\",#{json_payload}]"

    send_ws_frame(msg)
  end

  # ── Private: WiFi ────────────────────────────────────────

  defp connect_wifi do
    :io.format("[network] Connecting to WiFi SSID: ~s...~n", [@wifi_ssid])

    case :network.start(@wifi_ssid, @wifi_password) do
      :ok ->
        ip = get_ip()
        :io.format("[network] WiFi connected: ~s~n", [ip])
        :ok

      {:error, reason} ->
        :io.format("[network] WiFi failed: ~p~n", [reason])
        {:error, :wifi_failed}
    end
  end

  defp get_ip do
    try do
      :network.get_ip() |> Tuple.to_list() |> Enum.join(".")
    rescue
      _ -> "unknown"
    end
  end

  # ── Private: WebSocket ───────────────────────────────────

  defp connect_ws do
    # Open TCP socket to Phoenix
    case open_tcp(@phx_host, @phx_port) do
      {:ok, _socket} ->
        # Send HTTP Upgrade request for WebSocket
        upgrade_req = ws_upgrade_request()
        :ok = tcp_send(upgrade_req)
        # Read upgrade response (simplified — real impl validates)
        _response = tcp_recv()
        :ok

      {:error, reason} ->
        {:error, reason}
    end
  end

  defp join_lobby do
    # Phoenix Channel join: [join_ref, ref, topic, event, payload]
    join_msg = "[\"1\",\"1\",\"sensor:lobby\",\"phx_join\",{}]"

    case send_ws_frame(join_msg) do
      :ok ->
        :io.format("[network] Joined sensor:lobby channel~n")
        :ok

      {:error, reason} ->
        {:error, reason}
    end
  end

  # ── Private: WebSocket Framing (RFC 6455) ────────────────

  defp send_ws_frame(payload) do
    # Text frame (opcode 0x1), FIN bit set, no mask on server→client
    # But as a client we MUST mask frames
    frame =
      ws_text_frame(payload)
      |> ws_mask_frame()

    tcp_send(frame)
  end

  # Build a WebSocket text frame (unmasked)
  defp ws_text_frame(payload) do
    len = byte_size(payload)

    header =
      cond do
        len <= 125 ->
          <<0x81, len>>

        len <= 65535 ->
          <<0x81, 126, len::16>>

        true ->
          <<0x81, 127, len::64>>
      end

    header <> payload
  end

  # Apply client→server masking (RFC 6455 §5.3)
  defp ws_mask_frame(frame) do
    <<fin_op::8, rest::binary>> = frame
    masking_key = :crypto.strong_rand_bytes(4)
    masked_payload = mask(rest, masking_key, 0)

    masked_len = byte_size(rest)
    mask_bit = 1

    masked_header =
      cond do
        masked_len <= 125 ->
          <<fin_op, (masked_len ||| (mask_bit <<< 7))>>

        masked_len <= 65535 ->
          <<fin_op, (126 ||| (mask_bit <<< 7)), masked_len::16>>

        true ->
          <<fin_op, (127 ||| (mask_bit <<< 7)), masked_len::64>>
      end

    masked_header <> masking_key <> masked_payload
  end

  defp mask(<<byte, rest::binary>>, key, i) do
    <<xor(byte, :binary.at(key, rem(i, 4)))>> <> mask(rest, key, i + 1)
  end

  defp mask(<<>>, _key, _i), do: <<>>

  defp xor(a, b), do: :erlang.bxor(a, b)

  # WebSocket HTTP upgrade request
  defp ws_upgrade_request do
    key = Base.encode64(:crypto.strong_rand_bytes(16))
    # String.replace to handle padding '=' → no, Base.encode64 already handles

    "GET #{@phx_path} HTTP/1.1\r\n" <>
      "Host: #{@phx_host}:#{@phx_port}\r\n" <>
      "Upgrade: websocket\r\n" <>
      "Connection: Upgrade\r\n" <>
      "Sec-WebSocket-Key: #{key}\r\n" <>
      "Sec-WebSocket-Version: 13\r\n" <>
      "\r\n"
  end

  # ── Private: TCP (AtomVM socket module) ──────────────────

  defp open_tcp(host, port) do
    try do
      case :socket.open(:inet, :stream, :tcp) do
        {:ok, sock} ->
          case :socket.connect(sock, host, port) do
            :ok -> {:ok, sock}
            {:error, reason} -> {:error, reason}
          end

        {:error, reason} ->
          {:error, reason}
      end
    rescue
      _ -> {:error, :socket_unavailable}
    end
  end

  defp tcp_send(data) do
    try do
      :socket.send(data)
    rescue
      _ -> {:error, :send_failed}
    end
  end

  defp tcp_recv do
    try do
      :socket.recv(4096, 5_000)
    rescue
      _ -> {:error, :recv_failed}
    end
  end
end
