---
name: rule-to-guardrail
description: Convert human code-review corrections or recurring AI mistakes into executable lint rules, AST tests, or CI checks instead of appending prose to AGENTS.md. Activate whenever the user corrects a mistake or asks the agent to "remember this rule".
---

# Rule-to-Guardrail (Deterministic Taste Enforcement)

> *"Prose rules in `AGENTS.md` decay into context slop; deterministic checks enforce taste forever."*

When the user corrects a bug pattern, architectural violation, or style drift:

1. **Ask first: Can a machine verify this?**
   - Import boundary? -> Write an AST / dependency test.
   - Forbidden API or unsafe pattern? -> Add a `ruff` / ESLint / custom check script wired into CI.
   - Invariant on data/math? -> Add a property or regression unit test.
2. **Only write to `AGENTS.md` / `CLAUDE.md` when no static or runtime oracle can express the rule** (e.g., product priorities, approval boundaries).
3. **Keep root instructions lean**: State the invariant in one sentence and link to the executable verifier.
