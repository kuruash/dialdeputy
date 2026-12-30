# DialDeputy project structure

The repository root contains a single Go module defined in [go.mod](../go.mod).
The Stage 02 HTTP gateway uses only the Go standard library.

| Path | Responsibility |
| --- | --- |
| [.github/workflows/ci.yml](../.github/workflows/ci.yml) | Runs formatting, vet, unit tests, race detection, compilation and a Docker build on pull requests and pushes to `main`. |
| [Dockerfile](../Dockerfile) | Builds the gateway with Go and runs the compiled binary as a non-root user on Alpine Linux. |
| [.dockerignore](../.dockerignore) | Limits build inputs to `go.mod` and non-test Go sources under `cmd/` and `internal/`. |
| `cmd/` | Groups executable programs, each in its own directory. |
| [cmd/gateway/main.go](../cmd/gateway/main.go) | Validates `PORT`, routes readiness requests to the voice package and manages HTTP startup and shutdown. |
| [cmd/gateway/main_test.go](../cmd/gateway/main_test.go) | Checks the default port, custom ports and invalid settings. |
| `internal/` | Holds Go packages for use within DialDeputy. |
| [internal/voice/health.go](../internal/voice/health.go) | Defines the voice gateway's GET-only readiness handler. It has no external service dependencies. |
| [internal/voice/health_test.go](../internal/voice/health_test.go) | Checks status, headers, JSON and rejected methods using `httptest`. |
| `docs/` | Holds this guide, the [system architecture](architecture.md) and the [build checklist](build-checklist.md). |
| [.env.example](../.env.example) | Shows an example port and placeholders for future settings. The gateway reads only `PORT` from the process environment. |

See the [README](../README.md) for local run instructions and the build
checklist for the planned layout as new packages are introduced.
