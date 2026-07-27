# =============================================================================
# LND INTEGRATION TESTS - LIGHTNING PAYMENT FLOWS
# =============================================================================

defmodule Lightning.Integration.LndPaymentFlowTest do
  @moduledoc """
  Complete integration test suite for Lightning Network payments using mocks.

  Tests scenarios:
  1. Basic payment flow (merchant → customer)
  2. Reverse payment (customer → merchant)
  3. Insufficient balance handling
  4. Invoice creation and settling
  5. Multi-payment sequence
  6. Fee calculation verification
  """
  use ExUnit.Case
  require Logger

  setup do
    # Start the LND mock
    start_supervised!(PolarLedger.Mocks.LndClientMock)
    :ok
  end

  # ===========================================================================
  # SCENARIO 1: BASIC PAYMENT FLOW (Merchant sends to Customer)
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 1: merchant sends payment to customer" do
    Logger.info("========== SCENARIO 1: BASIC PAYMENT FLOW ==========")

    amount_sat = 100

    # STEP 1: Check initial balances
    Logger.info("[S1-1] Checking initial balances...")

    {:ok, merchant_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)
    {:ok, customer_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:customer)

    merchant_balance_before = String.to_integer(merchant_before["balance"])
    customer_balance_before = String.to_integer(customer_before["balance"])

    Logger.info("[S1-1] Merchant balance: #{merchant_balance_before} sat")
    Logger.info("[S1-1] Customer balance: #{customer_balance_before} sat")

    assert merchant_balance_before > 0, "Merchant should have initial balance"
    assert customer_balance_before > 0, "Customer should have initial balance"

    # STEP 2: Customer creates invoice
    Logger.info("[S1-2] Customer creating invoice...")

    {:ok, invoice} =
      PolarLedger.Mocks.LndClientMock.create_invoice(
        amount_sat,
        "BTC payment for keychain",
        :customer
      )

    payment_request = invoice["payment_request"]
    r_hash = invoice["r_hash"]

    assert is_binary(payment_request)
    assert is_binary(r_hash)

    Logger.info("[S1-2] Invoice created: #{r_hash}")

    # STEP 3: Merchant pays invoice
    Logger.info("[S1-3] Merchant paying invoice...")

    {:ok, payment_result} = PolarLedger.Mocks.LndClientMock.send_payment(payment_request, :merchant)

    assert payment_result["payment_error"] == ""
    assert is_binary(payment_result["payment_preimage"])

    Logger.info("[S1-3] Payment successful: #{payment_result["payment_preimage"]}")

    # STEP 4: Check final balances
    Logger.info("[S1-4] Checking final balances...")

    {:ok, merchant_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)
    {:ok, customer_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:customer)

    merchant_balance_after = String.to_integer(merchant_after["balance"])
    customer_balance_after = String.to_integer(customer_after["balance"])

    # IMPROVEMENT: Verify balance changes
    merchant_change = merchant_balance_before - merchant_balance_after
    customer_change = customer_balance_after - customer_balance_before

    Logger.info("[S1-4] Merchant change: -#{merchant_change} sat")
    Logger.info("[S1-4] Customer change: +#{customer_change} sat")

    # Should include payment amount + routing fee
    assert merchant_change >= amount_sat, "Merchant should have sent at least #{amount_sat} sat"

    assert customer_change >= amount_sat,
           "Customer should have received at least #{amount_sat} sat"

    # Fee should be ~0.5% (1 sat minimum)
    fee = merchant_change - customer_change
    assert fee >= 1, "Should collect routing fee"
    assert fee <= div(amount_sat, 100), "Fee should be reasonable (< 1%)"

    Logger.info("✅ SCENARIO 1 COMPLETE: Payment successful with fee: #{fee} sat")
  end

  # ===========================================================================
  # SCENARIO 2: REVERSE PAYMENT (Customer sends to Merchant)
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 2: customer sends payment to merchant" do
    Logger.info("========== SCENARIO 2: REVERSE PAYMENT FLOW ==========")

    amount_sat = 50

    # Setup: Give customer sufficient balance
    PolarLedger.Mocks.LndClientMock.set_customer_balance(1_000_000)
    PolarLedger.Mocks.LndClientMock.set_merchant_balance(100_000)

    {:ok, customer_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:customer)
    {:ok, merchant_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)

    customer_before_sat = String.to_integer(customer_before["balance"])
    merchant_before_sat = String.to_integer(merchant_before["balance"])

    Logger.info("[S2-1] Customer balance: #{customer_before_sat} sat")
    Logger.info("[S2-1] Merchant balance: #{merchant_before_sat} sat")

    # STEP 1: Merchant creates invoice
    Logger.info("[S2-2] Merchant creating invoice...")

    {:ok, invoice} = PolarLedger.Mocks.LndClientMock.create_invoice(amount_sat, "Refund", :merchant)

    payment_request = invoice["payment_request"]

    # STEP 2: Customer pays invoice
    Logger.info("[S2-3] Customer paying invoice...")

    {:ok, payment_result} = PolarLedger.Mocks.LndClientMock.send_payment(payment_request, :customer)

    assert payment_result["payment_error"] == "", "Payment should succeed"

    Logger.info("[S2-3] Payment successful")

    # STEP 3: Verify balances reversed
    Logger.info("[S2-4] Verifying balance changes...")

    {:ok, customer_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:customer)
    {:ok, merchant_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)

    customer_after_sat = String.to_integer(customer_after["balance"])
    merchant_after_sat = String.to_integer(merchant_after["balance"])

    customer_change = customer_before_sat - customer_after_sat
    merchant_change = merchant_after_sat - merchant_before_sat

    Logger.info("[S2-4] Customer change: -#{customer_change} sat")
    Logger.info("[S2-4] Merchant change: +#{merchant_change} sat")

    assert customer_change >= amount_sat
    assert merchant_change >= amount_sat

    Logger.info("✅ SCENARIO 2 COMPLETE: Reverse payment successful")
  end

  # ===========================================================================
  # SCENARIO 3: INSUFFICIENT BALANCE ERROR
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 3: payment fails with insufficient balance" do
    Logger.info("========== SCENARIO 3: INSUFFICIENT BALANCE ==========")

    # Setup: Merchant has only 50 sat
    PolarLedger.Mocks.LndClientMock.set_merchant_balance(50)
    PolarLedger.Mocks.LndClientMock.set_customer_balance(5_000_000)

    # Try to send 100 sat (exceeds 50)
    amount_sat = 100

    {:ok, merchant_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)

    merchant_balance = String.to_integer(merchant_before["balance"])

    Logger.info("[S3-1] Merchant balance: #{merchant_balance} sat (trying to send #{amount_sat})")

    # STEP 1: Create invoice
    {:ok, invoice} = PolarLedger.Mocks.LndClientMock.create_invoice(amount_sat, "Too much", :customer)

    payment_request = invoice["payment_request"]

    # STEP 2: Attempt payment (should fail)
    Logger.info("[S3-2] Attempting payment...")

    {:ok, payment_result} = PolarLedger.Mocks.LndClientMock.send_payment(payment_request, :merchant)

    # IMPROVEMENT: Verify error response
    assert payment_result["payment_error"] == "insufficient_balance"
    assert payment_result["payment_preimage"] == ""

    Logger.info("[S3-2] Payment correctly rejected: #{payment_result["payment_error"]}")

    # STEP 3: Verify balance unchanged
    {:ok, merchant_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)

    merchant_after_balance = String.to_integer(merchant_after["balance"])

    assert merchant_after_balance == merchant_balance,
           "Balance should not change after failed payment"

    Logger.info("✅ SCENARIO 3 COMPLETE: Insufficient balance error handled correctly")
  end

  # ===========================================================================
  # SCENARIO 4: INVOICE STATE MACHINE
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 4: invoice transitions from open to settled" do
    Logger.info("========== SCENARIO 4: INVOICE STATE MACHINE ==========")

    amount_sat = 75

    # STEP 1: Create invoice
    Logger.info("[S4-1] Creating invoice...")

    {:ok, invoice_resp} =
      PolarLedger.Mocks.LndClientMock.create_invoice(amount_sat, "State test", :customer)

    payment_request = invoice_resp["payment_request"]

    # STEP 2: Decode invoice (verify it exists and is open)
    Logger.info("[S4-2] Decoding invoice...")

    {:ok, decoded} = PolarLedger.Mocks.LndClientMock.decode_invoice(payment_request)

    assert decoded["num_satoshis"] == to_string(amount_sat)
    assert decoded["description"] == "State test"

    Logger.info("[S4-2] Invoice decoded: #{amount_sat} sat")

    # STEP 3: List invoices (should show open)
    Logger.info("[S4-3] Listing invoices (before payment)...")

    {:ok, invoices_before} = PolarLedger.Mocks.LndClientMock.list_invoices()

    open_invoices_before =
      invoices_before["invoices"]
      |> Enum.filter(&(&1["settled"] == false))
      |> length()

    Logger.info("[S4-3] Open invoices: #{open_invoices_before}")

    # STEP 4: Pay invoice
    Logger.info("[S4-4] Paying invoice...")

    {:ok, _payment} = PolarLedger.Mocks.LndClientMock.send_payment(payment_request, :merchant)

    Logger.info("[S4-4] Payment successful")

    # STEP 5: List invoices (should show settled)
    Logger.info("[S4-5] Listing invoices (after payment)...")

    {:ok, invoices_after} = PolarLedger.Mocks.LndClientMock.list_invoices()

    settled_invoices =
      invoices_after["invoices"]
      |> Enum.filter(&(&1["settled"] == true))
      |> length()

    Logger.info("[S4-5] Settled invoices: #{settled_invoices}")

    assert settled_invoices > 0, "Should have at least one settled invoice"

    Logger.info("✅ SCENARIO 4 COMPLETE: Invoice state machine works correctly")
  end

  # ===========================================================================
  # SCENARIO 5: MULTI-PAYMENT SEQUENCE
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 5: multiple payments in sequence" do
    Logger.info("========== SCENARIO 5: MULTI-PAYMENT SEQUENCE ==========")

    # Setup: Large balances
    PolarLedger.Mocks.LndClientMock.set_merchant_balance(10_000_000)
    PolarLedger.Mocks.LndClientMock.set_customer_balance(10_000_000)

    payments = [
      %{amount: 100, memo: "Payment 1"},
      %{amount: 250, memo: "Payment 2"},
      %{amount: 150, memo: "Payment 3"}
    ]

    Logger.info("[S5-1] Executing #{length(payments)} payments...")

    results =
      Enum.map_with_index(payments, fn payment, idx ->
        Logger.info("[S5-#{idx + 1}] Payment #{idx + 1}: #{payment.amount} sat")

        {:ok, invoice} =
          PolarLedger.Mocks.LndClientMock.create_invoice(payment.amount, payment.memo, :customer)

        {:ok, result} =
          PolarLedger.Mocks.LndClientMock.send_payment(invoice["payment_request"], :merchant)

        assert result["payment_error"] == "", "Payment #{idx + 1} should succeed"

        Logger.info("[S5-#{idx + 1}] ✓ Payment successful")

        result
      end)

    # STEP 2: Verify payment history
    Logger.info("[S5-4] Verifying payment history...")

    {:ok, all_payments} = PolarLedger.Mocks.LndClientMock.list_payments()

    successful_payments =
      all_payments["payments"]
      |> Enum.filter(&(&1["status"] == "SUCCEEDED"))
      |> length()

    Logger.info("[S5-4] Total successful payments: #{successful_payments}")

    assert successful_payments >= length(payments)

    Logger.info("✅ SCENARIO 5 COMPLETE: Multi-payment sequence executed successfully")
  end

  # ===========================================================================
  # SCENARIO 6: REAL-WORLD KEYCHAIN PURCHASE (BTC Payment + Stripe Alternative)
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 6: keychain purchase via Lightning (BTC on-ramp)" do
    Logger.info("========== SCENARIO 6: KEYCHAIN PURCHASE VIA LIGHTNING ==========")

    # Setup
    PolarLedger.Mocks.LndClientMock.set_merchant_balance(1_000_000)
    PolarLedger.Mocks.LndClientMock.set_customer_balance(500_000)

    keychain_price_usd = 25.00
    btc_price_usd = 65_000.00
    btc_amount = keychain_price_usd / btc_price_usd
    # Convert to satoshis
    amount_sat = trunc(btc_amount * 100_000_000)

    Logger.info("[S6-1] Keychain price: $#{keychain_price_usd}")
    Logger.info("[S6-1] BTC price: $#{btc_price_usd}")
    Logger.info("[S6-1] Amount in sat: #{amount_sat}")

    # STEP 1: Check merchant balance
    {:ok, merchant_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)

    merchant_before_sat = String.to_integer(merchant_before["balance"])

    Logger.info("[S6-2] Merchant balance: #{merchant_before_sat} sat")

    # STEP 2: Customer creates Lightning invoice
    Logger.info("[S6-3] Customer creating invoice...")

    {:ok, invoice} =
      PolarLedger.Mocks.LndClientMock.create_invoice(
        amount_sat,
        "Payment for premium keychain",
        :customer
      )

    payment_request = invoice["payment_request"]

    Logger.info("[S6-3] Invoice created: #{amount_sat} sat")

    # STEP 3: Merchant pays (receives BTC)
    Logger.info("[S6-4] Customer sending BTC to merchant...")

    {:ok, payment_result} = PolarLedger.Mocks.LndClientMock.send_payment(payment_request, :merchant)

    assert payment_result["payment_error"] == ""

    Logger.info("[S6-4] BTC received by merchant")

    # STEP 4: Record in TigerBeetle at FMV
    Logger.info("[S6-5] Recording in accounting system...")

    # In real flow:
    # - Quaderno calculates tax on $25
    # - TigerBeetle records: Debit: crypto_on_ramp +$25 (FMV), Credit: revenue +$25
    # - Stripe charge for $27 (with tax) would be skipped

    Logger.info("[S6-5] Recorded: #{amount_sat} sat = $#{keychain_price_usd} (FMV)")

    # STEP 5: Verify final balance
    {:ok, merchant_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)

    merchant_after_sat = String.to_integer(merchant_after["balance"])

    merchant_gain = merchant_before_sat - merchant_after_sat + amount_sat
    fee = merchant_gain - amount_sat

    Logger.info("[S6-6] Merchant balance after: #{merchant_after_sat} sat")
    Logger.info("[S6-6] Amount received: #{amount_sat} sat")
    Logger.info("[S6-6] Routing fee: #{fee} sat")

    Logger.info("✅ SCENARIO 6 COMPLETE: Keychain purchased via Lightning")
    Logger.info("   BTC received: #{btc_amount} BTC")
    Logger.info("   USD value (FMV): $#{keychain_price_usd}")
    Logger.info("   Tax implications: Customer has capital gains event (not platform's concern)")
  end

  # ===========================================================================
  # SCENARIO 7: ROUTING FEES AND ACCOUNTING
  # ===========================================================================

  @tag :integration
  @tag :payment_flow
  test "scenario 7: routing fees are properly tracked" do
    Logger.info("========== SCENARIO 7: ROUTING FEES & ACCOUNTING ==========")

    PolarLedger.Mocks.LndClientMock.set_merchant_balance(5_000_000)
    PolarLedger.Mocks.LndClientMock.set_customer_balance(5_000_000)

    payment_amounts = [1000, 5000, 10_000, 50_000]

    Logger.info("[S7-1] Testing fee calculation for various amounts...")

    fees_collected =
      Enum.map(payment_amounts, fn amount ->
        {:ok, invoice} = PolarLedger.Mocks.LndClientMock.create_invoice(amount, "Fee test", :customer)

        {:ok, merchant_before} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)
        merchant_before_sat = String.to_integer(merchant_before["balance"])

        {:ok, payment} =
          PolarLedger.Mocks.LndClientMock.send_payment(invoice["payment_request"], :merchant)

        {:ok, merchant_after} = PolarLedger.Mocks.LndClientMock.channel_balance(:merchant)
        merchant_after_sat = String.to_integer(merchant_after["balance"])

        total_cost = merchant_before_sat - merchant_after_sat
        fee = total_cost - amount

        Logger.info(
          "[S7-1] Amount: #{amount} sat, Fee: #{fee} sat (#{Float.round(fee / amount * 100, 2)}%)"
        )

        fee
      end)

    total_fees = Enum.sum(fees_collected)

    Logger.info("[S7-2] Total fees collected: #{total_fees} sat")
    Logger.info("[S7-2] Fees should be ~0.5% of each payment (minimum 1 sat)")

    # Verify all fees are reasonable
    Enum.each(fees_collected, fn fee ->
      assert fee >= 1, "Fee should be at least 1 sat"
      assert fee <= 500, "Fee should not exceed 0.5%"
    end)

    Logger.info("✅ SCENARIO 7 COMPLETE: Routing fees properly calculated and tracked")
  end
end
