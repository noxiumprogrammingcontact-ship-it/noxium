# Noxium v1 Interop / FFI (Baseline)

## Current (v0.1 baseline)
- **Command interop**: `process.run("cmd")` executes a shell command and returns output.
- **Environment**: `env.get/set`, `process.env_get/env_set`.
- **Filesystem/JSON/network**: stdlib modules provide system access.

## Planned (v1+)
- Native C FFI (`import cffi "lib.so"` / typed signatures).
- WASM module loading.
- Sandboxed permission model for command/ffi access.

## Safety
- `process.run` executes shell commands; treat as privileged. Future versions will gate this behind explicit permission flags.
