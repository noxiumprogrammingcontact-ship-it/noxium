# Noxium v1 Runtime (Step 3 decision)

## Primary runtime path
- **Primary execution model:** the reference interpreter (`eval.go`) is the canonical runtime.
- **Fast path:** straight-line functions compile to bytecode (`bytecode.go`) and execute via the VM fast path when supported; unsupported constructs fall back to AST evaluation transparently.
- **AOT path:** `noxium build` lowers a supported subset to native C (`build_c.go`/`native_runtime.go`) for compiled binaries.

## Why this choice
- Interpreter + bytecode preserves full-language semantics now.
- Native backend gives speed for the supported subset without blocking language features.
- A single reference runtime avoids semantic drift.

## Parity requirements
- Bytecode path must produce identical results to AST evaluation for supported programs.
- Native backend must match interpreter output for supported programs (see native compatibility tests).
- Benchmarks track interpreter/bytecode hot loops.
