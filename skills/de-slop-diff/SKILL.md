---
name: de-slop-diff
description: Audit and strip AI-generated code slop from uncommitted git diffs before finishing a task. Activate after implementing features/fixes and before committing or reporting completion.
---

# De-Slop Diff (Pre-Commit Deterministic Self-Review)

Run deterministic slop checks on every diff you author before declaring work complete:

```bash
asg scan --diff --fail-on medium
```

## Checklist Before Closing a Turn
1. **No swallowed errors (`ASG001`)**: Every `except` / `catch` must handle a specific failure mode, log context, or re-raise.
2. **No placeholders (`ASG002`)**: Zero `TODO: implement`, `pass` stubs, or `// ... rest of logic`.
3. **No chat narration (`ASG003`)**: Delete comments describing *what* the syntax already says; comment only *why* and non-obvious invariants.
4. **Reuse before reinventing (`ASG008`)**: Grep existing helpers before writing a new utility function.
5. **Minimal diff**: Revert drive-by formatting, unused imports, and debug prints (`ASG007`).
