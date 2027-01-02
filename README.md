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

### Optional voice configuration

The gateway reads its environment once at startup. Leave all four voice
settings unset or empty to run health checks without credentials. If any
has a value, startup requires the complete group.

| Variable | Expected value |
| --- | --- |
| `TWILIO_ACCOUNT_SID` | `AC` followed by 32 hexadecimal digits |
| `TWILIO_AUTH_TOKEN` | A nonblank token |
| `TWILIO_PHONE_NUMBER` | E.164 format, starting with `+` and a nonzero digit, with 2–15 digits total |
| `PUBLIC_BASE_URL` | An HTTPS URL with a hostname and no embedded credentials, such as `https://gateway.example.com` |

These checks only validate format. They do not contact Twilio or enable calls.

Use [.env.example](.env.example) as a reference. If you have a trusted,
shell-compatible `.env` with `NAME=value` assignments, run the following
from the repository root in Bash or Zsh. Sourcing executes shell code.
The subshell keeps the exports local to this run.

```sh
(
  set -a
  . ./.env || exit 1
  set +a
  go run ./cmd/gateway
)
```

Keep `.env` out of Git. On Render, set the voice variables in the web
service’s **Environment** settings and use the `PORT` supplied by Render.
See [operations](docs/operations.md#configuration) for deployment details.

## Incoming voice webhook

Set `PUBLIC_BASE_URL` to the public HTTPS origin, such as
`https://gateway.example.com`. The gateway uses its host and optional port
for both routes. Send form-encoded POST requests to `/twilio/voice`.
The Twilio Go SDK verifies the signature against the public HTTPS URL,
including the original query string, and the submitted form fields.
The gateway ignores forwarded host and protocol headers.

A valid request returns HTTP 200 with TwiML that instructs Twilio to
connect to `wss://gateway.example.com/twilio/relay` and play a welcome
greeting. The gateway handles the WebSocket upgrade on that path.

Run `go test -v ./internal/voice -run TestVoiceWebhook` to exercise the signed
request and rejection cases locally without contacting Twilio. With the
gateway running on port 8080, try an unsigned request:

```sh
curl -i -d 'CallSid=synthetic' http://localhost:8080/twilio/voice
```

Expect 403 with voice settings or 503 without them. Other methods return
405. For requests with a signature header, malformed or duplicate form
fields return 400 and bodies over 64 KiB return 413.

### ConversationRelay

The gateway checks the signature on `GET /twilio/relay` before upgrading.
Missing or invalid signatures return 403. Without voice settings, the route
returns 503 and readiness remains available.

Each socket must send a setup message with the configured account SID and
unique active call and session IDs. The gateway uses a stateless
`FixedResponder` that emits `{"type":"text","token":"I heard you.","last":true}`.
Each call numbers completed, nonblank prompts from 1 and passes their exact
text to the responder. Partial and blank prompts leave the current turn alone.

The TwiML sets `interruptible="speech"` and `reportInputDuringAgentSpeech="speech"`
so Twilio can stop playback and report speech during a reply. An interrupt
or a new completed prompt cancels the previous turn on the same socket.
The relay rejects late output and skips canceled fragments awaiting delivery.
Playback of audio already sent must be checked on a live call.

Run the local interruption and TwiML checks with synthetic inputs:

```sh
go test -race -count=100 -timeout=120s -run 'Interrupt|TestVoiceWebhook$|TestStreamingCancelFullQueue' ./internal/voice
```

Run a local simulation with synthetic events and no credentials:

```sh
go test -v ./internal/voice -run 'TestSignedVoiceToRelay|TestRelay'
```

Expect `PASS`. The tests exercise the signed webhook, TwiML and local
WebSocket clients. They do not verify speech playback or Render routing.

### Verify progressive delivery locally

```sh
go test -race -count=100 -timeout=90s -run '^TestStreaming' ./internal/voice
```

Expect `ok`. A test-only responder waits for the local WebSocket client to
read the first fragment before generating the next one. These tests also
check fragment boundaries across turns, concurrent calls, disconnects and
cancellation while the output queue is full. The gateway still uses
`FixedResponder` in production.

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
