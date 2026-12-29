# DialDeputy

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
![Status](https://img.shields.io/badge/status-in_development-orange)
![Python](https://img.shields.io/badge/Python-3.12+-blue)
![Twilio](https://img.shields.io/badge/Twilio-ConversationRelay-red)

**One call. Consider it handled.**

DialDeputy is an open-source AI voice concierge that helps people
delegate everyday tasks through a single phone call.

## The Problem

Everyday tasks often require searching multiple websites, calling
businesses, checking availability, comparing prices, and coordinating
with different people.

Many businesses still rely on phone calls and have no public APIs
or online booking systems.

## The Solution

DialDeputy is designed to handle these interactions on your behalf.

Call a single phone number, explain what you need, and let your
personal AI assistant coordinate the rest.

## Example

> Find me chicken biryani under $20 within five miles that I can
> pick up in the next 30 minutes.

DialDeputy will:

1. Understand your requirements.
2. Discover relevant nearby businesses.
3. Contact participating businesses.
4. Collect pricing and availability.
5. Compare the available options.
6. Request your confirmation.
7. Complete the approved order.
8. Send an SMS confirmation.

## Planned Features

- Real-time conversational voice interactions
- Customizable voices and personalities
- Intelligent task decomposition
- Concurrent outbound phone calls
- Business discovery and comparison
- Human-in-the-loop confirmations
- Interruption handling
- Failure recovery and retry mechanisms
- Cross-call context management
- SMS notifications

## Proposed Technology Stack

| Component | Technology |
|-----------|------------|
| Backend | Python, FastAPI |
| Voice Infrastructure | Twilio ConversationRelay |
| Telephony | Twilio Programmable Voice |
| Communication | WebSockets |
| Database | PostgreSQL |
| Session Management | Redis |
| AI | LLM provider adapters |
| Deployment | Docker |

## Project Status

Under active development.

Built for the Twilio Voice AI Hackathon 2026–2027.

## License

Apache License 2.0
