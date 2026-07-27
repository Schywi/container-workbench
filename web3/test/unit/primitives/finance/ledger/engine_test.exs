defmodule PolarLedger.Finance.Ledger.EngineTest do
  @moduledoc """
  Tests for PolarLedger.Finance.Ledger.Engine — the double-entry engine.

  TDD protocol (CLAUDE.md mandate):
  - All tests written before implementation of execute_split_payout/1.
  - internal_transfer/5 tests verify the already-implemented engine under real DB.
  - Property tests verify conservation invariants using StreamData.
  """
  use PolarLedger.DataCase, async: true
  use ExUnitProperties

  alias PolarLedger.Finance.Ledger.{Engine, Repository}
  alias PolarLedger.Finance.Ledger.{Account, Entry}

  # ---------------------------------------------------------------------------
  # Setup helpers
  # ---------------------------------------------------------------------------

  defp unique_entity, do: "entity_#{System.unique_integer([:positive])}"
  defp unique_name(prefix), do: "#{prefix}_#{System.unique_integer([:positive])}"

  defp create_account!(attrs) do
    defaults = %{legal_entity_id: unique_entity(), currency: "USD"}
    {:ok, account} = Repository.create_account(Map.merge(defaults, attrs))
    account
  end

  setup do
    entity = unique_entity()

    asset_a =
      create_account!(%{
        name: unique_name("asset_a"),
        type: :asset,
        currency: "USD",
        balance: 100_000,
        legal_entity_id: entity
      })

    asset_b =
      create_account!(%{
        name: unique_name("asset_b"),
        type: :asset,
        currency: "USD",
        balance: 50_000,
        legal_entity_id: entity
      })

    revenue =
      create_account!(%{
        name: unique_name("revenue"),
        type: :revenue,
        currency: "USD",
        balance: 0,
        legal_entity_id: entity
      })

    expense =
      create_account!(%{
        name: unique_name("expense"),
        type: :expense,
        currency: "USD",
        balance: 80_000,
        legal_entity_id: entity
      })

    {:ok,
     %{
       asset_a: asset_a,
       asset_b: asset_b,
       revenue: revenue,
       expense: expense,
       entity: entity
     }}
  end

  # ---------------------------------------------------------------------------
  # internal_transfer/5
  # ---------------------------------------------------------------------------

  describe "internal_transfer/5" do
    test "returns a LedgerEntry on success", %{asset_a: from, revenue: to} do
      assert {:ok, %Entry{} = entry} =
               Engine.internal_transfer(from.id, to.id, 5_000, "USD", %{reason: "test"})

      assert entry.amount == 5_000
      assert entry.currency == "USD"
      assert is_binary(entry.transaction_id)
      assert entry.debit_account_id == to.id
      assert entry.credit_account_id == from.id
    end

    test "debits the sender and credits the recipient", %{asset_a: from, revenue: to} do
      assert {:ok, _} = Engine.internal_transfer(from.id, to.id, 5_000, "USD", %{})

      assert Repository.get_account_balance(from.id) == 95_000
      assert Repository.get_account_balance(to.id) == 5_000
    end

    test "asset account cannot go negative — insufficient funds", %{asset_a: from, revenue: to} do
      assert {:error, :insufficient_funds} =
               Engine.internal_transfer(from.id, to.id, 200_000, "USD", %{})
    end

    test "expense account cannot go negative — insufficient funds", %{expense: from, revenue: to} do
      assert {:error, :insufficient_funds} =
               Engine.internal_transfer(from.id, to.id, 100_000, "USD", %{})
    end

    test "revenue and liability accounts can send freely (no solvency gate)", %{
      asset_a: destination,
      revenue: from
    } do
      # Revenue can credit out even with zero balance (no solvency gate applied to :revenue type)
      assert {:ok, _} = Engine.internal_transfer(from.id, destination.id, 1, "USD", %{})
    end

    test "returns error when sender account does not exist", %{revenue: to} do
      assert {:error, :sender_account_not_found} =
               Engine.internal_transfer(Ecto.UUID.generate(), to.id, 100, "USD", %{})
    end

    test "returns error when recipient account does not exist", %{asset_a: from} do
      assert {:error, :recipient_account_not_found} =
               Engine.internal_transfer(from.id, Ecto.UUID.generate(), 100, "USD", %{})
    end

    test "returns error when sender currency does not match transfer currency", %{revenue: to} do
      eur_account =
        create_account!(%{
          name: unique_name("eur_asset"),
          type: :asset,
          currency: "EUR",
          balance: 50_000
        })

      assert {:error, :sender_currency_mismatch} =
               Engine.internal_transfer(eur_account.id, to.id, 100, "USD", %{})
    end

    test "returns error when recipient currency does not match transfer currency", %{
      asset_a: from
    } do
      eur_account =
        create_account!(%{
          name: unique_name("eur_revenue"),
          type: :revenue,
          currency: "EUR",
          balance: 0
        })

      assert {:error, :recipient_currency_mismatch} =
               Engine.internal_transfer(from.id, eur_account.id, 100, "USD", %{})
    end

    test "failed transfer does not modify any balances", %{asset_a: from, revenue: to} do
      before_from = Repository.get_account_balance(from.id)
      before_to = Repository.get_account_balance(to.id)

      {:error, :insufficient_funds} =
        Engine.internal_transfer(from.id, to.id, 999_999, "USD", %{})

      assert Repository.get_account_balance(from.id) == before_from
      assert Repository.get_account_balance(to.id) == before_to
    end

    test "stores metadata on the entry", %{asset_a: from, revenue: to} do
      meta = %{order_id: "ord_123", source: "test_suite"}
      assert {:ok, entry} = Engine.internal_transfer(from.id, to.id, 1_000, "USD", meta)
      # Multi.insert returns the struct with casted atom keys (not reloaded from DB)
      assert entry.metadata[:order_id] == "ord_123"
      assert entry.metadata[:source] == "test_suite"
    end
  end

  # ---------------------------------------------------------------------------
  # execute_split_payout/1
  # ---------------------------------------------------------------------------

  describe "execute_split_payout/1" do
    test "atomically distributes funds across multiple legs", %{
      asset_a: source,
      revenue: dest1,
      asset_b: dest2
    } do
      params = %{
        legs: [
          %{
            from_account_id: source.id,
            to_account_id: dest1.id,
            amount: 30_000,
            currency: "USD"
          },
          %{
            from_account_id: source.id,
            to_account_id: dest2.id,
            amount: 70_000,
            currency: "USD"
          }
        ],
        metadata: %{reason: "isa_split", loan_id: "loan_001"}
      }

      assert {:ok, entries} = Engine.execute_split_payout(params)
      assert length(entries) == 2
      assert Enum.all?(entries, &match?(%Entry{}, &1))

      assert Repository.get_account_balance(source.id) == 0
      assert Repository.get_account_balance(dest1.id) == 30_000
      assert Repository.get_account_balance(dest2.id) == 120_000
    end

    test "all entries in a split share the same transaction_id", %{
      asset_a: source,
      revenue: dest1,
      asset_b: dest2
    } do
      params = %{
        legs: [
          %{
            from_account_id: source.id,
            to_account_id: dest1.id,
            amount: 10_000,
            currency: "USD"
          },
          %{
            from_account_id: source.id,
            to_account_id: dest2.id,
            amount: 10_000,
            currency: "USD"
          }
        ],
        metadata: %{}
      }

      assert {:ok, [entry1, entry2]} = Engine.execute_split_payout(params)
      assert entry1.transaction_id == entry2.transaction_id
    end

    test "rolls back ALL legs atomically when one leg fails", %{
      asset_a: source,
      revenue: dest1
    } do
      before_source = Repository.get_account_balance(source.id)
      before_dest1 = Repository.get_account_balance(dest1.id)

      params = %{
        legs: [
          %{
            from_account_id: source.id,
            to_account_id: dest1.id,
            amount: 10_000,
            currency: "USD"
          },
          # Second leg has a non-existent recipient — will fail
          %{
            from_account_id: source.id,
            to_account_id: Ecto.UUID.generate(),
            amount: 10_000,
            currency: "USD"
          }
        ],
        metadata: %{}
      }

      assert {:error, _reason} = Engine.execute_split_payout(params)

      # Entire transaction rolled back — no balances changed
      assert Repository.get_account_balance(source.id) == before_source
      assert Repository.get_account_balance(dest1.id) == before_dest1
    end

    test "returns error when source has insufficient funds for combined legs", %{
      asset_a: source,
      revenue: dest1,
      asset_b: dest2
    } do
      # source.balance == 100_000, but we ask for 60k + 60k = 120k
      params = %{
        legs: [
          %{
            from_account_id: source.id,
            to_account_id: dest1.id,
            amount: 60_000,
            currency: "USD"
          },
          %{
            from_account_id: source.id,
            to_account_id: dest2.id,
            amount: 60_000,
            currency: "USD"
          }
        ],
        metadata: %{}
      }

      assert {:error, :insufficient_funds} = Engine.execute_split_payout(params)
      assert Repository.get_account_balance(source.id) == 100_000
    end

    test "returns error when a source account does not exist", %{revenue: dest1} do
      params = %{
        legs: [
          %{
            from_account_id: Ecto.UUID.generate(),
            to_account_id: dest1.id,
            amount: 1_000,
            currency: "USD"
          }
        ],
        metadata: %{}
      }

      assert {:error, :account_not_found} = Engine.execute_split_payout(params)
    end

    test "executes a single-leg split payout (degenerate case)", %{
      asset_a: source,
      revenue: dest
    } do
      params = %{
        legs: [
          %{
            from_account_id: source.id,
            to_account_id: dest.id,
            amount: 1_000,
            currency: "USD"
          }
        ],
        metadata: %{reason: "single_leg"}
      }

      assert {:ok, [entry]} = Engine.execute_split_payout(params)
      assert entry.amount == 1_000
    end
  end

  # ---------------------------------------------------------------------------
  # Property tests (StreamData) — conservation invariants
  # ---------------------------------------------------------------------------

  describe "conservation invariant: sum of balances is preserved" do
    property "total balance is unchanged across any valid transfer", %{
      asset_a: from,
      revenue: to
    } do
      check all(amount <- integer(1..99_999)) do
        before_total =
          Repository.get_account_balance(from.id) + Repository.get_account_balance(to.id)

        case Engine.internal_transfer(from.id, to.id, amount, "USD", %{prop: true}) do
          {:ok, _entry} ->
            after_total =
              Repository.get_account_balance(from.id) + Repository.get_account_balance(to.id)

            assert after_total == before_total

          {:error, :insufficient_funds} ->
            # Balance exhausted mid-property-test — that's fine; invariant still holds
            :ok
        end
      end
    end
  end

  describe "no-negative-balance invariant on asset accounts" do
    property "asset account balance never drops below 0", %{asset_a: from, revenue: to} do
      check all(amount <- integer(1..500_000)) do
        Engine.internal_transfer(from.id, to.id, amount, "USD", %{prop: true})
        balance = Repository.get_account_balance(from.id)
        assert balance >= 0
      end
    end
  end
end
