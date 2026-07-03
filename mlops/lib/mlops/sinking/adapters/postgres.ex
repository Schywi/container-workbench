defmodule MLOps.Sinking.Adapters.Postgres do
  @moduledoc """
  Sink adapter: persists experiment run records to Postgres via Ecto.

  Updates the existing Experiment.Run record with metrics, tags, and
  model artifact path. This is the minimum viable sink — always on.
  """
  @behaviour MLOps.Sinking.Contract

  alias MLOps.Experiment.Run
  alias MLOps.Repo

  @impl true
  def sink(%Run{} = run, metrics, tags) do
    run
    |> Run.changeset(%{
      metrics: metrics,
      tags: (run.tags || []) ++ tags |> Enum.uniq(),
      status: "completed",
      completed_at: DateTime.utc_now()
    })
    |> Repo.insert_or_update()
    |> case do
      {:ok, _record} -> :ok
      {:error, changeset} -> {:error, changeset}
    end
  end
end
