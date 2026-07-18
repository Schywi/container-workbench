defmodule MLOps.Sinking.Adapters.MLflow do
  @moduledoc """
  Sink adapter: logs experiment runs to an MLflow tracking server.

  Extracted and adapted from game_analytics infra_mlops/mlflow_client.ex.
  Stripped hardcoded URLs and secrets — everything from config.
  Clean namespace.
  """
  @behaviour MLOps.Sinking.Contract

  @impl true
  def sink(run_data, metrics, tags) do
    base_url = get_config(:mlflow_uri, "http://localhost:5000")
    run_name = run_data[:id] || run_data["id"] || "unknown"

    MLOps.Telemetry.with_span("mlflow.sink", %{run_name: run_name}, fn ->
      with {:ok, experiment_id} <- ensure_experiment(base_url, "mlops-default"),
           {:ok, run_info} <- create_run(base_url, experiment_id, run_name),
           run_uuid = run_info["run"]["info"]["run_uuid"],
           :ok <- log_params(base_url, run_uuid, run_data[:params] || run_data["params"] || %{}),
           :ok <- log_metrics(base_url, run_uuid, metrics),
           :ok <- log_tags(base_url, run_uuid, tags),
           :ok <- set_terminated(base_url, run_uuid, "FINISHED") do
        {:ok, ["mlflow://#{run_uuid}"]}
      else
        {:error, reason} -> {:error, reason}
      end
    end)
  end

  # ── MLflow REST API ─────────────────────────────────────────────────

  defp ensure_experiment(base_url, name) do
    case api_post(base_url, "/api/2.0/mlflow/experiments/get-by-name", %{experiment_name: name}) do
      {:ok, %{"experiment" => exp}} -> {:ok, exp["experiment_id"]}
      {:ok, %{"error_code" => "RESOURCE_DOES_NOT_EXIST"}} ->
        case api_post(base_url, "/api/2.0/mlflow/experiments/create", %{name: name}) do
          {:ok, %{"experiment_id" => id}} -> {:ok, id}
          other -> other
        end
      other -> other
    end
  end

  defp create_run(base_url, experiment_id, run_name) do
    api_post(base_url, "/api/2.0/mlflow/runs/create", %{
      experiment_id: experiment_id,
      run_name: run_name,
      start_time: System.system_time(:millisecond)
    })
  end

  defp log_params(_base_url, _run_uuid, params) when map_size(params) == 0, do: :ok
  defp log_params(base_url, run_uuid, params) do
    params
    |> Enum.map(fn {k, v} -> %{key: to_string(k), value: inspect(v)} end)
    |> Enum.each(fn %{key: k, value: v} ->
      api_post(base_url, "/api/2.0/mlflow/runs/log-parameter", %{
        run_uuid: run_uuid, key: k, value: v
      })
    end)
    :ok
  end

  defp log_metrics(_base_url, _run_uuid, metrics) when map_size(metrics) == 0, do: :ok
  defp log_metrics(base_url, run_uuid, metrics) do
    Enum.each(metrics, fn {k, v} ->
      api_post(base_url, "/api/2.0/mlflow/runs/log-metric", %{
        run_uuid: run_uuid,
        key: to_string(k),
        value: to_float(v),
        timestamp: System.system_time(:millisecond)
      })
    end)
    :ok
  end

  defp log_tags(_base_url, _run_uuid, tags) when length(tags) == 0, do: :ok
  defp log_tags(base_url, run_uuid, tags) do
    Enum.each(tags, fn tag ->
      api_post(base_url, "/api/2.0/mlflow/runs/set-tag", %{
        run_uuid: run_uuid,
        key: "mlops.tag",
        value: to_string(tag)
      })
    end)
    :ok
  end

  defp set_terminated(base_url, run_uuid, status) do
    api_post(base_url, "/api/2.0/mlflow/runs/update", %{
      run_uuid: run_uuid,
      status: status,
      end_time: System.system_time(:millisecond)
    })
    :ok
  end

  defp api_post(base_url, path, body) do
    url = String.trim_trailing(base_url, "/") <> path
    case Req.post(url, json: body, connect_options: [timeout: 10_000]) do
      {:ok, %{status: status, body: body}} when status in 200..299 -> {:ok, body}
      {:ok, %{status: status, body: body}} -> {:error, "MLflow API error #{status}: #{inspect(body)}"}
      {:error, reason} -> {:error, reason}
    end
  end

  defp to_float(n) when is_number(n), do: n * 1.0
  defp to_float(s) when is_binary(s), do: String.to_float(s)

  defp get_config(key, default) do
    case Application.get_env(:mlops, key, default) do
      {:system, env_var, fallback} -> System.get_env(env_var, fallback)
      value -> value
    end
  end
end
