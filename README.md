# DialDeputy

**Under development** for the Twilio Voice AI Hackathon 2026–2027.

DialDeputy is a planned real-time voice AI assistant written in Go. Its goal
is to let callers compare options across businesses in a single phone call.

Many businesses only confirm prices and availability by phone. Finding a
meal within a budget and pickup window can mean calling several restaurants,
taking notes and starting over when plans change.

## Run the gateway locally

With Go 1.26.5 or later installed, run this command from the repository root.

```sh
go run ./cmd/gateway
```

The gateway listens on all interfaces and runs until you press Ctrl+C.
In a second terminal, check readiness.

```sh
curl -i http://localhost:8080/health/ready
```

Expect HTTP 200, `Content-Type: application/json` and `{"status":"ready"}`.
Only GET is supported. Other methods return HTTP 405. This check only
confirms that the gateway can serve HTTP requests.

The gateway reads `PORT` from the process environment. It defaults to 8080
when unset and rejects empty values or anything outside the decimal range
1–65535. It does not load `.env` files or require credentials.
To use a different port, stop the first process and run
`PORT=18080 go run ./cmd/gateway`. Use port 18080 in the curl command too.

## Run the gateway with Docker

With Docker running and port 8080 free, run these commands from the repository root.

```sh
docker build -t dialdeputy-gateway:local .
docker run -d --rm --name dialdeputy-gateway -p 127.0.0.1:8080:8080 dialdeputy-gateway:local
docker exec dialdeputy-gateway wget -qO- http://127.0.0.1:8080/health/ready
```

The last command checks readiness inside the container. Expect
`{"status":"ready"}`. To stop and remove the container, run
`docker stop dialdeputy-gateway`.

## Check the code

```sh
go vet ./...
go build ./...
go test ./...
go test -race ./...
```

## Planned first demo

A caller would ask DialDeputy to check pickup prices at two consenting test
restaurants. The caller could lower the budget mid-call and hear which
quotes still qualify. DialDeputy would read back the exact terms and ask
for explicit approval before placing a simulated order. No real purchases
or charges are planned for the demo.

## Planned technology stack

| Area | Technology |
| --- | --- |
| Gateway and background worker | Go standard library, including `net/http` |
| Voice and messaging | Twilio Programmable Voice, ConversationRelay and secure WebSockets via `coder/websocket` |
| AI orchestration | CloudWeGo Eino with OpenAI GPT-5.4 mini |
| Task state and job queue | PostgreSQL via `pgx` |
| Development and hosting | Docker Compose locally and Render for deployment |
| Observability | OpenTelemetry and Go's `log/slog` |

## Project documents

- [Project structure](docs/project-structure.md) describes the current directories and packages.
- [System architecture](docs/architecture.md) explains the design, trade-offs and safety boundaries.
- [Build checklist](docs/build-checklist.md) outlines the milestones and how to verify each one.

Licensed under the [Apache License 2.0](LICENSE).
