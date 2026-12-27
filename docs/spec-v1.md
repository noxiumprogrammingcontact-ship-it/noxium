# Noxium v1 Specification

Status: **v1 (locked for 0.1.x)**. This is the source of truth for Noxium language
behavior. If implementation and spec disagree, either the implementation is a bug
or the spec must be versioned/updated with tests.

## 1. Scope

Noxium v1 defines:
- source file form (`.nox`)
- syntax and grammar-level constructs
- runtime value model and evaluation rules
- module/import behavior
- error/diagnostic expectations
- core tooling commands

Out of scope / implementation-defined for v1:
- full optimizer/bytecode details
- native backend coverage beyond the supported subset
- concurrency/threads
- package registry transport details beyond manifest/lock semantics

## 2. Source files

- Source extension: `.nox`.
- Data/asset extension: `.zndata` (English DSL / data form).
- Encoding: UTF-8 text.
- Newlines: LF or CRLF accepted.
- Comments: `//` to end of line. `#` is accepted as a comment in supported forms.
- An optional module header may appear at top level: `owner <name>`.

## 3. Program execution

- A program is a sequence of top-level declarations and statements.
- Top-level statements execute in source order after imports are loaded.
- Functions/structs are registered in the program scope.
- Convention: define `f"main" paras() { ... }` and call `main()` explicitly.
- `noxium run <file.nox>` executes the file. `noxium check <file.nox>` parses/checks.

## 4. Lexical rules

- Identifiers: letters/`_` followed by letters/digits/`_` (ASCII identifier rules unless
  otherwise implemented).
- Keywords (reserved/recognized): `owner import use bring struct function f fn fnc paras
  params takes return returns gives type except none if else elif otherwise for each in
  while run var let set to attempt try handle catch rescue throw fail const types break
  continue and or not is yes no nothing define problem means fix end`.
- Literals: integers (`42`), decimals (`3.14`), strings (`"text"`), booleans (`true/false`,
  `yes/no`), nil (`nil/none/nothing`).
- String escapes include standard escapes and interpolation escapes (`{{` and `}}`).

## 5. Types and values

### 5.1 Primitive values
- **int** (`int/integer/whole`): whole number.
- **float/decimal** (`float/decimal/number`): decimal number.
- **string/text** (`string/text/str`): UTF-8 text.
- **bool** (`bool/boolean`, values `true/false/yes/no`).
- **nil** (`nil/none/nothing`): absence of value.

### 5.2 Composite values
- **list** (`list/array`): ordered mutable sequence `[a, b, c]`.
- **map** (`map/object/dict`): key/value map `{"k": v}`. Keys are string names/index keys.
- **struct**: named record declared by `struct Name { field ... }`.

### 5.3 Type names
Accepted type names include: `any`, `string`, `text`, `str`, `int`, `integer`, `whole`,
`float`, `decimal`, `number`, `num`, `bool`, `boolean`, `list`, `array`, `map`, `object`,
`dict`, `nil`, `none`, `void`, and declared struct names.

Type annotations may appear in params, returns, const/local declarations, and fields.

## 6. Variables and assignment

- Declaration: `var x = expr` or `let x = expr`.
- Assignment: `x = expr` or `set x to expr`.
- Multiple names may be declared where supported: `var a, b = expr`.
- Scope:
  - top-level names live in global scope.
  - function params/local declarations live in function-local scope.
  - locals shadow globals.
- Typed locals/fields/params/returns are checked. A type mismatch is an error.

## 7. Expressions

### 7.1 Evaluation order
- Expressions evaluate left-to-right.
- Function arguments evaluate left-to-right before the call.
- Assignment evaluates the right-hand side before binding.

### 7.2 Operators
- Arithmetic: `+ - * / %` (numeric semantics as implemented by runtime).
- Comparison: `== != < <= > >=`.
- Logic: `and`, `or`, `not` (also `!`).
- Indexing/member: `list[i]`, `map["k"]`, `obj.field`.
- Calls: `f(x)`, `obj.method(...)` / module member calls where supported.

### 7.3 Strings and interpolation (canonical)
- Text literals use double quotes.
- Interpolation is canonical: `"hello {name}"`, `"sum={a + b}"`.
- `{{` renders `{`, `}}` renders `}`.
- Unknown/invalid interpolation expressions are runtime errors (no silent fallback).
- `format_text`/printf-style `{}` and `{0}` remain supported for formatted calls.
- `+` concatenation and `to_text(...)` are valid but not preferred style.

### 7.4 Truthiness
- `false` and `nil` are falsey.
- `true` is truthy.
- Numbers: `0` is falsey, non-zero is truthy (runtime rule).
- Strings/lists/maps: empty is falsey, non-empty is truthy (runtime rule).
- `if/while` use truthiness.

## 8. Statements and control flow

- Block: `{ ... }`.
- Conditional: `if cond { } elif cond { } else { }` (`otherwise` accepted).
- While: `while cond { }`.
- For:
  - `for item in list { }`
  - `for i, value in list { }`
  - `for key, value in map { }`
- Loop control: `break`, `continue`.
- Return: `return expr` or `return a, b`.

## 9. Functions

Canonical forms:
```nox
f"name" paras(a, b) { ... }
f"name" paras(a, b) return[int] { ... }
fnc"name" paras(a, b) return[string] { ... }
function name(a, b) { ... }
```

Rules:
- Parameters are positional.
- `paras()` / no params means no parameters.
- `return[0]` / omitted return means no return value.
- Argument and return types are checked when declared.
- Calling an unknown function is an error.
- Undefined identifiers are errors.

## 10. Structs

```nox
struct Person { name age }
var p = Person{name: "Nova", age: 21}
p.age = 22
```

- Struct fields are named.
- Field access uses `value.field`.
- Field assignment updates the struct field.
- Declared field types are checked.

## 11. Errors

- Raise: `throw expr` or `fail expr`.
- Handle:
```nox
attempt {
    throw "boom"
} handle err {
    io.print(err)
}
```
- `try/catch/rescue` are accepted synonyms.
- Unhandled errors terminate execution with a diagnostic.
- Runtime diagnostics should include file/line/column when available and may include stack.

## 12. Imports and modules

- Built-in module import: `import c <name>` / `import c all`.
- File import: `import "path.nox"`.
- `use` and `bring` are synonyms for `import`.
- Module/file imports resolve relative to the importing file, then configured std paths.
- Imported modules register their exported functions/structs/globals in the runtime.

Core stdlib module names (v1): `io`, `text`, `math`, `data`, `noxmap`, `fs`, `json`, `time`,
`net`, `memory`, `convert`, `characters`, `types`, `env`, `process`, plus advanced modules exposed by runtime (`quantum`, `sentinel`, `forge`, `nexus`, `pulse`, `vault`, `cosmos`, `vision`, `neural`, `genesis`, `microservices`).

## 13. Standard I/O and core APIs

Canonical output:
```nox
io.print("hello {name}")
```

Rules:
- `io.print(...)` is the canonical print API.
- `show_line` is removed from the v1 surface.
- File helpers include `read_text_file`, `write_text_file`, `append_text_file`, `file_exists`.
- `fs` module provides file operations (`read/write/append/exists/...`).
- `json` module provides `encode/decode/pretty/read/make/parse`.
- `noxmap` provides map helpers (`make/get/set/has/delete/keys/values/len/merge`).

## 14. Tooling

- `noxium run <file.nox>` — execute.
- `noxium check <file.nox>` — parse/check.
- `noxium fmt <file.nox>` — format source.
- `noxium test [dir]` — run `test_*.nox` fixtures.
- `noxium build <file.nox> -o out` — build native subset.
- `noxium lsp` — language server (diagnostics/completions/hover/definition/formatting/etc.).
- `noxium init`, `noxium repl`, `noxium version`, `noxium help`.

## 15. Diagnostics

- Parse/runtime diagnostics should include source location: `file:line:col: message`.
- Interpolation failures are errors (e.g. unknown name/expression error).
- Tooling must not silently swallow syntax/type/runtime errors.

## 16. Compatibility and versioning

- v1 syntax is stable within 0.1.x except bug fixes and clearly documented clarifications.
- New syntax/features must be additive when possible.
- Breaking changes require: spec update, conformance test update, changelog note, and
  version bump according to release policy.

## 17. Conformance

A Noxium v1 implementation is conforming when it passes:
- parser/diagnostic tests
- runtime semantics tests
- stdlib/module tests
- interpolation/type/error behavior tests
- tooling smoke tests (`run/check/fmt/test/build/lsp`)

(Conformance suite is tracked by `tests/` and Go tests in this repository.)
