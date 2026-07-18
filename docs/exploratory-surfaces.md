# Exploratory Surfaces

This repository preserves two exploratory areas that are part of its historical platform story but are not part of the maintained core runtime.

## Why They Exist

The extraction is intentionally multi-context:
- Go scheduling and session orchestration
- infrastructure and delivery automation
- browser-facing validation
- experiments around desktop workloads and model-serving runtimes

The `exploratory/` tree keeps the last category visible without mixing it into the maintained Go backend.

## Preserved Areas

### Krita

Path:
- `exploratory/_exploration_krita`

What it represents:
- containerizing a legacy desktop C++ application
- exposing a Python plugin bridge
- evaluating remote-control patterns for a GUI workload

Why it matters:
- it broadens the platform story beyond HTTP services
- it demonstrates containerization work against a non-web runtime

### MLOps

Path:
- `exploratory/_exploration_mlops`

What it represents:
- KServe experiments
- Ray Serve deployment patterns
- LiveKit agent experimentation

Why it matters:
- it shows that the local-dev and orchestration work extended into AI/media runtimes
- it explains some of the broader runtime and infrastructure choices in the repository

## Boundaries

These directories are intentionally not treated as maintained product surfaces.

They are kept to:
- preserve architectural lineage
- document experimentation scope
- support future cleanup if one of the explorations becomes worth reviving

They are not kept to:
- present a production-ready public runtime
- claim stable APIs or deployment guarantees
