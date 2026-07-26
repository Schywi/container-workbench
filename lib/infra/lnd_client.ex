defmodule PolarLedger.Infra.LNDClient do
  @moduledoc """
  Stateful GenServer simulating LND (Lightning Network Daemon).

  Implements `PolarLedger.Contracts.PaymentGateway` so the Finance primitive
  treats Lightning identically to fiat (Stripe). The primitive calls
  `charge/4` without knowing whether it's fiat or crypto.

  Internally delegates to sub-modules under `PolarLedger.Infra.LND.*`:
  - `State` — initial state and state mutations
  - `Invoices` — BOLT11 invoice creation, decoding, listing
  - `Payments` — payment sending with balance checks and fee simulation
  - `Helpers` — cryptographic utilities
  """
  @behaviour PolarLedger.Contracts.PaymentGateway

  use GenServer
  require Logger

  alias PolarLedger.Infra.LND.{State, Invoices, Payments}

  # ===========================================================================
  # PaymentGateway behaviour callbacks
  # ===========================================================================

  @impl PolarLedger.Contracts.PaymentGateway
  def charge(amount_sat, _currency, payment_method, _opts) do
    memo = Map.get(payment_method, :description, "Lightning payment")

    case create_invoice(amount_sat, memo) do
      {:ok, %{"payment_request" => payment_request}} -> {:ok, payment_request}
      error -> error
    end
  end

  @impl PolarLedger.Contracts.PaymentGateway
  def refund(_transaction_id, _amount, _opts) do
    {:error, :not_supported}
  end

  @impl PolarLedger.Contracts.PaymentGateway
  def get_balance(_currency) do
    case GenServer.call(__MODULE__, {:channel_balance, :merchant, []}) do
      {:ok, %{"balance" => balance_str}} -> {:ok, String.to_integer(balance_str)}
      error -> error
    end
  end

  # ===========================================================================
  # Client API — thin wrappers around GenServer.call/3
  # ===========================================================================

  def start_link(opts) do
    GenServer.start_link(__MODULE__, opts, name: __MODULE__)
  end

  # Test helpers
  def reset, do: GenServer.call(__MODULE__, :reset)
  def set_merchant_balance(sat), do: GenServer.call(__MODULE__, {:set_merchant_balance, sat})
  def set_customer_balance(sat), do: GenServer.call(__MODULE__, {:set_customer_balance, sat})
  def get_state, do: GenServer.call(__MODULE__, :get_state)

  # LND API
  def ping(opts \\ []), do: GenServer.call(__MODULE__, {:ping, opts})
  def wallet_balance(opts \\ []), do: GenServer.call(__MODULE__, {:wallet_balance, opts})
  def channel_balance(who \\ :merchant, opts \\ []), do: GenServer.call(__MODULE__, {:channel_balance, who, opts})
  def list_channels(opts \\ []), do: GenServer.call(__MODULE__, {:list_channels, opts})
  def create_invoice(amount_sat, memo \\ "", who \\ :customer, opts \\ []), do: GenServer.call(__MODULE__, {:create_invoice, amount_sat, memo, who, opts})
  def send_payment(payment_request, who \\ :merchant, opts \\ []), do: GenServer.call(__MODULE__, {:send_payment, payment_request, who, opts})
  def decode_invoice(payment_request, opts \\ []), do: GenServer.call(__MODULE__, {:decode_invoice, payment_request, opts})
  def list_invoices(opts \\ []), do: GenServer.call(__MODULE__, {:list_invoices, opts})
  def list_payments(opts \\ []), do: GenServer.call(__MODULE__, {:list_payments, opts})
  def new_address(opts \\ []), do: GenServer.call(__MODULE__, {:new_address, opts})
  def list_peers(opts \\ []), do: GenServer.call(__MODULE__, {:list_peers, opts})
  def connect_peer(peer_pubkey, peer_host, opts \\ []), do: GenServer.call(__MODULE__, {:connect_peer, peer_pubkey, peer_host, opts})
  def open_channel(peer_pubkey, local_amt, push_amt \\ 0, opts \\ []), do: GenServer.call(__MODULE__, {:open_channel, peer_pubkey, local_amt, push_amt, opts})

  # ===========================================================================
  # GenServer callbacks
  # ===========================================================================

  @impl true
  def init(_opts), do: {:ok, State.init()}

  @impl true
  def handle_call(:reset, _from, _state) do
    Logger.info("[LND Mock] Resetting state")
    {:reply, :ok, State.reset()}
  end

  @impl true
  def handle_call({:set_merchant_balance, sat}, _from, state) do
    Logger.info("[LND Mock] Setting merchant balance to #{sat} sat")
    {:reply, :ok, State.set_merchant_balance(state, sat)}
  end

  @impl true
  def handle_call({:set_customer_balance, sat}, _from, state) do
    Logger.info("[LND Mock] Setting customer balance to #{sat} sat")
    {:reply, :ok, State.set_customer_balance(state, sat)}
  end

  @impl true
  def handle_call(:get_state, _from, state), do: {:reply, state, state}

  # --- Invoices (delegated) ---

  @impl true
  def handle_call({:create_invoice, amount_sat, memo, who, _opts}, _from, state) do
    {reply, new_state} = Invoices.create(state, amount_sat, memo, who)
    {:reply, {:ok, reply}, new_state}
  end

  @impl true
  def handle_call({:decode_invoice, payment_request, _opts}, _from, state) do
    {reply, new_state} = Invoices.decode(state, payment_request)
    {:reply, reply, new_state}
  end

  @impl true
  def handle_call({:list_invoices, _opts}, _from, state) do
    {reply, new_state} = Invoices.list(state)
    {:reply, reply, new_state}
  end

  # --- Payments (delegated) ---

  @impl true
  def handle_call({:send_payment, payment_request, who, _opts}, _from, state) do
    {reply, new_state} = Payments.send(state, payment_request, who)
    {:reply, reply, new_state}
  end

  @impl true
  def handle_call({:list_payments, _opts}, _from, state) do
    {reply, new_state} = Payments.list(state)
    {:reply, reply, new_state}
  end

  # --- Node & Channel info (inline — trivial) ---

  @impl true
  def handle_call({:ping, _opts}, _from, state) do
    response = %{
      "identity_pubkey" => state.node_info.identity_pubkey,
      "alias" => state.node_info.alias,
      "version" => state.node_info.version,
      "block_height" => state.node_info.block_height,
      "synced_to_chain" => state.node_info.synced_to_chain
    }
    Logger.info("[LND Mock] Ping successful")
    {:reply, {:ok, response}, state}
  end

  @impl true
  def handle_call({:wallet_balance, _opts}, _from, state) do
    response = %{
      "total_balance" => "1000000",
      "confirmed_balance" => "1000000",
      "unconfirmed_balance" => "0"
    }
    {:reply, {:ok, response}, state}
  end

  @impl true
  def handle_call({:channel_balance, who, _opts}, _from, state) do
    channel = state.channels["merchant_customer"]

    {balance, label} =
      case who do
        :merchant -> {channel.local_balance, "merchant (sender)"}
        :customer -> {channel.remote_balance, "customer (receiver)"}
        _ -> {0, "unknown"}
      end

    response = %{
      "balance" => to_string(balance),
      "pending_open_balance" => "0",
      "local_balance" => %{"sat" => to_string(balance)},
      "remote_balance" => %{"sat" => to_string(channel.local_balance + channel.remote_balance - balance)}
    }

    Logger.info("[LND Mock] Channel balance for #{label}: #{balance} sat")
    {:reply, {:ok, response}, state}
  end

  @impl true
  def handle_call({:list_channels, _opts}, _from, state) do
    channels_response =
      state.channels
      |> Map.values()
      |> Enum.map(fn ch ->
        %{
          "active" => ch.active,
          "remote_pubkey" => ch.remote_pubkey,
          "channel_point" => ch.channel_point,
          "chan_id" => ch.chan_id,
          "capacity" => to_string(ch.capacity),
          "local_balance" => to_string(ch.local_balance),
          "remote_balance" => to_string(ch.remote_balance),
          "commitment_type" => ch.commitment_type
        }
      end)

    {:reply, {:ok, %{"channels" => channels_response}}, state}
  end

  @impl true
  def handle_call({:new_address, _opts}, _from, state) do
    {:reply, {:ok, %{"address" => "bcrt1_new_wallet_address_#{:rand.uniform(100_000)}"}}, state}
  end

  @impl true
  def handle_call({:list_peers, _opts}, _from, state) do
    {:reply, {:ok, %{"peers" => [%{"pub_key" => "pubkey_customer", "address" => "127.0.0.1:9736", "inbound" => false, "ping_time" => "150"}]}}, state}
  end

  @impl true
  def handle_call({:connect_peer, peer_pubkey, peer_host, _opts}, _from, state) do
    Logger.info("[LND Mock] Connected to peer #{peer_pubkey}@#{peer_host}")
    {:reply, {:ok, %{}}, state}
  end

  @impl true
  def handle_call({:open_channel, peer_pubkey, local_amt, push_amt, _opts}, _from, state) do
    Logger.info("[LND Mock] Opened channel to #{peer_pubkey} with #{local_amt} sat (push: #{push_amt})")
    {:reply, {:ok, %{"funding_txid_bytes" => "funding_tx_id_#{:rand.uniform(1_000_000)}", "output_index" => 1, "pending_chan_id" => "pending_channel_id_#{:rand.uniform(1_000_000)}"}}, state}
  end
end
