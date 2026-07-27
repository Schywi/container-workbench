 
# test/test_helper.exs

ExUnit.start()

# No need to start Mox server manually in modern Elixir/ExUnit.

defmodule GameAnalytics.TestHelpers do
  @moduledoc """
  Provides mocks and test data factories for the entire application.
  This file is the single source of truth for the testing environment's dependency injection.
  """

  # ==========================================================================
  # 1. DEFINE MOCKS FOR ALL PRIMITIVE & INFRASTRUCTURE CONTRACTS
  # ==========================================================================
  # A mock is defined for every `Contract` or `Behaviour` that separates
  # a primitive from a domain, or a primitive from an infrastructure implementation.

  # --- Primitive Contracts ---
  # These are used to test DOMAINS in isolation from the primitives they use.
  Mox.defmock(GameAnalytics.FinanceMock, for: GameAnalytics.Finance.Contract)
  Mox.defmock(GameAnalytics.SalesMock, for: GameAnalytics.Sales.Contract)
  # Note: Logistics is mostly event-driven, but if it had a direct contract, it would be here.

  # --- MLOps Primitive's Internal Contracts ---
  # These are used to test the MLOps.Worker in isolation from its infra.
  Mox.defmock(GameAnalytics.MLOps.ArtifactStoreMock, for: GameAnalytics.Primitives.MLOps.Contracts.ArtifactStore)
  Mox.defmock(GameAnalytics.MLOps.ExperimentTrackerMock, for: GameAnalytics.Primitives.MLOps.Contracts.ExperimentTracker)

  # --- Logistics Primitive's Internal Contracts ---
  # Used to test Logistics services (Router, Worker) in isolation from infra.
  Mox.defmock(GameAnalytics.Logistics.ShippingCarrierMock, for: GameAnalytics.Logistics.Contracts.ShippingCarrier)
  Mox.defmock(GameAnalytics.Logistics.DemandOracleMock, for: GameAnalytics.Logistics.Contracts.DemandOracle)
  Mox.defmock(GameAnalytics.Logistics.PodCarrierMock, for: GameAnalytics.Logistics.Contracts.PrintOnDemandCarrier)

  # --- Finance Primitive's Internal Contracts ---
  # Used to test the Finance.Service in isolation from infra.
  Mox.defmock(GameAnalytics.Finance.PaymentGatewayMock, for: GameAnalytics.Finance.Contracts.PaymentGateway)
  Mox.defmock(GameAnalytics.Finance.ComplianceAdapterMock, for: GameAnalytics.Finance.Contracts.ComplianceAdapter)
  Mox.defmock(GameAnalytics.Finance.PayoutAdapterMock, for: GameAnalytics.Finance.Contracts.PayoutAdapter)
  Mox.defmock(GameAnalytics.Finance.AccountingAdapterMock, for: GameAnalytics.Finance.Contracts.AccountingAdapter)
  Mox.defmock(GameAnalytics.Finance.LedgerAdapterMock, for: GameAnalytics.Finance.Contracts.LedgerAdapter)
 

  # ==========================================================================
  # 2. CONFIGURE THE APPLICATION ENVIRONMENT FOR TESTS
  # ==========================================================================
  # This section uses `Application.put_env` to tell the application to use the
  # MOCKS defined above whenever it looks for a dependency. This is the core
  # of our dependency injection strategy for testing.

  # --- Configure Domain-Level Dependencies ---
  # When a Domain service (e.g., ArgoX.Procurement) asks for a primitive, give it the mock.
  Application.put_env(:game_analytics, :finance_contract, GameAnalytics.FinanceMock)
  Application.put_env(:game_analytics, :sales_contract, GameAnalytics.SalesMock)

  # --- Configure MLOps Primitive's Adapter Dependencies ---
  # When the MLOps.Worker runs, it will use these mocks instead of real infra.
  Application.put_env(:game_analytics, :ml_ops_adapters, [
    artifact_store: GameAnalytics.MLOps.ArtifactStoreMock,
    experiment_tracker: GameAnalytics.MLOps.ExperimentTrackerMock
  ])

  # --- Configure Logistics Primitive's Adapter Dependencies ---
  # When Logistics services run, they will use these mocks.
  Application.put_env(:game_analytics, :logistics_adapters, [
    shipping_carriers: %{ # Default mapping for the Gateway
      "warehouse_dubai" => GameAnalytics.Logistics.ShippingCarrierMock,
      "warehouse_usa" => GameAnalytics.Logistics.ShippingCarrierMock
    },
    print_on_demand: GameAnalytics.Logistics.PodCarrierMock,
    demand_oracle: GameAnalytics.Logistics.DemandOracleMock,
    sourcing_agent: nil # Or a mock if needed
  ])

  # --- Configure Finance Primitive's Adapter Dependencies ---
  # When the Finance.Service runs, it will use these mocks instead of real infra.
  Application.put_env(:game_analytics, :finance_adapters, %{
    payment: GameAnalytics.Finance.PaymentGatewayMock,
    payout: GameAnalytics.Finance.PayoutAdapterMock,
    accounting: GameAnalytics.Finance.AccountingAdapterMock,
    compliance: GameAnalytics.Finance.ComplianceAdapterMock,
    finance: GameAnalytics.Finance.LedgerAdapterMock
  })

 

  # ==========================================================================
 

end

# Make sure to start ExUnit
ExUnit.start() 