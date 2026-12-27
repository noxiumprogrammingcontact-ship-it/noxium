# Noxium language notes (current)

## Status
Noxium is a working interpreted language with an experimental native C build path (subset).

## Syntax (current)

- Function styles:
  - `f"name" paras(a, b) const[x int] return[int] { ... }`
  - `fnc"name" paras(...) return[string] { ... }`
  - `function name(a, b) { ... }`
- Declarations: `var x = 1`, `set x to 2`, `let x = 1`
- Structs: `struct Point { x y }`, literal `Point{x: 1, y: 2}`
- Maps/lists: `[1,2]`, `{"k": v}`, slicing `xs[1:3]`, `s[0:2]`
- Strings: interpolation is preferred, e.g. `"total={total}"`; literal braces use `{{` and `}}`
- Control flow: `if/elif/else`, `while`, `for x in xs`, `for i,v in xs`, `for k,v in map`
- Errors: `throw "msg"`, `attempt { ... } handle err { ... }`
- Imports: `import c all`, `use c math`, `import "helpers.nox"`

## Next priorities
1. Full type enforcement + typed locals
2. Module namespaces/exports
3. Structured errors + stack line/col snippets
4. Complete stdlib packaging
5. Expand C backend / VM
6. Formatter/LSP/docs
