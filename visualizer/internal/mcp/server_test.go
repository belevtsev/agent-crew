package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"synthetic","version":"1"}}}`
const initialized = `{"jsonrpc":"2.0","method":"notifications/initialized"}`

func exchange(t *testing.T, frames ...string) []map[string]any {
	t.Helper()
	var output bytes.Buffer
	options := Options{ClaudeSession: "fixture-session", IssueClaudeReceipt: func(ClaudeCall) (string, error) {
		return "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", nil
	}}
	if err := ServeConfigured(strings.NewReader(strings.Join(frames, "\n")+"\n"), &output, options); err != nil {
		t.Fatal(err)
	}
	var replies []map[string]any
	decoder := json.NewDecoder(&output)
	for {
		var reply map[string]any
		if err := decoder.Decode(&reply); err == io.EOF {
			return replies
		} else if err != nil {
			t.Fatalf("invalid response frame: %v", err)
		}
		replies = append(replies, reply)
	}
}

func TestWireEnrollment(t *testing.T) {
	got := exchange(t, initialize, initialized,
		`{"jsonrpc":"2.0","id":"tools","method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":"call","method":"tools/call","params":{"name":"begin","arguments":{},"_meta":{"claudecode/toolUseId":"first"}}}`,
		`{"jsonrpc":"2.0","id":-3,"method":"tools/call","params":{"name":"begin","_meta":{"claudecode/toolUseId":"second"}}}`)
	if len(got) != 4 {
		t.Fatalf("received %d replies, want four", len(got))
	}
	wantIDs := []any{float64(1), "tools", "call", float64(-3)}
	for i, reply := range got {
		if reply["jsonrpc"] != "2.0" || reply["id"] != wantIDs[i] || reply["error"] != nil {
			t.Fatalf("unexpected response envelope: %#v", reply)
		}
	}
	initResult := got[0]["result"].(map[string]any)
	if initResult["protocolVersion"] != "2025-06-18" || initResult["serverInfo"].(map[string]any)["name"] != "agent_crew" {
		t.Fatalf("unexpected server negotiation: %#v", initResult)
	}
	if initResult["capabilities"].(map[string]any)["tools"] == nil {
		t.Fatalf("server did not declare tool support: %#v", initResult)
	}
	listed := got[1]["result"].(map[string]any)["tools"].([]any)
	if len(listed) != 1 {
		t.Fatalf("listed %d tools, want one", len(listed))
	}
	tool := listed[0].(map[string]any)
	schema := tool["inputSchema"].(map[string]any)
	if tool["name"] != "begin" || schema["type"] != "object" || schema["additionalProperties"] != false || len(schema["properties"].(map[string]any)) != 0 {
		t.Fatalf("unexpected enrollment tool: %#v", tool)
	}
	for _, reply := range got[2:] {
		result := reply["result"].(map[string]any)
		content := result["content"].([]any)
		if result["isError"] != false || len(content) != 1 || content[0].(map[string]any)["type"] != "text" || content[0].(map[string]any)["text"] != "agent-crew:enrollment-accepted:v1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" {
			t.Fatalf("unexpected enrollment result: %#v", result)
		}
	}
}

func TestWireRejectionAndRecovery(t *testing.T) {
	got := exchange(t,
		`{"jsonrpc":"2.0","id":0,"method":"tools/call","params":{"name":"begin"}}`,
		initialize,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		initialized,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":3,"reason":"private"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"begin","arguments":{"session_id":"private"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"begin","arguments":null}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"wrong"}}`,
		`{"jsonrpc":"2.0","id":6,"method":"wrong"}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/list","params":{"cursor":"private"}}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/list","method":"tools/call"}`,
		`[{"jsonrpc":"2.0","id":9,"method":"tools/list"}]`,
		`{"jsonrpc":"2.0",`,
		`{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"begin"}}`)
	wantCodes := []int{-32002, 0, -32002, -32602, -32602, -32602, -32601, -32602, -32600, -32600, -32700, 0}
	if len(got) != len(wantCodes) {
		t.Fatalf("received %d replies, want %d", len(got), len(wantCodes))
	}
	for i, want := range wantCodes {
		if want == 0 {
			if got[i]["result"] == nil {
				t.Errorf("reply %d: want result, got %#v", i, got[i])
			}
			continue
		}
		detail, ok := got[i]["error"].(map[string]any)
		if !ok || detail["code"] != float64(want) || strings.Contains(fmt.Sprint(got[i]), "private") {
			t.Errorf("reply %d: want sanitized error %d, got %#v", i, want, got[i])
		}
	}
}

func TestWireRejectsUnboundedAndTruncatedFrames(t *testing.T) {
	for _, input := range []string{strings.Repeat("x", 128*1024) + "\n", initialize} {
		var output bytes.Buffer
		if err := ServeConfigured(strings.NewReader(input), &output, Options{}); err == nil || output.Len() != 0 {
			t.Fatalf("want connection failure with no response, got error %v and %d output bytes", err, output.Len())
		}
	}
}

func TestCodexEnrollmentRequiresHostCorrelationAndOneUseIssuer(t *testing.T) {
	var issued []CodexCall
	const token = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	options := Options{CodexPluginID: "agent-crew-visualizer@local", IssueCodexReceipt: func(call CodexCall) (string, error) {
		issued = append(issued, call)
		return token, nil
	}}
	var output bytes.Buffer
	frames := []string{initialize, initialized,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"begin"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"begin","_meta":{"sessionId":"session","threadId":"wrong","callId":"call","x-codex-turn-metadata":{"turn_id":"turn"}}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"begin","arguments":{},"_meta":{"sessionId":"session","threadId":"session","callId":"call","x-codex-turn-metadata":{"turn_id":"turn"}}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"begin","arguments":{},"_meta":{"plugin_id":"agent-crew-visualizer@local","sessionId":"session","threadId":"session","callId":"call","x-codex-turn-metadata":{"turn_id":"turn"}}}}`,
	}
	if err := ServeConfigured(strings.NewReader(strings.Join(frames, "\n")+"\n"), &output, options); err != nil {
		t.Fatal(err)
	}
	if len(issued) != 1 || issued[0] != (CodexCall{Session: "session", Turn: "turn", Call: "call"}) {
		t.Fatalf("receipt issuer received unexpected bindings: %#v", issued)
	}
	if strings.Count(output.String(), `"isError":false`) != 4 || strings.Count(output.String(), "This session is not being recorded.") != 3 || strings.Count(output.String(), `agent-crew:enrollment-accepted:v1:`+token) != 1 {
		t.Fatal("Codex receipt success and rejection results did not match the requests")
	}
}

func TestInitializedAcceptsStandardNotificationParameters(t *testing.T) {
	got := exchange(t, initialize,
		`{"jsonrpc":"2.0","method":"notifications/initialized","params":{"_meta":{"fixture":"metadata"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if len(got) != 2 || got[1]["result"] == nil {
		t.Fatalf("valid initialized notification did not transition to ready: %#v", got)
	}
}

func TestClaudeReceiptUsesProcessSessionAndNativeCallMetadata(t *testing.T) {
	const token = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	var issued []ClaudeCall
	options := Options{ClaudeSession: "cli-session", IssueClaudeReceipt: func(call ClaudeCall) (string, error) {
		issued = append(issued, call)
		return token, nil
	}}
	var output bytes.Buffer
	frames := []string{initialize, initialized,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"begin"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"begin","_meta":{"claudecode/toolUseId":"first","sessionId":"spoofed"}}}`,
	}
	if err := ServeConfigured(strings.NewReader(strings.Join(frames, "\n")+"\n"), &output, options); err != nil {
		t.Fatal(err)
	}
	if len(issued) != 1 || issued[0] != (ClaudeCall{Session: "cli-session", Call: "first"}) {
		t.Fatal("Claude receipt issuer did not bind the native process session and call")
	}
	if strings.Count(output.String(), `"isError":false`) != 2 || strings.Count(output.String(), "This session is not being recorded.") != 1 || strings.Count(output.String(), `agent-crew:enrollment-accepted:v1:`+token) != 1 || strings.Contains(output.String(), "spoofed") {
		t.Fatal("Claude responses did not reflect a single successful bound receipt")
	}
}
