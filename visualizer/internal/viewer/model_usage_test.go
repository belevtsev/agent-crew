package viewer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

func TestViewPublishesOnlyResolvedAgentSettings(t *testing.T) {
	view := recording.View{
		Session: recording.Summary{Client: recording.Codex},
		Snapshot: replay.Snapshot{Agents: []replay.Agent{
			{ID: "review-observed", Role: "reviewer", Status: replay.Started},
			{ID: "review-preset", Role: "reviewer", Status: replay.Started},
			{ID: "other-model", Role: "reviewer", Status: replay.Started},
			{ID: "unknown", Role: "reviewer", Status: replay.Started},
		}},
		Observed: map[string]recording.ModelObservation{
			"review-observed": {Model: "gpt-6.3-astra", Effort: "high"},
			"review-preset":   {Model: "gpt-6.3-astra"},
			"other-model":     {Model: "gpt-6.2-sol"},
			"never-projected": {Model: "gpt-6-luna", Effort: "low"},
		},
	}
	encoded, err := json.Marshal(viewFrom(view))
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Agents []map[string]json.RawMessage
	}
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	want := [][3]string{
		{`"gpt-6.3-astra"`, `"high"`, ""},
		{`"gpt-6.3-astra"`, `"xhigh"`, "true"},
		{`"gpt-6.2-sol"`, "", ""},
		{"", "", ""},
	}
	if len(payload.Agents) != len(want) || strings.Contains(string(encoded), "never-projected") {
		t.Fatalf("unexpected agent settings payload: %s", encoded)
	}
	for i, row := range payload.Agents {
		got := [3]string{string(row["model"]), string(row["effort"]), string(row["effortPreset"])}
		if got != want[i] {
			t.Errorf("settings for %s = %v, want %v", row["id"], got, want[i])
		}
	}
}

func TestViewPublishesOnlyKnownCurrentWorkerBadges(t *testing.T) {
	cases := []struct {
		id, kind, tool, phase, icon, badgePhase string
		status                                  replay.Status
	}{
		{"working", "start", "", "", "working", "working", replay.Started},
		{"search", "tool", "search", "before", "search", "working", replay.Started},
		{"file", "tool", "file", "after", "file", "result", replay.Started},
		{"shell", "tool", "shell", "failure", "shell", "failure", replay.Started},
		{"web", "tool", "web", "before", "web", "working", replay.Started},
		{"dispatch", "dispatch", "", "", "transfer", "sent", replay.Started},
		{"handoff", "handoff", "", "", "transfer", "sent", replay.Started},
		{"incoming", "", "", "", "", "", replay.Started},
		{"unknown-tool", "tool", "mcp", "before", "", "", replay.Started},
		{"unknown-phase", "tool", "file", "", "", "", replay.Started},
		{"stale", "turn_end", "", "", "", "", replay.Started},
		{"stopped", "tool", "search", "after", "", "", replay.Stopped},
		{"complete", "tool", "search", "after", "", "", replay.Completed},
		{"undisclosed", "tool", "search", "before", "", "", replay.Started},
	}
	view := recording.View{Through: 40, Session: recording.Summary{Through: 50, Ended: true}}
	view.Activity = append(view.Activity, recording.Activity{
		Sequence: 1, Kind: "dispatch", Target: "incoming",
	}, recording.Activity{
		Sequence: 2, Kind: "tool", Tool: "file", ToolPhase: "before", Actor: "stale",
	})
	for i, tc := range cases {
		role := "coder"
		if tc.id == "undisclosed" {
			role = "unsupported-role"
		}
		view.Snapshot.Agents = append(view.Snapshot.Agents, replay.Agent{
			ID: tc.id, Role: role, Status: tc.status, StartObserved: true,
		})
		if tc.kind != "" {
			view.Activity = append(view.Activity, recording.Activity{
				Sequence: uint64(i + 3), Kind: tc.kind, Actor: tc.id, Tool: tc.tool, ToolPhase: tc.phase,
			})
		}
	}
	view.Activity = append(view.Activity, recording.Activity{Sequence: 30, Kind: "model_usage", Actor: "file"})
	assertBadges := func(active bool) {
		t.Helper()
		encoded, err := json.Marshal(viewFrom(view))
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Agents []struct {
				ID, ActionIcon, ActionPhase string
			}
		}
		if err := json.Unmarshal(encoded, &payload); err != nil || len(payload.Agents) != len(cases) {
			t.Fatalf("invalid agent badge projection: %v", err)
		}
		for i, tc := range cases {
			wantIcon, wantPhase := "", ""
			if active {
				wantIcon, wantPhase = tc.icon, tc.badgePhase
			}
			row := payload.Agents[i]
			if row.ID != tc.id || row.ActionIcon != wantIcon || row.ActionPhase != wantPhase {
				t.Errorf("worker %q replay %d badge: got %s/%s, want %s/%s", row.ID, view.Through,
					row.ActionIcon, row.ActionPhase, wantIcon, wantPhase)
			}
		}
	}
	assertBadges(true)
	view.Through = 50
	assertBadges(false)
	view.Session.Ended = false
	view.Activity = append(view.Activity, recording.Activity{Sequence: 50, Kind: "session_end"})
	assertBadges(false)
}

func TestViewPublishesOnlyTheRecordedTokenTotal(t *testing.T) {
	view := recording.View{Through: 2, Activity: []recording.Activity{
		{Sequence: 1, Kind: string(recording.Enroll)},
		{Sequence: 2, Kind: string(recording.ModelUsage), Actor: "SYNTHETIC_USAGE_CANARY"},
	}}
	for _, count := range []string{"", "0", "18446744073709551614"} {
		view.RecordedTokens = count
		result := viewFrom(view)
		encoded, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		wire := string(encoded)
		if len(result.Activity) != 1 || result.Through != "2" || strings.Contains(wire, "SYNTHETIC_USAGE_CANARY") ||
			(count == "" && strings.Contains(wire, "recordedTokens")) ||
			(count != "" && !strings.Contains(wire, `"recordedTokens":"`+count+`"`)) {
			t.Fatalf("unexpected wire recording for count %q: %s", count, wire)
		}
	}
}
