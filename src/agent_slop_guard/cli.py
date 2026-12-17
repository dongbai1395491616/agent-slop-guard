"""Command-line interface for agent-slop-guard (and short alias 'asg')."""

from __future__ import annotations

import sys
from pathlib import Path

import click
from rich.console import Console
from rich.table import Table

from . import __version__
from .config import load_config
from .engine import scan_workspace
from .mcp_server import serve_stdio
from .models import RULES, Severity
from .reporters import render_json, render_markdown, render_rich, render_sarif
from .skills_installer import TARGET_DIRS, install_skills


def _should_fail(
    findings_severities: list[Severity],
    fail_on: str,
    slop_score: int,
    max_slop_score: int | None,
) -> bool:
    if max_slop_score is not None and slop_score > max_slop_score:
        return True
    if fail_on == "none":
        return False
    if fail_on == "high":
        return any(s is Severity.HIGH for s in findings_severities)
    if fail_on == "medium":
        return any(s in {Severity.HIGH, Severity.MEDIUM} for s in findings_severities)
    if fail_on == "low":
        return bool(findings_severities)
    return False


@click.group(context_settings={"help_option_names": ["-h", "--help"]})
@click.version_option(__version__, prog_name="agent-slop-guard")
def main() -> None:
    """Deterministic anti-slop guardrails, context bloat auditor & MCP server for AI coding agents."""


@main.command()
@click.argument("path", type=click.Path(exists=True, path_type=Path), default=Path("."))
@click.option("--diff", "diff_only", is_flag=True, help="Scan only added/modified lines in git diff.")
@click.option("--base", "base_ref", default=None, help="Git base ref for --diff (e.g. origin/main).")
@click.option("--context-only", is_flag=True, help="Audit only AGENTS.md / CLAUDE.md / .cursorrules.")
@click.option("--roast", is_flag=True, help="Enable witty 'All Code Is Slop (Except Mine)' Roast Mode.")
@click.option(
    "--format",
    "fmt",
    type=click.Choice(["rich", "markdown", "json", "sarif"], case_sensitive=False),
    default="rich",
    show_default=True,
)
@click.option("--lang", type=click.Choice(["zh", "en"], case_sensitive=False), default="zh", show_default=True)
@click.option(
    "--fail-on",
    type=click.Choice(["none", "high", "medium", "low"], case_sensitive=False),
    default="none",
    show_default=True,
    help="Exit with code 1 when findings at or above severity exist.",
)
@click.option("--max-slop-score", type=int, default=None, help="Exit with code 1 if Slop Index exceeds limit.")
@click.option("--config", "config_path", type=click.Path(exists=True, path_type=Path), default=None)
def scan(
    path: Path,
    diff_only: bool,
    base_ref: str | None,
    context_only: bool,
    roast: bool,
    fmt: str,
    lang: str,
    fail_on: str,
    max_slop_score: int | None,
    config_path: Path | None,
) -> None:
    """Scan a repository, file, or git diff for AI-generated code slop."""
    scan_root = path.resolve() if path.is_dir() else path.resolve().parent
    cfg = load_config(scan_root, explicit_config=config_path)
    summary = scan_workspace(path, cfg=cfg, diff_only=diff_only, base_ref=base_ref, context_only=context_only)

    fmt_low = fmt.lower()
    if fmt_low == "json":
        click.echo(render_json(summary), nl=False)
    elif fmt_low == "sarif":
        click.echo(render_sarif(summary), nl=False)
    elif fmt_low == "markdown":
        click.echo(render_markdown(summary, roast=roast, lang=lang.lower()), nl=False)
    else:
        click.echo(render_rich(summary, roast=roast, lang=lang.lower()), nl=False)

    sevs = [f.severity for f in summary.findings]
    if _should_fail(sevs, fail_on.lower(), summary.slop_score, max_slop_score):
        sys.exit(1)


@main.command()
@click.argument("path", type=click.Path(exists=True, path_type=Path), default=Path("."))
@click.option("--lang", type=click.Choice(["zh", "en"], case_sensitive=False), default="zh", show_default=True)
@click.option("--markdown", "as_md", is_flag=True, help="Output shareable Markdown roast card.")
def roast(path: Path, lang: str, as_md: bool) -> None:
    """Shortcut for 'scan --roast' ('All Code Is Slop — Except Mine?' roast report)."""
    summary = scan_workspace(path)
    if as_md:
        click.echo(render_markdown(summary, roast=True, lang=lang.lower()), nl=False)
    else:
        click.echo(render_rich(summary, roast=True, lang=lang.lower()), nl=False)


@main.command()
def rules() -> None:
    """List all deterministic anti-slop rules (ASG001 - ASG010)."""
    console = Console()
    table = Table(title="agent-slop-guard Deterministic Rule Catalog")
    table.add_column("ID", style="bold cyan", width=8)
    table.add_column("Severity", width=8)
    table.add_column("Slug", style="magenta")
    table.add_column("Description (ZH / EN)")
    for meta in RULES.values():
        table.add_row(
            meta.rule_id,
            meta.severity.value.upper(),
            meta.slug,
            f"{meta.title_zh}\n[dim]{meta.title_en}[/dim]",
        )
    console.print(table)


@main.command("init-skills")
@click.argument("dest", type=click.Path(exists=True, file_okay=False, path_type=Path), default=Path("."))
@click.option(
    "--target",
    type=click.Choice(list(TARGET_DIRS.keys()), case_sensitive=False),
    default="claude",
    show_default=True,
    help="Agent harness skill directory layout.",
)
@click.option("--overwrite", is_flag=True, help="Overwrite existing SKILL.md files.")
def init_skills_cmd(dest: Path, target: str, overwrite: bool) -> None:
    """Install modular anti-slop SKILL.md pack into .claude/skills, .agents/skills, or .cursor/skills."""
    written = install_skills(dest, target=target, overwrite=overwrite)
    click.echo(f"Installed {len(written)} skill(s) for '{target}' into {dest.resolve()}:")
    for item in written:
        click.echo(f"  - {item.relative_to(dest.resolve())}")


@main.command()
def mcp() -> None:
    """Run standard JSON-RPC 2.0 MCP server over stdio for Claude Code / Cursor / Codex."""
    serve_stdio()


if __name__ == "__main__":
    main()
