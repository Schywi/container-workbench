defmodule MLOps.Sinking.Adapters.File do
  @moduledoc """
  Sink adapter: writes experiment results to the local filesystem.

  Default output: `/tmp/mlops/<run_id>/`
  Creates:
  - `run.json` — experiment metadata (model type, metrics, tags)
  - `model.safetensors` — serialized model binary (if present)
  """
  @behaviour MLOps.Sinking.Contract

  @impl true
  def sink(run_data, metrics, tags) do
    run_id = run_data[:id] || run_data["id"] || timestamp()
    model_type = run_data[:model_type] || run_data["model_type"] || "unknown"
    model_binary = run_data[:model_binary] || run_data["model_binary"]
    base_dir = Application.get_env(:mlops, :sink_output_dir, "/tmp/mlops")

    dir = Path.join(base_dir, run_id)
    Elixir.File.mkdir_p!(dir)

    # Write run metadata
    metadata = %{
      id: run_id,
      model_type: model_type,
      metrics: metrics,
      tags: tags,
      timestamp: DateTime.utc_now() |> DateTime.to_iso8601()
    }

    Elixir.File.write!(Path.join(dir, "run.json"), Jason.encode!(metadata, pretty: true))

    # Write model binary if present
    if model_binary && model_binary != "" do
      Elixir.File.write!(Path.join(dir, "model.safetensors"), model_binary)
    end

    {:ok, ["file://#{dir}"]}
  end

  defp timestamp do
    DateTime.utc_now() |> DateTime.to_unix(:millisecond) |> Integer.to_string()
  end
end
