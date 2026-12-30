package host

import (
	"errors"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const fixturePlanProof = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func planHookFixture(client recording.Client) map[string]any {
	payload := []map[string]any{{"type": "text", "text": "agent-crew:plan-accepted:v1:" + fixturePlanProof}}
	f := map[string]any{
		"session_id": "root", "cwd": "/synthetic/project", "tool_use_id": "root-call", "turn_id": "root-turn", "prompt_id": "root-prompt",
		"tool_input": map[string]any{"revision": 1, "steps": []map[string]string{{"title": "Inspect plan – 猫", "status": "in_progress"}}},
	}
	if client == recording.Codex {
		f["tool_name"] = "mcp__agent_crew__plan"
		f["tool_response"] = map[string]any{"content": payload}
	} else {
		f["tool_name"] = "mcp__plugin_agent-crew_agent_crew__plan"
		f["tool_response"] = payload
		f["mcp_server"] = map[string]string{"name": "plugin:agent-crew:agent_crew", "source": "plugin"}
	}
	return f
}

func TestNativeOfficePlanRequiresSuccessfulRootToolProof(t *testing.T) {
	for _, client := range []recording.Client{recording.Codex, recording.Claude} {
		t.Run(string(client), func(t *testing.T) {
			f := planHookFixture(client)
			in, candidate, err := DecodePluginObservation(client, strings.NewReader(fixture(t, "PostToolUse", f)))
			if err != nil || candidate != nil || in.Kind != recording.PlanUpdate || in.Receipt != fixturePlanProof || in.Plan == nil ||
				in.Plan.Revision != 1 || len(in.Plan.Steps) != 1 || in.Plan.Steps[0].Title != "Inspect plan – 猫" ||
				in.Session != "root" || in.Call != "root-call" || in.Text != "" || len(in.Details) != 0 {
				t.Errorf("native root plan not decoded as dedicated title metadata: %+v %v", in, err)
			}
			for _, test := range []struct {
				name, event string
				edit        func(map[string]any)
			}{
				{"PreToolUse", "PreToolUse", func(map[string]any) {}},
				{"failure", "PostToolUseFailure", func(map[string]any) {}},
				{"child", "PostToolUse", func(f map[string]any) { f["agent_id"] = "fixture-child" }},
				{"parent provenance", "PostToolUse", func(f map[string]any) { f["parent_tool_use_id"] = "fixture-parent" }},
				{"tool error", "PostToolUse", func(f map[string]any) { f["error"] = "PRIVATE_FAILURE_DETAILS" }},
				{"invalid args", "PostToolUse", func(f map[string]any) {
					f["tool_input"] = map[string]any{"revision": 1, "steps": nil, "details": "PRIVATE_FAILURE_DETAILS"}
				}},
				{"unverified reply", "PostToolUse", func(f map[string]any) { f["tool_response"] = []any{} }},
				{"missing call", "PostToolUse", func(f map[string]any) { delete(f, "tool_use_id") }},
			} {
				f := planHookFixture(client)
				test.edit(f)
				in, candidate, err := DecodePluginObservation(client, strings.NewReader(fixture(t, test.event, f)))
				if !errors.Is(err, ErrIgnored) || in.Plan != nil || candidate != nil {
					t.Errorf("%s was retained as an activity or plan: kind %s, err %v", test.name, in.Kind, err)
				}
			}
			f = planHookFixture(client)
			if client == recording.Codex {
				f["tool_response"].(map[string]any)["isError"] = true
			} else {
				f["mcp_server"].(map[string]string)["source"] = "user"
			}
			if _, _, err := DecodePluginObservation(client, strings.NewReader(fixture(t, "PostToolUse", f))); !errors.Is(err, ErrIgnored) {
				t.Errorf("failed wrapper or unproven plugin was accepted: %v", err)
			}
		})
	}
}
