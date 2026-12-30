package host

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestNativeAgentSettingsDecodeAcrossHookKinds(t *testing.T) {
	const claudeActor = "abcdef1234567890"
	for _, tc := range []struct {
		name                                       string
		client                                     recording.Client
		event, actor, model, wantModel, wantEffort string
		wantUnknownModel                           bool
		fields                                     map[string]any
	}{
		{name: "Codex lifecycle", client: recording.Codex, event: "SubagentStart", actor: worker, model: "gpt-6.2-sol", wantModel: "gpt-6.2-sol", fields: map[string]any{"reasoning_effort": "low"}},
		{name: "Codex agent tool", client: recording.Codex, event: "PostToolUse", actor: worker, model: "gpt-6.3-astra", wantModel: "gpt-6.3-astra", fields: map[string]any{"tool_name": "Bash", "tool_use_id": "call", "effort": map[string]any{"level": "high"}}},
		{name: "Codex polluted model", client: recording.Codex, event: "SubagentStart", actor: worker, model: "gpt-6.2-sol private"},
		{name: "Codex unsupported identifier", client: recording.Codex, event: "SubagentStart", actor: worker, model: "gpt-unsupported-fixture", wantUnknownModel: true},
		{name: "Claude observed effort", client: recording.Claude, event: "SubagentStop", actor: claudeActor, model: "claude-opus-5-6", wantModel: "claude-opus-5-6", wantEffort: "high", fields: map[string]any{"effort": map[string]any{"level": "high", "unrelated": "private"}}},
		{name: "Claude unknown effort leaves model", client: recording.Claude, event: "PostToolUse", actor: claudeActor, model: "claude-opus-5-6", wantModel: "claude-opus-5-6", fields: map[string]any{"tool_use_id": "call", "tool_name": "Bash", "effort": map[string]any{"level": "private"}}},
		{name: "Claude caller tool", client: recording.Claude, event: "PostToolUse", actor: claudeActor, model: "claude-sonnet-5-6", wantModel: "claude-sonnet-5-6", wantEffort: "medium", fields: map[string]any{"tool_use_id": "call", "tool_name": "Bash", "effort": map[string]any{"level": "medium"}}},
		{name: "Claude root tool has no agent", client: recording.Claude, event: "PostToolUse", model: "claude-opus-5-6", fields: map[string]any{"tool_use_id": "call", "tool_name": "Bash", "effort": map[string]any{"level": "high"}}},
		{name: "root foreground child must not inherit settings", client: recording.Claude, event: "PostToolUse", model: "claude-sonnet-5-6", fields: map[string]any{"tool_use_id": "call", "tool_name": "Agent", "effort": map[string]any{"level": "high"}, "tool_response": map[string]any{"status": "completed", "agentId": claudeActor, "content": "private"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := tc.fields
			if fields == nil {
				fields = map[string]any{}
			}
			fields["model"] = tc.model
			if tc.actor != "" {
				fields["agent_id"], fields["agent_type"] = tc.actor, "coder"
			}
			in, _, err := DecodeObservation(tc.client, strings.NewReader(fixture(t, tc.event, fields)), false)
			if err != nil || in.Model != tc.wantModel || in.Effort != tc.wantEffort || in.Text != "" || len(in.Details) != 0 {
				t.Errorf("settings model %q effort %q details %v err %v, want %q %q", in.Model, in.Effort, in.Details, err, tc.wantModel, tc.wantEffort)
			}
			if want := tc.wantModel != "" || tc.wantUnknownModel; in.ModelReported != want {
				t.Errorf("model report marker = %t, want %t", in.ModelReported, want)
			}
		})
	}
}

func TestCodexHookSettingsRoundTripWithoutChangingTokenActivity(t *testing.T) {
	ctx := context.Background()
	cfg, err := state.Enable(ctx, filepath.Join(t.TempDir(), "state"), false)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(time.Minute).UTC()
	store, err := recording.OpenWithClock(ctx, cfg, func() time.Time { return at })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	prefix := fmt.Sprintf("%012x", at.UnixMilli())
	session := prefix[:8] + "-" + prefix[8:] + "-7000-8000-000000000003"
	input := recording.Input{Client: recording.Codex, Session: session, Kind: recording.Startup}
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
	input.Receipt, err = store.IssueEnrollment(ctx, session, "root-turn", "begin")
	if err != nil {
		t.Fatal(err)
	}
	input.Kind, input.Project, input.Turn, input.Call = recording.Enroll, "/synthetic/project", "root-turn", "begin"
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
	observe := func(event string, fields map[string]any) {
		t.Helper()
		fields["session_id"] = session
		in, _, err := DecodeObservation(recording.Codex, strings.NewReader(fixture(t, event, fields)), false)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Observe(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	observe("SubagentStart", map[string]any{"agent_id": worker, "agent_type": "coder", "turn_id": "child-turn", "model": "gpt-6.2-sol"})
	sample := func(agent, thread, request, model string) {
		observe("PostModelRequest", map[string]any{
			"agent_id": agent, "agent_type": "coder", "kind": "sampling", "status": "completed", "attempt_number": 1,
			"thread_id": thread, "request_id": request, "model": model, "reasoning_effort": "low",
			"token_usage": map[string]any{"total_tokens": 100},
		})
	}
	sample(worker, worker, "child-next", "gpt-6.3-astra")
	sample(worker, grandchild, "mismatched-child", "gpt-6.2-sol")
	sample("", session, "root-sample", "gpt-6-luna")

	summaries, err := store.List(ctx)
	if err != nil || len(summaries) != 1 {
		t.Fatalf("recording summary: %+v %v", summaries, err)
	}
	presetCursor := uint64(2)
	early, err := store.Read(ctx, summaries[0].ID, &presetCursor)
	if err != nil || len(early.Snapshot.Agents) != 1 {
		t.Fatalf("recording before sample: %+v %v", early, err)
	}
	wantPreset := recording.AgentSettings{Model: "gpt-6.2-sol", Effort: "xhigh", EffortPreset: true}
	if got := early.AgentSettings(early.Snapshot.Agents[0]); got != wantPreset {
		t.Errorf("lifecycle observation: %+v, want %+v", got, wantPreset)
	}
	view, err := store.Read(ctx, summaries[0].ID, nil)
	if err != nil || len(view.Snapshot.Agents) != 1 {
		t.Fatalf("recording with samples: %+v %v", view, err)
	}
	if got := view.AgentSettings(view.Snapshot.Agents[0]); got != (recording.AgentSettings{Model: "gpt-6.3-astra"}) {
		t.Errorf("child sample did not update the existing actor or accepted unrelated samples: %+v", got)
	}
	if view.RecordedTokens != "300" || len(view.Activity) != 5 {
		t.Fatalf("native model report changed token accounting: %+v", view)
	}
	for _, a := range view.Activity[2:] {
		if a.Actor != "" || a.Kind != string(recording.ModelUsage) {
			t.Errorf("token activity gained visible actor metadata: %+v", a)
		}
	}
}
