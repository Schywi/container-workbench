## Architecture

This repository is a multi-context extraction centered on local development and container-oriented orchestration.

The current tree keeps three cooperating surfaces:
- `backend/golang`: the Go API and scheduling logic
- `infra`: the deployment, cluster, workflow, and packaging assets
- `test`: cluster and browser-facing end-to-end harnesses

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
- [main.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/cmd/main.go)
- [route.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/route.go)
- [handler.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/handler.go)
- [views.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/views.go)
- [service.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/service.go)
- [repository.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/repository.go)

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

The scheduling model is simple and local-dev friendly:
- keep a table of available container runtimes
- reuse an available container when possible
- create a new Knative service when none is available
- claim the container by updating availability status transactionally
- create a `Session` row and matching `SessionData` row in the same booking transaction

This is implemented in [repository.go](/mnt/DATA/development/containers-foundation/backend/golang/internals/entities/containers/repository.go).

## Infrastructure Strategy

The `infra` tree is not auxiliary. It is part of the extracted developer experience.

### Helm

Key charts:
- [backend](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/backend)
- [rootapp](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/rootapp)
- [argocd](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/argocd)
- [dagster](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/dagster)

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

See [ingress.yaml](/mnt/DATA/development/containers-foundation/infra/helm_charts/charts/backend/templates/ingress.yaml).

### Terraform

Terraform is split across:
- [aws](/mnt/DATA/development/containers-foundation/infra/terraform/aws)
- [gcp](/mnt/DATA/development/containers-foundation/infra/terraform/gcp)

This repo is not only “app code plus deployment YAML.” It carries the cloud provisioning layer too.

### Operational Workflows

Runtime workflow code lives under:
- [ansible](/mnt/DATA/development/containers-foundation/infra/workflows/ansible)
- [dagster](/mnt/DATA/development/containers-foundation/infra/workflows/dagster)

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
 