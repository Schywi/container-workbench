defmodule PolarLedger.Infra.LND.Helpers do
  @moduledoc false

  @doc "Generates a random 32-byte hash, base64 encoded — simulates a payment hash."
  def generate_random_hash do
    :crypto.strong_rand_bytes(32)
    |> Base.encode64()
  end

  @doc "Generates a random 32-byte preimage, hex encoded — simulates proof of payment."
  def generate_random_preimage do
    :crypto.strong_rand_bytes(32)
    |> Base.encode16(case: :lower)
  end

  @doc "Generates a simplified BOLT11 payment request string for the given amount."
  def generate_payment_request(amount_sat, _memo) do
    "lnbcrt#{amount_sat}n1p5jy4gtpp5eykrt2aa66j2tk8avs2danr3vgjd0z0ty54utv83wzeqt528gu0sdqu2pshjmt9de6zqenvdamjqar9wd6qcqzzsxqrrsssp5jdmkusmy7tmd9xzv2t7ggjm7tj6nhx2t3j4hjtasnhc7lj9hhvas9qxpqysgq3q0s63klna426vxn4avmeup8vk9krdx5w9lzsfhqcfpyxj236v7kecwqelrj84pdqvqmk6swujmrkgu79xypclcc3dtws4v2g0apv5qqhz46wj"
  end
end
