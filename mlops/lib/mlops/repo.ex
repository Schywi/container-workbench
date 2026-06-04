defmodule MLOps.Repo do
  use Ecto.Repo,
    otp_app: :mlops,
    adapter: Ecto.Adapters.Postgres
end
