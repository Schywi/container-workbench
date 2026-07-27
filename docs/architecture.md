## Architecture

This repository is a multi-surface system rather than a single application. It combines a reusable container orchestration backend, platform infrastructure, validation harnesses, exploratory context, and three domain primitives: `mlops`, `iot`, and `web3`.

## Surface Map

The current tree keeps seven major surfaces:

- `backend/golang`: Go API and container scheduling logic
- `infra`: deployment, cluster, workflow, and provisioning assets
- `test`: cluster and browser-facing end-to-end harnesses
- `mlops`: stateless Elixir MLOps primitive
- `iot`: Elixir/Phoenix sensor telemetry primitive
- `web3`: Elixir Lightning and ledger primitive
- `exploratory`: preserved research surfaces for context and future extraction

## Platform Core

The reusable platform core is still centered on the `containers` backend plus the infrastructure and validation layers around it.

### Runtime Topology

```text
browser / frontend shell
  |
  | POST /container/
  v
Go backend (Gin)
  |
  +--> session middleware (Redis-backed cookie store)
  +--> container booking service
  |      |
  |      +--> Bun / SQLite session records
  |      +--> MinIO presigned uploads
  |      +--> Knative service creation/deletion
  |      +--> completion hook HTTP callback
  |
  +--> HTML iframe bootstrap for the scheduled container URL
         |
         v
     scheduled pod/container workload
```

### Backend Flow

The preserved backend business domain is `containers`.

Relevant files:

- [main.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/cmd/main.go)
- [route.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/route.go)
- [handler.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/handler.go)
- [views.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/views.go)
- [service.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/service.go)
- [repository.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/repository.go)

```text
GET/POST /container/
  -> session middleware creates or reuses session cookie
  -> views.GetSession()
  -> service.GenerateKnativeServiceName()
  -> service.AssignPodToSession()
  -> repository.CheckAvailableContainer()
     or repository.CreateContainer()
  -> repository.BookContainer() in transaction
  -> HTML iframe returned with scheduled service URL
```

```text
POST /container/presigned-upload
  -> handler.PutPresignedURL()
  -> service.PutPresignedURL()
  -> repository.PutPresignedURL()
  -> MinIO presigned PUT URL
```

```text
POST /container/save
  -> handler.SaveSessionData()
  -> service.ProcessSessionData()
  -> repository.FindSessionBySessionID()
  -> repository.WithTx(...)
       -> repository.InsertSessionData() or UpdateSessionData()
       -> repository.UpdateSessionCompletion()
  -> optional completion hook POST /process
```

### Scheduling Strategy

The scheduling model is intentionally local-development friendly:

- keep a table of available container runtimes
- reuse an available container when possible
- create a new Knative service when none is available
- claim the container by updating availability transactionally
- persist the `Session` and `SessionData` rows within the same booking flow

This logic is implemented in [repository.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/repository.go).

## Embedded Product Primitives

The repository now carries three standalone domain primitives alongside the platform core.

### MLOps Primitive

`mlops/` is a stateless Elixir ML pipeline surface built around three swappable contracts: ingestion, experiment, and sinking.

```text
MLOps.run(usecase: :name)
  -> Ingestion.receive(source)
  -> Experiment.run(dataset, config)
  -> Experiment.evaluate(run, data)
  -> Auto-tag
  -> Sinking.sink(run, metrics, tags)
```

Key traits:

- synchronous, sequential execution
- pure Elixir/Nx-oriented modeling path
- optional sinks for filesystem, MinIO/S3, and MLflow
- named demo use cases for analytics, forecasting, routing, anomaly detection, and intent classification

Primary doc: [mlops/README.md](/mnt/DATA/development/containers-foundation/mlops/README.md)

### IoT Primitive

`iot/` is a minimal Elixir/Phoenix telemetry demo focused on ingesting, calibrating, and broadcasting edge sensor readings.

```text
ESP32 edge node
  -> Phoenix SensorChannel
  -> Calibration
  -> ETS-backed SensorStore
  -> PubSub broadcast to clients
```

Key traits:

- WebSocket ingest path
- backend-side isolation of raw sensor values
- ETS ring buffer with TTL sweep
- simulation path that proves the protocol without hardware
- multiple firmware paths sharing the same wire contract

Primary doc: [iot/README.md](/mnt/DATA/development/containers-foundation/iot/README.md)

### Web3 Primitive

`web3/` is an Elixir financial primitive centered on a double-entry ledger and a gateway abstraction that can target Lightning or Stripe-style flows.

```text
Finance.Service
  -> PaymentGateway behaviour
     -> LNDClient
     -> StripeClient
  -> Ledger.Engine
  -> immutable entry persistence
```

Key traits:

- behaviour-based gateway swapping
- double-entry invariants enforced through the ledger layer
- Lightning-focused simulation path
- PostgreSQL-backed persistence through Ecto

Primary doc: [web3/README.md](/mnt/DATA/development/containers-foundation/web3/README.md)

## Infrastructure Strategy

The `infra` tree is a first-class architectural surface, not auxiliary scaffolding.

### Helm And ArgoCD

Key charts:

- [backend](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/backend)
- [rootapp](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/rootapp)
- [argocd](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/argocd)
- [dagster](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/dagster)

The backend chart packages:

- Deployment
- Service
- Ingress
- Redis and Postgres support manifests

The root app chart composes ArgoCD `Application` resources that point back into this repository.

### Provisioning

Terraform is split across:

- [aws](/mnt/DATA/development/containers-foundation/infra/terraform/aws)
- [gcp](/mnt/DATA/development/containers-foundation/infra/terraform/gcp)

### Operational Workflows

Workflow automation lives under:

- [ansible](/mnt/DATA/development/containers-foundation/infra/workflows/ansible)
- [dagster](/mnt/DATA/development/containers-foundation/infra/workflows/dagster)

## Validation Surfaces

The repository validates behavior through multiple execution styles.

- `test/e2e/k3s`: cluster-oriented validation using Helm rendering, kubeconform, and k3s/testcontainers-style flows
- `test/e2e/webapp`: browser-facing validation using Playwright against a running backend endpoint
- `backend/golang`: unit and package-level Go backend validation
- `mlops`, `iot`, `web3`: domain-local test suites inside each primitive

## Developer Experience Modes

The repository supports several different development modes depending on the surface you are changing.

```text
1. Backend-only iteration
   -> Go API
   -> local MinIO / Redis / SQLite assumptions

2. Compose-oriented local stack
   -> redis
   -> postgres
   -> backend_golang
   -> related support services

3. Kubernetes/Tilt iteration
   -> backend/golang/Tiltfile
   -> infra/Tiltfile

4. Cluster validation
   -> test/e2e/k3s
   -> Helm rendering + kubeconform + cluster tests

5. Browser-facing validation
   -> test/e2e/webapp
   -> Playwright against a backend service endpoint

6. Primitive-local iteration
   -> mlops/
   -> iot/
   -> web3/
```

## Exploratory Context

`exploratory/` preserves prior research and experimental surfaces that still provide architectural context:

- desktop/containerization work under `exploratory/krita`
- older MLOps-related exploration under `exploratory/mlops`

These directories are intentionally kept visible so future extraction or comparison work is grounded in the repo history, but they should not be confused with the main maintained product paths.
