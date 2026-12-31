# DialDeputy repository instructions

These instructions apply throughout the repository.

## Development Workflow

- Before changing architecture or implementation, read [the architecture](docs/architecture.md),
  [the build checklist](docs/build-checklist.md) and relevant component documentation.
- Follow the current checklist stage and requested scope. Defer future features
  and preserve unrelated files and existing user work.
- Challenge assumptions when evidence suggests a problem. Explain the risk,
  propose an alternative and describe how to verify it.
- Never expose credentials or sensitive information. Load credentials at
  runtime and use placeholders in examples.
- Never weaken tests or security checks to make them pass.
- Do not commit, push, merge or create pull requests unless explicitly requested.

## Go

- Write idiomatic Go, handle errors explicitly and propagate cancellation
  through `context.Context`.
- Prefer the standard library where it fits. Add dependencies or abstractions
  only for a concrete need and explain the benefit.

## Mandatory Verification

- Add or update automated tests for behavioral changes. Keep Go tests in
  adjacent `_test.go` files, cover failure paths and sanitize external service fixtures.
- After any Go code change, run all five checks in order:
  1. `gofmt -w` on modified Go files
  2. `go vet ./...`
  3. `go test ./...`
  4. `go test -race ./...`
  5. `go build ./...`
- When Docker configuration or container behavior changes, build the image
  and run the container to verify the affected behavior.
- Verify affected HTTP endpoints, including expected status codes and responses.
- Always run `git diff --check`. Skip irrelevant checks for documentation-only changes.
- Investigate failures, fix those introduced by your changes and rerun affected checks.
  Never claim a check passed without running it.

## Post-Implementation Report

After each implementation task, provide:

- A concise summary and the responsibilities of each file created or modified.
- How the implementation works internally, including important engineering
  decisions, alternatives considered and trade-offs.
- A compact verification table with results. Identify pre-existing failures
  and explain any checks that could not run.
- Manual test commands and expected outputs where applicable.
- Remaining limitations and potential improvements.

Explain unfamiliar concepts in plain English with practical examples.
Keep the level of detail proportional to the task.

## Documentation

- Keep documentation synchronized with code changes. Distinguish planned
  capabilities from implemented and verified behavior. Check off completed
  items in `docs/build-checklist.md`.
- Record lasting design decisions in `docs/architecture.md`.
- Maintain `docs/project-structure.md` as the central reference when adding,
  renaming, removing or changing significant directories and packages.
  Describe each one's purpose, responsibilities and important relationships.
- Add a directory README only when a component needs substantial independent
  documentation.

## Caller privacy and demo safety

- Keep phone numbers, transcripts, prompts and credentials out of logs,
  traces, test fixtures and reports. Use synthetic data for tests.
- Restrict demo calls to consenting test destinations. Keep orders simulated
  and require explicit caller approval of the exact terms.
