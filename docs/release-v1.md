# Noxium v1 Release Baseline

## Quality gates
- `go test -count=1 ./...` passes
- `noxium test tests` passes
- conformance tests pass (syntax/runtime/modules/diagnostics/types)
- docs updated (spec, diagnostics, runtime semantics, modules, packages)

## Release artifacts
- `noxium` binaries for Linux/macOS/Windows (CI workflow)
- checksums/signatures (when signing keys configured)

## Versioning
- SemVer. v0.1.x = baseline, breaking changes documented in CHANGELOG.
