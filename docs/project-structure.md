# DialDeputy project structure

The repository root contains a single Go module defined in [go.mod](../go.mod).
Stage 01 has one executable and uses only the Go standard library.

| Path | Responsibility |
| --- | --- |
| `cmd/` | Groups executable programs, each in its own directory. |
| [cmd/gateway/](../cmd/gateway/) | The gateway's `main` package. `main.go` prints a startup message and exits. `main_test.go` checks the output. |
| `docs/` | Holds this guide, the [system architecture](architecture.md) and the [build checklist](build-checklist.md). |
| [.env.example](../.env.example) | Lists placeholder settings for future stages. The gateway currently needs no configuration. |

See the [README](../README.md) for local run instructions and the build
checklist for the planned layout as new packages are introduced.
