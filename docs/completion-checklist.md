# Noxium Language Completion Checklist

## A. Spec & Semantics
- [x] A1. v1 spec covers syntax, types, scope, imports, errors, stdlib naming.
- [x] A2. Runtime semantics documented (truthiness, mutability, numbers, strings, equality).
- [x] A3. Diagnostics format documented and consistent.
- [x] A4. Conformance tests cover spec rules (interpolation, control flow, structs/functions, maps/lists, errors, types, imports/modules, env/fs/json/process, assert/aliases).

## B. Core Language
- [x] B1. Lexer/parser handles v1 syntax (functions, structs, control flow, imports, interpolation).
- [x] B2. Undefined names/type mismatches/interpolation errors are real errors.
- [x] B3. Typed params/returns/locals/fields/collections enforced (runtime + `check` static literal/call checks).
- [x] B4. Functions/returns/structs/maps/lists/loops/errors behave consistently.
- [x] B5. Module/import resolution stable (builtins + file imports, load-once).

## C. Standard Library
- [x] C1. Core modules: io, text, math, data, noxmap, fs, json, time, convert/memory, characters, types.
- [x] C2. System modules: env, process (command interop baseline), path/os helpers.
- [x] C3. Advanced modules load without breaking runtime (net/microservices/quantum/sentinel/forge/nexus/pulse/vault/cosmos/vision/neural/genesis/types). Smoke-tested.
- [x] C4. Module names/members documented and exposed to LSP/Noxide.

## D. Tooling
- [x] D1. `run/check/fmt/test/build/repl/lsp/doc/version/help` work.
- [x] D2. `noxium check` reports parse + type/literal issues.
- [x] D3. Formatter is usable (indent/whitespace normalizer; tested).
- [x] D4. LSP supports diagnostics/completion/hover/definition/references/rename/format/symbols/signatureHelp/codeAction/semanticTokens.

## E. Package/Project
- [x] E1. Manifest/lock/verify/resolve commands work (baseline).
- [x] E2. `noxium init project` creates runnable project (verified).
- [x] E3. Package workflow documented (`docs/packages-v1.md`).

## F. Quality/Release
- [x] F1. `go test ./...` passes.
- [x] F2. `noxium test tests` passes (23/23).
- [x] F3. Smoke tests for modules pass.
- [x] F4. Version/docs aligned (CLI/LSP 0.1.0 baseline); changelog/docs present.
- [x] F5. Noxide synced to language/modules and installed.

## Remaining (post-v1 product work)
- [ ] Full formal conformance suite for every stdlib function/edge case.
- [ ] Stronger static type inference/generics/flow typing.
- [x] Sandbox capability baseline (NOX_SAFE / NOX_ALLOW_RUN / NOX_ALLOW_FS). Real C/WASM FFI remains post-v1.
- [ ] Production package registry publish/install trust chain.
- [ ] Native backend/VM performance parity and optimization.
- [ ] Full async/concurrency model.
- [ ] Signed cross-platform distribution/auto-update infrastructure.
