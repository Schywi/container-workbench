defmodule Mix.Tasks.Mlops.Run do
  @moduledoc """
  Run an MLOps experiment from the command line.

      mix mlops.run --source seeded/classification
      mix mlops.run --source seeded/regression --model linear_regression
      mix mlops.run --source seeded/clustering --model kmeans --tags demo,test

  Results are printed to stdout and sunk to configured adapters.
  """
  use Mix.Task

  @shortdoc "Run an MLOps experiment"
  def run(args) do
    {opts, _} =
      OptionParser.parse!(args,
        strict: [
          source: :string,
          model: :string,
          tags: :string
        ],
        aliases: [s: :source, m: :model, t: :tags]
      )

    source = Keyword.get(opts, :source, "seeded/classification")
    model = Keyword.get(opts, :model)
    tags = parse_tags(Keyword.get(opts, :tags, ""))

    # Ensure all apps are started
    Application.ensure_all_started(:mlops)

    IO.puts("\n⚡ MLOps Pipeline")
    IO.puts("   source: #{source}")
    IO.puts("   model:  #{model || "auto-inferred"}")
    IO.puts("   tags:   #{Enum.join(tags, ", ")}")
    IO.puts("")

    case MLOps.run(source: source, model: model, tags: tags) do
      {:ok, result} ->
        IO.puts("✅ Experiment complete\n")
        IO.puts("   ID:      #{result.run_id}")
        IO.puts("   Model:   #{result.model_type}")
        IO.puts("   Tags:    #{Enum.join(result.tags, ", ")}")
        IO.puts("")
        IO.puts("   Metrics:")
        Enum.each(result.metrics, fn {k, v} ->
          IO.puts("     #{k}: #{format_metric(v)}")
        end)
        IO.puts("")
        IO.puts("   Artifacts:")
        Enum.each(result.artifacts, fn a ->
          IO.puts("     #{a}")
        end)
        IO.puts("")

      {:error, reason} ->
        IO.puts("❌ Pipeline failed: #{inspect(reason)}")
        System.halt(1)
    end
  end

  defp parse_tags(nil), do: []
  defp parse_tags(""), do: []

  defp parse_tags(str) do
    str |> String.split(",", trim: true) |> Enum.map(&String.trim/1)
  end

  defp format_metric(v) when is_float(v), do: Float.round(v, 4) |> Float.to_string()
  defp format_metric(v), do: to_string(v)
end
