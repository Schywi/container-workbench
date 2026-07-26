defmodule PolarLedger.Finance.Contract do
  @moduledoc """
  The Behaviour (Interface) for the PolarLedger.Finance primitive.

  Defines the contract for money movement. The key insight: `charge/4` works
  identically whether the underlying gateway is Stripe (fiat) or LND (Lightning
  Network) — the caller never knows which is underneath.
  """

  @type amount :: pos_integer()
  @type currency :: String.t()
  @type reason :: atom()
  @type metadata :: map()

  @type source_ref :: String.t() | map()

  @doc """
  Incoming money. Captures via a PaymentGateway and records a double-entry
  ledger transfer from clearing to revenue.

  Works with both Stripe (credit card token) and LND (BOLT11 payment_request).
  """
  @callback charge(amount(), currency(), source_ref(), metadata()) ::
              {:ok, transaction_id :: String.t()} | {:error, reason()}

  @doc """
  Pure internal movement between two ledger accounts.
  """
  @callback internal_transfer(from_id :: String.t(), to_id :: String.t(), amount(), metadata()) ::
              {:ok, transaction_id :: String.t()} | {:error, reason()}

  @doc """
  Health check. Returns Assets / Liabilities ratio for a legal entity.
  """
  @callback get_solvency_ratio(legal_entity_id :: String.t()) ::
              {:ok, ratio :: float() | :infinity} | {:error, reason()}

  @doc """
  Gets the current balance of a single ledger account (in smallest currency unit).
  """
  @callback get_balance(account_id :: String.t()) ::
              {:ok, integer()} | {:error, :account_not_found}
end
