defmodule MLOps.Sinking.Adapters.Minio do
  @moduledoc """
  Sink adapter: stores model binaries as artifacts in MinIO / S3.

  Extracted and adapted from game_analytics infra_mlops/artifact_store.ex.
  Stripped Sentry, uses Telemetry. Clean namespace.

  Model artifacts are serialized as Nx.Serving-safe binaries and stored
  under `s3://<bucket>/experiments/<run_id>/model.safetensors`.
  """
  @behaviour MLOps.Sinking.Contract

  alias MLOps.Experiment.Run

  @impl true
  def sink(%Run{id: run_id, model_binary: nil} = _run, _metrics, _tags) do
    {:error, :no_model_binary}
  end

  def sink(%Run{id: run_id, model_binary: model_binary} = _run, _metrics, _tags) do
    bucket = Application.get_env(:mlops, :minio_bucket, "mlops-artifacts")
    key = "experiments/#{run_id}/model.safetensors"

    MLOps.Telemetry.with_span("minio.put_object", %{bucket: bucket, key: key}, fn ->
      case ExAws.S3.put_object(bucket, key, model_binary) |> ExAws.request() do
        {:ok, _response} ->
          path = "s3://#{bucket}/#{key}"
          {:ok, path}

        {:error, reason} ->
          {:error, reason}
      end
    end)
  end
end
