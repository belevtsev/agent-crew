package recording

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestParsePlanUsesExactBoundedTitleSchema(t *testing.T) {
	good := `{"steps":[{"status":"pending","title":"Compare Office settings – 猫 \uD83D\uDC19"}],"revision":9007199254740991}`
	got, err := ParsePlan([]byte(good))
	if err != nil || got.Revision != 9007199254740991 || len(got.Steps) != 1 ||
		got.Steps[0] != (PlanStep{"Compare Office settings – 猫 🐙", "pending"}) {
		t.Errorf("valid plan did not round trip: %+v %v", got, err)
	}
	for _, bad := range []string{
		`{"revision":1,"revision":2,"steps":[{"title":"one","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"one","title":"two","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"one","status":"pending","details":"PRIVATE_DETAIL_CANARY"}]}`,
		`{"revision":1,"steps":[{"title":"one","status":"pending"}],"notes":"PRIVATE_DETAIL_CANARY"}`,
		`{"revision":1,"steps":[{"title":"one","status":"pending"}]}{}`,
		`{"revision":0,"steps":[{"title":"one","status":"pending"}]}`,
		`{"revision":-1,"steps":[{"title":"one","status":"pending"}]}`,
		`{"revision":1.5,"steps":[{"title":"one","status":"pending"}]}`,
		`{"revision":9007199254740992,"steps":[{"title":"one","status":"pending"}]}`,
		`{"revision":1,"steps":[]}`,
		`{"revision":1,"steps":null}`,
		`{"revision":1,"steps":[{"title":" ","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"line one\nline two","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"a\tB","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"right\u202Eleft","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"hidden\u200B","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"unpaired \ud800","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"one","status":"unknown"}]}`,
		`{"revision":1,"steps":[{"title":"` + strings.Repeat("界", 81) + `","status":"pending"}]}`,
		`{"revision":1,"steps":[` + strings.Repeat(`{"title":"one","status":"pending"},`, 12) + `{"title":"one","status":"pending"}]}`,
		string(bytes.Replace([]byte(good), []byte("猫"), []byte{0xff}, 1)),
	} {
		if _, err := ParsePlan([]byte(bad)); !errors.Is(err, ErrInvalidPlan) || strings.Contains(err.Error(), "PRIVATE_DETAIL_CANARY") {
			t.Errorf("invalid shape or title was accepted or disclosed: %v", err)
		}
	}
}

func TestOfficePlanReceiptRequiresActiveEnrollmentAndExactRootBinding(t *testing.T) {
	s, cfg := setup(t, false)
	ctx := context.Background()
	plan := Plan{Revision: 1, Steps: []PlanStep{{"PRIVATE_PLAN_TITLE_CANARY", "in_progress"}, {"Verify status", "pending"}}}
	if _, err := s.IssuePlanReceipt(ctx, Codex, privateSession, "turn", "PLAN_CALL_ID_CANARY_1834", plan); !errors.Is(err, ErrNotEligible) {
		t.Errorf("unenrolled root issued proof: %v", err)
	}
	id := enroll(t, s, privateSession)
	token, err := s.IssuePlanReceipt(ctx, Codex, privateSession, "turn", "PLAN_CALL_ID_CANARY_1834", plan)
	if err != nil || token == "" {
		t.Fatalf("enrolled root could not issue proof: %v", err)
	}
	if view := read(t, s, id, nil); view.Through != 1 || view.Plan != nil {
		t.Fatalf("issuance alone captured plan activity: %+v", view)
	}
	assertFilesExclude(t, cfg.Root, token, "PRIVATE_PLAN_TITLE_CANARY", "Verify status", "PLAN_CALL_ID_CANARY_1834")

	input := Input{Client: Codex, Session: privateSession, Kind: PlanUpdate, Turn: "turn", Call: "PLAN_CALL_ID_CANARY_1834", Receipt: token, Plan: &plan}
	for _, mutate := range []func(*Input){
		func(in *Input) { in.Actor = "child" },
		func(in *Input) { in.Parent = "parent" },
		func(in *Input) { in.Client = Claude },
		func(in *Input) { in.Session = "other" },
		func(in *Input) { in.Turn = "other" },
		func(in *Input) { in.Call = "other" },
		func(in *Input) { in.Receipt = "not-a-proof" },
		func(in *Input) { in.Kind = Tool },
		func(in *Input) {
			in.Plan = &Plan{Revision: 1, Steps: []PlanStep{{"different exact title", "in_progress"}}}
		},
		func(in *Input) {
			in.Plan = &Plan{Revision: 1, Steps: []PlanStep{{"PRIVATE_PLAN_TITLE_CANARY", "blocked"}, {"Verify status", "pending"}}}
		},
	} {
		forged := input
		mutate(&forged)
		if err := s.Observe(ctx, forged); !errors.Is(err, ErrNotEligible) {
			t.Errorf("uncorrelated or child plan accepted: %v", err)
		}
	}
	if view := read(t, s, id, nil); view.Through != 1 || view.Plan != nil || !view.Session.LastActivity.Equal(syntheticTime) {
		t.Fatalf("rejected plan changed timeline/retention: %+v", view)
	}
	if err := s.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
	if view := read(t, s, id, nil); view.Through != 2 || view.Plan == nil || view.Plan.Revision != 1 ||
		len(view.Plan.Steps) != 2 || view.Plan.Steps[0] != plan.Steps[0] || view.Activity[1].Text != "" {
		t.Errorf("valid confirmation did not capture only title metadata: %+v", view)
	}
	if err := s.Observe(ctx, input); !errors.Is(err, ErrNotEligible) {
		t.Errorf("replayed receipt was accepted: %v", err)
	}
	newer := Plan{Revision: 2, Steps: plan.Steps}
	if _, err := s.IssuePlanReceipt(ctx, Codex, privateSession, "turn", input.Call, newer); !errors.Is(err, ErrNotEligible) {
		t.Errorf("finished call could get another proof: %v", err)
	}
	assertFilesExclude(t, cfg.Root, token)
}

func TestOfficePlanReplaysAndRollsBackWithItsActivity(t *testing.T) {
	s, cfg := setup(t, false)
	id := enroll(t, s, privateSession)
	ctx := context.Background()
	issue := func(revision uint64, call string) Input {
		t.Helper()
		plan := Plan{Revision: revision, Steps: []PlanStep{{"Check receipt", "pending"}}}
		token, err := s.IssuePlanReceipt(ctx, Codex, privateSession, "turn", call, plan)
		if err != nil {
			t.Fatal(err)
		}
		return Input{Client: Codex, Session: privateSession, Kind: PlanUpdate, Turn: "turn", Call: call, Receipt: token, Plan: &plan}
	}
	first := issue(1, "first")
	stale := issue(2, "second")
	third := issue(3, "third")
	if err := s.Observe(ctx, first); err != nil {
		t.Fatal(err)
	}
	configure := func(statement string) {
		t.Helper()
		err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
			_, err := db.ExecContext(ctx, statement)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	configure(`CREATE TRIGGER synthetic_plan_failure BEFORE INSERT ON office_plans BEGIN SELECT RAISE(ABORT, 'PRIVATE_PLAN_SQL_CANARY'); END`)
	if err := s.Observe(ctx, third); err == nil || strings.Contains(err.Error(), "PRIVATE_PLAN_SQL_CANARY") {
		t.Fatalf("failed write was accepted or disclosed: %v", err)
	}
	if view := read(t, s, id, nil); view.Through != 2 || view.Plan == nil || view.Plan.Revision != 1 {
		t.Fatalf("failed snapshot did not roll back: %+v", view)
	}
	configure("DROP TRIGGER synthetic_plan_failure")
	if err := s.Observe(ctx, third); err != nil {
		t.Fatal(err)
	}
	if err := s.Observe(ctx, stale); !errors.Is(err, ErrNotEligible) {
		t.Errorf("an older issued revision replaced a newer confirmed one: %v", err)
	}
	for n, want := range map[uint64]uint64{0: 0, 1: 0, 2: 1, 3: 3} {
		view := read(t, s, id, &n)
		if want == 0 && view.Plan != nil || want != 0 && (view.Plan == nil || view.Plan.Revision != want) {
			t.Errorf("cursor %d plan %+v, want revision %d", n, view.Plan, want)
		}
	}
	view := read(t, s, id, nil)
	encoded, err := json.Marshal(view)
	if err != nil || bytes.Count(encoded, []byte("Check receipt")) != 1 || bytes.Contains(encoded, []byte(third.Receipt)) {
		t.Errorf("plan titles or proof leaked outside the one plan field: %v", err)
	}

	s.now = func() time.Time { return syntheticTime.Add(31 * 24 * time.Hour) }
	if len(list(t, s)) != 0 {
		t.Error("ordinary retention did not expire plans with the recording")
	}
	if err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		var count int
		err := db.QueryRowContext(ctx, "SELECT count(*) FROM office_plans").Scan(&count)
		if count != 0 {
			t.Error("plan survived expired recording")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := state.Disable(ctx, cfg.Root); err != nil {
		t.Fatal(err)
	}
}

func TestOfficePlanReceiptsExpireAndClockRollbackInvalidates(t *testing.T) {
	for _, c := range []struct {
		name string
		time time.Time
	}{
		{"deadline", syntheticTime.Add(receiptTTL)},
		{"wall rollback", syntheticTime.Add(-time.Second)},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setup(t, false)
			id := enroll(t, s, privateSession)
			ctx := context.Background()
			plan := Plan{Revision: 1, Steps: []PlanStep{{"Inspect only", "pending"}}}
			token, err := s.IssuePlanReceipt(ctx, Codex, privateSession, "turn", "call", plan)
			if err != nil {
				t.Fatal(err)
			}
			s.now = func() time.Time { return c.time }
			in := Input{Client: Codex, Kind: PlanUpdate, Session: privateSession, Turn: "turn", Call: "call", Plan: &plan, Receipt: token}
			if err := s.Observe(ctx, in); !errors.Is(err, ErrNotEligible) {
				t.Errorf("unfresh proof accepted: %v", err)
			}
			if view := read(t, s, id, nil); view.Plan != nil || view.Through != 1 {
				t.Errorf("unfresh proof changed recording: %+v", view)
			}
		})
	}
}

func TestOfficePlanFollowsEnrolledRootWhenWorkingDirectoryChanges(t *testing.T) {
	s, _ := setup(t, false)
	id := enroll(t, s, privateSession)
	ctx := context.Background()
	plan := Plan{Revision: 1, Steps: []PlanStep{{"Review the next directory", "pending"}}}
	token, err := s.IssuePlanReceipt(ctx, Codex, privateSession, "same-turn", "same-call", plan)
	if err != nil {
		t.Fatal(err)
	}
	input := Input{Client: Codex, Session: privateSession, Kind: PlanUpdate, Turn: "same-turn", Call: "same-call", Receipt: token, Plan: &plan, Project: "/synthetic/different"}
	if err := s.Observe(ctx, input); err != nil {
		t.Fatalf("same root/turn/call proof was rejected after the working directory changed: %v", err)
	}
	view := read(t, s, id, nil)
	if view.Plan == nil || view.Plan.Revision != 1 || view.Through != 2 {
		t.Errorf("same enrolled root did not record the plan: %+v", view)
	}
}

func requireLastRevision(t *testing.T, err, reason error, last uint64) {
	t.Helper()
	var refusal RevisionError
	if !errors.Is(err, reason) || !errors.As(err, &refusal) || refusal.Last != last {
		t.Errorf("refusal = %v (last revision %d), want %v with revision %d", err, refusal.Last, reason, last)
	}
}

func publishPlan(t *testing.T, s *Store, call string, revision uint64) error {
	t.Helper()
	plan := Plan{Revision: revision, Steps: []PlanStep{{Title: "Step", Status: "pending"}}}
	receipt, err := s.IssuePlanReceipt(context.Background(), Codex, privateSession, "turn", call, plan)
	if err != nil {
		return err
	}
	return s.Observe(context.Background(), Input{
		Client: Codex, Kind: PlanUpdate, Session: privateSession, Turn: "turn", Call: call, Receipt: receipt, Plan: &plan,
	})
}

func TestRepeatedBeginReportsLastRevision(t *testing.T) {
	s, _ := setup(t, false)
	enroll(t, s, privateSession)
	begin := func() error {
		_, err := s.IssueEnrollment(context.Background(), privateSession, "turn", "begin-again")
		return err
	}
	requireLastRevision(t, begin(), ErrAlreadyRecorded, 0)
	if err := publishPlan(t, s, "plan", 6); err != nil {
		t.Fatal(err)
	}
	requireLastRevision(t, begin(), ErrAlreadyRecorded, 6)
	observe(t, s, Input{Client: Codex, Session: privateSession}, SessionEnd)
	if err := begin(); !errors.Is(err, ErrNotEligible) {
		t.Errorf("begin in an ended recording = %v, want %v", err, ErrNotEligible)
	}
}

func TestRefusedPlanReportsLastRevision(t *testing.T) {
	s, _ := setup(t, false)
	if err := publishPlan(t, s, "early", 1); !errors.Is(err, ErrNotEligible) || errors.Is(err, ErrPlanRevision) {
		t.Errorf("plan without a recording = %v, want %v", err, ErrNotEligible)
	}
	enroll(t, s, privateSession)
	if err := publishPlan(t, s, "first", 3); err != nil {
		t.Fatal(err)
	}
	for _, revision := range []uint64{1, 3} {
		requireLastRevision(t, publishPlan(t, s, "lower", revision), ErrPlanRevision, 3)
	}
	if err := publishPlan(t, s, "next", 4); err != nil {
		t.Errorf("higher revision was refused: %v", err)
	}
}
