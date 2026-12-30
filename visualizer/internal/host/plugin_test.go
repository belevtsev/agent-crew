package host

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

func TestCodexFallbackUsesOnlyExactSuccessfulDefaultDispatch(t *testing.T) {
	const child = "12345678-1234-4234-8234-123456789abc"
	for _, tc := range []struct {
		name, agentType, message, event, target, want string
	}{
		{"recognized default", "default", "Agent Crew role: coder_pro\nPrivate work description", "PostToolUse", child, "coder_pro"},
		{"named override", "coder", "Agent Crew role: coder_pro\nPrivate work description", "PostToolUse", child, ""},
		{"unknown", "default", "Agent Crew role: impostor", "PostToolUse", child, ""},
		{"later", "default", "Private\nAgent Crew role: coder_pro", "PostToolUse", child, ""},
		{"indented", "default", " Agent Crew role: coder_pro", "PostToolUse", child, ""},
		{"trailing", "default", "Agent Crew role: coder_pro ", "PostToolUse", child, ""},
		{"unsuccessful", "default", "Agent Crew role: coder_pro", "PostToolUseFailure", child, ""},
		{"missing child", "default", "Agent Crew role: coder_pro", "PostToolUse", "", ""},
		{"missing explicit role", "", "Agent Crew role: coder_pro", "PostToolUse", child, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kind := "spawn_agent"
			result := map[string]any{"nickname": "coder", "agent_id": tc.target}
			args := map[string]any{"message": tc.message}
			if tc.agentType != "" {
				args["agent_type"] = tc.agentType
			}
			raw, _ := json.Marshal(map[string]any{
				"session_id": "root", "hook_event_name": tc.event, "tool_use_id": "call", "tool_name": kind,
				"tool_input": args, "tool_response": result,
			})
			in, _, err := DecodeObservation(recording.Codex, strings.NewReader(string(raw)), false)
			if err != nil || in.TargetRole != tc.want || len(in.Details) != 0 {
				t.Errorf("assigned role = %q, details = %v, err = %v, want %q", in.TargetRole, in.Details, err, tc.want)
			}
		})
	}
}

func TestCodexFallbackMatchesPackagedRolesWithoutClaimingNativeJiraWriter(t *testing.T) {
	const child = "12345678-1234-4234-8234-123456789abc"
	eligible := []string{"architect", "coder", "coder_pro", "context_explorer", "debugger", "diagram_writer", "docs_writer", "github", "jira", "lookup", "reviewer", "risk_reviewer", "verifier"}
	ineligible := []string{"jira_writer", "jira-writer", "agent-crew:jira-writer", "JIRA_WRITER", "jira_writer ", " jira_writer", "jira_writer\r", "Jira drafting", "coder-pro"}
	check := func(role, expected string) {
		t.Helper()
		raw := fixture(t, "PostToolUse", map[string]any{
			"tool_use_id": "call", "tool_name": "spawn_agent",
			"tool_response": map[string]any{"agent_id": child},
			"tool_input":    map[string]any{"agent_type": "default", "message": "Agent Crew role: " + role + "\nPrivate assignment body"},
		})
		input, _, err := DecodeObservation(recording.Codex, strings.NewReader(string(raw)), false)
		if err != nil || input.Kind != recording.Dispatch || input.Target != child ||
			input.TargetRole != expected || len(input.Details) != 0 || input.Text != "" {
			t.Errorf("role %q: kind %s, target %s, fallback %q, details = %v, err %v; want retained dispatch and role %q", role, input.Kind, input.Target, input.TargetRole, input.Details, err, expected)
		}
	}
	for _, role := range eligible {
		check(role, role)
	}
	for _, role := range ineligible {
		check(role, "")
	}
}
