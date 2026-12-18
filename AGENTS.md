# AGENTS.md

`agent-slop-guard` (`asg`) is a zero-dependency Go single-binary guardrail suite for AI coding agents.

## Always-On Invariants
- Keep every source file under 800 lines and every function under 100 lines with nesting depth <= 5.
- Never swallow errors/exceptions silently (`ASG001`), leave placeholder stubs (`ASG002`), or leak conversational comments (`ASG003`).
- Keep `go.mod` free of unnecessary third-party dependencies and ensure `CGO_ENABLED=0` cross-compilation stays green.
- Prefer executable Go unit tests, `go vet`, and `asg` checks over adding prose rules to this file.

## Verification Gate (Run Before Every Commit)
```bash
test -z "$(gofmt -l .)"
go vet ./...
go test -race -v ./...
go run ./cmd/asg scan . --fail-on low --max-slop-score 0
```

## Progressive-Disclosure Skills (Load On Demand Only)
- `skills/restate-first/SKILL.md` — before multi-file edits or ambiguous tasks.
- `skills/de-slop-diff/SKILL.md` — self-reviewing `git diff` before closing a task.
- `skills/rule-to-guardrail/SKILL.md` — converting human review feedback into deterministic tests/rules.
- `skills/context-diet/SKILL.md` — auditing and slimming agent instruction files.
