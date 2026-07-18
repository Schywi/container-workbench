# Exploration: MLOps

This directory preserves model-serving and runtime-orchestration experiments that were part of the broader platform exploration.

It is intentionally separated from the maintained Go backend because the code here is exploratory, uneven, and not public-ready as a standalone product surface.

## Why It Exists

The repository evolved as a multi-context engineering effort, not only as a Go API plus infrastructure code.

This tree records experiments in:
- Python-based inference APIs
- KServe packaging and local iteration
- Ray Serve deployment patterns
- LiveKit agent integration

Those experiments are part of the historical developer-experience story and explain why the repo includes orchestration, local clusters, ingress, browser harnesses, and multiple runtime modes.

## Layout

- `kserve/`: custom inference service experiments and local deployment paths
  - `core/`: FastAPI prototype, local test script, and Python dependencies
  - `config/`: Kubernetes and KServe manifests
  - `runtime/`: Docker, Tilt, and Compose entrypoints
- `rayserver/`: Ray Serve orchestration experiments for multimodal and TTS workloads
  - `core/`: service entrypoint and model-loading code
  - `config/`: Ray and Kubernetes configuration
  - `runtime/`: Docker and shell entrypoints
- `livekit/`
  - `core/`: minimal voice-agent exploration

## Structure Map

```text
exploratory/mlops/
  |
  +-- kserve/
  |     +-- core/
  |     |     +-- example.py
  |     |     +-- example_test.py
  |     |     +-- requirements.txt
  |     +-- config/
  |     |     +-- inference.yaml
  |     |     +-- kubernetes.yaml
  |     +-- runtime/
  |           +-- Dockerfile
  |           +-- Tiltfile
  |           +-- docker-compose.kserve.yaml
  |
  +-- rayserver/
  |     +-- core/
  |     |     +-- server.py
  |     |     +-- models.py
  |     |     +-- tts_model.py
  |     |     +-- requirements.txt
  |     +-- config/
  |     |     +-- config.json
  |     |     +-- deployment.yaml
  |     |     +-- rayservice.yaml
  |     +-- runtime/
  |           +-- Dockerfile
  |           +-- entrypoint.sh
  |           +-- ray_server.sh
  |
  +-- livekit/
        +-- core/
              +-- agent.py
```

The intent is to keep each exploration legible:
- `core/` holds the code being evaluated
- `config/` holds deployment and cluster wiring
- `runtime/` holds local execution and image-entrypoint material

## What Was Intentionally Left Out

The original source tree included local `.env` files, old Dockerfile variants, scratch test directories, and junk files. Those were excluded from this curated snapshot.

## Current State

This tree is preserved for reference, not for direct production use.

Known limitations:
- some manifests still reflect original product naming
- runtime assumptions are local and manual
- credentials and endpoints were originally handled in an ad hoc way
- several code paths are prototypes rather than stable services

## Interpretation

Treat this directory as evidence of experimentation around runtime strategy and model serving, not as a finished MLOps platform.
