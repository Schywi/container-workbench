defmodule MLOps.Ingestion.Contract do
  @moduledoc """
  Behaviour for data ingestion adapters.

  Every adapter receives a source descriptor and returns an Nx tensor
  (features) and optionally a label tensor (targets).

  This is the entry point of the pipeline.
  """

  @doc """
  Receive/load data from the given source.

  Returns `%{features: Nx.Tensor.t(), labels: Nx.Tensor.t() | nil, metadata: map()}`
  """
  @callback receive(source :: String.t(), config :: map()) :: %{
              features: Nx.Tensor.t(),
              labels: Nx.Tensor.t() | nil,
              metadata: map()
            }
end
