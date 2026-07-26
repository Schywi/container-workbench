defmodule PolarLedger.TestHelpers do
  @doc """
  Polls the given function until it returns successfully or the timeout is reached.
  Default timeout is 500ms with 10ms intervals.
  """
  def assert_eventually(fun, timeout \\ 500, interval \\ 10) do
    do_assert_eventually(fun, timeout, interval)
  end

  defp do_assert_eventually(fun, timeout, interval) do
    fun.()
  rescue
    error ->
      if timeout > 0 do
        :timer.sleep(interval)
        do_assert_eventually(fun, timeout - interval, interval)
      else
        reraise error, __STACKTRACE__
      end
  end
end
