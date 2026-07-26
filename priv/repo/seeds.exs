alias PolarLedger.Repo
alias PolarLedger.Finance.Ledger.Account

IO.puts("Seeding PolarLedger database...")

# Core ledger accounts
accounts = [
  %{name: "stripe_clearing_usd", type: "asset", currency: "USD", legal_entity_id: "polar_ledger", balance: 0},
  %{name: "revenue_usd", type: "revenue", currency: "USD", legal_entity_id: "polar_ledger", balance: 0},
  %{name: "stripe_clearing_btc", type: "asset", currency: "BTC", legal_entity_id: "polar_ledger", balance: 0},
  %{name: "revenue_btc", type: "revenue", currency: "BTC", legal_entity_id: "polar_ledger", balance: 0},
]

Enum.each(accounts, fn attrs ->
  %Account{}
  |> Account.changeset(attrs)
  |> Repo.insert!(on_conflict: :nothing)
end)

IO.puts("  ✓ #{length(accounts)} ledger accounts seeded")
