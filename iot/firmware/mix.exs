defmodule FarmFirmware.MixProject do
  use Mix.Project

  @app :farm_firmware
  @version "0.1.0"
  @all_targets [:esp32]

  def project do
    [
      app: @app,
      version: @version,
      elixir: "~> 1.15",
      start_permanent: Mix.env() == :prod,
      deps: deps()
    ]
  end

  def application do
    [
      mod: {FarmFirmware, []},
      extra_applications: [:logger]
    ]
  end

  defp deps do
    [
      # AtomVM support libraries
      {:atomvm, github: "atomvm/atomvm"},
      # EXVM tooling for cross-compilation and flashing
      {:exvm, "~> 0.1", only: :dev, runtime: false}
    ]
  end
end
