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

The Stage 01 gateway prints `DialDeputy gateway started` and exits.
It does not listen on a port or require credentials. The settings in
[`.env.example`](.env.example) are placeholders for later stages.

Run `go test ./...` to check the startup message and `go build ./...` to
verify that all packages compile.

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
