defmodule PolarLedger.DataCase do
  @moduledoc """
  Test case for tests requiring database access.

  Uses SQL sandbox so changes are reverted after each test.
  Set `use PolarLedger.DataCase, async: true` for parallel tests.
  """

  use ExUnit.CaseTemplate

  using do
    quote do
      alias PolarLedger.Repo

      import Ecto
      import Ecto.Changeset
      import Ecto.Query
      import PolarLedger.DataCase
      import PolarLedger.TestHelpers
    end
  end

  setup tags do
    PolarLedger.DataCase.setup_sandbox(tags)
    :ok
  end

  def setup_sandbox(tags) do
    :ok = Ecto.Adapters.SQL.Sandbox.checkout(PolarLedger.Repo)

    unless tags[:async] do
      Ecto.Adapters.SQL.Sandbox.mode(PolarLedger.Repo, {:shared, self()})
    end

    :ok
  end

  def errors_on(changeset) do
    Ecto.Changeset.traverse_errors(changeset, fn {message, opts} ->
      Regex.replace(~r"%{(\w+)}", message, fn _, key ->
        opts |> Keyword.get(String.to_existing_atom(key), key) |> to_string()
      end)
    end)
  end
end
