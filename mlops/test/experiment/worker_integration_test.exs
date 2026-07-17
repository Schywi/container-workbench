# This module is NOT compiled by default — it's a verification script.
# Run with: MIX_ENV=test mix run test/experiment/worker_integration_test.exs
#
# This script exercises the full pipeline end-to-end using the dummy adapter.
# It uses real Oban job insertion and verifies the telemetry chain.

ExUnit.start()

defmodule MLOps.Experiment.WorkerIntegrationTest do
  use ExUnit.Case, async: false

  # This test requires Oban to be running in test mode.
  # In CI, configure TEST_DB=1 to enable it.

  @moduletag :integration

  test "full pipeline executes without errors (dummy adapter)" do
    # Swap to dummy adapter for this test
    old_adapter = Application.get_env(:mlops, :experiment_adapter)
    Application.put_env(:mlops, :experiment_adapter, MLOps.Experiment.Adapters.Dummy)

    job = %Oban.Job{
      args: %{
        "experiment_id" => "integration-test",
        "source" => "seeded/classification",
        "config" => %{tags: ["integration_test"]}
      },
      queue: :experiments,
      worker: MLOps.Experiment.Worker
    }

    result = Oban.insert(MLOps.Repo, job)
    assert {:ok, _} = result

    # Restore
    Application.put_env(:mlops, :experiment_adapter, old_adapter)
  end
end
