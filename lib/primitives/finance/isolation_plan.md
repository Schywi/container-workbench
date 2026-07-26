# Financial Services Isolation Plan

This plan details the isolation of `Finance` and `Monetization` primitives into a lean, independent branch.

## External Dependencies Table

| Module | Purpose | Isolation Strategy |
| :--- | :--- | :--- |
| `GameAnalytics.Repo` | Database access | **Stub**: Implement a minimal mock Repo or use `Ecto.Repo` with a Sandbox if available (prefer stub for minimalist branch). |
| `Phoenix.PubSub` | Event broadcasting | **Stub**: A simple module with `broadcast/3` that returns `:ok`. |
| `Infra.StripeClient` | Payment gateway | **Stub**: `GameAnalytics.Stubs.Finance.StripeStub`. |
| `Infra.WiseClient` | Payout gateway | **Stub**: `GameAnalytics.Stubs.Finance.WiseStub`. |
| `Infra.QuickBooksClient` | Accounting | **Stub**: `GameAnalytics.Stubs.Finance.QuickBooksStub`. |
| `Infra.QuadernoClient` | Compliance/Tax | **Stub**: `GameAnalytics.Stubs.Finance.QuadernoStub`. |
| `Oban` | Background jobs | **Stub/Remove**: Either stub Oban calls or remove job triggering in isolation. |

## Stub Specifications

### Finance Adapters
Located in `lib/stubs/finance_stubs.ex`:
- `charge/4`, `payout/4`, `calculate_tax/3` must return `{:ok, result}`.

### Repo Stub
Located in `lib/stubs/repo_stub.ex`:
- `insert`, `get_by`, `one`, `all` should handle the schemas in `lib/primitives/finance/ledger/schemas`.

## Config Toggles

In `config/config.exs`:
```elixir
config :game_analytics, :finance_isolated, true

if Application.compile_env(:game_analytics, :finance_isolated) do
  config :game_analytics, :finance_adapters,
    payment: GameAnalytics.Stubs.Finance.StripeStub,
    payout: GameAnalytics.Stubs.Finance.WiseStub,
    accounting: GameAnalytics.Stubs.Finance.QuickBooksStub,
    compliance: GameAnalytics.Stubs.Finance.QuadernoStub
    
  config :game_analytics, GameAnalytics.Repo, adapter: Ecto.Adapters.Stub # Hypothetical or manual stub
end
```

## Verification Targets

- [ ] `mix test test/unit/primitives/finance/`
- [ ] `mix test test/unit/primitives/monetization/`
- [ ] `mix compile --warnings-as-errors`
