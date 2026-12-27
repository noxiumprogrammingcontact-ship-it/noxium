# Noxium Native C Compatibility Contract

Status: **v0.1 implementation contract**  
Scope: `noxium build <file.nox> -o <binary>`

This document defines which Noxium programs may be compiled to native C and
what behavior the native executable must have. The interpreter remains the
compatibility reference until a feature is marked **native** here.

## 1. Compatibility rules

1. A native build MUST preserve the observable result of the interpreter.
2. A program that uses unsupported syntax MUST fail at build time with a
   source location; it MUST NOT silently emit incorrect C.
3. `noxium check` validates language syntax independently of native support.
4. Native and interpreter tests use the same `.out` golden files.
5. `NOXIUM_PORTABLE=1` disables host-specific compiler flags, but does not
   change language behavior.
6. Native code uses a Noxium runtime for values and errors; generated C MUST
   not rely on undefined C behavior for Noxium semantics.

## 2. Current native subset

The current backend supports:

- `owner` and a single `main` entry point
- Function declarations and calls
- Parameters with primitive types
- `var`, `let`, assignment, and simple inferred locals
- Integer and floating-point numeric literals
- Boolean literals
- String literals in direct printing
- Arithmetic: `+`, `-`, `*`, `/`, `%`
- Comparisons: `==`, `!=`, `<`, `<=`, `>`, `>=`
- Boolean operators: `and`, `or`, `not`
- `if`, `elif`, and `else`
- `while`
- `for` over `range_numbers` and `range_from_to`
- Primitive returns
- Direct `io.print`, `print`, and `to_text` calls

## 3. Native value representation

The planned runtime representation is:

```c
typedef enum {
    NOX_NIL,
    NOX_BOOL,
    NOX_INT,
    NOX_FLOAT,
    NOX_TEXT,
    NOX_LIST,
    NOX_MAP,
    NOX_STRUCT
} NoxTag;
```

Until this runtime is complete, the current backend restricts generated
functions to primitive C values:

| Noxium type | Native C type |
|---|---|
| `int`, `integer`, `whole` | `long long` |
| `float`, `decimal`, `number` | `double` |
| `bool`, `boolean` | `int` |
| `string`, `str`, `text` | `const char *` |
| `any`, lists, maps, structs | runtime value, not currently native |

## 4. Explicitly unsupported today

These features must remain interpreter-only until their runtime lowering is
implemented:

- Lists, maps, structs, indexing, and slicing
- Dynamic member calls such as `io.print(...)`
- String concatenation with `+`
- Interpolation
- `try`/`catch`, typed handlers, and `throw`
- `change_to`, `type_of`, and `can_change_to`
- HTTP, microservices, filesystem, JSON, and advanced `c` modules
- Quantum workers and asynchronous tasks
- Multiple return values
- `break` and `continue`
- Destructuring
- File imports and imported functions
- Closures or functions stored in values
- Reflection and dynamic calls

The build command must reject these constructs rather than produce a
misleading partial executable.

## 5. Module policy

Native modules are added in this order:

1. `c io` primitive output
2. `c math` numeric functions
3. `c convert` primitive conversion
4. `c text` and owned text buffers
5. `c data` lists and maps
6. `c types` runtime conversion and type inspection
7. `c time`, `c characters`, and remaining pure modules
8. `c net`, `c microservices`, and system modules

Each module is native only when its interpreter behavior, error behavior, and
golden tests match.

## 6. Build modes

```text
noxium run file.nox             interpreter reference
noxium check file.nox           syntax and semantic checks
noxium build file.nox -o app    native C build
NOXIUM_PORTABLE=1 noxium build  portable native build
```

The native backend uses optimization flags by default. Optimization must
never be used as a substitute for compatibility tests.

## 7. Required acceptance tests

Every native feature must include:

- A positive interpreter test
- A positive native build/run test
- A type and boundary test
- An invalid-program diagnostic test
- A golden output comparison
- A benchmark only after correctness passes

The first native milestone is complete when every program in the documented
subset has identical interpreter and native output.
