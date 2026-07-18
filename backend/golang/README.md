## Backend/Golang

This package contains the reusable Go backend for scheduling and tracking ephemeral containers/pods.

## Scope

The backend keeps one core domain: `containers`.

That domain does four things:
- allocates or creates a container runtime target
- books the container for a user/session window
- stores uploaded session state in object storage + database rows
- triggers an optional post-completion hook after successful persistence

## Code Layout

```text
backend/golang/
  internals/cmd/                  server bootstrap and route registry
  internals/entities/containers/  handlers, service, repository, templates
  internals/helpers/              shared helpers
  internals/infra/db/             Bun/SQLite wiring
  internals/infra/kind/           Kind helpers and tmux orchestration
  internals/infra/knative/        Knative service helpers
  internals/infra/minio/          MinIO client helpers
```

## Main Dependencies

- Gin for HTTP routing
- Bun for database access
- SQLite for lightweight persistence
- Redis session storage
- MinIO for object storage uploads
- Knative for service/container scheduling
- Kind for local cluster workflows

## Running Tests

```bash
go test ./...
```

## Local Development

If your Go toolchain is installed outside the default shell PATH, export it before running commands:

```bash
export PATH="$PATH:/usr/local/go/bin"
```

Optional developer tools used by this backend:
- `air` for local reload loops
- `templ` if template generation is needed
- `tilt` for local Kubernetes-oriented iteration

Example commands:

```bash
air -c .air.toml
```

```bash
templ generate
```

## Runtime Assumptions

The backend expects external infrastructure for anything beyond in-memory/local tests:
- Redis for HTTP session state
- MinIO-compatible object storage
- Knative/Kubernetes when creating real container services

The bootstrap in `internals/entities/containers/cmd/main.go` seeds a local in-memory setup for development/testing.

## Current Notes

- `internals/entities/containers` is the only preserved business domain in this repo.
- External connectors are now behind seams so they can be mocked in unit tests.
- The remaining refactor work is mostly naming cleanup and infra/workflow hardening, not new product logic.
