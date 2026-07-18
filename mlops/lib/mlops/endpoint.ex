defmodule MLOps.Endpoint do
  @moduledoc """
  Minimal HTTP endpoint for triggering experiments.

  No Phoenix. Just Plug + Bandit.

  ## Endpoints

  - `GET  /health`     — liveness check
  - `GET  /usecases`   — list available use cases with descriptions
  - `POST /run`        — trigger an experiment

  ## POST /run examples

  Named use case (recommended):
      curl -X POST :4000/run -H "Content-Type: application/json" \\
        -d '{"usecase":"game_analytics"}'

  Ad-hoc experiment:
      curl -X POST :4000/run -H "Content-Type: application/json" \\
        -d '{"source":"seeded/classification","model":"logistic_regression","tags":["demo"]}'

  All runs are synchronous — the HTTP response arrives after the pipeline completes.
  """
  use Plug.Router

  plug Plug.Logger
  plug :match
  plug Plug.Parsers, parsers: [:json], json_decoder: Jason
  plug :dispatch

  get "/health" do
    send_resp(conn, 200, Jason.encode!(%{status: "ok"}))
  end

  get "/usecases" do
    usecases =
      MLOps.list_usecases()
      |> Enum.map(fn {name, desc} ->
        %{name: Atom.to_string(name), description: String.trim(desc)}
      end)

    conn
    |> put_resp_content_type("application/json")
    |> send_resp(200, Jason.encode!(%{usecases: usecases}))
  end

  post "/run" do
    body = conn.body_params
    usecase = body["usecase"]

    result =
      if usecase do
        tags = body["tags"] || []
        MLOps.run(usecase: String.to_atom(usecase), tags: tags)
      else
        source = Map.get(body, "source", "seeded/classification")
        model = body["model"]
        tags = body["tags"] || []
        MLOps.run(source: source, model: model, tags: tags)
      end

    case result do
      {:ok, result} ->
        conn
        |> put_resp_content_type("application/json")
        |> send_resp(200, Jason.encode!(result))

      {:error, reason} ->
        conn
        |> put_resp_content_type("application/json")
        |> send_resp(500, Jason.encode!(%{error: inspect(reason)}))
    end
  end

  match _ do
    send_resp(conn, 404, Jason.encode!(%{error: "not found"}))
  end
end
