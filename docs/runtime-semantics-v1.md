# Noxium v1 Runtime Semantics

## Values
- `int`: whole numbers (`int64` runtime).
- `float`/`decimal`: floating-point numbers (`float64`).
- `string`/`text`: UTF-8 strings.
- `bool`: `true`/`false` (`yes`/`no` aliases).
- `nil`/`none`/`nothing`: absence of value.
- `list`: ordered mutable list.
- `map`: mutable key/value table (string-keyed map semantics).
- `struct`: mutable named record.

## Mutability and copy
- Lists/maps/structs are reference-like values (mutations are visible through references).
- Primitives (int/float/bool/string/nil) behave as values.
- Assignment binds a name to a value.

## Equality and comparison
- `==` / `!=` compare values.
- `< <= > >=` are numeric/string comparisons where supported.
- Type mismatches in typed contexts produce type errors.

## Truthiness
- Falsey: `false`, `nil`, `0`, `0.0`, `""`, empty list, empty map.
- Truthy: everything else.

## Numbers
- Integer arithmetic uses int64 where possible.
- Division with `/` follows runtime numeric rules; use explicit conversion for clarity.
- Overflow/underflow behavior is currently runtime-platform defined (v1 baseline).

## Strings
- Strings are UTF-8 text.
- Interpolation: `{expr}` evaluates expression; `{{`/`}}` escape braces.
- Invalid interpolation is an error.

## Errors
- `throw/fail` raises an error value/message.
- `attempt/handle` catches errors.
- Undefined names and type mismatches are errors.

## Modules/imports
- Imports execute/load once per eval context.
- Built-in modules are resolved by name; file modules resolve relative to importer then std paths.
