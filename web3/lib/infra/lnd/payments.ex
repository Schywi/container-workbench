defmodule PolarLedger.Infra.LND.Payments do
  @moduledoc false
  alias PolarLedger.Infra.LND.{Helpers, Invoices}

  require Logger

  @routing_fee_bps 0.005

  @doc """
  Sends a Lightning payment. Routes to the correct handler based on the payer (:merchant or :customer).
  Returns {reply_map, new_state}.
  """
  def send(state, payment_request, who) do
    Logger.info("[LND Mock] Payment request received: #{String.slice(payment_request, 0, 50)}...")

    case Invoices.find_by_payment_request(state, payment_request) do
      nil ->
        Logger.error("[LND Mock] Invoice not found for payment request")
        {{:ok, invoice_not_found_response()}, state}

      invoice ->
        amount_sat = String.to_integer(invoice["value_sat"])
        channel = state.channels["merchant_customer"]

        case who do
          :merchant -> send_from_merchant(state, invoice, channel, amount_sat)
          :customer -> send_from_customer(state, invoice, channel, amount_sat)
          _ -> {{:ok, error_response("unknown_actor")}, state}
        end
    end
  end

  @doc "Lists all completed payments."
  def list(state) do
    payments_list =
      state.payments
      |> Map.values()
      |> Enum.map(fn payment ->
        %{
          "payment_hash" => payment["payment_hash"],
          "value_sat" => payment["value_sat"],
          "creation_date" => to_string(payment["creation_date"]),
          "status" => payment["status"],
          "payment_preimage" => payment["payment_preimage"]
        }
      end)

    response = %{
      "payments" => payments_list,
      "first_index_offset" => "0",
      "last_index_offset" => to_string(length(payments_list))
    }

    Logger.info("[LND Mock] Listed #{length(payments_list)} payments")
    {{:ok, response}, state}
  end

  # --- Private ---

  defp send_from_merchant(state, invoice, channel, amount_sat) do
    case check_sufficient_balance(channel.local_balance, amount_sat) do
      {:ok, total_cost} ->
        execute_payment(state, invoice, channel, amount_sat, total_cost, :local, :merchant, :customer)

      {:error, reason} ->
        Logger.warning("[LND Mock] Merchant insufficient balance: #{reason}")
        {{:ok, error_response("insufficient_balance")}, state}
    end
  end

  defp send_from_customer(state, invoice, channel, amount_sat) do
    case check_sufficient_balance(channel.remote_balance, amount_sat) do
      {:ok, total_cost} ->
        execute_payment(state, invoice, channel, amount_sat, total_cost, :remote, :customer, :merchant)

      {:error, reason} ->
        Logger.warning("[LND Mock] Customer insufficient balance: #{reason}")
        {{:ok, error_response("insufficient_balance")}, state}
    end
  end

  defp check_sufficient_balance(available, amount_sat) do
    routing_fee = max(1, round(amount_sat * @routing_fee_bps))
    total_cost = amount_sat + routing_fee

    if available >= total_cost do
      {:ok, total_cost}
    else
      {:error, "need #{total_cost}, have #{available}"}
    end
  end

  defp execute_payment(state, invoice, channel, amount_sat, total_cost, balance_side, from, to) do
    routing_fee = total_cost - amount_sat

    # Update channel balances
    {new_local, new_remote} =
      case balance_side do
        :local ->
          {channel.local_balance - total_cost, channel.remote_balance + amount_sat}

        :remote ->
          {channel.local_balance + amount_sat, channel.remote_balance - total_cost}
      end

    updated_channel = %{channel | local_balance: new_local, remote_balance: new_remote}

    # Settle the invoice
    settled_invoice = %{invoice | "settled" => true, "state" => "settled"}

    # Create payment record
    payment_id = "payment_#{state.payment_counter}"

    payment = %{
      "payment_hash" => invoice["r_hash"],
      "payment_preimage" => Helpers.generate_random_preimage(),
      "value_sat" => to_string(amount_sat),
      "status" => "SUCCEEDED",
      "creation_date" => DateTime.utc_now() |> DateTime.to_unix(),
      "fee_sat" => routing_fee,
      "payment_id" => payment_id
    }

    # Log transaction
    transaction = %{
      type: :payment,
      from: from,
      to: to,
      amount_sat: amount_sat,
      fee_sat: routing_fee,
      timestamp: DateTime.utc_now(),
      invoice_id: invoice["id"]
    }

    new_state = %{
      state
      | channels: Map.put(state.channels, "merchant_customer", updated_channel),
        invoices: Map.put(state.invoices, invoice["id"], settled_invoice),
        payments: Map.put(state.payments, payment_id, payment),
        payment_counter: state.payment_counter + 1,
        transaction_log: [transaction | state.transaction_log]
    }

    response = %{
      "payment_error" => "",
      "payment_preimage" => payment["payment_preimage"],
      "payment_hash" => invoice["r_hash"]
    }

    Logger.info("[LND Mock] Payment succeeded (#{from}→#{to}): #{amount_sat} sat + #{routing_fee} sat fee")

    {{:ok, response}, new_state}
  end

  defp error_response(error) do
    %{
      "payment_error" => error,
      "payment_preimage" => "",
      "payment_hash" => ""
    }
  end

  defp invoice_not_found_response do
    error_response("invoice_not_found")
  end
end
