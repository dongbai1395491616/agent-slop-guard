---
name: context-diet
description: Audit and slim down bloated AGENTS.md, CLAUDE.md, GEMINI.md, and .cursorrules files using progressive disclosure. Activate when instruction files exceed 16 KiB / 400 lines or contain duplicate/contradictory mandates.
---

# Context Diet (Prompt Hygiene & Progressive Disclosure)

Bloated always-on instruction files burn prompt cache, dilute attention, and lower coding agent accuracy.

## Procedure
1. Measure current context footprint:
   ```bash
   asg scan --context-only
   ```
2. **Classify every paragraph** in `AGENTS.md` / `CLAUDE.md`:
   - **Always-on invariant** (applies to >80% of turns, e.g., safety boundaries, test command): keep in root file, stated **once**, crisp and imperative.
   - **Task-specific workflow** (release steps, DB migration, UI review, debugging playbook): extract into `skills/<topic>/SKILL.md` with clear trigger description in YAML frontmatter.
   - **Enforceable code rule** (naming, forbidden calls, formatting): migrate into linter/test config (`rule-to-guardrail`) and delete the prose paragraph.
3. Verify `asg scan --context-only --fail-on medium` exits `0` (root file < 16 KiB, zero duplicate mandates, zero ALL-CAPS begging).
