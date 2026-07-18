defmodule MLOps do
  @moduledoc """
  MLOps — a lean, stateless Elixir MLOps primitive.

      MLOps.run(source: "seeded/classification", model: "logistic_regression")
      # => {:ok, %{metrics: %{...}, tags: [...], artifacts: [...]}}

  Three contracts, three adapter families, one pipeline function.

  No database. No Phoenix. No UI. No state in-process.
  Just data in, experiment out.
  """

  @doc """
  Run the full MLOps pipeline synchronously.

  ## Options
  - `:source` — ingestion source (default: `"seeded/classification"`)
  - `:model` — experiment model type (default: auto-inferred)
  - `:tags` — extra tags to attach (default: `[]`)
  - `:config` — adapter-specific config map

  Returns `{:ok, result_map}` or `{:error, reason}`.
  """
  @spec run(keyword()) :: {:ok, map()} | {:error, term()}
  def run(opts \\ []) do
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
