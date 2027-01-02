# DialDeputy project structure

The repository root contains a single Go module defined in [go.mod](../go.mod).
The gateway uses the official Twilio Go SDK for signature validation.
[go.sum](../go.sum) records dependency checksums.

| Path | Responsibility |
| --- | --- |
| [.github/workflows/ci.yml](../.github/workflows/ci.yml) | Runs formatting, vet, unit tests, race detection, compilation and a Docker build on pull requests and pushes to `main`. |
| [Dockerfile](../Dockerfile) | Builds the gateway with Go and runs the compiled binary as a non-root user on Alpine Linux. |
| [.dockerignore](../.dockerignore) | Limits build inputs to `go.mod`, `go.sum` and non-test Go sources under `cmd/` and `internal/`. |
| `cmd/` | Groups executable programs, each in its own directory. |
| [cmd/gateway/main.go](../cmd/gateway/main.go) | Loads gateway configuration, routes readiness and incoming voice requests to the voice package and coordinates HTTP and WebSocket shutdown. |
| [cmd/gateway/main_test.go](../cmd/gateway/main_test.go) | Checks startup errors and routing without voice configuration. |
| `internal/` | Holds Go packages for use within DialDeputy. |
| [internal/config/config.go](../internal/config/config.go) | Reads the process environment, validates the gateway port and checks optional voice settings before startup. |
| [internal/config/config_test.go](../internal/config/config_test.go) | Tests port defaults and limits, missing settings, synthetic voice configuration and safe errors. |
| [internal/voice/health.go](../internal/voice/health.go) | Defines the voice gateway's GET-only readiness handler. It has no external service dependencies. |
| [internal/voice/health_test.go](../internal/voice/health_test.go) | Checks status, headers, JSON and rejected methods using `httptest`. |
| [internal/voice/webhooks.go](../internal/voice/webhooks.go) | Validates signed form requests and encodes ConversationRelay TwiML using the configured public host. |
| [internal/voice/webhooks_test.go](../internal/voice/webhooks_test.go) | Signs synthetic requests locally and checks proxy handling, errors and XML output. |
| [internal/voice/relay.go](../internal/voice/relay.go) | Authenticates upgrades, manages per-call sessions with coder/websocket, and coordinates the reader, bounded response workers and serialized writer. |
| [internal/voice/relay_test.go](../internal/voice/relay_test.go) | Exercises the signed webhook-to-relay flow, isolation, error handling, interruption and shutdown using local sockets. |
| [internal/voice/responder.go](../internal/voice/responder.go) | Defines the responder interface and the fixed reply injected by the gateway. |
| [internal/voice/responder_test.go](../internal/voice/responder_test.go) | Checks exact input, turn numbering, output errors, isolation, interruption and shutdown. |
| [internal/voice/streaming_test.go](../internal/voice/streaming_test.go) | Uses a test-only responder and local WebSockets to verify progressive delivery, ordering and caller isolation. Tests cancellation on disconnect and with a full output queue. |
| [internal/voice/interruption_test.go](../internal/voice/interruption_test.go) | Exercises mid-stream cancellation, replacement prompts, late output, caller isolation and disconnect cleanup. |
| `docs/` | Holds this guide, the [system architecture](architecture.md) and the [build checklist](build-checklist.md). |
| [.env.example](../.env.example) | Lists the local port, optional voice settings and placeholders for later stages. |

See the [README](../README.md) for local run instructions and the build
checklist for the planned layout as new packages are introduced.
