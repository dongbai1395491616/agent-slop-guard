# Contributing to agent-slop-guard

Thanks for contributing! Keep changes focused, zero-dependency, and backed by deterministic tests.

## Local Verification Checklist

Before opening a pull request, run:

```bash
test -z "$(gofmt -l .)"
go vet ./...
go test -race -cover ./...
go run ./cmd/asg scan . --fail-on low --max-slop-score 0
```

## Guidelines
- Keep `go.mod` free of third-party runtime dependencies (`CGO_ENABLED=0` static build).
- Every bugfix or new rule (`ASGxxx`) must include regression unit tests covering both positive detection and false-positive avoidance.
- Update `CHANGELOG.md` under `[Unreleased]` for user-visible changes.
