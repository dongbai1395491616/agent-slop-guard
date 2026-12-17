"""Multi-language heuristic analyzers for AI slop patterns and file sprawl."""

from __future__ import annotations

import io
import re
import tokenize

from .models import RULES, Finding, ScanConfig
from .rules_ast import has_inline_ignore

SOURCE_EXTENSIONS: frozenset[str] = frozenset(
    {".py", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".go", ".rs", ".java", ".c", ".cc", ".cpp", ".h", ".hpp"}
)

_C_STYLE_EXTS: frozenset[str] = frozenset(
    {".ts", ".tsx", ".js", ".jsx", ".mjs", ".java", ".c", ".cc", ".cpp", ".h", ".hpp", ".rs"}
)

_EMPTY_CATCH_RE = re.compile(
    r"\bcatch\s*(?:\([^)]*\))?\s*\{\s*(?://[^\n]*|/\*.*?\*/)?\s*\}",
    re.DOTALL,
)

_COMMENT_LINE_RE = re.compile(r"^\s*(?:#|//|/\*|\*)\s*(.+)$")

_PLACEHOLDER_COMMENT_RE = re.compile(
    r"(?:\.\.\.\s*(?:rest of|existing|remaining)\s+(?:code|implementation|logic|methods|lines))"
    r"|(?:TODO\s*:\s*(?:implement|add logic|fill in|complete this)\b)"
    r"|(?:placeholder\s+implementation\b)",
    re.IGNORECASE,
)

_NARRATION_COMMENT_RE = re.compile(
    r"^(?:as an ai\b|here (?:is|we)\s+(?:define|import|implement|update|create)\b"
    r"|certainly!|sure!|i have (?:updated|fixed|implemented|added)\b"
    r"|step\s+\d+\s*:\s*(?:import|define|initialize|set up|create)\b"
    r"|let'?s\s+(?:import|define|create|initialize)\b)",
    re.IGNORECASE,
)

_BARE_TYPE_IGNORE_RE = re.compile(r"^#\s*type:\s*ignore(?!\s*\[)")
_TS_ESCAPE_RE = re.compile(r"(?://\s*@ts-(?:ignore|nocheck)\b)|(?::\s*any\b)|(?:\bas\s+any\b)")
_PY_DEBUG_STMT_RE = re.compile(r"^\s*(?:breakpoint\s*\(\s*\)|pdb\.set_trace\s*\(\s*\)|print\s*\(\s*['\"]DEBUG\b)")
_JS_DEBUG_STMT_RE = re.compile(r"^\s*(?:debugger\s*;?|console\.log\s*\(\s*['\"`]DEBUG\b)")


def _extract_python_comments(source: str) -> dict[int, str]:
    """Extract real Python '#' comments using stdlib tokenize (ignores '#' inside string literals)."""
    comments: dict[int, str] = {}
    try:
        for tok in tokenize.generate_tokens(io.StringIO(source).readline):
            if tok.type == tokenize.COMMENT:
                comments[tok.start[0]] = tok.string
    except tokenize.TokenError:
        return comments
    return comments


def _inspect_comment(
    rel_path: str,
    idx: int,
    raw_line: str,
    comment_body: str,
    lines: list[str],
    cfg: ScanConfig,
) -> list[Finding]:
    out: list[Finding] = []
    if (
        "ASG002" not in cfg.disabled_rules
        and _PLACEHOLDER_COMMENT_RE.search(comment_body)
        and not has_inline_ignore(lines, idx, "ASG002")
    ):
        meta = RULES["ASG002"]
        out.append(
            Finding(
                rule_id="ASG002",
                severity=meta.severity,
                file=rel_path,
                line=idx,
                message="Unfinished LLM placeholder comment left in source.",
                snippet=raw_line.strip()[:120],
                fix_hint=meta.fix_hint,
            )
        )
    if (
        "ASG003" not in cfg.disabled_rules
        and _NARRATION_COMMENT_RE.search(comment_body)
        and not has_inline_ignore(lines, idx, "ASG003")
    ):
        meta = RULES["ASG003"]
        out.append(
            Finding(
                rule_id="ASG003",
                severity=meta.severity,
                file=rel_path,
                line=idx,
                message="Conversational LLM narration comment adds noise instead of intent.",
                snippet=raw_line.strip()[:120],
                fix_hint=meta.fix_hint,
            )
        )
    return out


def _inspect_line_escapes_and_debug(
    rel_path: str,
    ext: str,
    idx: int,
    line: str,
    py_comment: str | None,
    lines: list[str],
    cfg: ScanConfig,
) -> list[Finding]:
    out: list[Finding] = []
    if "ASG006" not in cfg.disabled_rules and not has_inline_ignore(lines, idx, "ASG006"):
        if ext == ".py" and py_comment and _BARE_TYPE_IGNORE_RE.search(py_comment):
            meta = RULES["ASG006"]
            out.append(
                Finding(
                    rule_id="ASG006",
                    severity=meta.severity,
                    file=rel_path,
                    line=idx,
                    message="Unscoped 'type: ignore' comment missing specific error code '[...]'.",
                    snippet=line.strip()[:120],
                    fix_hint=meta.fix_hint,
                )
            )
        elif ext in {".ts", ".tsx"} and _TS_ESCAPE_RE.search(line):
            meta = RULES["ASG006"]
            out.append(
                Finding(
                    rule_id="ASG006",
                    severity=meta.severity,
                    file=rel_path,
                    line=idx,
                    message="TypeScript escape hatch ('any' / '@ts-ignore' / '@ts-nocheck').",
                    snippet=line.strip()[:120],
                    fix_hint=meta.fix_hint,
                )
            )

    if "ASG007" not in cfg.disabled_rules and not has_inline_ignore(lines, idx, "ASG007"):
        is_py_dbg = ext == ".py" and bool(_PY_DEBUG_STMT_RE.match(line))
        is_js_dbg = ext in {".ts", ".tsx", ".js", ".jsx", ".mjs"} and bool(_JS_DEBUG_STMT_RE.match(line))
        if is_py_dbg or is_js_dbg:
            meta = RULES["ASG007"]
            out.append(
                Finding(
                    rule_id="ASG007",
                    severity=meta.severity,
                    file=rel_path,
                    line=idx,
                    message="Leftover debug breakpoint or DEBUG print statement.",
                    snippet=line.strip()[:120],
                    fix_hint=meta.fix_hint,
                )
            )
    return out


def analyze_source_text(
    rel_path: str,
    ext: str,
    source: str,
    cfg: ScanConfig,
    is_test_file: bool = False,
) -> list[Finding]:
    findings: list[Finding] = []
    lines = source.splitlines()

    if (
        "ASG004" not in cfg.disabled_rules
        and len(lines) > cfg.max_file_lines
        and not has_inline_ignore(lines, 1, "ASG004")
    ):
        meta = RULES["ASG004"]
        findings.append(
            Finding(
                rule_id="ASG004",
                severity=meta.severity,
                file=rel_path,
                line=1,
                message=f"File has {len(lines)} lines (budget {cfg.max_file_lines}); split cohesive modules.",
                snippet=lines[0].strip()[:120] if lines else "",
                fix_hint=meta.fix_hint,
            )
        )

    if ext in _C_STYLE_EXTS and "ASG001" not in cfg.disabled_rules:
        for match in _EMPTY_CATCH_RE.finditer(source):
            lineno = source.count("\n", 0, match.start()) + 1
            if not has_inline_ignore(lines, lineno, "ASG001"):
                meta = RULES["ASG001"]
                findings.append(
                    Finding(
                        rule_id="ASG001",
                        severity=meta.severity,
                        file=rel_path,
                        line=lineno,
                        message="Empty catch block silently discards exceptions.",
                        snippet=lines[lineno - 1].strip()[:120] if lineno <= len(lines) else "",
                        fix_hint=meta.fix_hint,
                    )
                )

    if is_test_file:
        return findings

    py_comments = _extract_python_comments(source) if ext == ".py" else {}
    for idx, line in enumerate(lines, start=1):
        cm = _COMMENT_LINE_RE.match(line)
        if cm:
            findings.extend(_inspect_comment(rel_path, idx, line, cm.group(1).strip(), lines, cfg))
        findings.extend(_inspect_line_escapes_and_debug(rel_path, ext, idx, line, py_comments.get(idx), lines, cfg))

    return findings
