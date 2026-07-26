# test/test_helper.exs

# :pending     — unimplemented stubs (always excluded)
# :integration — E2E scenarios with stateful mock GenServers; run via:
#                mix test --include integration
ExUnit.start(exclude: [:pending, :integration])

Application.ensure_all_started(:mox)

# Start Ecto sandbox for database tests
Ecto.Adapters.SQL.Sandbox.mode(PolarLedger.Repo, :manual)

# Load all compiled .ex support files
Path.wildcard("test/support/**/*.ex")
|> Enum.each(&Code.require_file(&1))

# Load PolarLedger.Mocks GenServer implementations (stateful mock servers, .exs convention)
Path.wildcard("test/support/mocks/**/*.exs")
|> Enum.reject(&String.ends_with?(&1, "_test.exs"))
|> Enum.each(&Code.require_file(&1))
