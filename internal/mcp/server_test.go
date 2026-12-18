package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandleRequestLifecycleAndNotifications(t *testing.T) {
	initResp := HandleRequest(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{"protocolVersion": "2024-11-05"},
	})
	if initResp == nil || initResp["id"] != 1 {
		t.Fatalf("unexpected initialize response: %+v", initResp)
	}

	// JSON-RPC 2.0 notifications (without id) must never emit responses.
	for _, method := range []string{"notifications/initialized", "initialized", "notifications/cancelled"} {
		if resp := HandleRequest(map[string]any{"jsonrpc": "2.0", "method": method}); resp != nil {
			t.Fatalf("expected nil response for notification %q, got %+v", method, resp)
		}
	}

	pingResp := HandleRequest(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"})
	if pingResp["result"] == nil {
		t.Fatalf("expected ping result, got %+v", pingResp)
	}

	listResp := HandleRequest(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/list"})
	res, _ := listResp["result"].(map[string]any)
	if res == nil || res["tools"] == nil {
		t.Fatalf("expected tools list, got %+v", listResp)
	}

	unk := HandleRequest(map[string]any{"jsonrpc": "2.0", "id": 4, "method": "nonexistent"})
	errObj, _ := unk["error"].(map[string]any)
	if errObj == nil || errObj["code"] != -32601 {
		t.Fatalf("expected -32601 for unknown method, got %+v", unk)
	}
}

func TestHandleToolCallsAndServeStdio(t *testing.T) {
	tmp := t.TempDir()
	sample := filepath.Join(tmp, "bad.py")
	if err := os.WriteFile(sample, []byte("def f():\n    try:\n        x = 1\n    except Exception:\n        pass\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	scanResp := HandleRequest(map[string]any{
		"jsonrpc": "2.0",
		"id":      10,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "scan_codebase",
			"arguments": map[string]any{"path": tmp, "roast": true, "lang": "zh"},
		},
	})
	res := scanResp["result"].(map[string]any)
	content := res["content"].([]map[string]any)
	if !strings.Contains(content[0]["text"].(string), "ASG001") {
		t.Fatalf("expected ASG001 in scan_codebase output: %s", content[0]["text"])
	}

	rulesResp := HandleRequest(map[string]any{
		"jsonrpc": "2.0",
		"id":      11,
		"method":  "tools/call",
		"params":  map[string]any{"name": "list_guardrail_rules"},
	})
	rulesText := rulesResp["result"].(map[string]any)["content"].([]map[string]any)[0]["text"].(string)
	if !strings.Contains(rulesText, "ASG010") {
		t.Fatalf("expected ASG010 in rules catalog: %s", rulesText)
	}

	// ServeStdio: parse error + notification (ignored) + ping
	input := "not-json\n{\"jsonrpc\":\"2.0\",\"method\":\"initialized\"}\n{\"jsonrpc\":\"2.0\",\"id\":99,\"method\":\"ping\"}\n"
	var out bytes.Buffer
	if err := ServeStdio(strings.NewReader(input), &out); err != nil {
		t.Fatalf("ServeStdio failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected exactly 2 JSON responses (parse error + ping), got %d:\n%s", len(lines), out.String())
	}
	var first, second map[string]any
	_ = json.Unmarshal([]byte(lines[0]), &first)
	_ = json.Unmarshal([]byte(lines[1]), &second)
	if first["error"] == nil || second["result"] == nil {
		t.Fatalf("unexpected stdio responses: %v | %v", first, second)
	}
}
