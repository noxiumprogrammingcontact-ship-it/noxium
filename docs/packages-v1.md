# Noxium v1 Package Management

## Files
- `nox.toml` — package manifest (name, version, entry, dependencies).
- `nox.lock` — locked dependency metadata/checksums.

## Commands
- `noxium init project` — create starter project.
- `noxium manifest [nox.toml]` — validate manifest.
- `noxium add <name> <version>` — add dependency.
- `noxium remove <name>` — remove dependency.
- `noxium install` — generate/update lock.
- `noxium update` — refresh lock constraints.
- `noxium verify` — verify lock checksums.
- `noxium resolve` — validate dependency constraints.
- `noxium registry verify ...` — verify signed registry metadata.

## Policy
- SemVer for packages.
- Lockfile must be committed for reproducible builds.
- Registry publishing/signing is handled by registry tooling (v1 baseline).
