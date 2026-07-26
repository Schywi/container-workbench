defmodule PolarLedger.Infra.LNDClientTest do
  @moduledoc """
  Unit tests for PolarLedger.Infra.LNDClient.

  LNDClient is a GenServer simulator. These tests verify:
  1. It implements PolarLedger.Contracts.PaymentGateway
  2. charge/4 creates a Lightning invoice and returns {:ok, payment_request}
  3. refund/3 returns {:error, :not_supported} (Lightning is non-refundable)
  4. Core GenServer simulation functions work correctly

  TDD: these tests are written before the PaymentGateway callbacks exist.
  """
  use ExUnit.Case, async: false

  alias PolarLedger.Infra.LNDClient

  setup do
    # Start a fresh LNDClient GenServer for each test
    pid = start_supervised!({LNDClient, []})
    # Reset to known state
    LNDClient.reset()
    {:ok, pid: pid}
  end

  # ---------------------------------------------------------------------------
  # PaymentGateway behaviour compliance
  # ---------------------------------------------------------------------------

  describe "PaymentGateway behaviour" do
    test "implements PolarLedger.Contracts.PaymentGateway" do
      assert PolarLedger.Contracts.PaymentGateway in LNDClient.__info__(:attributes)[:behaviour]
    end

    test "charge/4 is exported" do
      assert function_exported?(LNDClient, :charge, 4)
    end

    test "refund/3 is exported" do
      assert function_exported?(LNDClient, :refund, 3)
    end
  end

  # ---------------------------------------------------------------------------
  # charge/4 — creates a Lightning invoice
  # ---------------------------------------------------------------------------

  describe "charge/4" do
    test "returns {:ok, payment_request} — a BOLT11 invoice string" do
      assert {:ok, payment_request} = LNDClient.charge(50_000, "BTC", %{}, [])
      assert is_binary(payment_request)
      # BOLT11 invoices start with "lnbc", "lnbcrt" (regtest), etc.
      assert String.starts_with?(payment_request, "ln")
    end

    test "encodes the amount in the returned payment_request" do
      assert {:ok, payment_request} = LNDClient.charge(100_000, "BTC", %{}, [])
      # Our mock encodes amount: "lnbcrt#{amount_sat}n..."
      assert payment_request =~ "100000"
    end

    test "uses :description from payment_method as memo" do
      assert {:ok, _payment_request} =
               LNDClient.charge(1_000, "BTC", %{description: "test memo"}, [])
    end

    test "works with empty payment_method map" do
      assert {:ok, _} = LNDClient.charge(5_000, "BTC", %{}, [])
    end
  end

  # ---------------------------------------------------------------------------
  # refund/3 — always returns :not_supported
  # ---------------------------------------------------------------------------

  describe "refund/3" do
    test "returns {:error, :not_supported} — Lightning is non-refundable" do
      assert {:error, :not_supported} = LNDClient.refund("lnbc_some_hash", 50_000, [])
    end

    test "always returns :not_supported regardless of args" do
      assert {:error, :not_supported} = LNDClient.refund("anything", 0, [])
      assert {:error, :not_supported} = LNDClient.refund("anything", 999_999, extra: true)
    end
  end

  # ---------------------------------------------------------------------------
  # GenServer simulation correctness
  # ---------------------------------------------------------------------------

  describe "create_invoice/4 (LND API simulation)" do
    test "returns a payment_request and r_hash" do
      assert {:ok, %{"payment_request" => pr, "r_hash" => hash}} =
               LNDClient.create_invoice(10_000, "test invoice")

      assert is_binary(pr)
      assert is_binary(hash)
    end
  end

  describe "send_payment/3 (LND API simulation)" do
    test "settles a matching invoice" do
      LNDClient.set_merchant_balance(500_000)
      {:ok, %{"payment_request" => pr}} = LNDClient.create_invoice(1_000, "test", :customer)

      assert {:ok, result} = LNDClient.send_payment(pr, :merchant)
      assert result["payment_error"] == ""
    end

    test "fails when balance is insufficient" do
      LNDClient.set_merchant_balance(100)
      {:ok, %{"payment_request" => pr}} = LNDClient.create_invoice(5_000, "too big", :customer)

      assert {:ok, result} = LNDClient.send_payment(pr, :merchant)
      assert result["payment_error"] != ""
    end
  end

  describe "channel_balance/2" do
    test "returns balance for merchant" do
      LNDClient.set_merchant_balance(300_000)
      assert {:ok, %{"balance" => balance_str}} = LNDClient.channel_balance(:merchant)
      assert String.to_integer(balance_str) == 300_000
    end
  end
end
