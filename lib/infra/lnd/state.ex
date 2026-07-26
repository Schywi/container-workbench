defmodule PolarLedger.Infra.LND.State do
  @moduledoc false

  @doc "Returns the initial GenServer state with one pre-configured merchant↔customer channel."
  def init do
    %{
      channels: %{
        "merchant_customer" => %{
          active: true,
          remote_pubkey: "pubkey_customer",
          channel_point: "channel_point:1",
          chan_id: "698189883703297",
          capacity: 10_000_000,
          local_balance: 500_000,
          remote_balance: 9_500_000,
          fee_per_kw: 2500,
          commitment_type: "ANCHORS",
          created_at: DateTime.utc_now()
        }
      },
      invoices: %{},
      invoice_counter: 0,
      payments: %{},
      payment_counter: 0,
      payment_keys: %{},
      transaction_log: [],
      node_info: %{
        identity_pubkey: "02b35d5d9ea1a5bbfda163459077aec75dfe52b9f219c85245cd44c7f3b0de2da4",
        alias: "mock_lnd_node",
        version: "0.19.1-beta",
        block_height: 792,
        synced_to_chain: true
      }
    }
  end

  @doc "Resets the state to initial values (for testing)."
  def reset, do: init()

  @doc "Updates the merchant-side channel balance, adjusting remote_balance to preserve capacity."
  def set_merchant_balance(state, sat) do
    update_channel_balance(state, :local, sat)
  end

  @doc "Updates the customer-side channel balance, adjusting local_balance to preserve capacity."
  def set_customer_balance(state, sat) do
    update_channel_balance(state, :remote, sat)
  end

  defp update_channel_balance(state, side, sat) do
    updated =
      Map.update(state.channels, "merchant_customer", %{}, fn channel ->
        capacity = channel.local_balance + channel.remote_balance

        case side do
          :local ->
            %{channel | local_balance: sat, remote_balance: capacity - sat}

          :remote ->
            %{channel | remote_balance: sat, local_balance: capacity - sat}
        end
      end)

    %{state | channels: updated}
  end
end
