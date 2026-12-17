"""Installer for progressive-disclosure Agent SKILL.md packs (Claude Code / Codex / Cursor)."""

from __future__ import annotations

import shutil
from pathlib import Path

TARGET_DIRS: dict[str, str] = {
    "claude": ".claude/skills",
    "codex": ".agents/skills",
    "cursor": ".cursor/skills",
}


def bundled_skills_root() -> Path:
    pkg_skills = Path(__file__).resolve().parent / "skills"
    if pkg_skills.is_dir():
        return pkg_skills
    repo_skills = Path(__file__).resolve().parents[2] / "skills"
    return repo_skills


def install_skills(dest_repo: Path, target: str = "claude", overwrite: bool = False) -> list[Path]:
    rel_dest = TARGET_DIRS.get(target.lower())
    if rel_dest is None:
        raise ValueError(f"Unsupported target '{target}'. Choose from: {', '.join(TARGET_DIRS)}")

    src_root = bundled_skills_root()
    if not src_root.is_dir():
        raise FileNotFoundError(f"Bundled skills directory not found: {src_root}")

    installed: list[Path] = []
    out_base = dest_repo.resolve() / rel_dest
    for skill_dir in sorted(p for p in src_root.iterdir() if p.is_dir()):
        skill_md = skill_dir / "SKILL.md"
        if not skill_md.is_file():
            continue
        dst_file = out_base / skill_dir.name / "SKILL.md"
        if dst_file.exists() and not overwrite:
            continue
        dst_file.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(skill_md, dst_file)
        installed.append(dst_file)
    return installed
