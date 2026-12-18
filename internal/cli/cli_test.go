package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dongbai1395491616/agent-slop-guard/internal/mcp"
)

func TestCLIScanRoastJSONSarifAndFailGate(t *testing.T) {
	dir := t.TempDir()
	badCode := "# Here we define a function\ndef broken():\n    try:\n        risky()\n    except Exception:\n        pass\n"
	if err := os.WriteFile(filepath.Join(dir, "sloppy.py"), []byte(badCode), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	code := Run([]string{"roast", dir, "--lang", "zh"}, &out, &errBuf, strings.NewReader(""))
	if code != 0 || !strings.Contains(out.String(), "ASG001") {
		t.Fatalf("roast failed (code=%d): out=%s err=%s", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"scan", dir, "--format", "json"}, &out, &errBuf, strings.NewReader(""))
	if code != 0 {
		t.Fatalf("json scan failed: code=%d err=%s", code, errBuf.String())
	}
	var payload struct {
		EleganceScore int `json:"elegance_score"`
		Counts        struct {
			High int `json:"high"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, out.String())
	}
	if payload.EleganceScore >= 100 || payload.Counts.High < 1 {
		t.Fatalf("unexpected json payload: %+v", payload)
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"scan", dir, "--format", "sarif"}, &out, &errBuf, strings.NewReader(""))
	if code != 0 {
		t.Fatalf("sarif scan failed: code=%d err=%s", code, errBuf.String())
	}
	var sarif struct {
		Version string `json:"version"`
		Runs    []struct {
			Results []any `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(out.Bytes(), &sarif); err != nil {
		t.Fatalf("invalid sarif json: %v", err)
	}
	if sarif.Version != "2.1.0" || len(sarif.Runs) != 1 || len(sarif.Runs[0].Results) < 1 {
		t.Fatalf("unexpected sarif structure: %+v", sarif)
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"scan", dir, "--fail-on", "high"}, &out, &errBuf, strings.NewReader(""))
	if code != 1 {
		t.Fatalf("expected exit code 1 with --fail-on high, got %d", code)
	}
}

func TestCLIInitSkillsInstallsFourSkills(t *testing.T) {
	dir := t.TempDir()
	var out, errBuf bytes.Buffer
	code := Run([]string{"init-skills", dir, "--target", "codex"}, &out, &errBuf, strings.NewReader(""))
	if code != 0 {
		t.Fatalf("init-skills failed (code=%d): %s", code, errBuf.String())
	}
	matches, err := filepath.Glob(filepath.Join(dir, ".agents", "skills", "*", "SKILL.md"))
	if err != nil || len(matches) != 4 {
		t.Fatalf("expected 4 installed SKILL.md files, got %d (%v)", len(matches), matches)
	}

	// Idempotent without --overwrite
	out.Reset()
	code = Run([]string{"init-skills", dir, "--target", "codex"}, &out, &errBuf, strings.NewReader(""))
	if code != 0 || !strings.Contains(out.String(), "Installed 0 skill(s)") {
		t.Fatalf("expected 0 overwritten skills, got code=%d out=%s", code, out.String())
	}
}

func TestMCPJsonRPCLifecycleAndStdio(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "clean.py"), []byte("def add(a: int, b: int) -> int:\n    return a + b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	initResp := mcp.HandleRequest(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}})
	res := initResp["result"].(map[string]any)
	info := res["serverInfo"].(map[string]any)
	if info["name"] != "agent-slop-guard" {
		t.Fatalf("unexpected serverInfo: %+v", info)
	}

	toolsResp := mcp.HandleRequest(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	tools := toolsResp["result"].(map[string]any)["tools"].([]map[string]any)
	if len(tools) != 4 {
		t.Fatalf("expected 4 MCP tools, got %d", len(tools))
	}

	callResp := mcp.HandleRequest(map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "scan_codebase",
			"arguments": map[string]any{"path": dir, "roast": true},
		},
	})
	content := callResp["result"].(map[string]any)["content"].([]map[string]any)
	if !strings.Contains(content[0]["text"].(string), "100/100") {
		t.Fatalf("expected 100/100 in MCP scan output, got: %s", content[0]["text"])
	}

	// Full stdio streaming test (including notification, ping, parse error)
	streamIn := strings.Join([]string{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":10,"method":"ping"}`,
		`{not valid json`,
	}, "\n") + "\n"
	var out, errBuf bytes.Buffer
	code := Run([]string{"mcp"}, &out, &errBuf, strings.NewReader(streamIn))
	if code != 0 {
		t.Fatalf("mcp stdio exited with %d: %s", code, errBuf.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], "-32700") {
		t.Fatalf("unexpected stdio responses: %+v", lines)
	}
}

func TestSelfDogfoodingRepositoryScores100(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"scan", repoRoot, "--format", "json", "--fail-on", "low", "--max-slop-score", "0"}, &out, &errBuf, strings.NewReader(""))
	if code != 0 {
		t.Fatalf("self-dogfooding failed (code=%d): out=%s err=%s", code, out.String(), errBuf.String())
	}
	var data struct {
		EleganceScore int    `json:"elegance_score"`
		SlopScore     int    `json:"slop_score"`
		Grade         string `json:"grade"`
	}
	if err := json.Unmarshal(out.Bytes(), &data); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if data.EleganceScore != 100 || data.SlopScore != 0 || data.Grade != "S+" {
		t.Fatalf("expected 100/100 S+ self-score, got %+v", data)
	}
}
