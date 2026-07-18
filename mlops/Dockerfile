# ── Build stage ───────────────────────────────────────────────────────
FROM hexpm/elixir:1.17.3-erlang-27.1.3-debian-bookworm-20240926 AS builder

WORKDIR /app

RUN mix local.hex --force && mix local.rebar --force

COPY mix.exs mix.lock ./
RUN mix deps.get --only prod

COPY config/ config/
COPY lib/ lib/
RUN mix compile

# ── Release ──────────────────────────────────────────────────────────
FROM hexpm/elixir:1.17.3-erlang-27.1.3-debian-bookworm-20240926-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/_build/prod/rel/mlops ./

ENV MIX_ENV=prod
ENV LANG=C.UTF-8
ENV MLOPS_OUTPUT_DIR=/data/mlops

EXPOSE 4000

CMD ["bin/mlops", "start"]
