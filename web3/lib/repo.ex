defmodule PolarLedger.Repo do
  use Ecto.Repo,
    otp_app: :polar_ledger,
    adapter: Ecto.Adapters.Postgres

  import Ecto.Query

  def get_for_update(schema, id) do
    from(x in schema, where: x.id == ^id, lock: "FOR UPDATE")
    |> one()
  end
end
