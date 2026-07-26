defmodule PolarLedger.Contracts.LedgerAdapter do
  @moduledoc """
  Abstracts the double-entry ledger backend. Swap between PostgreSQL (Ecto)
  and TigerBeetle (high-performance financial ledger) via config.

  Both implementations satisfy the same contract — the Finance.Service calls
  `internal_transfer/5` without knowing which backend is underneath.
  """

  @type amount :: pos_integer()
  @type currency :: String.t()
  @type metadata :: map()

  @doc """
  Moves value between two internal accounts atomically.
  Returns the created ledger entry/entries or an error.
  """
  @callback internal_transfer(
              from_id :: any(),
              to_id :: any(),
              amount(),
              currency(),
              metadata()
            ) :: {:ok, entry_or_entries :: any()} | {:error, reason :: any()}

  @doc """
  Returns the balance of a single account (in smallest currency unit).
  """
  @callback get_balance(account_id :: any()) :: {:ok, integer()} | {:error, reason :: any()}

  @doc """
  Lists accounts, optionally filtered by name prefix.
  """
  @callback list_accounts(opts :: keyword()) :: {:ok, [map()]} | {:error, reason :: any()}
end
