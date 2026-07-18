defmodule MLOps.Endpoint do
  @moduledoc """
  Minimal HTTP endpoint for triggering experiments.

  No Phoenix. Just Plug + Bandit.

  ## Endpoints

  - `GET  /health` — liveness check
  - `POST /run`   — trigger an experiment (JSON body)

  ## Example

      curl -X POST localhost:4000/run \\
        -H "Content-Type: application/json" \\
        -d '{"source":"seeded/classification","model":"logistic_regression","tags":["demo"]}'
  """
  use Plug.Router

  plug Plug.Logger
  plug :match
  plug Plug.Parsers, parsers: [:json], json_decoder: Jason
  plug :dispatch

  get "/health" do
    send_resp(conn, 200, Jason.encode!(%{status: "ok"}))
  end

  post "/run" do
    body = conn.body_params

    source = Map.get(body, "source", "seeded/classification")
    model = body["model"]
    tags = body["tags"] || []

    case MLOps.run(source: source, model: model, tags: tags) do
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
