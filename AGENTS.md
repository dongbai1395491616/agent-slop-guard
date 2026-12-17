# AGENTS.md

`agent-slop-guard` (`asg`) enforces deterministic anti-slop guardrails for AI coding agents.

## Always-On Invariants
- Keep every source file under 800 lines and every function under 100 lines with nesting depth <= 5.
- Never swallow exceptions silently (`ASG001`), leave placeholder stubs (`ASG002`), or leak conversational comments (`ASG003`).
- Prefer executable unit tests and `ruff` / `asg` checks over adding prose rules to this file.

## Verification Gate (Run Before Every Commit)
```bash
ruff check src tests
pytest -v
asg scan . --fail-on low --max-slop-score 0
```

## Progressive-Disclosure Skills (Load On Demand Only)
- `skills/restate-first/SKILL.md` — before multi-file edits or ambiguous tasks.
- `skills/de-slop-diff/SKILL.md` — self-reviewing `git diff` before closing a task.
- `skills/rule-to-guardrail/SKILL.md` — converting human review feedback into deterministic tests/rules.
- `skills/context-diet/SKILL.md` — auditing and slimming agent instruction files.
