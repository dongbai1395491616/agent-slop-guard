"""Integration tests for CLI, Roast/SARIF reporters, SKILL.md installer, and MCP server."""

from __future__ import annotations

import json
from pathlib import Path

from click.testing import CliRunner

from agent_slop_guard.cli import main
from agent_slop_guard.mcp_server import handle_mcp_request


def test_cli_scan_roast_json_sarif_and_fail_gate(tmp_path: Path) -> None:
    bad_file = tmp_path / "sloppy.py"
    bad_file.write_text(
        "# Here we define a function\ndef broken():\n    try:\n        risky()\n    except Exception:\n        pass\n",
        encoding="utf-8",
    )
    runner = CliRunner()

    res_roast = runner.invoke(main, ["roast", str(tmp_path), "--lang", "zh"])
    assert res_roast.exit_code == 0
    assert "ASG001" in res_roast.output

    res_json = runner.invoke(main, ["scan", str(tmp_path), "--format", "json"])
    assert res_json.exit_code == 0
    payload = json.loads(res_json.output)
    assert payload["elegance_score"] < 100
    assert payload["counts"]["high"] >= 1

    res_sarif = runner.invoke(main, ["scan", str(tmp_path), "--format", "sarif"])
    assert res_sarif.exit_code == 0
    sarif = json.loads(res_sarif.output)
    assert sarif["version"] == "2.1.0"
    assert len(sarif["runs"][0]["results"]) >= 1

    res_fail = runner.invoke(main, ["scan", str(tmp_path), "--fail-on", "high"])
    assert res_fail.exit_code == 1


def test_init_skills_installs_four_skills(tmp_path: Path) -> None:
    runner = CliRunner()
    res = runner.invoke(main, ["init-skills", str(tmp_path), "--target", "codex"])
    assert res.exit_code == 0
    installed = list((tmp_path / ".agents" / "skills").glob("*/SKILL.md"))
    assert len(installed) == 4


def test_mcp_jsonrpc_lifecycle(tmp_path: Path) -> None:
    (tmp_path / "clean.py").write_text("def add(a: int, b: int) -> int:\n    return a + b\n", encoding="utf-8")

    init_resp = handle_mcp_request({"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {}})
    assert init_resp is not None
    assert init_resp["result"]["serverInfo"]["name"] == "agent-slop-guard"

    tools_resp = handle_mcp_request({"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
    assert tools_resp is not None
    tool_names = {t["name"] for t in tools_resp["result"]["tools"]}
    assert {"scan_codebase", "scan_git_diff", "audit_agent_context", "list_guardrail_rules"} == tool_names

    call_resp = handle_mcp_request(
        {
            "jsonrpc": "2.0",
            "id": 3,
            "method": "tools/call",
            "params": {"name": "scan_codebase", "arguments": {"path": str(tmp_path), "roast": True}},
        }
    )
    assert call_resp is not None
    text = call_resp["result"]["content"][0]["text"]
    assert "100/100" in text


def test_self_dogfooding_repository_scores_100() -> None:
    repo_root = Path(__file__).resolve().parents[1]
    runner = CliRunner()
    res = runner.invoke(
        main,
        ["scan", str(repo_root), "--format", "json", "--fail-on", "low", "--max-slop-score", "0"],
    )
    assert res.exit_code == 0, res.output
    data = json.loads(res.output)
    assert data["elegance_score"] == 100
    assert data["grade"] == "S+"
