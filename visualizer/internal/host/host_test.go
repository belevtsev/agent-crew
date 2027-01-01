package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	codexFixtureToken = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	worker            = "00000000-0000-4000-8000-000000000001"
	grandchild        = "00000000-0000-4000-8000-000000000002"
	session           = "synthetic-session"
	project           = "/synthetic/crew-project"
)

func fixture(t *testing.T, event string, fields map[string]any) string {
	t.Helper()
	envelope := map[string]any{"hook_event_name": event, "session_id": session, "cwd": project}
	for key, value := range fields {
		envelope[key] = value
	}
	raw, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func checkInput(t *testing.T, client recording.Client, raw string, want recording.Input) {
	t.Helper()
	got, candidate, err := DecodePluginObservation(client, strings.NewReader(raw))
	if err != nil || candidate != nil {
		t.Fatalf("candidate present = %t, error = %v, want recording input", candidate != nil, err)
	}
	want.Client, want.Session = client, session
	if want.Kind == recording.Enroll {
		want.Project = project
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("input = %+v, want %+v", got, want)
	}
}

func checkIgnored(t *testing.T, client recording.Client, raw string) {
	t.Helper()
	got, candidate, err := DecodePluginObservation(client, strings.NewReader(raw))
	if !errors.Is(err, ErrIgnored) || candidate != nil || !reflect.DeepEqual(got, recording.Input{}) {
		t.Fatalf("input = %+v, error = %v, want empty input and ignored event", got, err)
	}
}

func TestDecodeUnsupportedControl(t *testing.T) {
	checkIgnored(t, recording.Codex, fixture(t, "FutureHook", map[string]any{"prompt": "fixture private text"}))
}

func TestDecodeCodexEnrollment(t *testing.T) {
	for _, tc := range []struct {
		name, event, tool string
		input, result     any
		envelope          map[string]any
		want              recording.Kind
	}{
		{name: "one-use receipt requires verification", event: "PostToolUse", tool: BeginTool, result: codexReceipt(codexFixtureToken), want: recording.Enroll},
		{name: "copyable static marker", event: "PostToolUse", tool: BeginTool},
		{name: "unrelated tool", event: "PostToolUse", tool: "mcp__crew_probe__begin", want: recording.Tool},
		{name: "suffix matching is insufficient", event: "PostToolUse", tool: BeginTool + "_other", want: recording.Tool},
		{name: "before tool invocation", event: "PreToolUse", tool: BeginTool},
		{name: "failure hook", event: "PostToolUseFailure", tool: BeginTool},
		{name: "child tool call", event: "PostToolUse", tool: BeginTool, envelope: map[string]any{"agent_id": worker, "agent_type": "lookup"}},
		{name: "role field signals ambiguous root", event: "PostToolUse", tool: BeginTool, envelope: map[string]any{"agent_type": "lookup"}},
		{name: "parent field signals ambiguous root", event: "PostToolUse", tool: BeginTool, envelope: map[string]any{"parent_agent_id": worker}},
		{name: "tool parent signals ambiguous root", event: "PostToolUse", tool: BeginTool, envelope: map[string]any{"parent_tool_use_id": "toolu_parent"}},
		{name: "malformed child field", event: "PostToolUse", tool: BeginTool, envelope: map[string]any{"agent_id": 42}},
		{name: "missing tool call identity", event: "PostToolUse", tool: BeginTool, envelope: map[string]any{"tool_use_id": nil}},
		{name: "prompt mention", event: "UserPromptSubmit", tool: BeginTool, envelope: map[string]any{"prompt": BeginReceipt}},
		{name: "model-supplied session argument", event: "PostToolUse", tool: BeginTool, input: json.RawMessage(`{"session_id":"another-session"}`)},
		{name: "non-object arguments", event: "PostToolUse", tool: BeginTool, input: "{}"},
		{name: "missing response", event: "PostToolUse", tool: BeginTool, result: json.RawMessage(`null`)},
		{name: "arbitrary output", event: "PostToolUse", tool: BeginTool, result: BeginReceipt},
		{name: "ordinary successful response is insufficient", event: "PostToolUse", tool: BeginTool, result: json.RawMessage(`{"content":[{"type":"text","text":"ordinary output"}]}`)},
		{name: "failure carrying exact receipt", event: "PostToolUse", tool: BeginTool, result: json.RawMessage(`{"isError":true,"content":[{"type":"text","text":"` + BeginReceipt + `"}]}`)},
		{name: "duplicate failure signal", event: "PostToolUse", tool: BeginTool, result: json.RawMessage(`{"isError":true,"isError":false,"content":[{"type":"text","text":"` + BeginReceipt + `"}]}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]any{
				"tool_name": tc.tool, "turn_id": "turn-root", "tool_use_id": "call-begin",
				"tool_input": map[string]any{}, "tool_response": map[string]any{
					"content": []map[string]string{{"type": "text", "text": BeginReceipt}},
				},
			}
			if tc.input != nil {
				fields["tool_input"] = tc.input
			}
			if tc.result != nil {
				fields["tool_response"] = tc.result
			}
			for key, value := range tc.envelope {
				fields[key] = value
			}
			raw := fixture(t, tc.event, fields)
			switch tc.want {
			case recording.Enroll:
				got, candidate, err := DecodePluginObservation(recording.Codex, strings.NewReader(raw))
				if err != nil || candidate == nil || !reflect.DeepEqual(got, recording.Input{}) {
					t.Fatalf("input = %+v, error = %v, want empty input and unverified Codex enrollment candidate", got, err)
				}
			case recording.Tool:
				checkInput(t, recording.Codex, raw, recording.Input{Kind: tc.want, Turn: "turn-root", Call: "call-begin", Tool: tc.tool, ToolPhase: "after"})
			default:
				checkIgnored(t, recording.Codex, raw)
			}
		})
	}
}

func TestDecodeSessionStartSources(t *testing.T) {
	for _, client := range []recording.Client{recording.Codex, recording.Claude} {
		for _, tc := range []struct {
			name   string
			source string
			want   recording.Kind
		}{
			{"fresh startup", "startup", recording.Startup},
			{"genuine resume", "resume", recording.Resume},
			{"clear", "clear", recording.Resume},
			{"fork", "fork", recording.Resume},
			{"compact", "compact", recording.Kind("compact")},
			{"unknown", "unknown", recording.Resume},
			{"missing source", "", recording.Resume},
		} {
			t.Run(string(client)+"/"+tc.name, func(t *testing.T) {
				fields := map[string]any{"transcript_path": "/synthetic/private/transcript.jsonl"}
				if tc.source != "" {
					fields["source"] = tc.source
				}
				raw := fixture(t, "SessionStart", fields)
				got, candidate, err := DecodePluginObservation(client, strings.NewReader(raw))
				want := recording.Input{Client: client, Session: session, Kind: tc.want}
				if client == recording.Claude && tc.source == "clear" {
					want.Kind = recording.Startup
				}
				if err != nil || candidate != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("input = %+v, candidate present = %t, error = %v, want %+v and no candidate", got, candidate != nil, err, want)
				}
			})
		}
	}
}

func TestDecodeCodexLifecycle(t *testing.T) {
	for _, tc := range []struct {
		event  string
		fields map[string]any
		want   recording.Input
	}{
		{"SubagentStart", map[string]any{"agent_id": worker, "agent_type": "lookup", "turn_id": "worker-turn"}, recording.Input{Kind: recording.Start, Actor: worker, Role: "lookup", Turn: "worker-turn"}},
		{"SubagentStart", map[string]any{"agent_id": grandchild, "agent_type": "lookup", "turn_id": "child-turn"}, recording.Input{Kind: recording.Start, Actor: grandchild, Role: "lookup", Turn: "child-turn"}},
		{"SubagentStart", map[string]any{"agent_type": "lookup"}, recording.Input{}},
		{"SubagentStop", map[string]any{"agent_id": worker, "agent_type": "lookup", "turn_id": "worker-turn"}, recording.Input{Kind: recording.Stop, Actor: worker, Turn: "worker-turn", Role: "lookup"}},
		{"SubagentStop", map[string]any{"agent_id": worker, "agent_type": "lookup", "turn_id": "worker-turn-followup", "stop_hook_active": true}, recording.Input{Kind: recording.Stop, Actor: worker, Turn: "worker-turn-followup", Role: "lookup"}},
		{"Stop", map[string]any{"turn_id": "root-one"}, recording.Input{Kind: recording.TurnEnd, Turn: "root-one"}},
		{"Stop", map[string]any{"turn_id": "root-two", "stop_hook_active": true}, recording.Input{Kind: recording.TurnEnd, Turn: "root-two"}},
		{"SessionEnd", map[string]any{"reason": "other"}, recording.Input{Kind: recording.SessionEnd}},
	} {
		t.Run(fmt.Sprintf("%s/%v", tc.event, tc.fields), func(t *testing.T) {
			raw := fixture(t, tc.event, tc.fields)
			if tc.want.Kind == "" {
				checkIgnored(t, recording.Codex, raw)
				return
			}
			checkInput(t, recording.Codex, raw, tc.want)
		})
	}
}

func TestDecodeCodexToolObservations(t *testing.T) {
	for _, tc := range []struct {
		name, event, caller, role, tool, turn, call string
		input, response                             any
		phase                                       string
		kind                                        recording.Kind
		target                                      string
	}{
		{"root dispatch", "PostToolUse", "", "", "spawn_agent", "root-turn", "call-spawn-1", nil, map[string]any{"agent_id": worker, "nickname": "not a role"}, "after", recording.Dispatch, worker},
		{"nested dispatch", "PostToolUse", worker, "lookup", "spawn_agent", "worker-turn", "call-spawn-2", nil, map[string]any{"agent_id": grandchild}, "after", recording.Dispatch, grandchild},
		{"dispatch failure lacks a child", "PostToolUse", worker, "lookup", "spawn_agent", "worker-turn", "call-spawn-3", nil, "arbitrary error from /synthetic/private", "after", recording.Tool, ""},
		{"handoff", "PostToolUse", "", "", "multi_agent_v1send_input", "root-turn", "call-send", map[string]any{"target": worker, "message": "work privately"}, map[string]any{"submission_id": grandchild}, "after", recording.Handoff, worker},
		{"unverified handoff remains a tool call", "PostToolUse", "", "", "multi_agent_v1send_input", "root-turn", "call-send-2", map[string]any{"target": worker}, "arbitrary error", "after", recording.Tool, ""},
		{"pre tool", "PreToolUse", worker, "lookup", "Bash", "worker-turn", "call-shell-1", map[string]any{"command": "secret command"}, nil, "before", recording.Tool, ""},
		{"post tool", "PostToolUse", worker, "lookup", "Bash", "worker-turn", "call-shell-1", nil, "secret output", "after", recording.Tool, ""},
		{"distinct tool attempt", "PostToolUse", grandchild, "lookup", "Bash", "child-turn", "call-shell-2", nil, "secret output", "after", recording.Tool, ""},
		{"mcp result error", "PostToolUse", "", "", "mcp__fixture__test", "root-turn", "call-mcp", nil, map[string]any{"isError": true, "content": []map[string]string{{"type": "text", "text": "secret error"}}}, "failure", recording.Tool, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fixture(t, tc.event, map[string]any{
				"agent_id": tc.caller, "agent_type": tc.role, "tool_name": tc.tool, "turn_id": tc.turn, "tool_use_id": tc.call,
				"tool_input": tc.input, "tool_response": tc.response, "prompt": "secret prompt", "error": "secret error",
				"transcript_path": "/synthetic/private/transcript.jsonl", "model": "secret model", "unknown": "secret future metadata",
			})
			checkInput(t, recording.Codex, raw, recording.Input{
				Kind: tc.kind, Actor: tc.caller, Role: tc.role, Target: tc.target, Turn: tc.turn, Call: tc.call, Tool: tc.tool, ToolPhase: tc.phase,
			})
		})
	}
}

func TestDecodeEnvelopeBounds(t *testing.T) {
	raw := fixture(t, "SessionStart", map[string]any{"source": "startup"})
	t.Run("at limit", func(t *testing.T) {
		checkInput(t, recording.Codex, raw+strings.Repeat(" ", MaxEnvelopeBytes-len(raw)), recording.Input{Kind: recording.Startup})
	})
	for _, tc := range []struct {
		name  string
		input io.Reader
		want  error
	}{
		{"oversized", strings.NewReader(raw + strings.Repeat(" ", MaxEnvelopeBytes-len(raw)+1)), ErrTooLarge},
		{"extra envelope", strings.NewReader(raw + raw), ErrMalformed},
		{"duplicate fields", strings.NewReader(`{"hook_event_name":"SessionStart","source":"resume","source":"startup","session_id":"fixture"}`), ErrMalformed},
		{"array instead of envelope", strings.NewReader(`[]`), ErrMalformed},
		{"truncated", strings.NewReader(`{"error":"synthetic sensitive detail`), ErrMalformed},
		{"reader failure", failingReader{}, ErrMalformed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := DecodePluginObservation(recording.Codex, tc.input)
			if !errors.Is(err, tc.want) || !reflect.DeepEqual(got, recording.Input{}) {
				t.Fatalf("input = %+v, error = %v, want empty input and %v", got, err, tc.want)
			}
		})
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("synthetic sensitive transport error")
}

func TestDecodeKeepsNoVisibleText(t *testing.T) {
	const child = "a71d28542588ac6bf"
	for _, tc := range []struct {
		name, event string
		client      recording.Client
		fields      map[string]any
		ignored     bool
	}{
		{"Codex prompt", "UserPromptSubmit", recording.Codex, map[string]any{"prompt": "visible fixture prompt"}, true},
		{"Codex command", "PreToolUse", recording.Codex, map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": "visible fixture command", "unknown": "hidden details"}}, false},
		{"Codex output", "PostToolUse", recording.Codex, map[string]any{"tool_name": "Bash", "tool_response": "visible fixture output"}, false},
		{"Codex MCP text blocks", "PostToolUse", recording.Codex, map[string]any{"tool_name": "mcp__fixture__probe", "tool_response": map[string]any{"content": []map[string]string{{"type": "text", "text": "visible MCP result"}}, "structuredContent": map[string]string{"unknown": "hidden details"}}}, false},
		{"Codex turn message", "Stop", recording.Codex, map[string]any{"last_assistant_message": "visible fixture reply"}, false},
		{"Codex error", "PostToolUseFailure", recording.Codex, map[string]any{"tool_name": "Bash", "error": "hidden error", "last_assistant_message": "visible fixture reply"}, false},
		{"Claude prompt", "UserPromptSubmit", recording.Claude, map[string]any{"prompt": "visible fixture prompt"}, true},
		{"Claude Bash stdout", "PostToolUse", recording.Claude, map[string]any{"tool_name": "Bash", "tool_response": map[string]any{"stdout": "visible fixture output", "stderr": "visible tool warning"}}, false},
		{"Claude background assignment", "PostToolUse", recording.Claude, map[string]any{"tool_name": "Agent", "tool_input": map[string]any{"prompt": "visible fixture assignment"}, "tool_response": map[string]any{"status": "async_launched", "agentId": child, "prompt": "visible duplicate"}}, false},
		{"Claude foreground assignment", "PostToolUse", recording.Claude, map[string]any{"tool_name": "Agent", "tool_input": map[string]any{"prompt": "visible fixture assignment"}, "tool_response": map[string]any{"status": "completed", "agentId": child, "content": []map[string]string{{"type": "text", "text": "visible fixture report"}, {"type": "thinking", "text": "hidden fixture reasoning"}}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.fields["tool_use_id"], tc.fields["reasoning"], tc.fields["private_instructions"] = "call", "hidden details", "hidden details"
			got, _, err := DecodePluginObservation(tc.client, strings.NewReader(fixture(t, tc.event, tc.fields)))
			if tc.ignored != errors.Is(err, ErrIgnored) || !tc.ignored && err != nil {
				t.Fatalf("decode error = %v, want ignored %t", err, tc.ignored)
			}
			decoded, err := json.Marshal(got)
			if err != nil || strings.Contains(string(decoded), "visible") || strings.Contains(string(decoded), "hidden") {
				t.Errorf("decoded input keeps text: %s, %v", decoded, err)
			}
		})
	}
}

func codexReceipt(token string) any {
	return map[string]any{
		"content": []map[string]string{{"type": "text", "text": BeginReceipt + ":" + token}},
	}
}

func TestDecodeCodexEnrollmentCandidate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   *EnrollmentCandidate
	}{
		{"valid receipt from authenticated hook context only", nil, &EnrollmentCandidate{Session: session, Project: project, Turn: "root-turn", Call: "root-call", Receipt: codexFixtureToken}},
		{"static marker", map[string]any{"tool_response": map[string]any{"content": []map[string]string{{"type": "text", "text": BeginReceipt}}}}, nil},
		{"noncanonical receipt", map[string]any{"tool_response": codexReceipt(strings.Repeat("A", 42) + "B")}, nil},
		{"padded receipt", map[string]any{"tool_response": codexReceipt(codexFixtureToken + "=")}, nil},
		{"missing turn", map[string]any{"turn_id": nil}, nil},
		{"model supplied identity", map[string]any{"tool_input": map[string]string{"session_id": "claimed-session"}}, nil},
		{"spoofed source claim never enrolls by itself", map[string]any{"tool_response": codexReceipt("not-a-token"), "mcp_server": map[string]string{"name": "agent_crew", "source": "user"}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]any{
				"tool_name": BeginTool, "tool_use_id": "root-call", "turn_id": "root-turn",
				"tool_input": map[string]any{}, "tool_response": codexReceipt(codexFixtureToken),
			}
			for key, value := range tc.fields {
				fields[key] = value
			}
			raw := fixture(t, "PostToolUse", fields)
			in, candidate, err := DecodePluginObservation(recording.Codex, strings.NewReader(raw))
			wantError := error(ErrIgnored)
			if tc.want != nil {
				wantError = nil
			}
			if !reflect.DeepEqual(in, recording.Input{}) || !reflect.DeepEqual(candidate, tc.want) || !errors.Is(err, wantError) {
				t.Fatalf("input = %+v, candidate present = %t, error = %v, want empty input, candidate present = %t and %v", in, candidate != nil, err, tc.want != nil, wantError)
			}
		})
	}
}

func TestDecodeLeavesActivityProjectToAdmission(t *testing.T) {
	for _, cwd := range []any{nil, "/synthetic/nested-worktree"} {
		fields := map[string]any{"cwd": cwd, "tool_name": "Bash", "tool_use_id": "call-shell"}
		checkInput(t, recording.Codex, fixture(t, "PostToolUse", fields), recording.Input{
			Kind: recording.Tool, Call: "call-shell", Tool: "Bash", ToolPhase: "after",
		})
	}
	checkInput(t, recording.Codex, fixture(t, "SessionStart", map[string]any{"cwd": nil, "source": "startup"}), recording.Input{Kind: recording.Startup})
}
