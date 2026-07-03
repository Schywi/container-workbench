defmodule MLOps.Sinking.Adapters.MLflow do
  @moduledoc """
  Sink adapter: logs experiment runs to an MLflow tracking server.

  Extracted and adapted from game_analytics infra_mlops/mlflow_client.ex.
  Stripped hardcoded URLs and secrets — everything comes from config.
  Clean namespace.

  Covers the subset of the MLflow REST API needed for experiment tracking:
  - Create experiment (idempotent)
  - Create run
  - Log params, metrics, tags
  - Set terminated status
  """
  @behaviour MLOps.Sinking.Contract

  alias MLOps.Experiment.Run

  @impl true
  def sink(%Run{} = run, metrics, tags) do
    base_url = Application.get_env(:mlops, :mlflow_uri, "http://localhost:5000")

    MLOps.Telemetry.with_span("mlflow.sink", %{run_name: run.name}, fn ->
      with {:ok, experiment_id} <- ensure_experiment(base_url, "mlops-default"),
           {:ok, run_info} <- create_run(base_url, experiment_id, run.name),
           run_uuid = run_info["run"]["info"]["run_uuid"],
           :ok <- log_params(base_url, run_uuid, run.params || %{}),
           :ok <- log_metrics(base_url, run_uuid, metrics),
           :ok <- log_tags(base_url, run_uuid, (run.tags || []) ++ tags),
           :ok <- set_terminated(base_url, run_uuid, "FINISHED") do
        # Store the MLflow run UUID in the artifact_uri for traceability
        {:ok, %{artifact_uri: "mlflow://#{run_uuid}"}}
      else
        {:error, reason} -> {:error, reason}
      end
    end)
  end

  # ── MLflow REST API calls ───────────────────────────────────────────

  defp ensure_experiment(base_url, name) do
    case api_post(base_url, "/api/2.0/mlflow/experiments/get-by-name",
           %{experiment_name: name}) do
      {:ok, %{"experiment" => exp}} ->
        {:ok, exp["experiment_id"]}

      {:ok, %{"error_code" => "RESOURCE_DOES_NOT_EXIST"}} ->
        case api_post(base_url, "/api/2.0/mlflow/experiments/create",
               %{name: name}) do
          {:ok, %{"experiment_id" => id}} -> {:ok, id}
          other -> other
        end

      other ->
        other
    end
  end

  defp create_run(base_url, experiment_id, run_name) do
    api_post(base_url, "/api/2.0/mlflow/runs/create", %{
      experiment_id: experiment_id,
      run_name: run_name,
      start_time: System.system_time(:millisecond)
    })
  end

  defp log_params(base_url, run_uuid, params) when map_size(params) == 0, do: :ok

  defp log_params(base_url, run_uuid, params) do
    # MLflow params must be string:string — serialize complex values
    string_params =
      Enum.map(params, fn {k, v} -> %{key: to_string(k), value: inspect(v)} end)

    api_post(base_url, "/api/2.0/mlflow/runs/log-parameter", %{
      run_uuid: run_uuid,
      key: hd(string_params).key,
      value: hd(string_params).value
    })

    string_params
    |> Enum.drop(1)
    |> Enum.each(fn %{key: k, value: v} ->
      api_post(base_url, "/api/2.0/mlflow/runs/log-parameter", %{
        run_uuid: run_uuid,
        key: k,
        value: v
      })
    end)

    :ok
  end

  defp log_metrics(base_url, run_uuid, metrics) when map_size(metrics) == 0, do: :ok

  defp log_metrics(base_url, run_uuid, metrics) do
    metric_entries =
      Enum.map(metrics, fn {k, v} ->
        %{key: to_string(k), value: to_float(v), timestamp: System.system_time(:millisecond)}
      end)

    # Log each metric individually (batch endpoint is nicer but optional)
    Enum.each(metric_entries, fn entry ->
      api_post(base_url, "/api/2.0/mlflow/runs/log-metric", %{
        run_uuid: run_uuid,
        key: entry.key,
        value: entry.value,
        timestamp: entry.timestamp
      })
    end)

    :ok
  end

  defp log_tags(base_url, run_uuid, tags) when length(tags) == 0, do: :ok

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

  # ── HTTP helper ─────────────────────────────────────────────────────

  defp api_post(base_url, path, body) do
    url = String.trim_trailing(base_url, "/") <> path

    case Req.post(url, json: body, connect_options: [timeout: 10_000]) do
      {:ok, %{status: status, body: body}} when status in 200..299 ->
        {:ok, body}

      {:ok, %{status: status, body: body}} ->
        {:error, "MLflow API error #{status}: #{inspect(body)}"}

      {:error, reason} ->
        {:error, reason}
    end
  end

  defp to_float(n) when is_number(n), do: n * 1.0
  defp to_float(s) when is_binary(s), do: String.to_float(s)
end
