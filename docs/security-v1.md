# Noxium v1 Security Baseline

## Current controls
- No implicit network/file mutation without code calling stdlib APIs.
- Undefined names and invalid interpolation fail loudly (no silent fallback).
- Manifest/lock verification commands (`noxium verify`, `noxium registry verify`).

## Baseline policy
- Treat `process.run`, `fs.write/append`, and network modules as privileged operations.
- Review lockfile changes in source control.
- Prefer `noxium check` + tests before running untrusted code.

## Runtime guards (baseline)
- `NOX_SAFE=1` disables privileged operations (process run / file write / file append).
- `NOX_ALLOW_RUN=0` disables `process.run` / `run_command`.
- `NOX_ALLOW_FS=0` disables file writes/appends.

## Planned
- CLI permission flags (`--allow-fs`, `--allow-net`, `--allow-run`).
- Finer-grained network sandbox.
- Dependency audit/signature enforcement in install flow.
