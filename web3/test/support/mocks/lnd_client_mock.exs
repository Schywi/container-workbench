defmodule PolarLedger.Mocks.LndClientMock do
  @moduledoc """
  Thin alias exposing PolarLedger.Infra.LNDClient under the
  PolarLedger.Mocks namespace for integration tests.

  `start_supervised!(PolarLedger.Mocks.LndClientMock)` starts the LNDClient GenServer
  and registers it as PolarLedger.Infra.LNDClient. All
  delegate calls route to the same named GenServer.
  """
  alias PolarLedger.Infra.LNDClient

  defdelegate start_link(opts), to: LNDClient
  defdelegate child_spec(opts), to: LNDClient

  # Balances
  defdelegate channel_balance(who), to: LNDClient
  defdelegate set_merchant_balance(sat), to: LNDClient
  defdelegate set_customer_balance(sat), to: LNDClient

  # Invoice lifecycle
  defdelegate create_invoice(amount, memo, who), to: LNDClient
  defdelegate decode_invoice(payment_request), to: LNDClient
  defdelegate list_invoices(), to: LNDClient

  # Payments
  defdelegate send_payment(payment_request, who), to: LNDClient
  defdelegate list_payments(), to: LNDClient

  # State management
  defdelegate reset(), to: LNDClient
end
