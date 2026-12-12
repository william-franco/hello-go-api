# Hello Go API

Minimal Go REST API: health check, JSON greetings, Swagger documentation, and local or container execution via **Kiri**.

See [CHANGELOG.md](CHANGELOG.md) for release history. Project layout: [ARCH.md](ARCH.md) (Clean Architecture).

## Run Project

```bash
go build -o bin/api ./cmd/api
go run ./cmd/api
```

Default port is `8080` (`http://localhost:8080`). To match compose, set `PORT=8090` before starting the server.

For Swagger UI and permissive CORS locally, set `APP_ENV=development` (see below). Without it, the server behaves like production (no `/swagger` routes).

## Unit tests

```bash
go test ./... -race -count=1
# or
make test
```

## Swagger

Swagger **HTTP routes** (`/swagger/*`) are registered only when `APP_ENV=development` (e.g. Kiri compose). Generated files under `docs/` remain in the repo for CI; they are not served in production-like runs.

Generate or refresh docs after changing handler annotations:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
make swagger
```

| Resource | URL when `APP_ENV=development` (compose :8090) | Local :8080 with `APP_ENV=development` |
|----------|-----------------------------------------------|----------------------------------------|
| Swagger UI | http://localhost:8090/swagger/index.html | http://localhost:8080/swagger/index.html |
| OpenAPI JSON | http://localhost:8090/swagger/doc.json | http://localhost:8080/swagger/doc.json |

## CORS

| Variable | Values | Behavior |
|----------|--------|----------|
| `APP_ENV` | `development` | Allows all origins (`*`) for browser clients |
| `APP_ENV` | other / unset | Uses `CORS_ALLOWED_ORIGINS` (comma-separated list, e.g. `https://app.example.com`) |

`compose.yaml` sets `APP_ENV=development` for local containers. In production, omit `APP_ENV=development` and set explicit origins.

## Run with Kiri (Docker)

On **Linux**, the Kiri daemon must be running before any `kiri compose` (otherwise: *needs root: sudo kiri daemon*):

```bash
sudo kiri daemon          # in one terminal, or in the background
docker context use kiri     # if the default context still points to another engine
```

From this project directory:

```bash
kiri compose build
kiri compose up -d          # note the space: "up -d", not "up-d"
```

Equivalent with Docker Compose (classic engine at `/var/run/docker.sock`):

```bash
docker compose build
docker compose up -d
```

To stop: `kiri compose down` or `docker compose down`.

### Docker image (multi-stage)

The [`Dockerfile`](Dockerfile) follows [official golang](https://hub.docker.com/_/golang) dependency caching **only in the build stage** (`go.mod` / `go.sum` → `go mod download`). It does **not** use `FROM golang` as the runtime (minimal final image without the SDK):

| Stage | Image | Role |
|-------|--------|------|
| build | `golang:1.23-bookworm` | builds `./cmd/api` (static, `CGO_ENABLED=0`) |
| run | `distroless/static-debian12:nonroot` | `/api` binary, non-root user (`scratch` + `USER 65532` may fail `exec` on some engines) |

Local build: `make docker-build` or `docker build -t hello-go-api:local .`

`compose.yaml` sets `read_only: true` and a non-root process (`distroless:nonroot`). Avoid `security_opt: no-new-privileges` on some Kiri/Docker engines (`exec /api: operation not permitted`).

## Request logs

Each HTTP request writes one line to **stdout** (view with `kiri compose logs -f api` or `docker compose logs -f api`).

| Variable | Values | Purpose |
|----------|--------|---------|
| `LOG_FORMAT` | `json` (compose) / `text` (local default) | `slog` output format |

Example (`LOG_FORMAT=json`):

```json
{"time":"...","level":"INFO","msg":"access","method":"GET","path":"/api/v1/hello","status":200,"duration_ms":1,"bytes":28,"request_id":"...","remote_addr":"..."}
```

## CI (GitHub Actions)

Workflow [`.github/workflows/ci.yml`](.github/workflows/ci.yml) on `push` / `pull_request`:

- **test** — `go mod verify`, `go vet`, `go test -race`
- **swagger** — `swag init` and diff on `docs/`
- **docker** — image build + smoke (`scripts/e2e-smoke.sh`)

Mirror locally: `make test && make swagger && git diff docs/ && make docker-build`

## Smoke test (E2E)

With the API listening on **8090** (container or `PORT=8090 go run ./cmd/api`):

```bash
make smoke
# BASE_URL=http://localhost:8080 make smoke   # when using go run only
```

## Accessing

| Endpoint | Example (Kiri, host 8090) |
|----------|-------------------------|
| Health | http://localhost:8090/health |
| Default hello | http://localhost:8090/api/v1/hello |
| Hello by name | http://localhost:8090/api/v1/hello/World |

## Structure

```mermaid
flowchart TB
  main[cmd/api main] --> wire[app.BuildRouter]
  wire --> HTTP[infrastructure/http]
  HTTP --> App[application]
  App --> Domain[domain]
```

## Stack

| Technology | Version |
|------------|---------|
| Go | 1.23 |
| Chi | v5.2.1 |
| go-chi/cors | v1.2.1 |
| Swag | v1.16.4 |
| http-swagger v2 | v2.0.2 |
| Compose host port | 8090 |

## Architecture

Clean Architecture em camadas reduzidas: **domain** (`Greet`), **application** (`HelloService` + DTOs), **infrastructure/http** (handlers, router, middleware, config). Composição em `internal/app/wire.go`. Sem pacote `ports` (sem persistência externa). Detalhes em [ARCH.md](ARCH.md).

```
internal/
├── domain/
├── application/
│   └── dto/
├── app/
│   └── wire.go
└── infrastructure/
    ├── config/
    └── http/
        ├── handler/
        ├── router/
        └── middleware/
```

## Commits

```
git add . && git commit -m ":rocket: Initial commit." && git push
git add . && git commit -m ":building_construction: Added initial project architecture." && git push
git add . && git commit -m ":building_construction: Update project architecture." && git push
git add . && git commit -m ":memo: Updated project documentation." && git push
git add . && git commit -m ":memo: Updated code documentation." && git push
git add . && git commit -m ":white_check_mark: Added feature xyz." && git push
git add . && git commit -m ":wrench: Fixed xyz usage." && git push
git add . && git commit -m ":heavy_minus_sign: Removed xyz." && git push
git add . && git commit -m ":memo: Adjusted project imports." && git push
git add . && git commit -m ":arrow_up: Updated dependencies." && git push
git add . && git commit -m ":arrow_down: Removed dependencies." && git push
git add . && git commit -m ":wastebasket: Removed unused code." && git push
git add . && git commit -m ":test_tube: Added test functionality xyz." && git push
git add . && git commit -m ":construction_worker: Building in progress." && git push
git add . && git commit -m ":construction_worker: Added CI build system." && git push
```

## License

MIT License

Copyright (c) 2026 William Franco

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.