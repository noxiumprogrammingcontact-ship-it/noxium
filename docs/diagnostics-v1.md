# Noxium v1 Diagnostics

## Format

Parse/check errors:
- `file:line:col: message`
- CLI prints the source line and caret when available.

Runtime errors:
- `message`
- may include stack trace:
  - `stack:`
  - `  at function()`

## Common categories

- **Syntax/parse**: unexpected token, expected token, malformed construct.
- **Name error**: `undefined name "x"`.
- **Type error**: `type error for ...` / `expected ... got ...`.
- **Interpolation error**: `interpolation error in {expr}: ...`.
- **Import/module error**: module not found / load failure.
- **Runtime error**: invalid operation, index/key errors, file I/O errors.

## Policy

- No silent fallbacks for invalid interpolation or undefined names.
- Diagnostics must be deterministic for the same source/input.
- New diagnostics should keep file/line/col where available.
