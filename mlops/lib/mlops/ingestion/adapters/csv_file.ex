defmodule MLOps.Ingestion.Adapters.CsvFile do
  @moduledoc """
  Reads tabular data from a CSV file on disk or from MinIO/S3.

  Uses Nx to parse numeric columns into tensors.
  Expects the last column to be the label (target).
  """
  @behaviour MLOps.Ingestion.Contract

  @impl true
  def receive(path, _config) do
    content = File.read!(path)
    parse_csv(content, path)
  end

  defp parse_csv(content, path) do
    lines =
      content
      |> String.split("\n", trim: true)
      |> Enum.reject(&(String.trim(&1) == ""))

    [_header | rows] = lines

    parsed =
      rows
      |> Enum.map(fn row ->
        row
        |> String.split(",", trim: true)
        |> Enum.map(&String.trim/1)
        |> Enum.map(&parse_numeric/1)
      end)
      |> Enum.reject(&is_nil/1)

    n = length(parsed)
    n_features = length(hd(parsed)) - 1

    features =
      parsed
      |> Enum.map(fn row -> Enum.slice(row, 0, n_features) end)
      |> List.flatten()
      |> Nx.tensor()
      |> Nx.reshape({n, n_features})
      |> Nx.as_type(:f32)

    labels =
      parsed
      |> Enum.map(fn row -> List.last(row) end)
      |> Nx.tensor()
      |> Nx.as_type(:f32)

    %{
      features: features,
      labels: labels,
      metadata: %{source: "csv_file", path: path, samples: n, features: n_features}
    }
  end

  defp parse_numeric(str) do
    case Float.parse(str) do
      {num, ""} -> num
      _ -> nil
    end
  end
end
