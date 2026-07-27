# IoT Subtree

This repository vendors the standalone IoT repository into the `iot/` directory using `git subtree`.

## Current Mapping

- Parent repository path: `iot/`
- Source repository path: `/mnt/DATA/development/projects/repos/iot`
- Source remote name in this repo: `iot-source`
- Source branch: `open-source-iot`

## Initial Import

The subtree was imported with a squashed history:

```bash
git fetch iot-source open-source-iot
git subtree add --prefix=iot --squash iot-source open-source-iot
```

## Update `iot/` From The Standalone Repo

Pull the latest changes from the standalone IoT repository into this repository:

```bash
git fetch iot-source open-source-iot
git subtree pull --prefix=iot --squash iot-source open-source-iot
```

## Push Changes From `iot/` Back To The Standalone Repo

If you edit files inside `iot/` from this repository and want to send those changes back to the standalone IoT repository:

```bash
git subtree push --prefix=iot iot-source open-source-iot
```

## Remote Setup

If the `iot-source` remote does not exist yet in a fresh clone of this repository, recreate it with:

```bash
git remote add iot-source /mnt/DATA/development/projects/repos/iot
git fetch iot-source open-source-iot
```

## Notes

- `--squash` keeps this repository history smaller and easier to read.
- The standalone IoT repository remains the source of truth for direct IoT-only work.
- The subtree workflow is one-way until you explicitly run `git subtree push`.
