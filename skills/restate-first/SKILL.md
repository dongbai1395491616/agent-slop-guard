---
name: restate-first
description: Restate user goal, invariants, blast radius, and deterministic verification criteria before editing non-trivial code. Activate before multi-file changes, refactors, or ambiguous requests.
---

# Restate First (Anti-Slop Alignment Protocol)

Before writing or modifying non-trivial code, align on problem framing in **6 lines or fewer**:

1. **Goal**: State in your own words what outcome the user wants (not just which file to touch).
2. **Invariants & Boundaries**: List contracts, public APIs, or files that must **not** change.
3. **Deterministic Oracle**: Specify the exact executable check (unit test, typecheck, `asg scan --diff`, build) that proves correctness.

## Hard Rules
- If two plausible interpretations lead to incompatible designs, ask **one** focused question before writing code.
- Skip ceremony on trivial 1-line fixes; apply strictly when blast radius crosses modules or contracts.
