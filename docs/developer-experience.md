## Developer Experience

This repository supports several local-development entry points. They are complementary, not redundant.

## Modes

### 1. Backend Unit and Integration Loop

Use this when iterating on Go logic and connector seams.

Path:
- [backend/golang](../backend/golang)

Core command:

```bash
cd backend/golang
/usr/local/go/bin/go test ./...
```

### 2. Compose-Based Local Services

Use this when you want local infrastructure dependencies without a full Kubernetes flow.

File:
- [docker-compose.yaml](../infra/docker-compose.yaml)

Services defined there:
- `redis`
- `postgres`
- `backend_golang`
- `excalidraw`

What this gives you:
- Redis-backed session store
- Postgres service for app/database scenarios
- backend container runtime
- browser-side workload support through the legacy `excalidraw` service container

### 3. Tilt + Kubernetes-Oriented Iteration

There are two Tilt entry points:
- [Tiltfile](../backend/golang/Tiltfile)
- [Tiltfile](../infra/Tiltfile)

The backend Tiltfile focuses on:
- building `Dockerfile.containers`
- syncing Go source for live iteration
- applying the container entity Kubernetes manifest

The infra Tiltfile acts as a broader orchestration surface and references additional cluster workflows.

### 4. Kind Helpers

Relevant code:
- [helper.go](../backend/golang/internals/infra/kind/helper.go)
- [tmux.go](../backend/golang/internals/infra/kind/tmux.go)

This layer exists for local cluster lifecycle management:
- create/load cluster configs
- export kubeconfig
- apply manifests and run follow-up steps
- open tmux sessions for cluster inspection

### 5. k3s End-to-End Validation

Path:
- [test/e2e/k3s](../test/e2e/k3s)

This suite covers:
- rendering Helm charts
- validating Kubernetes manifests
- copying rendered manifests into a k3s container
- browser and service-level validation around the cluster

It is the closest thing in the repository to "does the packaged stack actually boot coherently?"

### 6. Browser Harness

Path:
- [test/e2e/webapp](../test/e2e/webapp)

This suite is not the frontend application itself. It is a browser-facing verification harness.

What it demonstrates:
- request/response behavior expected by a browser client
- hostname mapping to the backend endpoint
- carousel/session-style interaction assumptions inherited from the original system

That makes it useful for documenting integration expectations even after product-specific code was removed.

## Key Environment Assumptions

Common variables visible in the codebase:
- `CONTAINER_SERVICE_URL`
- `MINIO_INTERNAL_ENDPOINT`
- `MINIO_EXTERNAL_ENDPOINT`
- `MINIO_ACCESS_KEY`
- `MINIO_SECRET_KEY`
- `REDIS_ADDR`
- `POST_COMPLETION_SERVICE_URL`
- `KUBECONFIG`
- `CLUSTER_IP`

## What This Extraction Optimizes For

The current repository is optimized for:
- local backend development
- cluster-oriented experimentation
- packaging and deployment iteration
- reproducible test seams around third-party connectors

It is not yet optimized for:
- one-command onboarding
- polished public documentation
- a clean split between “active” and “historical but still informative” workflows

That is why the documentation needs to sit beside the code instead of relying on historical memory.
# Developer Experience

This repository supports more than one development surface. The maintained core is the Go backend plus infrastructure and end-to-end harnesses, but the repo also preserves exploratory runtime work under `exploratory/`.

Use that split deliberately:
- iterate on `backend/golang`, `infra`, and `test` for the maintained platform story
- treat `exploratory/` as historical runtime research unless you are explicitly reviving one of those paths
