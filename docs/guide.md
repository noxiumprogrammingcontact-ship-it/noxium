# Noxium Guide (v0.1)

This guide shows how to use Noxium: syntax, CLI, and every built-in module/import.

## Install / Build

```bash
git clone https://github.com/noxiumprogrammingcontact-ship-it/noxium.git
cd noxium
go build -o ~/.local/bin/noxium .
```

Check version:

```bash
noxium version
```

## Hello World

Create `main.nox`:

```nox
owner main

import c all

f"main" paras() {
    io.print("Hello, Noxium!")
}

main()
```

Run:

```bash
noxium run main.nox
```

## Project Setup

```bash
noxium init
```

Creates a starter `main.nox` (and basic project files).

## CLI

```bash
noxium run <file.nox>                 # run with interpreter
noxium run --native <file.nox>        # run native C backend (supported subset, cached)
noxium check <file.nox>               # syntax/type-ish checks
noxium fmt <file.nox>                 # format code
noxium test [dir]                     # run .nox tests (default: tests)
noxium build <file.nox> -o app        # build native binary (supported subset)
noxium build <file.nox> --emit-c out.c
noxium doc <file.nox>                 # generate docs
noxium bench <file.nox>               # benchmark
noxium lsp                            # start language server
```

Useful run flags:

```bash
noxium run --safe app.nox             # disable run/fs/net by policy
noxium run --no-run app.nox
noxium run --no-fs app.nox
noxium run --no-net app.nox
noxium run --allow-run --allow-fs --allow-net app.nox
```

Environment sandbox flags:

```bash
NOX_SAFE=1 noxium run app.nox
NOX_ALLOW_RUN=0 noxium run app.nox
NOX_ALLOW_FS=0 noxium run app.nox
NOX_ALLOW_NET=0 noxium run app.nox
```

## Language Basics

### File header and imports

```nox
owner main

import c all          // load all standard modules
import c io
import c json
import c microservices
```

### Variables

```nox
var name = "Noxium"
var age = 1
var pi = 3.14
var ok = true
var nothing = null
```

### Strings and interpolation

Use `{expr}` inside strings:

```nox
var name = "world"
io.print("hello {name}")
io.print("2 + 2 = {2 + 2}")
```

Escape braces with `{{` and `}}`.

### Functions

```nox
f"add" paras(a, b) {
    return a + b
}

f"main" paras() {
    io.print(add(2, 3))
}

main()
```

### If / while / for

```nox
var x = 10
if x > 5 {
    io.print("big")
} else {
    io.print("small")
}

var i = 0
while i < 3 {
    io.print(i)
    i = i + 1
}

var nums = [1, 2, 3]
for n in nums {
    io.print(n)
}
```

### Lists and maps

```nox
var nums = [1, 2, 3]
push(nums, 4)
io.print(nums[0])
io.print(len(nums))

var user = {"name": "Alice", "age": 30}
io.print(user["name"])
user["role"] = "admin"
```

### Structs

```nox
struct User {
    name
    age
}

f"main" paras() {
    var u = User("Alice", 30)
    io.print(u.name)
}
main()
```

### Error handling (`attempt` / `handle`)

```nox
attempt {
    var data = json.decode("{bad json}")
    io.print(data)
} handle err {
    io.print("Error: {err}")
}
```

`err` is a professional error string (type + message + hint), so `io.print("Error: {err}")` gives a clear, professional error.

## Modules / Imports

Use:

```nox
import c all
```

or import specific modules:

```nox
import c io
import c text
import c math
import c json
```

Common module names:
- `io`, `text`, `math`, `data`, `noxmap`
- `fs`, `json`, `env`, `process`, `path`
- `net`, `microservices` (also includes REST API aliases), `rest`/`api` aliases
- `time`, `memory`, `characters`, `convert`, `types`
- `noxchart` (data + charts)
- `webforge` (websites `.wf` + Noxium backend APIs)
- `quantum`, `sentinel`, `forge`, `nexus`, `pulse`, `vault`, `cosmos`, `vision`, `neural`, `genesis`

---
## Module Reference

## `io` (input/output)

```nox
owner main
import c io

f"main" paras() {
    io.print("hello")
    var line = io.read_line()
    io.print("you typed: {line}")
}
main()
```

Common functions: `io.print(...)`, `io.read_line()`, file helpers (`read_text_file`, `write_text_file`, `append_text_file`, `file_exists`).

## `text` (strings)

```nox
owner main
import c io
import c text

f"main" paras() {
    var s = "  Hello Noxium  "
    io.print(text.trim(s))
    io.print(text.upper("noxium"))
    io.print(text.lower("NOXIUM"))
    io.print(text.contains("noxium", "oxi"))
    io.print(text.replace("hello world", "world", "noxium"))
    io.print(text.split("a,b,c", ","))
}
main()
```

Common: `length_of_text/join/split/trim/find/replace/upper/lower/contains`.

## `math`

```nox
owner main
import c io
import c math

f"main" paras() {
    io.print(math.sqrt(81))
    io.print(math.power(2, 8))
    io.print(math.abs(-5))
    io.print(math.floor(3.9))
    io.print(math.ceil(3.1))
    io.print(math.min(3, 9))
    io.print(math.max(3, 9))
}
main()
```

## `data` / lists / maps

```nox
owner main
import c io
import c data

f"main" paras() {
    var nums = [1, 2, 3]
    push(nums, 4)
    io.print(nums)
    io.print(len(nums))
    io.print(range_from_to(1, 5))

    var m = {"name": "Noxium", "year": 2026}
    io.print(keys_of(m))
    io.print(values_of(m))
    io.print(has_key(m, "name"))
}
main()
```

## `noxmap` (map module)

```nox
owner main
import c io
import c noxmap

f"main" paras() {
    var m = noxmap.make("name", "Alice", "age", 30)
    io.print(noxmap.get(m, "name"))
    m = noxmap.set(m, "role", "admin")
    io.print(noxmap.has(m, "role"))
    io.print(noxmap.keys(m))
    io.print(noxmap.values(m))
    io.print(noxmap.len(m))
    m = noxmap.delete(m, "age")
    io.print(m)
}
main()
```

## `fs` (files)

```nox
owner main
import c io
import c fs

f"main" paras() {
    fs.write("note.txt", "hello\n")
    fs.append("note.txt", "world\n")
    io.print(fs.exists("note.txt"))
    io.print(fs.read("note.txt"))
    io.print(fs.is_file("note.txt"))
    io.print(fs.size("note.txt"))
}
main()
```

Common: `read`, `write`, `append`, `exists`, `is_file`, `is_dir`, `mkdir`, `remove/delete`, `list_dir/read_dir`, `size`, `abs`, `name`.

## `json`

```nox
owner main
import c io
import c json

f"main" paras() {
    var obj = {"name": "Noxium", "ok": true, "n": 3}
    var text = json.encode(obj)
    io.print(text)

    var parsed = json.decode(text)
    io.print(parsed["name"])

    // plain-English aliases
    var text2 = json_text(obj)
    var parsed2 = json_read(text2)
    io.print(parsed2["ok"])

    // inside HTTP handlers: read request body JSON
    // var body = json_body(request)
    // return json_reply({"ok": true})
}
main()
```

Common: `encode/decode/pretty/read/make/parse` and aliases `text/read/body/reply`.

## `env`

```nox
owner main
import c io
import c env

f"main" paras() {
    io.print(env.cwd())
    env.set("NOX_DEMO", "1")
    io.print(env.get("NOX_DEMO"))
}
main()
```

## `process`

```nox
owner main
import c io
import c process

f"main" paras() {
    io.print(process.cwd())
    var out = process.run("echo hello")
    io.print(out)
}
main()
```

Note: process execution can be disabled by sandbox flags (`--no-run`, `NOX_ALLOW_RUN=0`, `NOX_SAFE=1`).

## `path`

```nox
owner main
import c io
import c path

f"main" paras() {
    io.print(path.join("/tmp", "demo.txt"))
    io.print(path.base("/tmp/demo.txt"))
    io.print(path.dir("/tmp/demo.txt"))
    io.print(path.ext("/tmp/demo.txt"))
}
main()
```

## `time`

```nox
owner main
import c io
import c time

f"main" paras() {
    io.print(current_timestamp())
    sleep_for_milliseconds(100)
    io.print("done")
}
main()
```

## `microservices` (REST API + microservices, one module)

`import c microservices` is the unified module for both REST APIs and microservices.
Aliases: `services`, `rest`, `api`.

### REST API (plain-English)

```nox
owner main

import c all
import c json
import c microservices

f"list_orders" paras(req) {
    return json_reply([{"id": 1, "item": "keyboard"}])
}

f"make_order" paras(req) {
    var body = json_body(req)
    return json_reply({"ok": true, "order": body})
}

f"main" paras() {
    var api = make_api("127.0.0.1", 8080)
    api_get(api, "/orders", list_orders)
    api_post(api, "/orders", make_order)
    io.print("API on http://127.0.0.1:8080")
    start_api(api)
}

main()
```

Test with curl:

```bash
curl http://127.0.0.1:8080/orders
curl -X POST http://127.0.0.1:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"item":"mouse","qty":2}'
```

### Microservice style

```nox
owner main

import c all
import c json
import c microservices

f"list_orders" paras(req) {
    return json_reply({"orders": [{"id": 1, "item": "keyboard"}]})
}

f"main" paras() {
    var svc = make_service("orders", "1.0.0", "127.0.0.1", 8769)
    service_get(svc, "/orders", list_orders)
    service_post(svc, "/orders", make_order)
    io.print("service on http://127.0.0.1:8769")
    start_service(svc)
}
main()
```

Common names:
- REST: `make_api`, `api_get`, `api_post`, `api_put`, `api_delete`, `start_api`, `stop_api`
- Microservice: `make_service`/`microservice`, `service_get/post/put/delete`, `service_route`, `service_start`, `service_info`, `service_health`

## `net` (low-level HTTP module)

`net` remains available for direct HTTP server helpers.

```nox
owner main
import c all
import c net

f"health" paras(request) {
    return {"ok": true}
}

f"main" paras() {
    var server = http_server("127.0.0.1", 8081)
    http_get(server, "/health", health)
    http_start(server)
}
main()
```



## Domain (`domain`) — custom/local/public website names

Use `domain` with WebForge/microservices to use a real website name instead of `127.0.0.1:8080`.

```nox
owner main
import c all
import c json
import c webforge
import c domain

f"hello_api" paras(req) { return json_reply({"ok": true, "message": "Hello"}) }

f"main" paras() {
    var app = make_web_app("127.0.0.1", 8080)
    web_page(app, "/", "website.wf")
    web_api_get(app, "/api/hello", hello_api)

    // 1) local custom domain (adds /etc/hosts mapping when permitted)
    var d = use_domain(app, "noxium-nexus.local")
    io.print("Website: {web_link(app)}")
    io.print(d.hosts)

    // 2) public domain config (Caddy + nginx + DNS instructions)
    var pub = make_public_domain_config("example.com", 8080, "Caddyfile")
    io.print(pub.dns_file)

    start_web_app(app)
}
main()
```

Functions:
- `use_domain(app, name)` — set domain, attempt local hosts mapping, return status
- `web_link(app)` — full URL (`http://name:port`)
- `domain_info(app)` — domain info
- `add_domain_host(domain, ip?)` — add hosts mapping manually
- `make_public_domain_config(domain, port, out_path?)` — writes Caddyfile, nginx config, DNS instructions

Local domain: opens as `http://noxium-nexus.local:8080` after hosts mapping.  
Public domain: point DNS to your server, run Caddy/nginx with generated config, run Noxium app on the configured port.
## WebForge (`webforge`) — `.wf` websites + Noxium backend

`webforge` serves a `.wf` webpage and Noxium API routes from one app (backend uses Noxium microservices/HTTP).

```nox
owner main

import c all
import c json
import c webforge

f"hello_api" paras(req) {
    return json_reply({"ok": true, "message": "Hello from NOXIUM NEXUS API"})
}

f"main" paras() {
    var app = make_web_app("127.0.0.1", 8080)
    web_page(app, "/", "website.wf")        // .wf or .html
    web_api_get(app, "/api/hello", hello_api)
    io.print("WEBFORGE running on http://127.0.0.1:8080")
    start_web_app(app)
}

main()
```

### `.wf` (v0.1) example

```wf
website "NOXIUM NEXUS" {
  page {
    title "NOXIUM NEXUS"
    heading "WELCOME TO THE NEXUS"
    paragraph "The future of developer communication."
    button "Enter Nexus" as enter_button

    section "Features" {
      card "Messaging" { paragraph "Communicate with developers." }
      card "File Sharing" { paragraph "Share your .nox projects." }
    }
  }

  design {
    background "#1a1b26"
    text color "#c0caf5"
    font "JetBrains Mono"

    heading { color "#bb9af7"; size 32; align center; }
    button enter_button { background "#7aa2f7"; color "#ffffff"; round corners 10; padding 14; glow "#7aa2f7"; }
  }

  behavior {
    when enter_button is clicked { show message "Welcome to NOXIUM NEXUS!"; }
  }
}
```

### Functions

- `make_web_app(host, port)` create web app
- `web_page(app, route, file)` serve `.wf`/`.html` page
- `web_api_get/post/put/delete(app, path, handler)` API routes
- `start_web_app(app)` start backend server

v0.1 compiles `.wf` page/design/behavior into HTML/CSS/JS served by Noxium.
## `noxchart` (data + charts)

`noxchart` handles data tables (CSV) and chart creation.
Data ops are Go-native; chart rendering uses Python `matplotlib`.

```nox
owner main
import c all
import c noxchart

f"main" paras() {
    var data = load_csv("sales.csv")
    io.print("rows: {count_rows(data)}")

    var march = keep_rows_where(data, "month", "March")
    var sorted = sort_rows_by(data, "revenue", "down")
    var top5 = first_rows(sorted, 5)
    var grouped = group_sum(data, "product", "revenue")
    var total = sum_column(data, "revenue")
    var avg = average_column(data, "revenue")

    io.print("total={total} avg={avg}")
    io.print(json.encode(grouped))

    make_bar_chart(top5, "product", "revenue", "Top 5 Products", "top5.png")
    make_line_chart(sorted, "product", "revenue", "Revenue", "line.png")
    make_pie_chart(grouped, "product", "revenue", "Revenue Share", "pie.png")
    make_scatter_chart(sorted, "product", "revenue", "Revenue Scatter", "scatter.png")
}
main()
```

Common functions:
- `load_csv`, `save_csv`, `count_rows`
- `keep_rows_where`, `sort_rows_by`, `first_rows`, `last_rows`
- `pick_columns`, `column_values`, `sum_column`, `average_column`, `group_sum`
- `make_bar_chart`, `make_line_chart`, `make_pie_chart`, `make_scatter_chart`

## `types` / conversion

```nox
owner main
import c all
import c types

f"main" paras() {
    var n = change_to("42", "int")
    var t = change_to(42, "text")
    io.print(n)
    io.print(t)
    io.print(type_of(n))
    io.print(can_change_to("123", "int"))
}
main()
```

## `convert`

```nox
owner main
import c io
import c convert

f"main" paras() {
    io.print(to_text(123))
    io.print(to_whole_number("42"))
    io.print(to_number("3.14"))
}
main()
```

## `characters`

```nox
owner main
import c io
import c characters

f"main" paras() {
    io.print(is_letter("A"))
    io.print(is_digit("7"))
    io.print(is_space(" "))
}
main()
```

## `memory`

Low-level memory helpers (advanced/optional). Use only when needed.

## `quantum`

```nox
owner main
import c io
import c quantum

f"main" paras() {
    io.print(quantum.workers())
    io.print(quantum.range(1, 5))
    quantum.sleep(100)
}
main()
```

## `sentinel` (safety helpers)

```nox
owner main
import c io
import c sentinel

f"main" paras() {
    io.print(sentinel.hash("hello"))
    io.print(sentinel.equal("a", "a"))
    io.print(sentinel.safe_path("folder/file.txt"))
}
main()
```

## `vault` (in-memory secrets)

```nox
owner main
import c io
import c vault

f"main" paras() {
    vault.set("api_key", "secret123")
    io.print(vault.has("api_key"))
    io.print(vault.get("api_key"))
}
main()
```

## `pulse` (logging/metrics)

```nox
owner main
import c pulse

f"main" paras() {
    pulse.log("started")
    pulse.metric("requests", 1)
}
main()
```

## `forge`, `nexus`, `cosmos`, `vision`, `neural`, `genesis`

Utility modules for project/files, URL joining, numeric helpers, file info, simple text scoring, and small generators.

```nox
owner main
import c all

f"main" paras() {
    io.print(cosmos.clamp(150, 0, 100))
    io.print(cosmos.distance(0, 0, 3, 4))
    io.print(vision.extension("report.csv"))
    io.print(neural.words("hello noxium world"))
}
main()
```

---

## Native / AOT Notes

Noxium has a native C backend for a supported subset:

```bash
noxium build app.nox -o app
noxium run --native app.nox
```

If a program uses unsupported features for AOT, use the normal interpreter:

```bash
noxium run app.nox
```

## Safety Notes

```bash
noxium run --safe app.nox
NOX_ALLOW_NET=0 noxium run app.nox
NOX_ALLOW_FS=0 noxium run app.nox
NOX_ALLOW_RUN=0 noxium run app.nox
```

## More Examples

See the `examples/` folder in this repo:
- `examples/microservice_orders.nox`
- `examples/rest_api_practice.nox`
- `examples/noxchart_data_chart.nox`
- `examples/module_fs_json_env.nox`
- `examples/module_text_math.nox`
- `examples/module_noxmap_data.nox`
