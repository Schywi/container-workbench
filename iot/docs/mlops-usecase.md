# IoT Sensor Mesh → MLOps Bridge

How the IoT sensor mesh feeds into the `containers-foundation/mlops` primitive
for automated anomaly detection, predictive calibration, and model-driven alerting.

## The Missing Link

The IoT pipeline ingests raw sensor telemetry and calibrates it in-memory.
That's step one. Step two is feeding that data into an MLOps pipeline for:

1. **Anomaly detection** — is this soil moisture reading normal or a sensor fault?
2. **Calibration drift** — is the sensor's slope/offset degrading over time?
3. **Predictive alerting** — will the tank run dry in the next 6 hours?
4. **Model feedback loop** — retrain models on new data, push updated params back to edge nodes

## Architecture Bridge

```
ESP32 Edge Node                    Phoenix Backend (IoT)         MLOps Primitive
  │                                     │                           │
  ├─ DHT22 temp/hum                     │                           │
  ├─ Soil moisture ADC                  │                           │
  ├─ HC-SR04 tank level        →       SensorChannel               │
  └─ Relay                           │ Calibration                 │
                                      │ SensorStore (ETS)           │
                                      │                            │
                                      │ POST /run ←────────────────┤
                                      │   {source: "iot_sensor_csv",│
                                      │    model: "classification", │
                                      │    tags: ["iot","anomaly"]} │
                                      │                            │
                                      │ ──→ {:ok, %{               │
                                      │       metrics: %{          │
                                      │         accuracy: 0.94,     │
                                      │         precision: 0.91    │
                                      │       },                   │
                                      │       tags: ["high_conf"], │
                                      │       artifacts: [...]     │
                                      │     }}                     │
```

## Use Case: IoT Sensor Anomaly Detection

### `iot_anomaly` — Classify sensor readings as normal vs. anomalous

| Field | Value |
|---|---|
| Source | CSV export from IoT SensorStore (sensor_id, value, status, hour_of_day, day_since_deploy) |
| Model | Logistic Regression (scholar) |
| Domain Tags | `iot`, `anomaly_detection`, `sensor_health`, `predictive_maintenance` |
| Business Question | "Is this sensor reading normal, or about to fail?" |

### Input Features (from IoT pipeline)

```csv
sensor_id,value,status,hour_of_day,day_since_deploy,rolling_mean_1h,rolling_std_1h,is_fault
soil_01,49.97,ok,14,45,48.2,3.1,false
soil_01,52.10,ok,14,45,49.1,2.8,false
soil_01,95.30,out_of_range,16,46,52.4,18.7,true
soil_01,0.00,sensor_fault,16,46,null,null,true
temp_01,22.50,ok,6,30,21.8,1.2,false
temp_01,45.00,out_of_range,14,32,24.1,8.3,true
```

### Training Flow

```elixir
# 1. Export IoT data as CSV
mix run scripts/export_training_csv.exs   # SensorStore → CSV with features
# 2. Run MLOps classification
curl -X POST :4000/run \
  -H "Content-Type: application/json" \
  -d '{
    "source": "iot_sensor_csv",
    "model": "logistic_regression",
    "tags": ["iot", "anomaly_detection", "soil_moisture"]
  }'
# 3. Read results
# => {"metrics": {"accuracy": 0.94, "precision": 0.91, "recall": 0.88},
#     "tags": ["iot", "anomaly_detection", "high_confidence", "small_dataset"]}
```

### How to add this use case to `containers-foundation/mlops`

Create `lib/mlops/usecases/iot_anomaly.ex`:

```elixir
defmodule MLOps.Usecases.IotAnomaly do
  use MLOps.Usecase

  @impl true
  def config do
    %{
      source: "csv_file",
      model: "logistic_regression",
      tags: ["iot", "anomaly_detection", "sensor_health", "predictive_maintenance"],
      config: %{
        csv_path: "/tmp/iot_sensor_training.csv",
        target_column: "is_fault"
      }
    }
  end

  @impl true
  def description do
    "IoT Sensor Anomaly Detection — classify sensor readings as normal vs. " <>
    "anomalous. Uses logistic regression on engineered features: hour of day, " <>
    "days since deployment, rolling mean/std, and sensor status history."
  end
end
```

Register in `lib/mlops/usecases/registry.ex`:

```elixir
@usecases [
  MLOps.Usecases.GameAnalytics,
  MLOps.Usecases.ShopForecast,
  MLOps.Usecases.LogisticsRoute,
  MLOps.Usecases.RiskAnomaly,
  MLOps.Usecases.SentimentIntent,
  MLOps.Usecases.IotAnomaly     # ← ADD THIS
]
```

That's it. No other wiring needed. The use case is now available via:

```bash
mix mlops.run -u iot_anomaly
curl -X POST :4000/run -d '{"usecase":"iot_anomaly"}'
```

## Use Case: Calibration Drift Detection

### `iot_calibration_drift` — Detect when sensor calibration needs retuning

| Field | Value |
|---|---|
| Source | CSV with per-sensor calibration history (sensor_id, original_slope, original_offset, observed_error, days_deployed) |
| Model | Linear Regression (scholar) |
| Domain Tags | `iot`, `calibration_drift`, `sensor_lifecycle`, `maintenance_schedule` |
| Business Question | "When will this sensor's calibration drift beyond acceptable error?" |

### What it predicts

Given a sensor's deployment history, predicts expected error at N days.
If `predicted_error > max_acceptable_error`, trigger recalibration workflow.

```
sensor_id: soil_01, days_deployed: 90
→ predicted_error: 2.3%
→ max_acceptable: 3.0%
→ verdict: OK, recheck in 30 days

sensor_id: soil_01, days_deployed: 180
→ predicted_error: 4.1%
→ max_acceptable: 3.0%
→ verdict: RECALIBRATE, drift exceeding threshold
```

## Use Case: Predictive Tank Depletion

### `iot_tank_forecast` — Forecast hours until tank runs dry

| Field | Value |
|---|---|
| Source | CSV with tank level time series (tank_01, liters, hour_of_day, day_of_week, avg_flow_rate_last_6h) |
| Model | Linear Regression (scholar) |
| Domain Tags | `iot`, `time_series`, `resource_forecast`, `irrigation` |
| Business Question | "How many hours until the 500L reservoir is empty?" |

Fits linear regression to tank depletion rate with seasonal features
(hour of day, day of week). Predicts hours-to-empty.

```bash
mix mlops.run -u iot_tank_forecast
# => {"metrics": {"rmse": 0.8, "mae": 0.6},
#     "tags": ["iot", "time_series", "high_confidence", "small_dataset"]}
```

## The Feedback Loop

```
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│  ESP32 ──→ Phoenix ──→ ETS Ring Buffer                          │
│    ▲                      │                                     │
│    │                      │ CSV export                           │
│    │                      ▼                                     │
│    │              MLOps Pipeline                                 │
│    │              ├─ Ingest CSV                                  │
│    │              ├─ Train (Logistic Regression / Linear Reg)    │
│    │              ├─ Evaluate                                    │
│    │              └─ Sink → results.json                        │
│    │                      │                                     │
│    │                      │ Read results                         │
│    │                      ▼                                     │
│    └─── Update calibration params ←─── Calibration hot-reload    │
│         (future: OTA firmware update)                            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## What the `containers-foundation/mlops` Team Needs to Build

To make the `iot_anomaly` use case work, they need:

1. **CSV Ingestion adapter** — already exists: `MLOps.Ingestion.Adapters.CsvFile`
   - Just point `csv_path` to the IoT export file
   - The adapter reads CSV → features + labels

2. **The use case module** — `lib/mlops/usecases/iot_anomaly.ex`
   - 20 lines of config + description
   - Registered in `registry.ex` (1 line)

3. **Training data** — exported from the IoT pipeline
   - `scripts/export_training_csv.exs` (needs to be written on the IoT side)

## Reference: Existing MLOps Adapters

From `containers-foundation/mlops`:

| Adapter | File | Relevance to IoT |
|---|---|---|
| `Seeded` | `ingestion/adapters/seeded.ex` | Synthetic data for testing |
| `CsvFile` | `ingestion/adapters/csv_file.ex` | **Directly usable** for IoT CSV training data |
| `NxAdapter` | `experiment/adapters/nx_adapter.ex` | LogisticRegression, LinearRegression, KMeans |
| `File` | `sinking/adapters/file.ex` | Write results to disk |
| `Minio` | `sinking/adapters/minio.ex` | Store model binaries in S3/MinIO |
| `MLflow` | `sinking/adapters/mlflow.ex` | Track experiments in MLflow |
