# Exploratory Surfaces

This directory preserves important exploration work that informed the wider platform and developer-experience story of this repository.

These trees are intentionally isolated from the maintained Go backend and infrastructure paths:
- they are historically relevant
- they demonstrate runtime and containerization experiments
- they are not promoted as production-ready modules

Current areas:
- `_exploration_krita`: containerizing a legacy desktop C++ application with a Python bridge
- `_exploration_mlops`: model-serving and runtime orchestration experiments across KServe, Ray Serve, and LiveKit

Use these directories as:
- architecture and experimentation reference material
- evidence of multi-runtime platform work
- a basis for future cleanup if one of the explorations becomes worth reviving

Do not treat them as supported runtime entrypoints without a dedicated cleanup pass.
