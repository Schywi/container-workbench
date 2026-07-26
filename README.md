# Containers Foundation

This repository extracts the reusable backend, infrastructure, and end-to-end workflow layers from the original codebase.

It keeps the parts that are reusable in another project:
- a Go backend that schedules and tracks ephemeral containers/pods
- infrastructure code for local development and cloud/Kubernetes deployment
- end-to-end test harnesses for cluster and browser flows
- an embedded `iot/` subtree for the standalone IoT codebase when it needs to travel with this repo
- an embedded `web3/` subtree for the standalone Web3 codebase when it needs to travel with this repo

## Why This Exists

The original codebase mixed product-specific language, frontend concerns, and several experiments into the same history.
This repository is the first cleanup pass around the reusable core:
- container scheduling and session tracking
- object storage upload flow
- Knative/Kind/Kubernetes infrastructure helpers
- infrastructure-as-code and delivery workflows
- end-to-end coverage for infrastructure-backed flows

It is intentionally narrower than the parent repo, but it is still a multi-context system rather than a single Go service.

## Repository Layout

```text
backend/
  golang/                  Go API and container scheduling domain
exploratory/
  krita/                   legacy desktop containerization experiment
  mlops/                   model-serving and runtime exploration
infra/
  helm_charts/             Helm assets for cluster deployment
  terraform/               Cloud infrastructure for AWS and GCP
  vagrant/                 Local VM-oriented setup assets
  workflows/               Runtime workflow code (Ansible, Dagster)
test/
  e2e/k3s/                 Cluster-oriented end-to-end tests
  e2e/webapp/              Browser-driven end-to-end test harness
iot/
  ...                      subtree import of the standalone IoT repository
web3/
  ...                      subtree import of the standalone Web3 repository
.github/
  workflows/               GitHub Actions workflows
docs/
  developer-experience.md  local development and toolkit guide
  iot-subtree.md           subtree maintenance notes for the embedded IoT repo
  web3-subtree.md          subtree maintenance notes for the embedded Web3 repo
```

## Stack

- Go 1.23
- Gin
- Bun + SQLite
- Redis-backed HTTP sessions
- MinIO
- Knative
- Kind
- Tilt
- Terraform
- Helm
- Playwright/Testcontainers/Terratest
- Python runtime experiments for GUI and inference workloads

## Capabilities

- schedule or reuse ephemeral containers/pods through a Go backend
- persist session lifecycle and uploaded state
- issue presigned upload URLs for object storage flows
- expose browser-facing session URLs through an iframe bootstrap route
- package backend and supporting services with Helm
- provision cloud infrastructure with Terraform for AWS and GCP
- validate cluster packaging with k3s/Testcontainers and browser integration with Playwright
- support multiple local-dev modes: backend-only, Compose, Tilt, Kind, and k3s
- preserve exploratory runtime work without mixing it into the maintained backend

## Documentation Index

- [Developer Experience](docs/developer-experience.md)
- [Exploratory Surfaces](docs/exploratory-surfaces.md)
- [IoT Subtree](docs/iot-subtree.md)
- [Web3 Subtree](docs/web3-subtree.md)

## System Map

```text
browser / frontend shell
  -> Go backend
     -> Redis session middleware
     -> Bun/SQLite session records
     -> MinIO presigned uploads
     -> Knative service creation
     -> optional completion hook

infra/
  -> Helm charts
  -> Terraform
  -> ArgoCD root app
  -> Ansible + Dagster workflow code

test/
  -> k3s cluster validation
  -> Playwright browser harness
```

## Architecture

This repository is a multi-context extraction centered on local development and container-oriented orchestration.

The current tree keeps four cooperating surfaces:
- `backend/golang`: the Go API and scheduling logic
- `exploratory`: preserved desktop and model-serving experiments
- `infra`: the deployment, cluster, workflow, and packaging assets
- `test`: cluster and browser-facing end-to-end harnesses
- `iot`: subtree-imported standalone IoT repository
- `web3`: subtree-imported standalone Web3 repository

## Runtime Topology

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

## Backend Flow

The preserved domain is `containers`.

Relevant files:
- [main.go](backend/golang/internals/entities/containers/cmd/main.go)
- [route.go](backend/golang/internals/entities/containers/route.go)
- [handler.go](backend/golang/internals/entities/containers/handler.go)
- [views.go](backend/golang/internals/entities/containers/views.go)
- [service.go](backend/golang/internals/entities/containers/service.go)
- [repository.go](backend/golang/internals/entities/containers/repository.go)

### Request Flow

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

The scheduling model is simple and local-development friendly:
- keep a table of available container runtimes
- reuse an available container when possible
- create a new Knative service when none is available
- claim the container by updating availability status transactionally
- create a `Session` row and matching `SessionData` row in the same booking transaction

This is implemented in [repository.go](backend/golang/internals/entities/containers/repository.go).

## Infrastructure Strategy

The `infra` tree is not auxiliary. It is part of the extracted developer experience.

### Helm

Key charts:
- [backend](infra/helm_charts/charts/backend)
- [rootapp](infra/helm_charts/charts/rootapp)
- [argocd](infra/helm_charts/charts/argocd)
- [dagster](infra/helm_charts/charts/dagster)

The backend chart includes:
- Deployment
- Service
- Ingress
- Redis and Postgres support manifests

The root app chart composes ArgoCD `Application` resources that point back into this repo.

### Network Exposure

Ingress hosts currently show the intended local routing model:
- `argocd.localhost`
- `dagster.localhost`
- `backend.localhost`

See [ingress.yaml](infra/helm_charts/charts/backend/templates/ingress.yaml).

### Terraform

Terraform is split across:
- [aws](infra/terraform/aws)
- [gcp](infra/terraform/gcp)

This repo is not only “app code plus deployment YAML.” It carries the cloud provisioning layer too.

### Operational Workflows

Runtime workflow code lives under:
- [ansible](infra/workflows/ansible)
- [dagster](infra/workflows/dagster)

## Developer Experience Surfaces

The extraction still supports multiple development styles:

```text
1. Backend-only iteration
   -> Go API
   -> local MinIO / Redis / SQLite assumptions

2. Compose-oriented local stack
   -> redis
   -> postgres
   -> backend_golang
   -> excalidraw

3. Kubernetes/Tilt iteration
   -> backend/golang/Tiltfile
   -> infra/Tiltfile

4. Cluster validation
   -> test/e2e/k3s
   -> Helm rendering + kubeconform + testcontainers/k3s

5. Browser-facing validation
   -> test/e2e/webapp
   -> Playwright against a backend service endpoint
```
 

## Runtime Surfaces

### Backend

The backend currently exposes one preserved domain: `containers`.

That domain is responsible for:
- creating or reusing an available container
- booking it for a session window
- persisting session metadata and uploaded scene/container state
- notifying an optional completion hook after the session is saved

The important backend code is under `backend/golang/internals/entities/containers` and the reusable infra adapters live under `backend/golang/internals/infra`.

### Infrastructure

The `infra` tree is part of the extracted platform story:
- Helm charts
- Terraform modules
- local orchestration files
- operational workflows for Ansible and Dagster

### Tests

The test tree is split by execution style:
- `test/e2e/k3s` validates cluster-oriented flows
- `test/e2e/webapp` keeps a browser harness for end-to-end interaction tests
 
## Local Development

Backend-specific setup is documented in `backend/golang/README.md`.

Common commands:

```bash
cd backend/golang
go test ./...
```

```bash
cd test/e2e/k3s
go test ./...
```

## CI and Automation

GitHub Actions now live in `.github/workflows`.

Those workflows cover:
- backend image builds
- infrastructure validation and cost estimation
- Terraform deployment flows
- operational automation experiments that were previously stranded under `infra/github_actions`
