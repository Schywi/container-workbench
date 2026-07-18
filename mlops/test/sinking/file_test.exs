defmodule MLOps.Sinking.FileTest do
  use ExUnit.Case, async: true

  alias MLOps.Sinking.Adapters.File

  setup do
    tmp = Path.join(System.tmp_dir!(), "mlops_test_#{System.unique_integer()}")
    Application.put_env(:mlops, :sink_output_dir, tmp)
    on_exit(fn -> File.rm_rf!(tmp) end)
    {:ok, dir: tmp}
  end

  test "sink/3 writes run.json and model binary" do
    run_data = %{
      id: "test-123",
      model_type: "logistic_regression",
      model_binary: "fake_binary_data",
      params: %{"coeff" => [1.0, 2.0]}
    }

    metrics = %{"accuracy" => 0.95}
    tags = ["high_confidence", "demo"]

    {:ok, [ref]} = File.sink(run_data, metrics, tags)

    assert ref =~ "file://"
    assert ref =~ "test-123"

    # Verify files exist
    dir = ref |> String.replace_prefix("file://", "")
    assert File.exists?(Path.join(dir, "run.json"))
    assert File.exists?(Path.join(dir, "model.safetensors"))

    # Verify JSON content
    {:ok, json} = File.read(Path.join(dir, "run.json"))
    decoded = Jason.decode!(json)

    assert decoded["id"] == "test-123"
    assert decoded["model_type"] == "logistic_regression"
    assert decoded["metrics"]["accuracy"] == 0.95
    assert "high_confidence" in decoded["tags"]
  end
end
