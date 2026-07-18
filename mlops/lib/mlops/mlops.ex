defmodule MLOps do
  @moduledoc """
  MLOps — a lean, stateless Elixir MLOps primitive.

      # Run a predefined use case
      MLOps.run(usecase: :game_analytics)
      # => {:ok, %{run_id: "...", model_type: "logistic_regression",
      #            metrics: %{"accuracy" => 0.98, ...}, tags: [...], artifacts: [...]}}

      # Run raw (ad-hoc experiment)
      MLOps.run(source: "seeded/classification", model: "logistic_regression")
      # => {:ok, %{...}}

  Three contracts, three adapter families, one pipeline function.
  Five named use cases for real-world demo scenarios.

  No database. No Phoenix. No UI. No state in-process.
  Just data in, experiment out.
  """

  @doc """
  Run the full MLOps pipeline synchronously.

  ## Options
  - `:usecase` — atom naming a predefined use case (e.g. `:game_analytics`)
  - `:source` — ingestion source (default: `"seeded/classification"`)
  - `:model` — experiment model type (default: auto-inferred)
  - `:tags` — extra tags to attach (default: `[]`)
  - `:config` — adapter-specific config map

  When `:usecase` is provided, `:source`, `:model`, and `:tags` are
  taken from the use case definition and merged with any extras.

  All calls are synchronous — use cases run one at a time in the
  calling process. Nx.BinaryBackend is CPU-bound; parallel execution
  within the same BEAM scheduler offers no benefit.

  Returns `{:ok, result_map}` or `{:error, reason}`.
  """
  @spec run(keyword()) :: {:ok, map()} | {:error, term()}
  def run(opts \\ []) do
    usecase = Keyword.get(opts, :usecase)

    if usecase do
      MLOps.Usecases.Registry.run(usecase, opts)
    else
      source = Keyword.get(opts, :source, "seeded/classification")
      model = Keyword.get(opts, :model)
      tags = Keyword.get(opts, :tags, [])
      config = Keyword.get(opts, :config, %{})

      config =
        if model do
          Map.put(config, :model, model)
        else
          config
        end

      MLOps.Pipeline.run(source, config, tags)
    end
  end

  @doc """
  List all available use cases with their descriptions.
  """
  @spec list_usecases() :: %{atom() => String.t()}
  def list_usecases, do: MLOps.Usecases.Registry.descriptions()
end
