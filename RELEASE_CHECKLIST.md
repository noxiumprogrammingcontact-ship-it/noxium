# Noxium v0.1 Release Checklist

## Code
- [ ] `go test -count=1 ./...` passes
- [ ] `noxium test tests` passes
- [ ] `noxium run examples/hello.nox` works
- [ ] Version updated in `VERSION` and `main.go`

## Docs
- [ ] README updated
- [ ] `docs/spec-v1.md` reviewed
- [ ] `docs/runtime-v1.md` reviewed
- [ ] `docs/stdlib-v1.md` reviewed
- [ ] CHANGELOG updated

## Packaging/Release
- [ ] Tag `v0.1.0`
- [ ] Build binaries (linux/mac/windows)
- [ ] Publish checksums
- [ ] Publish release notes
