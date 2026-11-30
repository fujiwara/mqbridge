# mqbridge

Message bridge between RabbitMQ and SAKURA Cloud SimpleMQ.

User-facing behavior and configuration are documented in `README.md` and `spec.md`. This file only records what cannot be read off the code.

## Build & Test

```bash
go build ./cmd/mqbridge
docker compose up -d   # RabbitMQ on localhost:5672
go test -v -race ./...
```

- SimpleMQ and Secret Manager tests need no external service (in-process mocks).
- Tests that need RabbitMQ are skipped locally when it is unreachable, so start it before changing RabbitMQ-related code. In CI (`CI` set) an unreachable RabbitMQ is a failure.

## Conventions

- CLI logic lives in the `mqbridge` package, not `main`, for testability.
- Take constants and defaults from upstream SDKs when available (e.g. the SimpleMQ default API URL) instead of hardcoding them.
- Test helpers that need unexported fields go in `export_test.go` (package `mqbridge`, not `mqbridge_test`). Do not put test-only helpers in production code files.
- When adding a feature, add tests that cover both a single destination and multiple destinations (fan-out).
- Use `t.Context()` instead of `context.Background()` in tests.
- Run `go fmt ./...` and `go fix ./...` before commit.
