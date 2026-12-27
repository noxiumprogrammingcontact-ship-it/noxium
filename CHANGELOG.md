# Changelog

## 0.1.0 (2026-03-25)
- Canonical output: `io.print` (removed `show_line`).
- String interpolation is canonical (`{expr}`), with `{{` / `}}` escaping and no silent interpolation fallback.
- Added/standardized modules: `noxmap`, `fs`, `json` (available via `import c all`).
- Runtime decision documented: interpreter + bytecode fast path; native C AOT subset.
- Added safety/runtime/stdlib tests and v1 docs (`spec-v1`, `runtime-v1`, `stdlib-v1`).
