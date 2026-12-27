# Noxium Syntax Lock (v0.2)

This document locks the current working syntax/behavior for Noxium v0.2.

## File / program
- File extension: `.nox` (code), `.zndata` (English error/asset DSL)
- Optional: `owner main`
- Asset import (top-level): `ASSET("file.zndata")`
- Imports: `import c all`, `use c math`, `bring c text`, `import "file.nox"`

## Functions
- `f"name" paras(a, b) const[x int] return[int] { ... }`
- `fn"name" paras(...) { ... }`
- `fnc"name" paras(...) return[string] { ... }`
- `function name(a, b) { ... }`

## Variables / assignment
- `var x = 1`
- `let x = 1`
- `set x to 1`
- `x = 2`
- Multi-assign/destructure: `var a, b = pair()`
- `const[name string]` in function header creates typed local defaults

## Values
- Strings: `"hello {name}"` (interpolation supported; `{{` and `}}` write literal braces)
- Numbers: `1`, `3.5`
- Bool: `true/false`, `yes/no`
- Nil: `nil`, `nothing`, `none`
- Lists: `[1, 2, 3]`
- Maps: `{"k": "v"}`

## Operators / comparisons
- Math: `+ - * / %`
- Compare: `== != < <= > >=`
- English compare: `is`, `not`, `is not` (`err not nil`)
- Logic: `and or not` and `!`

## Control flow
- `if cond { } elif cond { } otherwise { } else { }`
- `while cond { }`
- `for x in list { }`
- `for i, v in list { }`
- `for k, v in map { }`
- `for each x in list { }`
- `break`, `continue`, `return`

## Errors
- `throw "msg"` / `fail "msg"`
- `attempt { ... } handle err { ... }` (aliases try/catch/rescue)

## Structs
```zn
struct Person { name age }
var p = Person{name: "Nova", age: 21}
```

## .zndata error DSL (v1)
- Problem: `define problem "name" ... means "..." ... fix "..." ... end`
- Rule: `define rule "check_name" take name when name is empty stop with "missing_name" done end`
- Helpers: `problem_message`, `problem_fix`, `explain_problem`, `is_problem`, `raise_problem`

## CLI
`run`, `check`, `build`, `test`, `init`, `repl`, `version`, `help`
