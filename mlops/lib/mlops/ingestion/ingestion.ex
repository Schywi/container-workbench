defmodule MLOps.Ingestion do
  @moduledoc """
  Ingestion facade — delegates to the configured adapter.

  Config key: `:mlops, :ingestion_adapter`
  Default: `MLOps.Ingestion.Adapters.Seeded`
  """

  @adapter Application.compile_env(:mlops, :ingestion_adapter, MLOps.Ingestion.Adapters.Seeded)

  @doc """
  Receive data from a source via the configured adapter.
  """
  def receive(source \\ "seeded", config \\ %{}) do
    @adapter.receive(source, config)
  end
end
