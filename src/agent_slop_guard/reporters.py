"""Output formatters: Rich terminal scorecard, Roast Mode, Markdown PR summary, JSON, and SARIF 2.1.0."""

from __future__ import annotations

import json
from io import StringIO

from rich.box import HEAVY, ROUNDED
from rich.console import Console
from rich.panel import Panel
from rich.table import Table
from rich.text import Text

from . import __version__
from .models import RULES, ScanSummary, Severity


def _sev_color(sev: Severity) -> str:
    if sev is Severity.HIGH:
        return "bold red"
    if sev is Severity.MEDIUM:
        return "yellow"
    return "cyan"


def _grade_color(grade: str) -> str:
    if grade in {"S+", "A"}:
        return "bold bright_green"
    if grade == "B":
        return "bold yellow"
    if grade == "C":
        return "bold dark_orange"
    return "bold bright_red"


def render_rich(summary: ScanSummary, roast: bool = False, lang: str = "zh", width: int = 108) -> str:
    buf = StringIO()
    console = Console(file=buf, force_terminal=False, width=width)
    counts = summary.counts_by_severity()
    gcolor = _grade_color(summary.grade)

    if roast:
        title = (
            "🔥 AGENT-SLOP-GUARD · 毒舌架构师屎山体检卡 (All Code Is Slop — Except Mine?)"
            if lang == "zh"
            else "🔥 AGENT-SLOP-GUARD · ROAST MODE (All Code Is Slop — Except Mine?)"
        )
        banner = summary.roast_banner_zh if lang == "zh" else summary.roast_banner_en
    else:
        title = "🛡️ AGENT-SLOP-GUARD · Deterministic AI Coding Guardrails"
        banner = summary.verdict_zh if lang == "zh" else summary.verdict_en

    header = Text()
    header.append(f"Elegance Score: {summary.elegance_score}/100  ", style=gcolor)
    header.append(f"[Grade {summary.grade}]  ", style=gcolor)
    header.append(f"Slop Index: {summary.slop_score}/100\n", style="bold")
    header.append(
        f"Scanned: {summary.files_scanned} files ({summary.lines_scanned} lines, "
        f"{summary.context_files_scanned} agent context files) | "
        f"Findings: {len(summary.findings)} "
        f"(High: {counts['high']}, Medium: {counts['medium']}, Low: {counts['low']})\n",
        style="dim",
    )
    header.append(banner, style="bold")

    console.print(Panel(header, title=title, box=HEAVY if roast else ROUNDED, expand=False))

    if summary.findings:
        table = Table(box=ROUNDED, show_lines=roast, expand=True)
        table.add_column("Rule", style="bold", width=8)
        table.add_column("Sev", width=7)
        table.add_column("Location", style="magenta", ratio=2)
        table.add_column("Diagnosis & Roast" if roast else "Finding & Deterministic Fix", ratio=5)

        for item in summary.findings[:60]:
            meta = RULES[item.rule_id]
            loc = f"{item.file}:{item.line}"
            if roast:
                quip = meta.roast_zh if lang == "zh" else meta.roast_en
                detail = f"{item.message}\n💬 {quip}\n🔧 Fix: {item.fix_hint or meta.fix_hint}"
            else:
                detail = f"{item.message}\nFix: {item.fix_hint or meta.fix_hint}"
            table.add_row(
                item.rule_id,
                Text(item.severity.value.upper(), style=_sev_color(item.severity)),
                loc,
                detail,
            )
        console.print(table)
        if len(summary.findings) > 60:
            console.print(f"... and {len(summary.findings) - 60} additional findings (use --format json for all).")

    return buf.getvalue()


def render_markdown(summary: ScanSummary, roast: bool = False, lang: str = "zh") -> str:
    counts = summary.counts_by_severity()
    banner = (
        (summary.roast_banner_zh if lang == "zh" else summary.roast_banner_en)
        if roast
        else (summary.verdict_zh if lang == "zh" else summary.verdict_en)
    )
    heading = "🔥 Agent Slop Guard — Roast Report" if roast else "🛡️ Agent Slop Guard Report"
    out = [
        f"## {heading}",
        "",
        (
            f"- **Elegance Score**: `{summary.elegance_score}/100` "
            f"(**Grade `{summary.grade}`**) | **Slop Index**: `{summary.slop_score}/100`"
        ),
        (
            f"- **Coverage**: `{summary.files_scanned}` files "
            f"(`{summary.lines_scanned}` lines, `{summary.context_files_scanned}` context docs)"
        ),
        (
            f"- **Findings**: `{len(summary.findings)}` "
            f"(`{counts['high']}` high, `{counts['medium']}` medium, `{counts['low']}` low)"
        ),
        f"- **Verdict**: {banner}",
        "",
    ]
    if not summary.findings:
        out.append("✅ **Zero AI slop patterns detected.**")
        return "\n".join(out) + "\n"

    out.extend(
        [
            "| Rule | Severity | Location | Diagnosis |",
            "| :--- | :--- | :--- | :--- |",
        ]
    )
    for item in summary.findings[:50]:
        meta = RULES[item.rule_id]
        extra = f" *({meta.roast_zh if lang == 'zh' else meta.roast_en})*" if roast else ""
        msg = item.message.replace("|", "\\|")
        row = f"| `{item.rule_id}` | `{item.severity.value.upper()}` | `{item.file}:{item.line}` | {msg}{extra} |"
        out.append(row)
    return "\n".join(out) + "\n"


def render_json(summary: ScanSummary) -> str:
    return json.dumps(summary.to_dict(), ensure_ascii=False, indent=2) + "\n"


def render_sarif(summary: ScanSummary) -> str:
    sarif_level = {Severity.HIGH: "error", Severity.MEDIUM: "warning", Severity.LOW: "note"}
    rules_payload = [
        {
            "id": meta.rule_id,
            "name": meta.slug,
            "shortDescription": {"text": meta.title_en},
            "help": {"text": meta.fix_hint},
            "defaultConfiguration": {"level": sarif_level[meta.severity]},
        }
        for meta in RULES.values()
    ]
    results_payload = [
        {
            "ruleId": f.rule_id,
            "level": sarif_level[f.severity],
            "message": {"text": f"{f.message} Fix: {f.fix_hint or RULES[f.rule_id].fix_hint}"},
            "locations": [
                {
                    "physicalLocation": {
                        "artifactLocation": {"uri": f.file},
                        "region": {"startLine": max(1, f.line)},
                    }
                }
            ],
        }
        for f in summary.findings
    ]
    doc = {
        "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
        "version": "2.1.0",
        "runs": [
            {
                "tool": {
                    "driver": {
                        "name": "agent-slop-guard",
                        "version": __version__,
                        "informationUri": "https://github.com/dongbai1395491616/agent-slop-guard",
                        "rules": rules_payload,
                    }
                },
                "results": results_payload,
            }
        ],
    }
    return json.dumps(doc, ensure_ascii=False, indent=2) + "\n"
