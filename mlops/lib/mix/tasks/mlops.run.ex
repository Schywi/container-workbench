defmodule Mix.Tasks.Mlops.Run do
  @moduledoc """
  Run an MLOps experiment from the command line.

  ## Named use cases (recommended)

      mix mlops.run --usecase game_analytics
      mix mlops.run --usecase shop_forecast
      mix mlops.run --usecase logistics_route
      mix mlops.run --usecase risk_anomaly
      mix mlops.run --usecase sentiment_intent

  ## List available use cases

      mix mlops.run --list

  ## Ad-hoc experiments

      mix mlops.run --source seeded/classification --model logistic_regression --tags demo,test
      mix mlops.run --source seeded/regression --model linear_regression
      mix mlops.run --source seeded/clustering --model kmeans

  All runs are synchronous and sequential — each experiment completes
  before the next starts. Nx.BinaryBackend operations are CPU-bound;
  there is no benefit to concurrent execution within the same BEAM.
  """
  use Mix.Task

  @shortdoc "Run an MLOps experiment"
  def run(args) do
    {opts, _} =
      OptionParser.parse!(args,
        strict: [
          usecase: :string,
          source: :string,
          model: :string,
          tags: :string,
          list: :boolean
        ],
        aliases: [
          u: :usecase,
          s: :source,
          m: :model,
          t: :tags,
          l: :list
        ]
      )

    if Keyword.get(opts, :list, false) do
      print_usecases()
    else
      usecase = Keyword.get(opts, :usecase)
      source = Keyword.get(opts, :source)
      model = Keyword.get(opts, :model)
      tags = parse_tags(Keyword.get(opts, :tags, ""))

      Application.ensure_all_started(:mlops)

      if usecase do
        run_usecase(String.to_atom(usecase), tags)
      else
        run_raw(source, model, tags)
      end
    end
  end

  defp run_usecase(name, extra_tags) do
    IO.puts("\n⚡ MLOps Pipeline — #{name}")
    IO.puts("")

    case MLOps.run(usecase: name, tags: extra_tags) do
      {:ok, result} -> print_result(result)
      {:error, reason} ->
        IO.puts("❌ Use case not found: #{name}")
        IO.puts("   Available: #{MLOps.Usecases.Registry.list() |> Enum.map_join(", ", &to_string/1)}")
        IO.puts("   Details: #{inspect(reason)}")
        System.halt(1)
    end
  end

  defp run_raw(source, model, tags) do
    source = source || "seeded/classification"

    IO.puts("\n⚡ MLOps Pipeline (ad-hoc)")
    IO.puts("   source: #{source}")
    IO.puts("   model:  #{model || "auto-inferred"}")
    IO.puts("   tags:   #{Enum.join(tags, ", ")}")
    IO.puts("")

    case MLOps.run(source: source, model: model, tags: tags) do
      {:ok, result} -> print_result(result)
      {:error, reason} ->
        IO.puts("❌ Pipeline failed: #{inspect(reason)}")
        System.halt(1)
    end
  end

  defp print_usecases do
    IO.puts("\n📋 Available Use Cases\n")

    MLOps.list_usecases()
    |> Enum.each(fn {name, desc} ->
      IO.puts("  #{String.pad_trailing(Atom.to_string(name), 20)} #{String.slice(desc, 0..80)}...")
    end)

    IO.puts("")
  end

  defp print_result(result) do
    IO.puts("✅ Experiment complete\n")
    IO.puts("   ID:      #{result.run_id}")
    IO.puts("   Model:   #{result.model_type}")
    IO.puts("   Tags:    #{Enum.join(result.tags, ", ")}")
    IO.puts("")
    IO.puts("   Metrics:")
    Enum.each(result.metrics, fn {k, v} ->
      IO.puts("     #{String.pad_trailing(k, 16)} #{format_metric(v)}")
    end)
    IO.puts("")
    IO.puts("   Artifacts:")
    Enum.each(result.artifacts, fn a ->
      IO.puts("     #{a}")
    end)
    IO.puts("")
  end

  defp parse_tags(nil), do: []
  defp parse_tags(""), do: []

  defp parse_tags(str) do
    str |> String.split(",", trim: true) |> Enum.map(&String.trim/1)
  end

  defp format_metric(v) when is_float(v), do: Float.round(v, 4) |> Float.to_string()
  defp format_metric(v), do: to_string(v)
end
