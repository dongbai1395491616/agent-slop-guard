"""Configuration loading for agent-slop-guard."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any

from .models import ScanConfig

if sys.version_info >= (3, 11):
    import tomllib
else:
    import tomli as tomllib

DEFAULT_EXCLUDED_DIRS: frozenset[str] = frozenset(
    {
        ".git",
        ".hg",
        ".svn",
        ".venv",
        "venv",
        "env",
        "node_modules",
        "dist",
        "build",
        "target",
        "vendor",
        "__pycache__",
        ".pytest_cache",
        ".ruff_cache",
        ".mypy_cache",
        ".tox",
        ".next",
        "coverage",
    }
)


def _apply_mapping(cfg: ScanConfig, raw: dict[str, Any]) -> None:
    int_fields = (
        "max_file_lines",
        "max_func_lines",
        "max_nesting_depth",
        "max_context_bytes",
        "max_context_lines",
        "min_dup_func_lines",
    )
    for key in int_fields:
        if key in raw and isinstance(raw[key], int):
            setattr(cfg, key, raw[key])
    if "disabled_rules" in raw and isinstance(raw["disabled_rules"], list):
        cfg.disabled_rules.update(str(item).upper() for item in raw["disabled_rules"])
    if "exclude" in raw and isinstance(raw["exclude"], list):
        cfg.exclude_globs.extend(str(item) for item in raw["exclude"])


def load_config(root: Path, explicit_config: Path | None = None) -> ScanConfig:
    cfg = ScanConfig()
    if explicit_config and explicit_config.is_file():
        data = tomllib.loads(explicit_config.read_text(encoding="utf-8"))
        section = data.get("tool", {}).get("agent-slop-guard", data)
        if isinstance(section, dict):
            _apply_mapping(cfg, section)
        return cfg

    slop_toml = root / ".slopguard.toml"
    if slop_toml.is_file():
        data = tomllib.loads(slop_toml.read_text(encoding="utf-8"))
        if isinstance(data, dict):
            _apply_mapping(cfg, data)
        return cfg

    pyproject = root / "pyproject.toml"
    if pyproject.is_file():
        data = tomllib.loads(pyproject.read_text(encoding="utf-8"))
        section = data.get("tool", {}).get("agent-slop-guard")
        if isinstance(section, dict):
            _apply_mapping(cfg, section)
    return cfg
