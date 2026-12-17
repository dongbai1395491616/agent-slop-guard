"""Unit tests for polyglot rules, context bloat auditor, and git diff parser."""

from __future__ import annotations

from pathlib import Path

from agent_slop_guard.git_diff import parse_unified_diff
from agent_slop_guard.models import ScanConfig
from agent_slop_guard.rules_context import audit_context_file
from agent_slop_guard.rules_polyglot import analyze_source_text


def test_typescript_slop_rules() -> None:
    ts_code = (
        "// Step 1: Import dependencies\n"
        "// @ts-ignore\n"
        "export function parsePayload(input: any): any {\n"
        "  try {\n"
        "    console.log('DEBUG payload', input);\n"
        "    // ... rest of implementation\n"
        "  } catch (err) {}\n"
        "}\n"
    )
    findings = analyze_source_text("handler.ts", ".ts", ts_code, ScanConfig())
    found_ids = {f.rule_id for f in findings}
    assert {"ASG001", "ASG002", "ASG003", "ASG006", "ASG007"}.issubset(found_ids)


def test_context_file_bloat_shouting_and_duplication() -> None:
    repeated = (
        "Always run deterministic verification checks before committing any code change to the repository main branch."
    )
    content = "\n".join(
        [
            "# AGENTS.md",
            "CRITICAL!! NEVER EVER break tests!!",
            "IMPORTANT!! YOU MUST ALWAYS obey!!",
            "ABSOLUTELY NEVER!! skip checks!!",
            repeated,
            repeated,
        ]
    )
    cfg = ScanConfig(max_context_bytes=100, max_context_lines=4)
    findings = audit_context_file("AGENTS.md", content, cfg)
    assert len(findings) == 3
    assert all(f.rule_id == "ASG009" for f in findings)


def test_parse_unified_diff_tracks_added_lines() -> None:
    sample_diff = (
        "diff --git a/src/foo.py b/src/foo.py\n"
        "--- a/src/foo.py\n"
        "+++ b/src/foo.py\n"
        "@@ -10,0 +11,3 @@\n"
        "+def newly_added():\n"
        "+    pass\n"
        "+    return 1\n"
    )
    parsed = parse_unified_diff(sample_diff)
    assert parsed == {"src/foo.py": {11, 12, 13}}


def test_god_file_sprawl_budget(tmp_path: Path) -> None:
    big = "\n".join(f"x_{i} = {i}" for i in range(55))
    findings = analyze_source_text("huge.py", ".py", big, ScanConfig(max_file_lines=50))
    assert any(f.rule_id == "ASG004" for f in findings)
