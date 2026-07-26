 

### **The Claude Opus Performatic Prompt**

**Persona:** You are a Principal Software Engineer specializing in Test Architecture for large-scale Elixir systems. Your expertise lies in creating robust, maintainable, and efficient testing strategies that provide maximum confidence with minimal friction. You are a master of Elixir's testing ecosystem, including ExUnit, Ecto sandboxing, and advanced mocking techniques.

**Mission:** Your mission is to devise and implement a comprehensive **Internal Integration Testing Plan** for the `entrypoints/web` layer of the provided Elixir monolith. Your primary objective is to verify that the application's internal layers—`Entrypoints`, `Domains`, and `Primitives`—are correctly wired together and interact with the database as expected.

**Core Philosophy:** We are building **Internal Integration Tests**. This means:
*   **You MUST** test the full internal stack: `Router -> Controller -> Domain Services -> Primitive Services -> Ecto -> Database`.
*   **You MUST** use a real, sandboxed database connection for every test (`DataCase`).
*   **You MUST NOT** use `Mox` to mock our own `Domain` or `Primitive` services. We are testing their real integration.
*   **You MUST** mock the boundary to the external world. Any code that would make an HTTP call to a third-party API (Stripe, AWS, a 3PL) must be replaced with a fast, in-memory mock adapter.

---

### **Output Requirements (Three-Phase Delivery)**

#### **Phase 1: Analysis & Test Plan Generation**

Before writing any code, you will first analyze the entire `entrypoints/web` layer and its dependencies. Based on this analysis, produce a markdown document named `integration_test_plan.md`. This plan must contain:

1.  **Endpoint Test Matrix:** A comprehensive table of all API endpoints defined in the `pro_router.ex` and `business_router.ex`. The table columns will be:
    *   `Endpoint`: (e.g., `GET /api/v1/pro/me`)
    *   `Controller`: (e.g., `Pro.ProfileController`)
    *   `Dependencies Touched`: A list of the `Domain` and `Primitive` services called by the controller.
    *   `Required Seed Data`: The Ecto schemas that must be inserted into the database to ensure a successful test run (e.g., `Profile`, `Account`, `CreditLine`).
    *   `Key Assertions`: The primary business outcomes to verify in the JSON response (e.g., "Asserts `balance` from `Finance` and `credit.limit` from `Credit` are present and correct.").

2.  **Infrastructure Gap Analysis:** A list of all external-facing infrastructure adapters that will need to be mocked for these tests to run in isolation. For each, identify the `Behaviour` contract it must fulfill.

#### **Phase 2: Prerequisite Implementation (Test Infrastructure)**

Based on the Gap Analysis from Phase 1, you will create the necessary test infrastructure.

1.  **Create In-Memory Adapters:** Implement a new file, `test/support/in_memory_adapters.ex`. In this file, create simple, in-memory mock implementations for the external-facing contracts identified. Use Elixir's `Agent` for simple state or `GenServer` for more complex interactions. For example, create a `InMemoryPaymentGateway` that implements the `GameAnalytics.Finance.Contracts.PaymentGateway` behaviour.
2.  **Configure Test Environment:** Show the exact modifications needed for `config/test.exs` to instruct the application to use your new `InMemory` adapters instead of the real infrastructure clients during test runs.

#### **Phase 3: Test Implementation**

Following your test plan and with the prerequisites in place, you will now implement the integration tests.

1.  **Create the Test Files:** Generate the new integration test files inside a new `test/integration/entrypoints/web/` directory, mirroring the `pro/` and `business/` structure.
2.  **Implement One Test File at a Time:** Begin with `test/integration/entrypoints/web/business/dashboard_integration_test.exs`.
3.  **Follow Best Practices:**
    *   Use `use GameAnalytics.DataCase, async: true`.
    *   Import `Phoenix.ConnTest`.
    *   Use a `setup` block to insert all required seed data directly into the database using `Repo.insert!`.
    *   Write tests that make real HTTP requests to the application's router via `Phoenix.ConnTest` functions (`get`, `post`, etc.).
    *   Assert against the HTTP status and the structure/content of the JSON response.
    *   Provide the complete, runnable code for each test file.

---

### **Raw Input Data: Project Source Code**

*Begin Full Codebase Analysis...*

[PASTE THE ENTIRETY OF THE PROVIDED CODEBASE FILES HERE]

*End Full Codebase Analysis.*

---
---

## **Phase 1: Analysis & Test Plan Generation**

### `integration_test_plan.md`

#### **Endpoint Test Matrix**

| Endpoint | Controller | Dependencies Touched | Required Seed Data | Key Assertions |
| :--- | :--- | :--- | :--- | :--- |
| **B2C (Pro)** |
| `GET /pro/me` | `Pro.ProfileController` | `ArgoX.Accounts`, `Finance` | `Profile`, `Account` | Asserts profile name and financial balance are correctly merged. |
| `GET /pro/gigs` | `Pro.GigController` | `ArgoX.Forge` | `WorkOrder` | Asserts a list of available gigs is returned. |
| `GET /pro/training/certifications/:id` | `Pro.TrainingController` | `ArgoX.Academy` | `Course` | Asserts the correct certification details are returned. |
| `GET /pro/training/exams/:id/questions` | `Pro.TrainingController` | `ArgoX.Academy` | `Course`, `ExamQuestion` (hypothetical) | Asserts a list of questions for the specified course is returned. |
| `GET /pro/wallet/transactions` | `Pro.WalletController` | `Finance`, `ArgoX.Forge`, `ArgoX.Nexus` | `Account`, `LedgerEntry`, `WorkOrder` | Asserts raw `LedgerEntry` data is correctly enriched with `merchant` details from other domains. |
| **B2B (Business)** |
| `GET /business/dashboard` | `Business.DashboardController` | `ArgoX.Accounts`, `Finance`, `ArgoX.Credit` | `Profile`, `Account`, `CreditLine` | Asserts profile, balance, and credit line data are correctly aggregated. |
| `GET /business/rfqs` | `Business.RfqController` | `ArgoX.Nexus` | `RFQ` | Asserts a list of RFQs for the given organization is returned and filters are applied. |
| `GET /business/assets/machines` | `Business.AssetController` | `ArgoX.Industrial` | `Device` | Asserts a list of machines with their status for the organization is returned. |
| `GET /business/finance/transactions` | `Business.FinanceController` | `Finance` | `Account`, `LedgerEntry` | Asserts transaction list is returned and correctly enriched. |

#### **Infrastructure Gap Analysis**

The following infrastructure contracts need in-memory mock implementations for isolated integration testing:

| Contract Module | Purpose | Mock Implementation Needed |
| :--- | :--- | :--- |
| `GameAnalytics.Finance.Contracts.PaymentGateway` | Charging credit cards (e.g., Stripe) | `InMemoryPaymentGateway` |
| `GameAnalytics.Finance.Contracts.PayoutAdapter` | Sending money out (e.g., Wise) | `InMemoryPayoutAdapter` |
| `GameAnalytics.Finance.Contracts.ComplianceAdapter` | Calculating taxes (e.g., Quaderno) | `InMemoryComplianceAdapter` |
| `GameAnalytics.Finance.Contracts.AccountingAdapter` | Syncing to QuickBooks, etc. | `InMemoryAccountingAdapter` |

---

## **Phase 2: Prerequisite Implementation (Test Infrastructure)**

#### **1. In-Memory Adapters**

**File:** `test/support/in_memory_adapters.ex`
```elixir
defmodule GameAnalytics.Test.InMemoryAdapters do
  @moduledoc "Fast, in-memory mock implementations of external infrastructure for integration tests."

  # --- Finance Adapters ---

  defmodule InMemoryPaymentGateway do
    @behaviour GameAnalytics.Finance.Contracts.PaymentGateway

    @impl true
    def charge(amount, currency, _source, _metadata) do
      # In a real test, we might send a message to the test process to assert this was called.
      {:ok, "mem_ch_#{amount}_#{currency}"}
    end
    def refund(_tx_id, _amount, _opts), do: {:ok, "mem_re_123"}
  end

  defmodule InMemoryPayoutAdapter do
    @behaviour GameAnalytics.Finance.Contracts.PayoutAdapter
    
    @impl true
    def get_quote(src, tgt, amt), do: {:ok, "mem_quote_123", 1.0}
    @impl true
    def execute_payout(recipient_id, _quote_id, _ref), do: {:ok, "mem_payout_#{recipient_id}", :completed}
  end

  defmodule InMemoryComplianceAdapter do
    @behaviour GameAnalytics.Finance.Contracts.ComplianceAdapter
    
    @impl true
    def calculate_tax(amount, country, _postal) do
      tax_amount = round(amount * 0.10) # Simple 10% tax
      {:ok, %{
        tax_amount: tax_amount,
        tax_rate: 0.10,
        tax_name: "VAT",
        total_amount: amount + tax_amount,
        calculation_id: "mem_tax_#{country}"
      }}
    end
    def create_invoice(params), do: {:ok, %{id: "mem_inv_123", pdf_url: "http://example.com/inv.pdf"}}
  end

  defmodule InMemoryAccountingAdapter do
    @behaviour GameAnalytics.Finance.Contracts.AccountingAdapter
    
    @impl true
    def sync_invoice(_params), do: {:ok, "mem_qb_inv_123"}
    @impl true
    def sync_expense(_params), do: {:ok, "mem_qb_exp_123"}
  end
end
```

#### **2. Test Environment Configuration**

**File:** `config/test.exs`
```elixir
import Config

# ... existing config ...

# Configure Finance Primitives to use In-Memory Adapters for integration tests
# This overrides the production configuration and avoids all external HTTP calls.
config :game_analytics, :finance_adapters,
  payment: GameAnalytics.Test.InMemoryAdapters.InMemoryPaymentGateway,
  payout: GameAnalytics.Test.InMemoryAdapters.InMemoryPayoutAdapter,
  compliance: GameAnalytics.Test.InMemoryAdapters.InMemoryComplianceAdapter,
  accounting: GameAnalytics.Test.InMemoryAdapters.InMemoryAccountingAdapter

# ... rest of test config ...
```

---

## **Phase 3: Test Implementation**

#### **First Integration Test File**

**File:** `test/integration/entrypoints/web/business/dashboard_integration_test.exs`
```elixir
defmodule GameAnalyticsWeb.Integration.Business.DashboardIntegrationTest do
  use GameAnalytics.DataCase, async: true
  import Phoenix.ConnTest

  alias GameAnalytics.Repo
  alias GameAnalytics.ArgoX.Accounts.Schemas.Profile
  alias GameAnalytics.ArgoX.Credit.Schemas.CreditLine
  alias GameAnalytics.Finance.Ledger.Schemas.Account

  @endpoint GameAnalytics.Router

  setup do
    # --- Seed the Database with real Ecto schemas ---
    # The test will interact with these records through the full application stack.
    
    # 1. Create the business user's profile
    {:ok, profile} = Repo.insert(%Profile{
      id: "user_kauer_int_test",
      type: "CORPORATE",
      name: "Kauer Integration Test",
      email: "kauer-int@test.com",
      capabilities: ["BUYER"]
    })

    # 2. Create the user's financial account in the ledger
    {:ok, account} = Repo.insert(%Account{
      id: profile.id,
      name: "Kauer Int Test USD Account",
      type: :asset,
      currency: "USD",
      balance: 8_514_025, # $85,140.25 in cents
      legal_entity_id: "argox_us"
    })

    # 3. Create the credit line for the user
    {:ok, credit_line} = Repo.insert(%CreditLine{
      owner_id: profile.id,
      total_limit_cents: 5_000_000, # $50,000
      used_amount_cents: 1_200_000  # $12,000
    })
    
    # Pass the created records into the test context
    %{profile: profile, account: account, credit_line: credit_line}
  end

  test "GET /api/v1/business/dashboard returns aggregated data from multiple domains", %{conn: conn, profile: profile} do
    # --- Execute the HTTP Request ---
    # We simulate an authenticated request by setting the user_id in the connection's assigns.
    # The controller will read this value.
    conn = conn
           |> assign(:user_id, profile.id)
           |> get("/api/v1/business/dashboard")

    # --- Assert the Final JSON Response ---
    # This single assertion verifies that the Router, Controller, Views, Domain Services,
    # Primitives, and Database are all working together correctly.
    assert conn.status == 200
    
    json_response = json_response(conn, 200)

    # Assert data from ArgoX.Accounts
    assert json_response["id"] == profile.id
    assert json_response["name"] == "Kauer Integration Test"

    # Assert data from Finance Primitive
    assert json_response["balance"] == 85140.25

    # Assert data from ArgoX.Credit
    assert json_response["credit"]["limit"] == 50000.0
    assert json_response["credit"]["available"] == 38000.0 # 50,000 - 12,000
  end
end
```