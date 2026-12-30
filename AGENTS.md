# DialDeputy repository instructions

These instructions apply throughout the repository.

## Scope and decisions

- Before changing architecture or implementation, read [the architecture](docs/architecture.md),
  [the build checklist](docs/build-checklist.md) and any relevant component documentation.
- Follow the current checklist stage and the requested scope. Defer later
  components until their stage. Leave unrelated files and existing user work alone.
- Challenge assumptions when evidence suggests a problem. Explain the risk,
  propose an alternative and describe how to verify it.
- Explain significant engineering decisions, the alternatives considered and
  their trade-offs. Record lasting design decisions in the architecture document.

## Go and testing

- Write idiomatic Go and format changed Go files with `gofmt`. Handle errors
  explicitly and propagate cancellation through `context.Context`.
- Prefer the standard library where it fits. Add dependencies or abstractions
  only for a concrete need and explain the benefit.
- Include tests for new functionality in adjacent `_test.go` files. Cover
  failure paths and use sanitized fixtures for external services.
- Run `go test ./...` for Go changes and `go test -race ./...` for concurrent
  code. Report what passed, what failed and what could not be tested.

## Documentation

- Keep documentation synchronized with code changes. Distinguish planned
  capabilities from implemented and verified behavior.
- Maintain `docs/project-structure.md` as the central reference when adding,
  renaming, removing or changing significant directories and packages.
  Describe each one's purpose, responsibilities and important relationships.
- Add a directory README only when a component needs substantial independent
  documentation.
- Keep updating the documentation whereever there are code changes and also 
  build-checklist if we completed it update it with checkmarks.

## Secrets and caller privacy

- Never commit secrets or expose sensitive information. Load credentials at
  runtime and use placeholders in examples.
- Keep phone numbers, transcripts, prompts and credentials out of logs,
  traces, test fixtures and reports. Use synthetic data for tests.
- Restrict demo calls to consenting test destinations. Keep orders simulated
  and require explicit caller approval of the exact terms.
