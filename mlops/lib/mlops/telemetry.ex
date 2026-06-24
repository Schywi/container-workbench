defmodule MLOps.Telemetry do
  @moduledoc """
  Lightweight telemetry wrapper — extracted pattern from Shop's OpenTelemetry instrumentation.

  Wraps pipeline steps in spans. Falls back gracefully when OpenTelemetry
  is not configured (no crashes, just passes through).
  """
  @doc """
  Wrap a function call in a named span with attributes.

  If OpenTelemetry is available, emits span start/stop events.
  Otherwise the function runs normally.
  """
  def with_span(name, attributes \\ %{}, fun) when is_function(fun, 0) do
    if otel_available?() do
      do_otel_span(name, attributes, fun)
    else
      emit_telemetry(name, attributes, fun)
    end
  end

  defp otel_available? do
    Code.ensure_loaded?(:otel_tracer) and
      Application.get_env(:opentelemetry, :enabled, false)
  end

  defp do_otel_span(name, attributes, fun) do
    tracer_id = :opentelemetry
    span_ctx = :otel_tracer.start_span(tracer_id, name, %{attributes: attributes})
    :otel_tracer.set_current_span(span_ctx)

    try do
      result = fun.()
      :otel_tracer.set_status(:ok, "")
      result
    rescue
      e ->
        :otel_tracer.set_status(:error, Exception.message(e))
        reraise e, __STACKTRACE__
    after
      :otel_tracer.end_span(span_ctx)
    end
  end

  defp emit_telemetry(name, attributes, fun) do
    start = System.monotonic_time(:millisecond)
    :telemetry.execute([:mlops, :span, :start], %{time: start}, %{name: name, attributes: attributes})

    result = fun.()

    stop = System.monotonic_time(:millisecond)
    duration = stop - start
    status = :ok
    :telemetry.execute([:mlops, :span, :stop], %{duration: duration}, %{name: name, status: status})

    result
  end
end
