# Web3 Subtree

This repository vendors the standalone Web3 repository into the `web3/` directory using `git subtree`.

## Current Mapping

- Parent repository path: `web3/`
- Source repository path: `/mnt/DATA/development/projects/_work/polar-ledger`
- Source remote name in this repo: `web3-source`
- Source branch: `main`

## Initial Import

The subtree was imported with a squashed history:

```bash
git fetch web3-source main
git subtree add --prefix=web3 --squash web3-source main
```

## Update `web3/` From The Standalone Repo

Pull the latest changes from the standalone Web3 repository into this repository:

```bash
git fetch web3-source main
git subtree pull --prefix=web3 --squash web3-source main
```

## Push Changes From `web3/` Back To The Standalone Repo

If you edit files inside `web3/` from this repository and want to send those changes back to the standalone Web3 repository:

```bash
git subtree push --prefix=web3 web3-source main
```

## Remote Setup

If the `web3-source` remote does not exist yet in a fresh clone of this repository, recreate it with:

```bash
git remote add web3-source /mnt/DATA/development/projects/_work/polar-ledger
git fetch web3-source main
```

## Notes

- `--squash` keeps this repository history smaller and easier to read.
- The standalone Web3 repository remains the source of truth for direct Web3-only work.
- The subtree workflow is one-way until you explicitly run `git subtree push`.
