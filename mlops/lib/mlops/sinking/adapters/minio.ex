defmodule MLOps.Sinking.Adapters.Minio do
  @moduledoc """
  Sink adapter: stores model binaries as artifacts in MinIO / S3.

  Extracted and adapted from game_analytics infra_mlops/artifact_store.ex.
  Stripped Sentry, uses Telemetry. Clean namespace.

  Model artifacts are stored under `s3://<bucket>/experiments/<run_id>/model.safetensors`.
  """
  @behaviour MLOps.Sinking.Contract

  @impl true
  def sink(run_data, _metrics, _tags) do
    model_binary = run_data[:model_binary] || run_data["model_binary"]

    if is_nil(model_binary) || model_binary == "" do
      {:error, :no_model_binary}
    else
      run_id = run_data[:id] || run_data["id"]
      bucket = get_config(:minio_bucket, "mlops-artifacts")
      key = "experiments/#{run_id}/model.safetensors"

      MLOps.Telemetry.with_span("minio.put_object", %{bucket: bucket, key: key}, fn ->
        case ExAws.S3.put_object(bucket, key, model_binary) |> ExAws.request() do
          {:ok, _response} ->
            {:ok, ["s3://#{bucket}/#{key}"]}

          {:error, reason} ->
            {:error, reason}
        end
      end)
    end
  end

  defp get_config(key, default) do
    case Application.get_env(:mlops, key, default) do
      {:system, env_var, fallback} ->
        System.get_env(env_var, fallback)
      value ->
        value |> strip_scheme()
    end
  end

  defp strip_scheme(url) when is_binary(url) do
    url |> String.replace(~r{^https?://}, "")
  end
  defp strip_scheme(v), do: v
end
