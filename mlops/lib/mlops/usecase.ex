defmodule MLOps.Usecase do
  @moduledoc """
  Behaviour for named experiment use cases.

  Each use case module defines a `config/0` (adapter params + tags)
  and a `description/0` (human-readable summary). The registry
  auto-discovers all `MLOps.Usecases.*` modules at compile time.

  ## Implementing a use case

      defmodule MLOps.Usecases.MyDomain do
        use MLOps.Usecase

        @impl true
        def config do
          %{
            source: "seeded/classification",
            model: "logistic_regression",
            tags: ["my_domain", "experiment_v1"]
          }
        end

        @impl true
        def description do
          "My Domain — explain what this experiment does."
        end
      end

  ## Usage

      MLOps.run(usecase: :my_domain)
      mix mlops.run --usecase my_domain
  """

  @doc "Returns the experiment configuration map."
  @callback config() :: map()

  @doc "Returns a human-readable description of this use case."
  @callback description() :: String.t()

  defmacro __using__(_opts) do
    quote do
      @behaviour MLOps.Usecase

      @impl true
      def config, do: %{}

      @impl true
      def description, do: ""

      defoverridable config: 0, description: 0
    end
  end
end
