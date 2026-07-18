# Exploration: Krita

This directory preserves an exploration around containerizing Krita, a legacy desktop C++ application, and exposing a Python bridge for remote control.

## Why It Exists

The main repository story is not only web backends and Kubernetes delivery. This exploration captures a harder runtime problem:
- packaging a GUI application inside a container
- exposing a remote session for interaction
- driving the application through Krita's Python plugin surface

That makes it historically important to the platform narrative even though it is not part of the maintained Go backend.

## What Is Here

- `Dockerfile`: container image experiment for running Krita with the plugin bridge
- `extension_template/`: Krita plugin code and HTTP bridge experiments
- `main.py`: Flask-based control API prototype
- `root/` and `kritarc`: runtime configuration experiments
- `scripts/`: local notes and helper commands kept as historical reference

## What Was Intentionally Left Out

The original source tree contained more throwaway variants than this curated copy keeps. The public repo snapshot excludes the most obviously stale duplicates while preserving the main bridge and runtime path.

## Current State

This is exploration code, not a maintained product surface.

Known limitations:
- multiple approaches to the control bridge were explored
- comments and structure still reflect prototype work
- the runtime assumptions are local and manual
- there is no supported deployment or test contract for this tree

## Interpretation

The value of this directory is architectural:
- containerizing a non-web desktop workload
- bridging GUI automation through Python
- evaluating how a legacy application could fit into a broader container-oriented platform
