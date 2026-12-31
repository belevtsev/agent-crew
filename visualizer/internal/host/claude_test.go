package host

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

func TestDecodeClaudeEnrollment(t *testing.T) {
	const (
		pluginTool   = "mcp__plugin_agent-crew-visualizer_agent_crew__begin"
		pluginServer = "plugin:agent-crew-visualizer:agent_crew"
		receiptToken = codexFixtureToken
		callID       = "toolu_synthetic"
	)
	receipt := BeginReceipt + ":" + receiptToken
	textResult := func(text string) []map[string]string {
		return []map[string]string{{"type": "text", "text": text}}
	}
	provenance := func(name, source string) map[string]string {
		return map[string]string{"name": name, "source": source}
	}
	for _, tc := range []struct {
		name, event string
		fields      map[string]any
		candidate   bool
		regularTool string
	}{
		{name: "native plugin receipt", candidate: true},
		{name: "independent prompt identity", fields: map[string]any{"prompt_id": "prompt-fixture"}, candidate: true},
		{name: "same-name plugin static marker", fields: map[string]any{"tool_response": textResult(BeginReceipt)}},
		{name: "malformed receipt", fields: map[string]any{"tool_response": textResult(BeginReceipt + ":malformed")}},
		{name: "unrecognized receipt shape", fields: map[string]any{"tool_response": receipt}},
		{name: "legacy user server", fields: map[string]any{"tool_name": "mcp__agent_crew__begin", "mcp_server": provenance("agent_crew", "user"), "tool_response": textResult(BeginReceipt)}},
		{name: "project server with claimed namespace", fields: map[string]any{"mcp_server": provenance(pluginServer, "project")}},
		{name: "local server with claimed namespace", fields: map[string]any{"mcp_server": provenance(pluginServer, "local")}},
		{name: "user server with claimed namespace", fields: map[string]any{"mcp_server": provenance(pluginServer, "user")}},
		{name: "missing provenance", fields: map[string]any{"mcp_server": nil}},
		{name: "provenance for another plugin", fields: map[string]any{"mcp_server": provenance("plugin:another-plugin:agent_crew", "plugin")}},
		{name: "another plugin tool", fields: map[string]any{"tool_name": "mcp__plugin_another-plugin_agent_crew__begin", "mcp_server": provenance("plugin:another-plugin:agent_crew", "plugin")}, regularTool: "mcp__plugin_another-plugin_agent_crew__begin"},
		{name: "tool suffix lookalike", fields: map[string]any{"tool_name": pluginTool + "_other"}, regularTool: pluginTool + "_other"},
		{name: "model-supplied provenance", fields: map[string]any{"mcp_server": nil, "tool_input": map[string]any{"mcp_server": provenance(pluginServer, "plugin")}}},
		{name: "model-supplied session", fields: map[string]any{"tool_input": map[string]string{"session_id": "claimed-session"}}},
		{name: "worker", fields: map[string]any{"agent_id": "a71d28542588ac6bf", "agent_type": "lookup"}},
		{name: "main session run as an agent", fields: map[string]any{"agent_type": "lookup"}, candidate: true},
		{name: "missing tool call identity", fields: map[string]any{"tool_use_id": nil}},
		{name: "failure", event: "PostToolUseFailure", fields: map[string]any{"error": "synthetic error"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event := tc.event
			if event == "" {
				event = "PostToolUse"
			}
			fields := map[string]any{
				"tool_name": pluginTool, "tool_use_id": callID, "tool_input": map[string]any{},
				"mcp_server": provenance(pluginServer, "plugin"), "tool_response": textResult(receipt),
			}
			for key, value := range tc.fields {
				fields[key] = value
			}
			raw := fixture(t, event, fields)
			if tc.regularTool != "" {
				checkInput(t, recording.Claude, raw, recording.Input{Kind: recording.Tool, Tool: tc.regularTool, ToolPhase: "after", Call: callID})
				return
			}
			if !tc.candidate {
				checkIgnored(t, recording.Claude, raw)
				return
			}
			turn, _ := fields["prompt_id"].(string)
			want := &EnrollmentCandidate{Session: session, Project: project, Turn: turn, Call: callID, Receipt: receiptToken}
			in, candidate, err := DecodeObservation(recording.Claude, strings.NewReader(raw), true)
			if !reflect.DeepEqual(in, recording.Input{}) || !reflect.DeepEqual(candidate, want) || err != nil {
				t.Fatalf("input = %+v, candidate present = %t, error = %v, want empty input and a candidate", in, candidate != nil, err)
			}
			in, err = Decode(recording.Claude, strings.NewReader(raw))
			if !reflect.DeepEqual(in, recording.Input{}) || !errors.Is(err, ErrUnverifiedEnrollment) {
				t.Fatalf("input = %+v, error = %v, want empty input and unverified enrollment", in, err)
			}
		})
	}
}

func TestDecodeClaudeAgentResult(t *testing.T) {
	const (
		parent = "a85a45a1d2d3ab01f"
		child  = "a71d28542588ac6bf"
	)
	for _, tc := range []struct {
		name, event, caller, status string
		want                        recording.Input
	}{
		{"root dispatch", "PostToolUse", "", "async_launched", recording.Input{Kind: recording.Dispatch, Target: child, ToolPhase: "after"}},
		{"nested dispatch", "PostToolUse", parent, "async_launched", recording.Input{Kind: recording.Dispatch, Actor: parent, Target: child, ToolPhase: "after"}},
		{"foreground completion", "PostToolUse", parent, "completed", recording.Input{Kind: recording.Complete, Actor: child, Parent: parent, ToolPhase: "after", Assignment: &recording.ForegroundAssignment{CallerRole: "lookup"}}},
		{"foreground actorless completion", "PostToolUse", "", "completed", recording.Input{Kind: recording.Complete, Actor: child, ToolPhase: "after", Assignment: &recording.ForegroundAssignment{}}},
		{"self-addressed completion", "PostToolUse", child, "completed", recording.Input{Kind: recording.Tool, Actor: child, ToolPhase: "after"}},
		{"failed tool", "PostToolUseFailure", parent, "completed", recording.Input{Kind: recording.Tool, Actor: parent, ToolPhase: "failure"}},
		{"unrecognized status", "PostToolUse", parent, "future_status", recording.Input{Kind: recording.Tool, Actor: parent, ToolPhase: "after"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]any{
				"prompt_id": "claude-prompt", "tool_name": "Agent", "tool_use_id": "toolu_agent",
				"tool_input":    map[string]any{"prompt": "visible assignment", "subagent_type": "lookup"},
				"tool_response": map[string]any{"status": tc.status, "agentId": child, "outputFile": "/fixture/output"},
			}
			if tc.caller != "" {
				fields["agent_id"], fields["agent_type"] = tc.caller, "lookup"
				if tc.want.Kind != recording.Complete {
					tc.want.Role = "lookup"
				}
			}
			tc.want.Tool, tc.want.Call, tc.want.Turn = "Agent", "toolu_agent", "claude-prompt"
			checkInput(t, recording.Claude, fixture(t, tc.event, fields), tc.want)
		})
	}
	for _, event := range []string{"SubagentStart", "SubagentStop"} {
		t.Run(event, func(t *testing.T) {
			kind := recording.Start
			if event == "SubagentStop" {
				kind = recording.Stop
			}
			checkInput(t, recording.Claude, fixture(t, event, map[string]any{
				"prompt_id": "claude-prompt", "agent_id": child, "agent_type": "agent-crew:lookup",
			}), recording.Input{Kind: kind, Actor: child, Role: "lookup", Turn: "claude-prompt"})
		})
	}
}

func TestDecodeClaudeDetailedToolOutput(t *testing.T) {
	for _, tc := range []struct {
		name, event, tool string
		response          any
		phase             string
		want              []recording.Detail
	}{
		{"Bash stdout", "PostToolUse", "Bash", map[string]any{"stdout": "visible fixture output", "stderr": "tool warning", "isImage": false}, "after", []recording.Detail{{Kind: recording.OutputDetail, Text: "visible fixture output"}}},
		{"Bash image", "PostToolUse", "Bash", map[string]any{"stdout": "binary image representation", "isImage": true}, "after", nil},
		{"interrupted Bash", "PostToolUse", "Bash", map[string]any{"stdout": "unclassified output", "interrupted": true}, "failure", nil},
		{"failed Bash", "PostToolUseFailure", "Bash", map[string]any{"stdout": "unclassified output"}, "failure", nil},
		{"background Agent launch", "PostToolUse", "Agent", map[string]any{"status": "async_launched", "agentId": "a71d28542588ac6bf", "prompt": "unselected duplicate response"}, "after", []recording.Detail{{Kind: recording.MessageDetail, Text: "visible fixture assignment"}}},
		{"foreground Agent completion", "PostToolUse", "Agent", map[string]any{"status": "completed", "agentId": "a71d28542588ac6bf", "content": []map[string]string{{"type": "text", "text": "visible fixture report"}, {"type": "thinking", "text": "hidden fixture reasoning"}}}, "after", []recording.Detail{{Kind: recording.MessageDetail, Text: "visible fixture report"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fixture(t, tc.event, map[string]any{"tool_name": tc.tool, "tool_use_id": "toolu_fixture", "tool_response": tc.response, "tool_input": map[string]any{"prompt": "visible fixture assignment"}, "error": "sensitive fixture error"})
			got, err := DecodeDetailed(recording.Claude, strings.NewReader(raw))
			if err != nil || !reflect.DeepEqual(got.Details, tc.want) || got.ToolPhase != tc.phase {
				t.Fatalf("details = %+v, phase = %q, error = %v, want %+v and %q", got.Details, got.ToolPhase, err, tc.want, tc.phase)
			}
			if tc.name == "foreground Agent completion" {
				if got.Assignment == nil || got.Assignment.Message != "visible fixture assignment" {
					t.Fatalf("foreground assignment lost its invocation prompt: %+v", got.Assignment)
				}
			} else if got.Assignment != nil {
				t.Fatal("non-foreground tool result contained a paired assignment")
			}
		})
	}
}

func TestDecodeNormalizesExactRegisteredRoles(t *testing.T) {
	// The role catalog uses canonical keys, while the Claude build emits
	// hyphenated frontmatter names for both standalone and plugin roles.
	for _, tc := range []struct {
		canonical string
		claude    string
	}{
		{"architect", "architect"},
		{"coder", "coder"},
		{"coder_pro", "coder-pro"},
		{"debugger", "debugger"},
		{"reviewer", "reviewer"},
		{"risk_reviewer", "risk-reviewer"},
		{"lookup", "lookup"},
		{"context_explorer", "context-explorer"},
		{"verifier", "verifier"},
		{"jira", "jira"},
		{"jira_writer", "jira-writer"},
		{"github", "github"},
		{"docs_writer", "docs-writer"},
		{"diagram_writer", "diagram-writer"},
	} {
		t.Run("claude/"+tc.claude, func(t *testing.T) {
			raw := fixture(t, "SubagentStart", map[string]any{"agent_id": worker, "agent_type": tc.claude})
			checkInput(t, recording.Claude, raw, recording.Input{Kind: recording.Start, Actor: worker, Role: tc.canonical})
		})
		t.Run("claude/agent-crew:"+tc.claude, func(t *testing.T) {
			raw := fixture(t, "SubagentStart", map[string]any{"agent_id": worker, "agent_type": "agent-crew:" + tc.claude})
			checkInput(t, recording.Claude, raw, recording.Input{Kind: recording.Start, Actor: worker, Role: tc.canonical})
		})
		t.Run("codex/"+tc.canonical, func(t *testing.T) {
			raw := fixture(t, "SubagentStart", map[string]any{"agent_id": worker, "agent_type": tc.canonical})
			checkInput(t, recording.Codex, raw, recording.Input{Kind: recording.Start, Actor: worker, Role: tc.canonical})
		})
	}
}

func TestDecodeRejectsUnregisteredRoleNames(t *testing.T) {
	for _, tc := range []struct {
		client recording.Client
		raw    string
	}{
		{recording.Claude, "another-plugin:docs-writer"},
		{recording.Claude, "agent-crew:docs_writer"},
		{recording.Claude, "agent-crew:project-specific-worker"},
		{recording.Claude, "project-specific-worker"},
		{recording.Codex, "project-specific-worker"},
		{recording.Codex, "docs-writer"},
	} {
		t.Run(string(tc.client)+"/"+tc.raw, func(t *testing.T) {
			raw := fixture(t, "SubagentStart", map[string]any{"agent_id": worker, "agent_type": tc.raw})
			checkInput(t, tc.client, raw, recording.Input{Kind: recording.Start, Actor: worker})
		})
	}
}

func TestDecodePreUseBindsMainSessionCalls(t *testing.T) {
	for _, tool := range []string{PluginClaudeBeginTool, PluginClaudePlanTool} {
		for _, tc := range []struct {
			name   string
			fields map[string]any
			bound  bool
		}{
			{"main session", nil, true},
			{"main session run as an agent", map[string]any{"agent_type": "coder"}, true},
			{"worker", map[string]any{"agent_id": "a71d28542588ac6bf", "agent_type": "coder"}, false},
			{"other server", map[string]any{"mcp_server": map[string]string{"name": pluginClaudeBeginServer, "source": "user"}}, false},
			{"missing provenance", map[string]any{"mcp_server": nil}, false},
			{"missing call", map[string]any{"tool_use_id": nil}, false},
		} {
			fields := map[string]any{
				"tool_name": tool, "tool_use_id": "call", "tool_input": map[string]any{"revision": "PRIVATE"},
				"mcp_server": map[string]string{"name": pluginClaudeBeginServer, "source": "plugin"},
			}
			for key, value := range tc.fields {
				fields[key] = value
			}
			in, candidate, err := DecodePluginObservation(recording.Claude, strings.NewReader(fixture(t, "PreToolUse", fields)))
			want := recording.Input{}
			if tc.bound {
				want = recording.Input{Client: recording.Claude, Kind: recording.ToolBinding, Session: session, Call: "call"}
			}
			if candidate != nil || errors.Is(err, ErrIgnored) == tc.bound || !reflect.DeepEqual(in, want) {
				t.Errorf("%s %s = %+v, %v", tc.name, tool, in, err)
			}
		}
	}
	for _, tool := range []string{BeginTool, PlanTool} {
		raw := fixture(t, "PreToolUse", map[string]any{"tool_name": tool, "tool_use_id": "call", "turn_id": "turn"})
		if in, _, err := DecodePluginObservation(recording.Codex, strings.NewReader(raw)); !errors.Is(err, ErrIgnored) {
			t.Errorf("Codex %s before use = %+v, %v", tool, in, err)
		}
	}
}
