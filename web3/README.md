# PolarLedger — Lightning Network Payment Ledger

A focused double-entry ledger in Elixir/OTP demonstrating Lightning Network payment
processing. The LND client (GenServer) and Stripe client implement the same behaviour
contract — swap one for the other without changing any caller code.

**11 source files. Understandable in 5 minutes.**

## Architecture

```
config/ ──▶ Finance.Service ──▶ PaymentGateway (behaviour)
                    │                    ├── LNDClient (Lightning)
                    ▼                    └── StripeClient (fiat)
              Ledger.Engine
              (double-entry)
```

The `Finance.Service` orchestrates: capture via gateway → record in ledger. The gateway
is swappable via config — `PolarLedger.Infra.LNDClient` or `PolarLedger.Infra.StripeClient`.

| Callback | Description |
|---|---|
| `charge/4` | Incoming money — captures via gateway, records double-entry |
| `internal_transfer/4` | Pure internal movement between accounts |
| `get_solvency_ratio/1` | Assets / Liabilities for a legal entity |
| `get_balance/1` | Read-only balance query |

Every money movement goes through `Ledger.Engine.internal_transfer/5`. Entries are
immutable — corrections are new entries. Conservation is enforced at the DB level.

### Lightning Network Simulator

`PolarLedger.Infra.LNDClient` is a 700-line GenServer that implements
`PolarLedger.Contracts.PaymentGateway` — the same behaviour as the Stripe client.

- Dual-channel state (merchant ↔ customer)
- BOLT11 invoice generation with state machine (open → settled)
- Routing fee simulation (0.5%)
- Idempotency key registry
- Transaction audit trail
- `refund/3` correctly returns `{:error, :not_supported}` (Lightning is final)

## Quick Start

```bash
# Install deps
mix deps.get

# Start PostgreSQL
docker compose up -d postgres

# Setup database
mix ecto.setup

# Run tests
mix test
```

## Polar Lightning Network (Local Regtest)

For end-to-end LND testing, use [Polar](https://lightningpolar.com/) to spin up a local
regtest Bitcoin + Lightning Network. **Use the AppImage — the docker-compose files are
reference only and may not work out of the box.**

### Recommended: Polar AppImage

```bash
# 1. Download Polar AppImage (v3.3.0 or later)
#    https://lightningpolar.com/

# 2. Make executable and run
chmod +x polar-linux-x86_64-v3.3.0.AppImage
./polar-linux-x86_64-v3.3.0.AppImage

# 3. Create a regtest network via the Polar GUI
#    Polar will spin up Bitcoin + LND nodes automatically
```

The TLS certificates for connecting to Polar's LND nodes are preserved in `docker/polar/`:
- `customer_tls.cert`
- `merchant_tls.cert`

### Reference: Docker Compose Files

The docker-compose files in `docker/polar/` are provided as configuration reference — they
show the correct LND flags, Bitcoin regtest RPC settings, and TigerBeetle setup. If the
AppImage approach doesn't suit your workflow, you can try the dockerized stack:

```bash
# Reference only — may need tweaking for your environment
docker compose -f docker/polar/docker-compose.yaml.polar up -d   # Bitcoin + LND
docker compose -f docker/docker-compose.tigerbeetle.yml up -d    # TigerBeetle
```

## Project Structure

```
lib/
├── infra/
│   ├── lnd_client.ex          # LND GenServer simulator (the star)
│   └── stripe_client.ex       # Stripe gateway (comparison)
├── primitives/finance/
│   ├── contract.ex            # Finance behaviour (charge/transfer/balance)
│   ├── service.ex             # Orchestrator
│   ├── contracts/
│   │   └── payment_gateway.ex # Gateway behaviour (Stripe + LND unified)
│   └── ledger/
│       ├── engine.ex          # Double-entry core
│       ├── account.ex         # Account schema
│       ├── entry.ex           # Immutable entry schema
│       └── repository.ex      # DB queries
├── application.ex             # OTP app
└── repo.ex                    # Ecto repo

test/
├── unit/infra/lnd_client_test.exs
├── unit/primitives/finance/ledger/engine_test.exs
├── integration/infra/lnd_client_test.exs
└── support/
    ├── data_case.ex
    ├── integration_case.ex
    ├── mocks.ex
    └── mocks/lnd_client_mock.exs

docker/
└── polar/                     # Polar Lightning Network configs

config/                        # Environment configs
priv/repo/
├── migrations/                # DB schema
└── seeds.exs                  # Demo ledger accounts
```

## Tech Stack

- **Elixir** 1.16+ / OTP
- **Ecto** + PostgreSQL (double-entry ledger)
- **StreamData** (property-based testing)
- **Mox** (behaviour-based mocking)

## Testing Philosophy

- Never mock the Ledger — use real Ledger with DataCase sandbox
- Always mock external gateways via Mox
- Money functions have StreamData property tests (conservation invariant)

## License

MIT
