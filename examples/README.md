# Noxium Examples

## Systems programming
- `systems_programming.nox` — structs, fs/env/process/json/noxmap, config parsing, errors.

```bash
noxium run examples/systems_programming.nox
```

## REST API
- `rest_api.nox` — HTTP server with GET/POST routes and JSON responses.

```bash
noxium run examples/rest_api.nox
# then:
# curl http://127.0.0.1:8080/health
# curl http://127.0.0.1:8080/hello?name=Nova
# curl -X POST http://127.0.0.1:8080/echo -d '{"msg":"hi"}'
```

## Microservice
- `microservice.nox` — Noxium microservice with built-in `/health` and `/info`, plus custom routes.

```bash
noxium run examples/microservice.nox
# then:
# curl http://127.0.0.1:8090/health
# curl http://127.0.0.1:8090/info
# curl http://127.0.0.1:8090/hello?name=Nova
```
