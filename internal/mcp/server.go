// Package mcp implements a standard JSON-RPC 2.0 stdio MCP Server for AI coding agents.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/engine"
	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
	"github.com/dongbai1395491616/agent-slop-guard/internal/reporter"
	"github.com/dongbai1395491616/agent-slop-guard/internal/version"
)

// Tools lists all exposed MCP tools and their JSON schemas.
var Tools = []map[string]any{
	{
		"name":        "scan_codebase",
		"description": "Scan a repository or directory for AI code slop, AST complexity, and context bloat.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":  map[string]any{"type": "string", "description": "Target directory or file path (default '.')"},
				"roast": map[string]any{"type": "boolean", "description": "Enable witty Roast Mode commentary"},
				"lang":  map[string]any{"type": "string", "description": "Output language: 'en' or 'zh' (default 'en')"},
			},
		},
	},
	{
		"name":        "scan_git_diff",
		"description": "Scan only uncommitted or branch git diff lines touched by the coding agent.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":     map[string]any{"type": "string", "description": "Git workspace path (default '.')"},
				"base_ref": map[string]any{"type": "string", "description": "Optional git base ref (e.g. 'origin/main')"},
			},
		},
	},
	{
		"name":        "audit_agent_context",
		"description": "Audit AGENTS.md, CLAUDE.md, GEMINI.md, and .cursorrules for prompt bloat & duplicate rules.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "Repository root path (default '.')"},
			},
		},
	},
	{
		"name":        "list_guardrail_rules",
		"description": "List all deterministic anti-slop rules (ASG001-ASG010) and remediation hints.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
	},
}

// HandleRequest processes a single JSON-RPC 2.0 MCP message.
func HandleRequest(req map[string]any) map[string]any {
	method, _ := req["method"].(string)
	reqID, hasID := req["id"]
	params, _ := req["params"].(map[string]any)
	if params == nil {
		params = map[string]any{}
	}

	if !hasID || reqID == nil {
		return nil
	}

	switch method {
	case "initialize":
		protoVer, _ := params["protocolVersion"].(string)
		if protoVer == "" {
			protoVer = "2024-11-05"
		}
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      reqID,
			"result": map[string]any{
				"protocolVersion": protoVer,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "agent-slop-guard", "version": version.Version},
			},
		}
	case "ping":
		return map[string]any{"jsonrpc": "2.0", "id": reqID, "result": map[string]any{}}
	case "tools/list":
		return map[string]any{"jsonrpc": "2.0", "id": reqID, "result": map[string]any{"tools": Tools}}
	case "tools/call":
		return handleToolCall(reqID, params)
	default:
		return errorResp(reqID, -32601, fmt.Sprintf("Method not found: %s", method))
	}
}

func handleToolCall(reqID any, params map[string]any) map[string]any {
	name, _ := params["name"].(string)
	args, _ := params["arguments"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	target, _ := args["path"].(string)
	if target == "" {
		target = "."
	}

	var text string
	switch name {
	case "scan_codebase":
		roast, _ := args["roast"].(bool)
		lang, _ := args["lang"].(string)
		if lang != "zh" {
			lang = "en"
		}
		summary, err := engine.ScanWorkspace(target, engine.ScanOptions{})
		if err != nil {
			return toolErrorResp(reqID, err.Error())
		}
		text = reporter.RenderMarkdown(summary, roast, lang)
	case "scan_git_diff":
		baseRef, _ := args["base_ref"].(string)
		summary, err := engine.ScanWorkspace(target, engine.ScanOptions{DiffOnly: true, BaseRef: baseRef})
		if err != nil {
			return toolErrorResp(reqID, err.Error())
		}
		text = reporter.RenderMarkdown(summary, false, "en")
	case "audit_agent_context":
		summary, err := engine.ScanWorkspace(target, engine.ScanOptions{ContextOnly: true})
		if err != nil {
			return toolErrorResp(reqID, err.Error())
		}
		text = reporter.RenderMarkdown(summary, false, "en")
	case "list_guardrail_rules":
		text = buildRulesCatalogJSON()
	default:
		return errorResp(reqID, -32601, fmt.Sprintf("Unknown tool: %s", name))
	}

	return map[string]any{
		"jsonrpc": "2.0",
		"id":      reqID,
		"result": map[string]any{
			"content": []map[string]any{{"type": "text", "text": text}},
			"isError": false,
		},
	}
}

func buildRulesCatalogJSON() string {
	catalog := make([]map[string]any, 0, len(model.RuleIDs))
	for _, id := range model.RuleIDs {
		r := model.Rules[id]
		catalog = append(catalog, map[string]any{
			"rule_id":  r.RuleID,
			"slug":     r.Slug,
			"severity": string(r.Sev),
			"title":    r.TitleEN,
			"fix_hint": r.FixHint,
		})
	}
	raw, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func toolErrorResp(reqID any, msg string) map[string]any {
	return map[string]any{
		"jsonrpc": "2.0",
		"id":      reqID,
		"result": map[string]any{
			"content": []map[string]any{{"type": "text", "text": "Error: " + msg}},
			"isError": true,
		},
	}
}

func errorResp(reqID any, code int, msg string) map[string]any {
	return map[string]any{
		"jsonrpc": "2.0",
		"id":      reqID,
		"error":   map[string]any{"code": code, "message": msg},
	}
}

// ServeStdio serves line-delimited JSON-RPC 2.0 MCP requests until EOF.
func ServeStdio(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req map[string]any
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(errorResp(nil, -32700, "Parse error"))
			continue
		}
		if resp := HandleRequest(req); resp != nil {
			if err := enc.Encode(resp); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
