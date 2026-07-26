# Use a full-featured Elixir image as our one and only layer.
# This contains Elixir, Mix, Hex, Rebar, and a sane OS.
FROM hexpm/elixir:1.16.0-erlang-26.2.1-debian-bookworm-20231009-slim

# Install any necessary system-level packages.
RUN apt-get update && apt-get install -y build-essential git curl postgresql-client vim

# Set the working directory for all subsequent commands.
WORKDIR /app

# We need the full Mix environment, so ensure Hex and Rebar are installed.
RUN mix local.hex --force && mix local.rebar --force

# Copy the dependency definitions first to leverage Docker's layer caching.
COPY mix.exs ./

# Fetch ALL dependencies, not just prod ones, because we are in a dev environment.
RUN mix deps.get

# Copy the rest of your application source code into the container.
COPY . .
 

# Compile the project so all modules are available.
#RUN mix compile
#RUN mix ecto.migrate
#RUN mix test lib/logistics/ > lib/logistics/logistics_test.txt 2>&1


# This is the standard command for a development container.
# It starts the container and does nothing forever. This keeps the container
# running in the background so you can get a shell inside it.
CMD ["sleep", "infinity"]