package office

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

func TestOfficeSavesAConfirmedPlan(t *testing.T) {
	f := newFixture(t)
	svc, _ := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	plan := recording.Plan{Revision: 1, Steps: []recording.PlanStep{{Title: "Inspect Office state", Status: "pending"}}}
	token, err := svc.IssueClaudePlanReceipt(f.ctx, "record", "plan-call", plan)
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudePlanHook("record", token, plan))
	summary := requireCount(t, svc, f.ctx, 1)[0]
	if view, err := svc.Read(f.ctx, summary.ID, nil); err != nil || view.Plan == nil || view.Plan.Revision != 1 || view.Through != 2 {
		t.Errorf("the confirmed plan was not saved: %+v %v", view, err)
	}
}

func TestPlanReceiptEndsWithItsRecording(t *testing.T) {
	f := newFixture(t)
	svc, _ := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	plan := recording.Plan{Revision: 1, Steps: []recording.PlanStep{{Title: "Inspect Office state", Status: "pending"}}}
	issue := func() string {
		t.Helper()
		token, err := svc.IssueClaudePlanReceipt(f.ctx, "record", "plan-call", plan)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	unused := issue()
	for _, on := range []bool{false, true} {
		if _, err := svc.SetEnabled(f.ctx, on); err != nil {
			t.Fatal(err)
		}
	}
	recordOfficeFixture(t, svc, f.ctx, "record")
	id := requireCount(t, svc, f.ctx, 1)[0].ID
	before, err := svc.Read(f.ctx, id, nil)
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudePlanHook("record", unused, plan))
	if view, err := svc.Read(f.ctx, id, nil); err != nil || view.Plan != nil || view.Through != before.Through {
		t.Errorf("a receipt from the deleted recording was accepted: %+v %v", view, err)
	}
	callHook(t, svc, f.ctx, claudePlanHook("record", issue(), plan))
	if view, err := svc.Read(f.ctx, id, nil); err != nil || view.Plan == nil || view.Through != before.Through+1 {
		t.Errorf("a new receipt was refused: %+v %v", view, err)
	}
}

// The suffix is the evidence of consent to save plan titles.
func TestEveryJournalNamesThePlanTitleConsent(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	generation := f.job.job.Generation
	for intent, stopping := range map[string]bool{"active": false, "stopping": true} {
		if err := svc.saveJournal(lifecycleJournal{Generation: generation, Stopping: stopping}); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(root, journalName)); err != nil || string(got) != intent+"\n"+generation+"\nplan-titles-v1" {
			t.Errorf("%s journal = %q, %v", intent, got, err)
		}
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
