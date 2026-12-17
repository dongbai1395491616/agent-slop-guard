"""AI Agent instruction & context hygiene auditor (AGENTS.md / CLAUDE.md / .cursorrules)."""

from __future__ import annotations

import re
from pathlib import Path

from .models import RULES, Finding, ScanConfig

AGENT_CONTEXT_FILENAMES: frozenset[str] = frozenset(
    {
        "AGENTS.md",
        "CLAUDE.md",
        "GEMINI.md",
        ".cursorrules",
        ".windsurfrules",
        "copilot-instructions.md",
    }
)

_SHOUTING_RE = re.compile(r"\b(?:CRITICAL|IMPORTANT|NEVER EVER|YOU MUST ALWAYS|ABSOLUTELY NEVER)\b[!]{2,}")


def is_agent_context_file(path: Path) -> bool:
    if path.name in AGENT_CONTEXT_FILENAMES:
        return True
    if path.suffix in {".md", ".mdc"} and ".cursor" in path.parts and "rules" in path.parts:
        return True
    return False


def audit_context_file(rel_path: str, content: str, cfg: ScanConfig) -> list[Finding]:
    if "ASG009" in cfg.disabled_rules:
        return []

    findings: list[Finding] = []
    meta = RULES["ASG009"]
    raw_bytes = len(content.encode("utf-8"))
    lines = content.splitlines()
    est_tokens = max(1, raw_bytes // 4)

    if raw_bytes > cfg.max_context_bytes or len(lines) > cfg.max_context_lines:
        findings.append(
            Finding(
                rule_id="ASG009",
                severity=meta.severity,
                file=rel_path,
                line=1,
                message=(
                    f"Always-on agent context file is bloated ({raw_bytes} B / {len(lines)} lines, "
                    f"~{est_tokens} tokens/turn; budget {cfg.max_context_bytes} B / {cfg.max_context_lines} lines)."
                ),
                snippet=lines[0].strip()[:120] if lines else "",
                fix_hint=meta.fix_hint,
            )
        )

    shouting_lines = [idx for idx, ln in enumerate(lines, start=1) if _SHOUTING_RE.search(ln)]
    if len(shouting_lines) >= 3:
        first_ln = shouting_lines[0]
        findings.append(
            Finding(
                rule_id="ASG009",
                severity=meta.severity,
                file=rel_path,
                line=first_ln,
                message=(
                    f"Found {len(shouting_lines)} lines of ALL-CAPS exclamation begging; "
                    "replace prose pleading with deterministic lints/CI checks."
                ),
                snippet=lines[first_ln - 1].strip()[:120],
                fix_hint=meta.fix_hint,
            )
        )

    seen_paragraphs: dict[str, int] = {}
    for idx, ln in enumerate(lines, start=1):
        norm = " ".join(ln.strip().lower().split())
        if len(norm) >= 90 and not norm.startswith(("|", "```", "http")):
            if norm in seen_paragraphs:
                findings.append(
                    Finding(
                        rule_id="ASG009",
                        severity=meta.severity,
                        file=rel_path,
                        line=idx,
                        message=f"Duplicate mandate line repeats line {seen_paragraphs[norm]} verbatim.",
                        snippet=ln.strip()[:120],
                        fix_hint="State each invariant once to keep prompt signal density high.",
                    )
                )
                break
            seen_paragraphs[norm] = idx

    return findings
