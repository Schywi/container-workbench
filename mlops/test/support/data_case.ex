defmodule MLOps.DataCase do
  @moduledoc """
  Test helper for database-backed tests.

  Uses Ecto SQL Sandbox for concurrent, isolated test transactions.
  """
  use ExUnit.CaseTemplate

  using do
    quote do
      alias MLOps.Repo

      import Ecto
      import Ecto.Changeset
      import Ecto.Query
      import MLOps.DataCase
    end
  end

  setup tags do
    MLOps.DataCase.setup_sandbox(tags)
    :ok
  end

  def setup_sandbox(tags) do
    pid = Ecto.Adapters.SQL.Sandbox.start_owner!(MLOps.Repo, shared: not tags[:async])
    on_exit(fn -> Ecto.Adapters.SQL.Sandbox.stop_owner(pid) end)
  end
end
