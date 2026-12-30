package office

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestOfficePlanTitlesRequireAChangedGenerationAfterUpgrade(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	cfg, err := state.Load(f.ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(root, journalName)
	if err := os.WriteFile(legacy, []byte("active\n"+cfg.Generation), 0o600); err != nil {
		t.Fatal(err)
	}
	recordOfficeFixture(t, svc, f.ctx, "legacy")
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || status.PlanTitlesAuthorized {
		t.Fatalf("legacy generation got title permission from a repeated enable: %+v %v", status, err)
	}
	plan := recording.Plan{Revision: 1, Steps: []recording.PlanStep{{Title: "Inspect Office state", Status: "pending"}}}
	if _, err := svc.IssueClaudePlanReceipt(f.ctx, "legacy", "plan-call", plan); !errors.Is(err, recording.ErrNotEligible) {
		t.Errorf("legacy generation could issue a plan proof: %v", err)
	}
	// A receipt alone cannot make a previously installed generation eligible.
	store, err := svc.open(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.IssuePlanReceipt(f.ctx, recording.Claude, "legacy", "", "plan-call", plan)
	_ = store.Close()
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudePlanHook("legacy", token, plan))
	legacySummary := requireCount(t, svc, f.ctx, 1)[0]
	if view, err := svc.Read(f.ctx, legacySummary.ID, nil); err != nil || view.Plan != nil || view.Through != 1 {
		t.Errorf("confirmation recorded titles without upgraded consent: %+v %v", view, err)
	}
	if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Enabled || status.PlanTitlesAuthorized {
		t.Fatalf("off did not revoke title capture: %+v %v", status, err)
	}
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || !status.PlanTitlesAuthorized {
		t.Fatalf("fresh enable did not carry upgraded title permission: %+v %v", status, err)
	}
	recordOfficeFixture(t, svc, f.ctx, "fresh")
	callHook(t, svc, f.ctx, claudePlanHook("fresh", token, plan))
	fresh := requireCount(t, svc, f.ctx, 1)[0]
	if fresh.Through != 1 {
		t.Errorf("old generation proof changed new recording: %+v", fresh)
	}
	token, err = svc.IssueClaudePlanReceipt(f.ctx, "fresh", "plan-call", plan)
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudePlanHook("fresh", token, plan))
	if view, err := svc.Read(f.ctx, fresh.ID, nil); err != nil || view.Plan == nil || view.Plan.Revision != 1 || view.Through != 2 {
		t.Errorf("fresh title permission did not activate valid capture: %+v %v", view, err)
	}
	if _, err := svc.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("turning off did not remove the approved title store: %v", err)
	}
}

func claudePlanHook(session, proof string, plan recording.Plan) map[string]any {
	return map[string]any{
		"hook_event_name": "PostToolUse", "session_id": session, "cwd": "/synthetic/project", "tool_name": host.PluginClaudePlanTool,
		"tool_use_id": "plan-call", "tool_input": plan,
		"mcp_server":    map[string]string{"name": "plugin:agent-crew:agent_crew", "source": "plugin"},
		"tool_response": []map[string]string{{"type": "text", "text": host.PlanReceipt + ":" + proof}},
	}
}
