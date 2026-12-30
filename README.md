# Noxium

Noxium is a small English-style scripting language (Go interpreter) with C-style standard libraries, a native C build path for a subset, and simple tooling.

## Docs

- Full guide: [`docs/guide.md`](docs/guide.md)
- Language spec: [`docs/spec-v1.md`](docs/spec-v1.md)
- Modules: [`docs/modules-v1.md`](docs/modules-v1.md)

## Run

```bash
noxium run hello.nox
noxium run --native hello.nox      # AOT compile + run (fast path)
noxium check hello.nox
noxium fmt hello.nox
noxium build hello.nox -o hello
noxium bench hello.nox
noxium test tests
noxium init myapp
noxium init project
noxium doc
noxium --help
```

## Noxide IDE

Noxide is the official Noxium-only IDE (Qt6/QML) with editor, LSP diagnostics/completion, terminal, tasks, and Git basics.

## Example

```zn
owner main

import c all

struct Person {
    name
    age
}

f"greet" paras(person) const[msg string] return[string] {
    return "hello, {person.name}"
}

f"main" paras() {
    var p = Person{name: "Nova", age: 21}
    io.print(greet(p))
}

main()
```

## Language highlights

- English-style functions: `f"name" paras(...) const[...] return[...] { ... }` (also `fn/fnc`, and classic `function name(...)`).
- Plain structs (no field types required): `struct Person { name age }` and struct literals `Person{name: "Nova"}`.
- Variables: `var x = 1`, `set x to 2`, `x = 3`, destructuring `var a, b = swap(1, 2)`.
- Control flow: `if/elif/else`, `while`, `for item in list`, `for i, v in list`, `for k, v in map`, `break/continue`.
- Errors: `throw "msg"` / `fail "msg"` and `attempt { ... } handle err { ... }`.
- Imports: built-in modules (`import c all`, `use c math`, `bring c text`) and file modules (`import "helpers.nox"`).
- Data: lists, maps (`{"k": "v"}`), slicing (`xs[1:3]`, `text[0:4]`).
- String interpolation: `"total={total}"`, `"{greet(person)}"`; literal braces use `{{` and `}}`.

## C-style English std modules

- `c io`: `print`, `read_line`, `read_text_file`, `write_text_file`, `append_text_file`, `file_exists`, `format_text`
- `c text`: `length_of_text`, `join_text`, `split_text`, `trim_text`, `find_text`, `replace_text`, `make_uppercase`, `make_lowercase`, `text_contains`, ...
- `c math`: `square_root_of`, `power_of`, `absolute_value`, `round_down`, `round_up`, `smallest_of`, `largest_of`, ...
- `c memory`: `to_whole_number`, `to_number`, `to_text`, `random_number`, `random_up_to`, `stop_program`, `get_environment_value`
- `c time`: `current_time_text`, `current_timestamp`, `sleep_for_milliseconds`
- `c net`: `http_server`, `http_get`, `http_post`, `http_put`, `http_delete`, `http_start`, `http_stop`, `http_json`, `http_status`
- `c microservices`: `microservice`, `service_route`, `service_start`, `service_info`, `service_health`
- `c quantum`: worker count, ranges, and timed tasks
- `c sentinel`: secure hashing, constant-time equality, and safe-path checks
- `c forge`: project naming and file/build helpers
- `c nexus`: service URL composition
- `c pulse`: structured logs and metrics
- `c vault`: in-memory secret storage
- `c cosmos`: distance and numeric clamp helpers
- `c vision`: file and extension inspection
- `c neural`: word tokenization and text scoring
- `c genesis`: list and timestamp project primitives
- `c types`: `change_to`, `can_change_to`, `type_of`
- `c characters`: `is_letter`, `is_digit`, `is_space`, `is_uppercase_letter`, `is_lowercase_letter`
- `c convert`: `to_whole_number`, `to_number`, `to_text`, `number_to_text`, `text_to_number`
- `c data`: `length_of`, `append_to_list`, `keys_of`, `values_of`, `has_key`, `contains_item`, `range_from_to`
- `c noxmap`: `make`, `get`, `set/put`, `has`, `delete/remove`, `keys`, `values`, `len`, `merge` (Go-map style helpers)

### Short English module style

The original names remain available. After `import c all`, each module also
has a short English namespace:

```nox
io.print(text.upper("hello"))
math.root(81)
memory.number("42")
time.now()
characters.letter("N")
convert.text(42)
data.length([1, 2, 3])
net.get("https://example.com")
services.make("api", "1.0.0", "127.0.0.1", 8080)
quantum.count()
sentinel.safe("data/file.json")
forge.name("My Project")
nexus.join("https://example.com", "api", "status")
pulse.log("info", "online")
vault.save("token", "secret")
cosmos.dist(0, 0, 3, 4)
vision.ext("status.json")
neural.split("one two three")
genesis.list(1, 2, 3)
```

This is only an API alias layer; Noxium's grammar and existing long names are
unchanged. See `docs/spec-v1.md` and `noxium doc` for module reference.

### Runtime conversion and typed handlers

Untyped fields can be converted explicitly:

```nox
var count = types.change_to("42", "int")
var ratio = change_to("3.14", "float")
var label = change_to(42, "string")
```

Conversion failures can be caught by type:

```nox
try {
    var count = change_to("not-a-number", "int")
} catch err type conversion {
    io.print("conversion failed")
}
```

## Fast function declarations

Use `paras()` for a function with no parameters and `return[0]` for a function
with no return contract:

```nox
f"tick" paras() return[0] {
    io.print("tick")
}
```

The compact equivalent is:

```nox
f"tick" [NONE] {
    io.print("tick")
}
```

The parser records these declarations up front, allowing the evaluator to skip
unneeded parameter binding and return validation. Existing declarations remain
fully compatible. Run the comparison benchmark with:

```bash
./benchmarks/run_speed.sh
```

## Native build (subset)

`noxium build` transpiles a supported subset to C and compiles an optimized
native binary. The exact compatibility contract and interpreter-only features
are documented in `docs/native-compatibility.md`.

Supported subset today: ints/floats/bools, functions, if/else, while, range for-loops, arithmetic/comparisons, basic printing.

## Tests

```bash
noxium test tests
```

## REST API

Run the working example:

```bash
noxium run examples/rest_api.nox
curl http://127.0.0.1:8080/health
curl -X POST -d 'hello' http://127.0.0.1:8080/echo
```

HTTP handlers receive a request map with `method`, `path`, `query`, `headers`,
and `body`. Returning a map automatically produces a JSON response.

For the batteries-included service runtime:

```bash
noxium run examples/microservice.nox
curl http://127.0.0.1:8080/health
curl http://127.0.0.1:8080/info
curl http://127.0.0.1:8080/hello
```

## Project layout

- `noxium.go` / `parser_eval.go` / `eval.go` / `main.go` / `build_c.go` - language implementation
- `std/` - std Noxium modules
- `tests/` - test programs
- `examples/` - examples
- `docs/` - notes/spec

## Package manifest

Projects use `nox.toml`:

```toml
[package]
name = "my-project"
version = "0.1.0"
entry = "main.nox"

[dependencies]
```

Validate it with:

```bash
noxium manifest
```


## Native build (performance)

```bash
noxium build hello.nox -o hello
noxium run --native hello.nox
NOXIUM_EMIT_C=out.c noxium build hello.nox -o hello
```

For supported numeric/system subset programs, native AOT builds run at C-compiled speed.

## Security

```bash
NOX_SAFE=1 noxium run app.nox
NOX_ALLOW_RUN=0 noxium run app.nox
NOX_ALLOW_FS=0 noxium run app.nox
NOX_ALLOW_NET=0 noxium run app.nox
noxium run --safe app.nox
```

## Docs

- `docs/spec-v1.md` - language spec
- `docs/runtime-semantics-v1.md` - runtime semantics
- `docs/modules-v1.md` - modules/imports
- `docs/packages-v1.md` - package workflow
- `docs/completion-checklist.md` - completion baseline
