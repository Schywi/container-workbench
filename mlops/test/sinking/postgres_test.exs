defmodule MLOps.Sinking.PostgresTest do
  use MLOps.DataCase, async: true

  alias MLOps.Experiment.Run
  alias MLOps.Sinking.Adapters.Postgres
  alias MLOps.Repo

  describe "sink/3" do
    test "persists experiment run with metrics and tags" do
      run = %Run{
        name: "test-sink-#{System.unique_integer()}",
        status: "running",
        adapter: "nx_adapter",
        tags: ["mlops"]
      }

      metrics = %{"accuracy" => 0.95, "f1" => 0.93}
      tags = ["high_confidence", "classification"]

      :ok = Postgres.sink(run, metrics, tags)

      # Verify the record was persisted
      persisted = Repo.get_by!(Run, name: run.name)
      assert persisted.status == "completed"
      assert persisted.metrics["accuracy"] == 0.95
      assert "high_confidence" in persisted.tags
      assert "classification" in persisted.tags
      assert persisted.completed_at != nil
    end
  end
end
