package recording

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

func TestRepeatedLifecycleKeepsFirstSourceKey(t *testing.T) {
	s, _ := setup(t, false)
	id := enroll(t, s, privateSession)
	worker := Input{Client: Codex, Session: privateSession, Actor: privateActor, Turn: privateTurn, Role: "coder"}
	for _, kind := range []Kind{Start, Start, Stop, Stop, Start, Start, Stop, Start} {
		observe(t, s, worker, kind)
	}
	var kinds []string
	for _, item := range read(t, s, id, nil).Activity[1:] {
		kinds = append(kinds, item.Kind)
	}
	if got := fmt.Sprint(kinds); got != "[start stop start stop start]" {
		t.Errorf("recorded lifecycle = %s, want each change once", got)
	}
	var first [2]string
	var want [2]string
	err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		// Earlier versions used exactly these keys. Keeping them lets a
		// session that is upgraded midway still recognize a repeated hook.
		want = [2]string{identity(key, "event/start", privateActor, privateTurn), identity(key, "event/stop", privateActor, privateTurn)}
		return errors.Join(
			db.QueryRowContext(ctx, "SELECT source FROM activity WHERE kind='start' ORDER BY sequence LIMIT 1").Scan(&first[0]),
			db.QueryRowContext(ctx, "SELECT source FROM activity WHERE kind='stop' ORDER BY sequence LIMIT 1").Scan(&first[1]),
		)
	})
	if err != nil || first != want {
		t.Errorf("first source keys = %v, %v, want %v", first, err, want)
	}
}

// Rows and tables from a later version must not stop this reader.
func TestUnknownActivityKindsAreIgnored(t *testing.T) {
	s, _ := setup(t, false)
	id := enroll(t, s, privateSession)
	observe(t, s, Input{Client: Codex, Session: privateSession, Actor: privateActor, Turn: privateTurn, Role: "coder"}, Start)
	before := read(t, s, id, nil)
	err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		return transact(ctx, db, func(tx *sql.Tx) error {
			if err := execute(ctx, tx, "CREATE TABLE later_table (id TEXT)"); err != nil {
				return err
			}
			_, err := appendActivity(ctx, tx, id, "later", Activity{
				Sequence: 3, At: syntheticTime, Kind: "later_kind", Actor: before.Activity[1].Actor, Target: "unknown",
			}, nil)
			return err
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	after := read(t, s, id, nil)
	if after.Through != 3 || len(after.Snapshot.Issues) != 0 || len(after.Snapshot.Agents) != 1 ||
		after.Snapshot.Agents[0] != before.Snapshot.Agents[0] {
		t.Errorf("view with an unknown kind = %+v, want %+v", after, before.Snapshot)
	}
}

func TestClaudeToolBindingIsBoundedAndExpires(t *testing.T) {
	s, _ := setup(t, false)
	ctx := context.Background()
	start := func(session string) {
		observe(t, s, Input{Client: Claude, Session: session}, Startup)
	}
	bind := func(session, call string) {
		observe(t, s, Input{Client: Claude, Session: session, Call: call}, ToolBinding)
	}
	start("current")
	bind("current", "call")
	if _, err := s.IssueClaudeEnrollment(ctx, "server", "call"); err != nil {
		t.Errorf("bound call was refused: %v", err)
	}
	if _, err := s.IssueClaudeEnrollment(ctx, "server", "other-call"); !errors.Is(err, ErrNotEligible) {
		t.Errorf("unbound call = %v, want %v", err, ErrNotEligible)
	}
	if _, err := s.IssueClaudeEnrollment(ctx, "current", "other-call"); err != nil {
		t.Errorf("unbound call from the server's own session was refused: %v", err)
	}
	s.now = func() time.Time { return syntheticTime.Add(5 * time.Minute) }
	if _, err := s.IssueClaudeEnrollment(ctx, "server", "call"); !errors.Is(err, ErrNotEligible) {
		t.Errorf("expired binding = %v, want %v", err, ErrNotEligible)
	}
	for i := range 257 {
		bind("current", fmt.Sprint("many-", i))
	}
	rows := func() (count int) {
		t.Helper()
		err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
			return db.QueryRowContext(ctx, "SELECT count(*) FROM office_calls").Scan(&count)
		})
		if err != nil {
			t.Fatal(err)
		}
		return count
	}
	if got := rows(); got != 256 {
		t.Errorf("stored bindings = %d, want 256", got)
	}
	s.now = func() time.Time { return syntheticTime }
	bind("current", "rolled-back")
	if got := rows(); got != 0 {
		t.Errorf("bindings after the clock moved back = %d, want 0", got)
	}
}

func TestFallbackWorkersShowNoPresetEffort(t *testing.T) {
	for _, tc := range []struct {
		name     string
		dispatch Input
		start    Input
		preset   bool
	}{
		{"message header", Input{Target: "child", TargetRole: "reviewer", Tool: "spawn_agent", ToolPhase: "after"}, Input{Actor: "child"}, false},
		{"task name", Input{AgentPath: "/root/a", Fallback: true}, Input{Actor: "child", AgentPath: "/root/a", Role: "reviewer", Fallback: true}, false},
		{"native role", Input{AgentPath: "/root/a"}, Input{Actor: "child", AgentPath: "/root/a", Role: "reviewer"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := setup(t, false)
			id := enroll(t, s, privateSession)
			tc.dispatch.Client, tc.dispatch.Session, tc.dispatch.Call, tc.dispatch.Turn = Codex, privateSession, "spawn", "root-turn"
			tc.start.Client, tc.start.Session, tc.start.Turn, tc.start.Model = Codex, privateSession, "turn", "gpt-6.3-astra"
			observe(t, s, tc.dispatch, Dispatch)
			observe(t, s, tc.start, Start)
			view := read(t, s, id, nil)
			if len(view.Snapshot.Agents) != 1 || view.Snapshot.Agents[0].Role != "reviewer" {
				t.Fatalf("workers = %+v", view.Snapshot.Agents)
			}
			if got := view.AgentSettings(view.Snapshot.Agents[0]); got.Model != "gpt-6.3-astra" || got.EffortPreset != tc.preset {
				t.Errorf("settings = %+v, want preset %t", got, tc.preset)
			}
		})
	}
}

func TestAgentPathsAreStoredOnlyAsHashes(t *testing.T) {
	s, config := setup(t, false)
	id := enroll(t, s, privateSession)
	input := Input{Client: Codex, Session: privateSession, Turn: privateTurn, Call: "spawn", AgentPath: "/root/LABEL_CANARY"}
	observe(t, s, input, Dispatch)
	observe(t, s, Input{Client: Codex, Session: privateSession, Turn: "t", Actor: privateActor, AgentPath: "/root/LABEL_CANARY"}, Start)
	assertFilesExclude(t, config.Root, "LABEL_CANARY", "/root/")
	view := read(t, s, id, nil)
	if view.Activity[1].Target == "" || view.Activity[1].Target != view.Activity[2].Actor {
		t.Errorf("dispatch is not linked: %+v", view.Activity)
	}
	// Before the start the recipient is still unknown.
	cursor := uint64(2)
	if early := read(t, s, id, &cursor); early.Activity[1].Target != "" || len(early.Snapshot.Agents) != 0 {
		t.Errorf("dispatch shows its future recipient: %+v", early)
	}
	if got := agentStatus(view, view.Activity[2].Actor); got != replay.Started {
		t.Errorf("worker status = %d", got)
	}
}
