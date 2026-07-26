defmodule PolarLedger.IntegrationCase do
  @moduledoc """
  Test case for integration tests requiring database access.
  Uses SQL sandbox — changes are reverted after each test.
  """

  use ExUnit.CaseTemplate

  using do
    quote do
      alias PolarLedger.Repo
      import Ecto
      import Ecto.Changeset
      import Ecto.Query

      import PolarLedger.IntegrationCase
      import PolarLedger.TestHelpers
    end
  end

  setup tags do
    :ok = Ecto.Adapters.SQL.Sandbox.checkout(PolarLedger.Repo)

    unless tags[:async] do
      Ecto.Adapters.SQL.Sandbox.mode(PolarLedger.Repo, {:shared, self()})
    end

    :ok
  end
end
