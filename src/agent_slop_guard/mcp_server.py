"""Standard JSON-RPC 2.0 stdio MCP Server so Claude Code / Cursor / Codex can self-check slop."""

from __future__ import annotations

import json
import sys
from pathlib import Path
from typing import Any

from . import __version__
from .engine import scan_workspace
from .models import RULES
from .reporters import render_markdown

MCP_TOOLS: list[dict[str, Any]] = [
    {
        "name": "scan_codebase",
        "description": "Scan a repository or directory for AI code slop, AST complexity, and context bloat.",
        "inputSchema": {
            "type": "object",
            "properties": {
                "path": {"type": "string", "description": "Target directory or file path (default '.')"},
                "roast": {"type": "boolean", "description": "Enable witty Roast Mode commentary"},
            },
        },
    },
    {
        "name": "scan_git_diff",
        "description": "Scan only uncommitted or branch git diff lines touched by the coding agent.",
        "inputSchema": {
            "type": "object",
            "properties": {
                "path": {"type": "string", "description": "Git workspace path (default '.')"},
                "base_ref": {"type": "string", "description": "Optional git base ref (e.g. 'origin/main')"},
            },
        },
    },
    {
        "name": "audit_agent_context",
        "description": "Audit AGENTS.md, CLAUDE.md, GEMINI.md, and .cursorrules for prompt bloat & duplicate rules.",
        "inputSchema": {
            "type": "object",
            "properties": {
                "path": {"type": "string", "description": "Repository root path (default '.')"},
            },
        },
    },
    {
        "name": "list_guardrail_rules",
        "description": "List all deterministic anti-slop rules (ASG001-ASG010) and remediation hints.",
        "inputSchema": {"type": "object", "properties": {}},
    },
]


def handle_mcp_request(req: dict[str, Any]) -> dict[str, Any] | None:
    method = req.get("method", "")
    req_id = req.get("id")
    params = req.get("params") or {}

    if req_id is None and method.startswith("notifications/"):
        return None

    if method == "initialize":
        protocol_version = params.get("protocolVersion", "2024-11-05")
        return {
            "jsonrpc": "2.0",
            "id": req_id,
            "result": {
                "protocolVersion": protocol_version,
                "capabilities": {"tools": {}},
                "serverInfo": {"name": "agent-slop-guard", "version": __version__},
            },
        }

    if method == "ping":
        return {"jsonrpc": "2.0", "id": req_id, "result": {}}

    if method == "tools/list":
        return {"jsonrpc": "2.0", "id": req_id, "result": {"tools": MCP_TOOLS}}

    if method == "tools/call":
        name = params.get("name", "")
        args = params.get("arguments") or {}
        target = Path(str(args.get("path", ".")))

        if name == "scan_codebase":
            roast = bool(args.get("roast", False))
            summary = scan_workspace(target)
            text = render_markdown(summary, roast=roast, lang="en")
        elif name == "scan_git_diff":
            base_ref = args.get("base_ref")
            summary = scan_workspace(target, diff_only=True, base_ref=str(base_ref) if base_ref else None)
            text = render_markdown(summary, roast=False, lang="en")
        elif name == "audit_agent_context":
            summary = scan_workspace(target, context_only=True)
            text = render_markdown(summary, roast=False, lang="en")
        elif name == "list_guardrail_rules":
            catalog = [
                {
                    "rule_id": r.rule_id,
                    "slug": r.slug,
                    "severity": r.severity.value,
                    "title": r.title_en,
                    "fix_hint": r.fix_hint,
                }
                for r in RULES.values()
            ]
            text = json.dumps(catalog, indent=2)
        else:
            return {
                "jsonrpc": "2.0",
                "id": req_id,
                "error": {"code": -32601, "message": f"Unknown tool: {name}"},
            }

        return {
            "jsonrpc": "2.0",
            "id": req_id,
            "result": {"content": [{"type": "text", "text": text}], "isError": False},
        }

    return {
        "jsonrpc": "2.0",
        "id": req_id,
        "error": {"code": -32601, "message": f"Method not found: {method}"},
    }


def serve_stdio() -> None:
    for raw_line in sys.stdin:
        line = raw_line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
        except json.JSONDecodeError:
            err = {"jsonrpc": "2.0", "id": None, "error": {"code": -32700, "message": "Parse error"}}
            sys.stdout.write(json.dumps(err) + "\n")
            sys.stdout.flush()
            continue

        resp = handle_mcp_request(req)
        if resp is not None:
            sys.stdout.write(json.dumps(resp, ensure_ascii=False) + "\n")
            sys.stdout.flush()
