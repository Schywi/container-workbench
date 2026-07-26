# Containers Foundation

Containers Foundation is a multi-surface engineering repository. It combines a reusable container orchestration backend, infrastructure and validation layers, and three embedded product primitives: `mlops/`, `iot/`, and `web3/`.

The repo is no longer just a Go service extraction. It is a workbench of backend, platform, and domain-specific primitives that can be developed independently or carried together in one tree.

## What Is Here

- `backend/golang`: Go service for session-aware ephemeral container scheduling
- `infra`: deployment, cluster, workflow, and provisioning assets
- `test`: cluster and browser-facing end-to-end validation
- `mlops`: stateless Elixir MLOps primitive with named experiment use cases
- `iot`: Elixir/Phoenix sensor telemetry demo for ESP32-style edge nodes
- `web3`: Elixir double-entry ledger and Lightning payment primitive
- `exploratory`: preserved research surfaces that are useful context but not the main maintained product paths

## Repository Layout

```text
backend/
  golang/                  Go API and container scheduling domain
docs/
  architecture.md          cross-surface technical map
  developer-experience.md  local development and workflow guide
  exploratory-surfaces.md  preserved research surface boundaries
  iot-subtree.md           subtree maintenance notes for IoT
  web3-subtree.md          subtree maintenance notes for Web3
exploratory/
  krita/                   desktop/containerization exploration
  mlops/                   older model-serving/runtime explorations
infra/
  helm_charts/             Helm charts and ArgoCD root app assets
  terraform/               AWS and GCP infrastructure
  vagrant/                 VM-oriented setup assets
  workflows/               Ansible and Dagster operational code
iot/
  ...                      embedded IoT subtree
mlops/
  ...                      standalone MLOps primitive
test/
  e2e/k3s/                 cluster-oriented end-to-end tests
  e2e/webapp/              browser-facing end-to-end tests
web3/
  ...                      embedded Web3 subtree
```

## Technology Surfaces

- Containers backend: Go, Gin, Bun, SQLite, Redis, MinIO, Knative, Kind
- MLOps primitive: Elixir, Nx, Scholar, Bandit, MLflow, MinIO, Telemetry
- IoT primitive: Elixir, Phoenix Channels, ETS, AtomVM/ESP32-oriented firmware paths
- Web3 primitive: Elixir, Ecto, PostgreSQL, Lightning and Stripe gateway abstractions
- Platform layer: Helm, Terraform, Tilt, Playwright, Testcontainers, Terratest, Dagster, Ansible

## Capability Map

- `backend/golang` allocates or reuses runtime targets, books them to sessions, stores uploaded state, and exposes browser-facing session URLs.
- `mlops` runs synchronous ML pipelines with pluggable ingestion, experiment, and sink adapters across named demo use cases such as churn prediction, forecasting, routing, anomaly detection, and intent classification.
- `iot` ingests raw sensor telemetry over WebSockets, calibrates it in the backend, stores recent readings in ETS, and supports simulation without hardware.
- `web3` demonstrates double-entry financial flows with a swappable payment gateway layer, including a Lightning-focused simulator and a Stripe-compatible interface.
- `infra` and `test` package, provision, and validate these surfaces across local, Kubernetes, and browser-driven workflows.

## Choose Your Entry Point

- Container backend: [backend/golang/README.md](backend/golang/README.md)
- MLOps primitive: [mlops/README.md](mlops/README.md)
- IoT primitive: [iot/README.md](iot/README.md)
- Web3 primitive: [web3/README.md](web3/README.md)
- Repo-wide architecture: [docs/architecture.md](docs/architecture.md)
- Developer workflow: [docs/developer-experience.md](docs/developer-experience.md)
- Exploratory context: [docs/exploratory-surfaces.md](docs/exploratory-surfaces.md)

## Documentation Index

- [Architecture](docs/architecture.md)
- [Developer Experience](docs/developer-experience.md)
- [Exploratory Surfaces](docs/exploratory-surfaces.md)
- [Backend/Golang](backend/golang/README.md)
- [MLOps Primitive](mlops/README.md)
- [IoT Sensor Mesh](iot/README.md)
- [PolarLedger](web3/README.md)
- [IoT Subtree](docs/iot-subtree.md)
- [Web3 Subtree](docs/web3-subtree.md)

## How The Pieces Relate

The repository has two major layers.

- Platform core: `backend/`, `infra/`, and `test/` hold the reusable container orchestration, deployment, and validation surfaces.
- Product primitives: `mlops/`, `iot/`, and `web3/` are independent domain-focused modules with their own runtime assumptions, tests, and documentation.

The `exploratory/` tree is preserved for context and research continuity. It is useful for understanding prior directions, but it should not be treated as the main product path unless a specific exploration is being revived.

## Subtree Notes

`iot/` and `web3/` are vendored into this repository with `git subtree`.

- IoT subtree workflow: [docs/iot-subtree.md](docs/iot-subtree.md)
- Web3 subtree workflow: [docs/web3-subtree.md](docs/web3-subtree.md)
