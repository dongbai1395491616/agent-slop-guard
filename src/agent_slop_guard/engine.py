"""Workspace & git-diff scan orchestrator and Elegance / Slop scoring engine."""

from __future__ import annotations

import fnmatch
import math
import os
from collections import defaultdict
from pathlib import Path

from .config import DEFAULT_EXCLUDED_DIRS, load_config
from .git_diff import collect_git_diff
from .models import RULES, Finding, ScanConfig, ScanSummary
from .rules_ast import FunctionFingerprint, analyze_python_ast
from .rules_context import audit_context_file, is_agent_context_file
from .rules_polyglot import SOURCE_EXTENSIONS, analyze_source_text


def _is_test_path(rel_path: str) -> bool:
    parts = Path(rel_path).parts
    name = Path(rel_path).name
    if any(p in {"tests", "test", "__tests__", "fixtures"} for p in parts):
        return True
    return name.startswith("test_") or name.endswith(("_test.py", ".test.ts", ".spec.ts", ".test.js"))


def _matches_excludes(rel_path: str, globs: list[str]) -> bool:
    return any(fnmatch.fnmatch(rel_path, pat) for pat in globs)


def _collect_candidate_files(root: Path) -> list[Path]:
    if root.is_file():
        return [root]
    candidates: list[Path] = []
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = [d for d in sorted(dirnames) if d not in DEFAULT_EXCLUDED_DIRS and not d.startswith(".git")]
        for fname in sorted(filenames):
            candidates.append(Path(dirpath) / fname)
    return candidates


def _find_duplicate_clones(
    fingerprints: list[FunctionFingerprint],
    diff_map: dict[str, set[int]] | None,
) -> list[Finding]:
    by_digest: dict[str, list[FunctionFingerprint]] = defaultdict(list)
    for fp in fingerprints:
        by_digest[fp.digest].append(fp)

    clones: list[Finding] = []
    meta = RULES["ASG008"]
    for group in by_digest.values():
        if len(group) < 2:
            continue
        origin = group[0]
        for dup in group[1:]:
            if diff_map is not None and dup.rel_path not in diff_map:
                continue
            clones.append(
                Finding(
                    rule_id="ASG008",
                    severity=meta.severity,
                    file=dup.rel_path,
                    line=dup.lineno,
                    message=(
                        f"Function '{dup.func_name}' ({dup.span} lines) is structurally identical "
                        f"to '{origin.func_name}' at {origin.rel_path}:{origin.lineno}."
                    ),
                    snippet=f"def {dup.func_name}(...)",
                    fix_hint=meta.fix_hint,
                )
            )
    return clones


def _grade_and_verdicts(elegance: int) -> tuple[str, str, str, str, str]:
    if elegance >= 95:
        return (
            "S+",
            "Certified Non-Slop — Crisp, deterministic engineering.",
            "零屎山认证：边界清晰、克制优雅。",
            "🏆 【全天下代码皆屎山，唯独阁下这仓确实优雅】All Code Is Slop — Except Yours!",
            "🏆 [All Code Is Slop — Except Yours!] Zero detectable agent slop. Chef's kiss.",
        )
    if elegance >= 85:
        return (
            "A",
            "Clean codebase with minor rough edges.",
            "整体干净清爽，仅有少量边角细节可收紧。",
            "✨ 【相当体面】只有一点点 Vibe Coding 余温，顺手铲两下就能封神。",
            "✨ [Respectably Clean] Faint whiff of vibe coding, easily polished to perfection.",
        )
    if elegance >= 70:
        return (
            "B",
            "Moderate slop accumulation; tighten guardrails before scaling agents.",
            "轻度 AI 坏味道堆积，建议上齐门禁防止继续发酵。",
            "🧐 【初现屎山苗头】已经能闻到 Ctrl+C/V 的焦味了，趁还没包浆赶紧重构！",
            "🧐 [Early Slop Fermentation] The Ctrl+C/V aroma is rising. Refactor before it calcifies.",
        )
    if elegance >= 50:
        return (
            "C",
            "Noticeable AI spaghetti patterns impacting maintainability.",
            "中度 AI 意大利面条化，维护成本明显上升。",
            "⚠️ 【中度赛博意大利面】局部注释写得像教科书，全局拼起来已经开始克苏鲁了。",
            "⚠️ [Cyber Spaghetti] Textbook comments locally, Lovecraftian architecture globally.",
        )
    if elegance >= 30:
        return (
            "D",
            "Heavy technical debt and swallowed failure modes.",
            "重度技术债与静默故障隐患。",
            "🚨 【高危祖传屎山预备役】空 catch 与上帝文件齐飞，修一个 Bug 大概率孵出仨。",
            "🚨 [Legacy Hazard Zone] Empty catches and god-files everywhere. Touch one line, break three.",
        )
    return (
        "F",
        "Critical AI slop overload — halt autonomous merges immediately.",
        "灾难级 AI 屎山过载，请立即暂停无审查合并。",
        "🏔️ 【史诗级赛博屎山遗址】建议直接围起来立碑申遗，连写它的 Agent 第二天都看不懂！",
        "🏔️ [UNESCO Heritage Shit-Mountain] Even the LLM that generated this has filed a restraining order.",
    )


def compute_scores(findings: list[Finding], lines_scanned: int) -> tuple[int, int]:
    if not findings:
        return 100, 0
    raw_penalty = sum(item.severity.weight for item in findings)
    norm_factor = max(1.0, math.log2(max(200, lines_scanned) / 200.0) * 0.85)
    slop_score = max(1, min(100, int(round(raw_penalty / norm_factor))))
    return max(0, 100 - slop_score), slop_score


def scan_workspace(
    target: Path,
    cfg: ScanConfig | None = None,
    diff_only: bool = False,
    base_ref: str | None = None,
    context_only: bool = False,
) -> ScanSummary:
    root = target.resolve()
    scan_root = root if root.is_dir() else root.parent
    active_cfg = cfg or load_config(scan_root)
    diff_map = collect_git_diff(scan_root, base_ref=base_ref) if (diff_only and scan_root.is_dir()) else None

    findings: list[Finding] = []
    fingerprints: list[FunctionFingerprint] = []
    files_scanned = lines_scanned = context_files_scanned = 0

    for file_path in _collect_candidate_files(root):
        rel_path = file_path.relative_to(scan_root).as_posix() if file_path != scan_root else file_path.name
        if _matches_excludes(rel_path, active_cfg.exclude_globs):
            continue
        if diff_map is not None and rel_path not in diff_map:
            continue

        is_ctx = is_agent_context_file(file_path)
        ext = file_path.suffix.lower()
        if (context_only and not is_ctx) or (not is_ctx and ext not in SOURCE_EXTENSIONS):
            continue

        try:
            content = file_path.read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue

        files_scanned += 1
        lines_scanned += len(content.splitlines())
        file_findings: list[Finding] = []

        if is_ctx:
            context_files_scanned += 1
            file_findings.extend(audit_context_file(rel_path, content, active_cfg))
        else:
            test_flag = _is_test_path(rel_path)
            file_findings.extend(analyze_source_text(rel_path, ext, content, active_cfg, is_test_file=test_flag))
            if ext == ".py":
                ast_f, ast_fp = analyze_python_ast(rel_path, content, active_cfg, is_test_file=test_flag)
                file_findings.extend(ast_f)
                fingerprints.extend(ast_fp)

        if diff_map is not None:
            touched = diff_map.get(rel_path, set())
            file_findings = [f for f in file_findings if f.line in touched or f.line == 1]
        findings.extend(file_findings)

    if not context_only and "ASG008" not in active_cfg.disabled_rules:
        findings.extend(_find_duplicate_clones(fingerprints, diff_map))

    sev_rank = {"high": 0, "medium": 1, "low": 2}
    findings.sort(key=lambda f: (sev_rank[f.severity.value], f.file, f.line, f.rule_id))
    elegance, slop = compute_scores(findings, lines_scanned)
    grade, v_en, v_zh, r_zh, r_en = _grade_and_verdicts(elegance)
    return ScanSummary(
        root=str(scan_root),
        files_scanned=files_scanned,
        lines_scanned=lines_scanned,
        context_files_scanned=context_files_scanned,
        findings=findings,
        elegance_score=elegance,
        slop_score=slop,
        grade=grade,
        verdict_en=v_en,
        verdict_zh=v_zh,
        roast_banner_zh=r_zh,
        roast_banner_en=r_en,
    )
