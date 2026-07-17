# ── Build stage ───────────────────────────────────────────────────────
FROM hexpm/elixir:1.17.3-erlang-27.1.3-debian-bookworm-20240926 AS builder

WORKDIR /app

# Install hex + rebar
RUN mix local.hex --force && mix local.rebar --force

# Cache deps
COPY mix.exs mix.lock ./
RUN mix deps.get --only prod

# Compile
COPY config/ config/
COPY lib/ lib/
COPY priv/ priv/
RUN mix compile

# ── Release ──────────────────────────────────────────────────────────
FROM hexpm/elixir:1.17.3-erlang-27.1.3-debian-bookworm-20240926-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/_build/prod/rel/mlops ./

ENV MIX_ENV=prod
ENV LANG=C.UTF-8

EXPOSE 4000

# Start the app — runs Oban queues, no HTTP server by default
CMD ["bin/mlops", "start"]
