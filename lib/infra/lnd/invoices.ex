defmodule PolarLedger.Infra.LND.Invoices do
  @moduledoc false
  alias PolarLedger.Infra.LND.Helpers

  require Logger

  @doc """
  Creates a new BOLT11 invoice in the open state.
  Returns {reply_map, new_state}.
  """
  def create(state, amount_sat, memo, who) do
    invoice_id = "inv_#{state.invoice_counter}"
    r_hash = Helpers.generate_random_hash()
    payment_request = Helpers.generate_payment_request(amount_sat, memo)

    invoice = %{
      "id" => invoice_id,
      "r_hash" => r_hash,
      "payment_request" => payment_request,
      "add_index" => to_string(state.invoice_counter),
      "value_sat" => to_string(amount_sat),
      "memo" => memo,
      "settled" => false,
      "creation_date" => DateTime.utc_now() |> DateTime.to_unix(),
      "expiry" => 3600,
      "creator" => Atom.to_string(who),
      "state" => "open"
    }

    new_state = %{
      state
      | invoices: Map.put(state.invoices, invoice_id, invoice),
        invoice_counter: state.invoice_counter + 1
    }

    Logger.info("[LND Mock] Created invoice #{invoice_id} for #{amount_sat} sat (creator: #{who})")

    response = %{
      "r_hash" => r_hash,
      "payment_request" => payment_request,
      "add_index" => to_string(state.invoice_counter)
    }

    {response, new_state}
  end

  @doc "Decodes a payment request string into invoice details."
  def decode(state, payment_request) do
    matching =
      state.invoices
      |> Map.values()
      |> Enum.find(&(&1["payment_request"] == payment_request))

    if matching do
      response = %{
        "destination" => "pubkey_customer",
        "payment_hash" => matching["r_hash"],
        "num_satoshis" => matching["value_sat"],
        "timestamp" => to_string(matching["creation_date"]),
        "expiry" => to_string(matching["expiry"]),
        "description" => matching["memo"]
      }

      Logger.info("[LND Mock] Invoice decoded")
      {{:ok, response}, state}
    else
      {{:error, "invoice_not_found"}, state}
    end
  end

  @doc "Lists all invoices."
  def list(state) do
    invoices_list =
      state.invoices
      |> Map.values()
      |> Enum.map(fn inv ->
        %{
          "memo" => inv["memo"],
          "r_hash" => inv["r_hash"],
          "value" => inv["value_sat"],
          "settled" => inv["settled"],
          "creation_date" => to_string(inv["creation_date"]),
          "payment_request" => inv["payment_request"]
        }
      end)

    response = %{
      "invoices" => invoices_list,
      "first_index_offset" => "0",
      "last_index_offset" => to_string(length(invoices_list))
    }

    Logger.info("[LND Mock] Listed #{length(invoices_list)} invoices")
    {{:ok, response}, state}
  end

  @doc "Finds an invoice by payment_request string. Returns nil if not found."
  def find_by_payment_request(state, payment_request) do
    state.invoices
    |> Map.values()
    |> Enum.find(&(&1["payment_request"] == payment_request))
  end
end
