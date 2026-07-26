defmodule SensorAppWeb.ChannelCase do
  use ExUnit.CaseTemplate

  using do
    quote do
      use Phoenix.ChannelTest
      @endpoint SensorAppWeb.Endpoint
    end
  end
end
