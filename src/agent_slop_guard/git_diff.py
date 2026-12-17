"""Unified git diff parser for incremental PR / agent session scanning."""

from __future__ import annotations

import re
import subprocess
from pathlib import Path

_HUNK_RE = re.compile(r"^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@")


def parse_unified_diff(diff_text: str) -> dict[str, set[int]]:
    """Return mapping of relative file path -> 1-based added/modified line numbers."""
    changed: dict[str, set[int]] = {}
    current_file: str | None = None
    cur_line = 0

    for raw_line in diff_text.splitlines():
        if raw_line.startswith("+++ "):
            target = raw_line[4:].strip()
            if target == "/dev/null":
                current_file = None
            else:
                current_file = target[2:] if target.startswith("b/") else target
                changed.setdefault(current_file, set())
            continue

        if current_file is None:
            continue

        hunk = _HUNK_RE.match(raw_line)
        if hunk:
            start = int(hunk.group(1))
            count = int(hunk.group(2)) if hunk.group(2) is not None else 1
            cur_line = start
            if count == 0:
                continue
            continue

        if raw_line.startswith("+") and not raw_line.startswith("+++"):
            changed[current_file].add(cur_line)
            cur_line += 1
        elif raw_line.startswith("-") and not raw_line.startswith("---"):
            continue
        elif raw_line.startswith(" "):
            cur_line += 1

    return {path: lines for path, lines in changed.items() if lines}


def collect_git_diff(root: Path, base_ref: str | None = None) -> dict[str, set[int]]:
    """Invoke git diff safely (shell=False) and parse touched lines."""
    cmd = ["git", "-C", str(root), "diff", "--unified=0", "--no-color"]
    if base_ref:
        cmd.append(base_ref)
    else:
        cmd.append("HEAD")

    proc = subprocess.run(cmd, capture_output=True, text=True, check=False)
    if proc.returncode != 0:
        fallback = ["git", "-C", str(root), "diff", "--unified=0", "--no-color"]
        proc = subprocess.run(fallback, capture_output=True, text=True, check=False)
    return parse_unified_diff(proc.stdout)
