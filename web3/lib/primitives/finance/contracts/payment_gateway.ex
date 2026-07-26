defmodule PolarLedger.Contracts.PaymentGateway do
  @moduledoc """
  Abstracts payment acceptance. Supports both Fiat (Stripe) and Crypto (LND).
  """

  # "USD", "EUR", "BTC"
  @type currency :: String.t()
  # In cents or satoshis
  @type amount :: non_neg_integer()
  # %{token: "tok_..."} or %{payment_request: "lnbc..."}
  @type payment_method :: map()

  @doc """
  Authorizes and captures a payment immediately.
  """
  @callback charge(amount(), currency(), payment_method(), opts :: keyword()) ::
              {:ok, transaction_id :: String.t()} | {:error, reason :: any()}

  @doc """
  Refunds a previously successful charge.
  """
  @callback refund(transaction_id :: String.t(), amount(), opts :: keyword()) ::
              {:ok, refund_id :: String.t()} | {:error, reason :: any()}

  @doc """
  Fetches the current balance for the given currency from the external gateway.
  Used by the Synchronizer for drift detection.
  Returns `{:ok, balance_in_smallest_unit}` or `{:error, reason}`.
  """
  @callback get_balance(currency :: String.t()) ::
              {:ok, non_neg_integer()} | {:error, reason :: any()}
end
