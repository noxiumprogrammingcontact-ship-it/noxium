# Noxium Spec (v0.2.0, working draft)

## 1. Program structure
- Optional `owner <name>`
- Imports: `import c all`, `import c math`, `use c io`, `bring c text`, `import "file.nox"`
- Top-level: structs, functions, statements/calls

## 2. Functions
Supported forms:
- `f"name" paras(a, b) const[x int] return[int] { ... }`
- `fn"name" paras(...) { ... }`
- `fnc"name" paras(...) return[string, int] { ... }`
- `function name(a, b) { ... }`

Notes:
- `paras/params/takes` for parameters
- `const[name string, age int]` declares typed local defaults in function scope
- `return[...]` / `returns[...]` / `gives[...]` declares return type hint(s)
- `return a, b` returns multiple values

## 3. Variables
- `var x = 1`
- `let x = 1`
- `set x to 1`
- `x = 2` (assign existing/new name in current env)
- Destructure: `var a, b = pair()`

## 4. Types (runtime-checked, light)
`any`, `string/text`, `int/integer/whole`, `float/decimal`, `number`, `bool/boolean`, `list/array`, `map/object/dict`, `nil/none/void`, struct names.
Types are checked on function params/returns when declared and on struct typed fields when provided.

## 5. Structs
```zn
struct Person { name age }
var p = Person{name: "Nova", age: 21}
var q = Person()
q.name = "Nova"
```

## 5b. Strings
- Interpolation is preferred: `"total={total}"`, `"{greet(person)}"`, `"{"obj.field}"`.
- Literal braces are written `{{` and `}}`.

## 6. Data
- List: `[1, 2, 3]`
- Map: `{"name": "noxium", "ver": 1}`
- Index: `xs[0]`, `m["name"]`, `text[0]`
- Slice: `xs[1:3]`, `text[0:4]`, `text[2:]`

## 7. Control flow
- `if cond { } elif cond { } else { }`
- `while cond { }`
- `for x in xs { }`
- `for i, v in xs { }`
- `for k, v in map { }`
- `break`, `continue`

## 8. Errors
- `throw "message"` / `fail "message"`
- `attempt { ... } handle err { ... }` (aliases: try/catch/rescue)

## 9. Imports/modules
- Built-ins: `c io`, `c text`, `c math`, `c memory`, `c time`, `c characters`, `c convert`, `c data`, `c all`
- File modules: `import "helpers.nox"` (resolved relative to file, then std paths)
- Canonical aliases supported: `file_abs`/`path_abs`/`files_abs`, `append_to_list`/`add_to_list`/`push_to_list`/`appen_to_list`, `print` (via `io.print`).
- Function declarations may use `paras()` and `return[0]` as explicit no-argument/no-return markers. The parser records these facts so calls skip parameter binding and return-contract checks when they are not needed.
- `[NONE]` is the compact equivalent of `paras() return[0]`, for example
  `f"main" [NONE] { ... }`. The longer spelling remains supported.
- When a function has no parameters, `paras()` may be omitted before a return
  declaration: `f"name" return[string] { ... }` and
  `f"name" paras() return[string] { ... }` are equivalent.

## 10. CLI
- `noxium run <file.nox>`
- `noxium check <file.nox>`
- `noxium build <file.nox> -o out` (C backend subset)
- `noxium test [dir]` (supports golden `.out` files)
- `noxium init [name]`
- `noxium manifest [nox.toml]`
- `noxium repl`
- `noxium --help` / `noxium version`

## 11. Native C compatibility
- The native subset and its compatibility guarantees are defined in
  `docs/native-compatibility.md`.
- Unsupported features must be rejected by `noxium build`, not silently
  miscompiled.
