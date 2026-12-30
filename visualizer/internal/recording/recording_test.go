package recording

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

const (
	privateProject = "/home/test/PROJECT_CANARY_70398"
	privateActor   = "ACTOR_CANARY_16991"
	privateCall    = "CALL_CANARY_66598"
	privateTurn    = "TURN_CANARY_17589"
)

var (
	syntheticTime  = time.Date(2025, 12, 29, 10, 0, 0, 0, time.UTC)
	privateSession = fixtureCodexSession(syntheticTime, 1)
)

func TestAdmissionRequiresNewSessionAndExplicitEnrollment(t *testing.T) {
	s, config := setup(t, false)
	input := Input{Client: Codex, Session: privateSession, Project: privateProject}
	observe(t, s, input, Start)
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("enroll without startup = %v", err)
	}
	observe(t, s, input, Startup)
	if got := list(t, s); len(got) != 0 {
		t.Fatalf("startup made a recording visible: %v", got)
	}
	assertFilesExclude(t, config.Root, privateSession, privateProject)

	resumed := input
	resumed.Session = fixtureCodexSession(syntheticTime, 2)
	observe(t, s, resumed, Startup)
	observe(t, s, resumed, Resume)
	observe(t, s, resumed, Startup)
	if err := observeErr(s, resumed, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("enroll after a resume = %v", err)
	}
	closed := input
	closed.Session = fixtureCodexSession(syntheticTime, 3)
	observe(t, s, closed, Startup)
	observe(t, s, closed, SessionEnd)
	if err := observeErr(s, closed, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("enroll after session end = %v", err)
	}

	approveCodexEnrollment(t, s, input)
	other := input
	other.Client = Claude
	if err := observeErr(s, other, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("enroll in a different client without startup = %v", err)
	}
	observe(t, s, other, Startup)
	other.Project = "/home/test/other"
	other.Call = "claude-begin"
	var err error
	other.Receipt, err = s.IssueClaudeEnrollment(context.Background(), other.Session, other.Call)
	if err != nil {
		t.Fatal(err)
	}
	observe(t, s, other, Enroll)
	if err := observeErr(s, other, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("repeated Claude enrollment receipt = %v", err)
	}
	got := list(t, s)
	if len(got) != 2 || got[0].ID == got[1].ID || got[0].Project == got[1].Project {
		t.Fatalf("enrolled session/project isolation = %+v", got)
	}
	for _, summary := range got {
		if summary.Through != 1 || !summary.StartedAt.Equal(syntheticTime) {
			t.Errorf("current enrollment summary = %+v", summary)
		}
	}
}

func TestMetadataAllowlistAndReplayAtCursor(t *testing.T) {
	s, config := setup(t, false)
	id := enroll(t, s, privateSession)
	root := Input{Client: Codex, Session: privateSession, Project: privateProject, Actor: privateActor, Role: "coder"}
	observe(t, s, root, Start)
	child := Input{Client: Codex, Session: privateSession, Project: privateProject, Actor: "child-canary", Parent: privateActor, Role: "ROLE_CANARY_70598"}
	observe(t, s, child, Start)
	tool := child
	tool.Call, tool.Turn, tool.Tool, tool.ToolPhase = privateCall, privateTurn, "TOOL_CANARY_76544", "before"
	tool.Details = []Detail{{CommandDetail, "COMMAND_CANARY_63265"}}
	tool.Text = "RAW_TOOL_CANARY_59921"
	observe(t, s, tool, Tool)
	tool.ToolPhase = "after"
	tool.Details = []Detail{{OutputDetail, "OUTPUT_CANARY_99683"}}
	observe(t, s, tool, Tool)
	observe(t, s, tool, Tool)
	observe(t, s, child, Complete)
	observe(t, s, Input{Client: Codex, Session: privateSession, Project: "/wrong/project", Actor: "unexpected"}, Start)
	observe(t, s, Input{Client: Codex, Session: privateSession, Project: privateProject}, SessionEnd)
	observe(t, s, Input{Client: Codex, Session: privateSession, Actor: "after-end"}, Start)
	latest := read(t, s, id, nil)
	if latest.Through != 7 || !latest.Session.Ended || len(latest.Activity) != 7 || len(latest.Snapshot.Agents) != 2 || len(latest.Snapshot.Issues) != 0 {
		t.Fatalf("latest activity and reduced snapshot = %+v", latest)
	}
	for i, activity := range latest.Activity {
		if activity.Sequence != uint64(i+1) || activity.Text != "" {
			t.Fatalf("metadata-only activity = %+v", activity)
		}
	}
	start, childStart, firstTool, lastTool := latest.Activity[1], latest.Activity[2], latest.Activity[3], latest.Activity[4]
	if start.Role != "coder" || start.Actor == privateActor || childStart.Role != "" || childStart.Parent != start.Actor || firstTool.Tool != "" || firstTool.ToolPhase != "before" || lastTool.ToolPhase != "after" {
		t.Fatalf("normalized activity = %+v", latest.Activity)
	}
	positions := []uint64{0, 5, 6, 8}
	empty := read(t, s, id, &positions[0])
	if len(empty.Activity) != 0 || len(empty.Snapshot.Agents) != 0 || empty.Session.Ended || empty.Session.Through != 0 {
		t.Fatalf("sequence zero = %+v", empty)
	}
	middle := read(t, s, id, &positions[1])
	if len(middle.Activity) != 5 || middle.Session.Ended || middle.Session.Through != 5 || agentStatus(middle, childStart.Actor) != replay.Started {
		t.Fatalf("snapshot before completion = %+v", middle)
	}
	if completed := read(t, s, id, &positions[2]); agentStatus(completed, childStart.Actor) != replay.Completed {
		t.Fatalf("snapshot at completion = %+v", completed)
	}
	if _, err := s.Read(context.Background(), id, &positions[3]); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("read beyond latest = %v", err)
	}
	assertFilesExclude(t, config.Root, privateSession, privateProject, privateActor, privateCall, privateTurn,
		"ROLE_CANARY_70598", "TOOL_CANARY_76544", "COMMAND_CANARY_63265", "RAW_TOOL_CANARY_59921", "OUTPUT_CANARY_99683", "child-canary", "/wrong/project")
}

func TestDetailedTextClassifiesRedactsAndBounds(t *testing.T) {
	s, config := setup(t, true)
	id := enroll(t, s, privateSession)
	input := Input{Client: Codex, Session: privateSession, Tool: "shell", Call: "tool-one", ToolPhase: "before"}
	input.Text = "RAW_UNCLASSIFIED_CANARY_61835"
	input.Details = []Detail{{CommandDetail, "echo visible-command --password=PASSWORD_CANARY_78901 /tmp/PATH_CANARY_12345 ROOT_CANARY_1222/item '/tmp/QUOTED_CANARY_99991 FILE_CANARY_99992'"}, {OutputDetail, "WRONG_PHASE_CANARY_89242"}}
	observe(t, s, input, Tool)
	input.ToolPhase = "after"
	input.Details = []Detail{{OutputDetail, "visible-output\nAuthorization: Bearer AUTH_CANARY_19290\nemail address canary-private@example.test"}}
	observe(t, s, input, Tool)
	input.ToolPhase = "failure"
	input.Details = []Detail{{OutputDetail, "RAW_ERROR_CANARY_82099"}}
	observe(t, s, input, Tool)
	input.Turn = "turn-one"
	input.Details = []Detail{{MessageDetail, "visible-message " + strings.Repeat("é", 1500)}}
	observe(t, s, input, TurnEnd)
	input.Turn = "turn-two"
	input.Details = []Detail{{MessageDetail, "<analysis>PRIVATE_REASONING_CANARY_61932</analysis>"}}
	observe(t, s, input, TurnEnd)
	input.Turn = "turn-three"
	input.Details = []Detail{{MessageDetail, "visible-prompt"}}
	observe(t, s, input, Prompt)
	view := read(t, s, id, nil)
	if len(view.Activity) != 7 {
		t.Fatalf("detailed activity count = %d", len(view.Activity))
	}
	for at, visible := range map[int]string{1: "visible-command", 2: "visible-output", 4: "visible-message", 6: "visible-prompt"} {
		if act := view.Activity[at]; !strings.Contains(act.Text, visible) || len(act.Text) > 1024 {
			t.Errorf("visible activity %d missing or unbounded: %q", at, act.Text)
		}
	}
	if view.Activity[3].Text != "" || view.Activity[5].Text != "" {
		t.Error("failure or reasoning became detailed activity")
	}
	assertFilesExclude(t, config.Root, "RAW_UNCLASSIFIED_CANARY_61835", "WRONG_PHASE_CANARY_89242", "PASSWORD_CANARY_78901", "PATH_CANARY_12345", "ROOT_CANARY_1222", "QUOTED_CANARY_99991", "FILE_CANARY_99992",
		"AUTH_CANARY_19290", "canary-private@example.test", "RAW_ERROR_CANARY_82099", "PRIVATE_REASONING_CANARY_61932")
}

func TestExpiryIgnoresDuplicatesAndCannotResurrect(t *testing.T) {
	s, config := setup(t, true)
	id := enroll(t, s, privateSession)
	pending := Input{Client: Codex, Session: fixtureCodexSession(syntheticTime, 4), Project: privateProject}
	observe(t, s, pending, Startup)
	event := Input{Client: Codex, Session: privateSession, Call: "one", Tool: "shell", ToolPhase: "after", Details: []Detail{{OutputDetail, "EXPIRED_CANARY_84324"}}}
	s.now = func() time.Time { return syntheticTime.Add(24 * time.Hour) }
	observe(t, s, event, Tool)
	last := syntheticTime.Add(24 * time.Hour)
	s.now = func() time.Time { return last.Add(30*24*time.Hour - time.Nanosecond) }
	observe(t, s, event, Tool)
	if summary := list(t, s); len(summary) != 1 || !summary[0].LastActivity.Equal(last) || summary[0].Through != 2 {
		t.Fatalf("duplicate refreshed retention or sequence: %+v", summary)
	}
	s.now = func() time.Time { return last.Add(30 * 24 * time.Hour) }
	if got := list(t, s); len(got) != 0 {
		t.Fatalf("expired session visible before pruning: %+v", got)
	}
	if _, err := s.Read(context.Background(), id, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired read = %v", err)
	}
	if err := s.Prune(context.Background()); err != nil {
		t.Fatal(err)
	}
	assertFilesExclude(t, config.Root, "EXPIRED_CANARY_84324")
	input := Input{Client: Codex, Session: privateSession, Project: privateProject}
	observe(t, s, input, Startup)
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("expired recording re-enrollment = %v", err)
	}
	observe(t, s, pending, Startup)
	if err := observeErr(s, pending, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("expired unconfirmed startup enrollment = %v", err)
	}
	if err := state.Disable(context.Background(), config.Root); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(context.Background()); !errors.Is(err, state.ErrInactive) {
		t.Fatalf("previously opened viewer after disable = %v", err)
	}
	if _, err := state.Enable(context.Background(), config.Root, false); err != nil {
		t.Fatal(err)
	}
	if err := observeErr(s, input, Startup); !errors.Is(err, state.ErrInactive) {
		t.Fatalf("stale generation writer after re-enable = %v", err)
	}
	if err := s.Prune(context.Background()); !errors.Is(err, state.ErrInactive) {
		t.Fatalf("stale generation scheduled cleanup after re-enable = %v", err)
	}
}

func TestCrossProcessRetryAssignsGaplessSequence(t *testing.T) {
	s, config := setup(t, false)
	id := enroll(t, s, privateSession)
	const processes = 8
	for i := 0; i < processes; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			binary, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "-test.run=^TestHookProcessHelper$")
			cmd.Env = append(os.Environ(), "VISUALIZER_TEST_ROOT="+config.Root, fmt.Sprintf("VISUALIZER_TEST_INDEX=%d", i))
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("hook process: %v: %s", err, output)
			}
		})
	}
	t.Cleanup(func() {
		latest := read(t, s, id, nil)
		if latest.Through != processes+2 || len(latest.Activity) != processes+2 {
			t.Fatalf("accepted events after hook retries = %d", latest.Through)
		}
		for i, activity := range latest.Activity {
			if activity.Sequence != uint64(i+1) {
				t.Fatalf("sequence at %d = %d", i, activity.Sequence)
			}
		}
	})
}

func TestHookProcessHelper(t *testing.T) {
	root := os.Getenv("VISUALIZER_TEST_ROOT")
	if root == "" {
		t.Skip("only invoked by the cross-process hook regression")
	}
	ctx := context.Background()
	config, err := state.Load(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.now = func() time.Time { return syntheticTime }
	input := Input{Client: Codex, Session: privateSession, Tool: "shell", ToolPhase: "after", Call: os.Getenv("VISUALIZER_TEST_INDEX")}
	observe(t, s, input, Tool)
	observe(t, s, input, Tool)
	input.Call = "shared-retry-id"
	observe(t, s, input, Tool)
}

func setup(t *testing.T, detailed bool) (*Store, state.Config) {
	t.Helper()
	ctx := context.Background()
	config, err := state.Enable(ctx, filepath.Join(t.TempDir(), "state"), detailed)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	s.activatedAt = syntheticTime.Add(-time.Second)
	s.now = func() time.Time { return syntheticTime }
	return s, config
}

func enroll(t *testing.T, s *Store, session string) string {
	t.Helper()
	input := Input{Client: Codex, Session: session, Project: privateProject}
	observe(t, s, input, Startup)
	approveCodexEnrollment(t, s, input)
	summaries := list(t, s)
	if len(summaries) != 1 {
		t.Fatalf("explicit enrollment did not create a recording: %v", summaries)
	}
	return summaries[0].ID
}

func approveCodexEnrollment(t *testing.T, s *Store, input Input) {
	t.Helper()
	input.Turn, input.Call = privateTurn, privateCall
	receipt, err := s.IssueEnrollment(context.Background(), input.Session, input.Turn, input.Call)
	if err != nil {
		t.Fatalf("issue enrollment receipt: %v", err)
	}
	input.Receipt = receipt
	observe(t, s, input, Enroll)
}

func observe(t *testing.T, s *Store, input Input, kind Kind) {
	t.Helper()
	if err := observeErr(s, input, kind); err != nil {
		t.Fatalf("observe %s: %v", kind, err)
	}
}

func observeErr(s *Store, input Input, kind Kind) error {
	input.Kind = kind
	return s.Observe(context.Background(), input)
}

func list(t *testing.T, s *Store) []Summary {
	t.Helper()
	got, err := s.List(context.Background())
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	return got
}

func read(t *testing.T, s *Store, id string, through *uint64) View {
	t.Helper()
	got, err := s.Read(context.Background(), id, through)
	if err != nil {
		t.Fatalf("read session: %v", err)
	}
	return got
}

func agentStatus(view View, id string) replay.Status {
	for _, agent := range view.Snapshot.Agents {
		if agent.ID == id {
			return agent.Status
		}
	}
	return 0
}

func assertFilesExclude(t *testing.T, root string, canaries ...string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		file, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, canary := range canaries {
			if bytes.Contains(file, []byte(canary)) {
				t.Errorf("file %s contains a private synthetic canary", entry.Name())
			}
		}
	}
}

func TestCodexEnrollmentReceiptIsPrivateBoundExpiringAndSingleUse(t *testing.T) {
	s, config := setup(t, true)
	ctx := context.Background()
	input := Input{Client: Codex, Session: privateSession, Project: privateProject, Turn: privateTurn, Call: privateCall}
	if _, err := s.IssueEnrollment(ctx, input.Session, input.Turn, input.Call); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("issue receipt before startup = %v", err)
	}
	observe(t, s, input, Startup)
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("unproven Codex enrollment = %v", err)
	}
	expired, err := s.IssueEnrollment(ctx, input.Session, input.Turn, input.Call)
	if err != nil || len(expired) != 43 {
		t.Fatalf("issue receipt for eligible session: size %d, error %v", len(expired), err)
	}
	assertFilesExclude(t, config.Root, expired, privateCall, privateTurn, privateProject)
	s.now = func() time.Time { return syntheticTime.Add(5 * time.Minute) }
	input.Receipt = expired
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("expired Codex receipt accepted: %v", err)
	}
	input.Receipt, err = s.IssueEnrollment(ctx, input.Session, input.Turn, input.Call)
	if err != nil {
		t.Fatal(err)
	}
	otherTurn := input
	otherTurn.Turn = "wrong-bound-turn"
	if err := observeErr(s, otherTurn, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("receipt accepted on another turn: %v", err)
	}
	otherCall := input
	otherCall.Call = "wrong-bound-call"
	if err := observeErr(s, otherCall, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("receipt accepted on another call: %v", err)
	}
	otherSession := input
	otherSession.Session = fixtureCodexSession(syntheticTime, 5)
	observe(t, s, otherSession, Startup)
	if err := observeErr(s, otherSession, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("receipt accepted for another session: %v", err)
	}
	observe(t, s, input, Enroll)
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("consumed Codex receipt accepted twice: %v", err)
	}
	summaries := list(t, s)
	if len(summaries) != 1 || summaries[0].Through != 1 {
		t.Fatalf("receipt acceptance = %+v", summaries)
	}
	observe(t, s, Input{
		Client: Codex, Session: input.Session, Tool: "mcp", ToolPhase: "after", Call: input.Call,
		Details: []Detail{{OutputDetail, "agent-crew:enrollment-accepted:v1:" + input.Receipt + " token appeared alone " + input.Receipt}},
	}, Tool)
	assertFilesExclude(t, config.Root, expired, input.Receipt, privateCall, privateTurn, privateProject)
}

func TestEnrollmentTransactionRollsBackOnAppendFailure(t *testing.T) {
	s, config := setup(t, false)
	ctx := context.Background()
	input := Input{Client: Codex, Session: privateSession, Project: privateProject, Turn: privateTurn, Call: privateCall}
	observe(t, s, input, Startup)
	var err error
	input.Receipt, err = s.IssueEnrollment(ctx, input.Session, input.Turn, input.Call)
	if err != nil {
		t.Fatal(err)
	}
	const fault = "SYNTHETIC_SQL_DIAGNOSTIC_CANARY_6113"
	configureFault := func(statement string) {
		t.Helper()
		err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
			_, err := db.ExecContext(ctx, statement)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	configureFault(`CREATE TRIGGER synthetic_fault BEFORE INSERT ON activity
WHEN NEW.kind = 'enroll' BEGIN SELECT RAISE(ABORT, '` + fault + `'); END`)
	if err := observeErr(s, input, Enroll); err == nil || strings.Contains(err.Error(), fault) {
		t.Fatalf("forced append failure did not return a sanitized error: %v", err)
	}
	if got := list(t, s); len(got) != 0 {
		t.Fatalf("failed transaction published session state: %+v", got)
	}
	configureFault("DROP TRIGGER synthetic_fault")
	observe(t, s, input, Enroll)
	if got := list(t, s); len(got) != 1 || got[0].Through != 1 {
		t.Fatalf("same receipt could not retry cleanly: %+v", got)
	}
	assertFilesExclude(t, config.Root, input.Receipt)
}

func TestToolCallIdentityIncludesNativeTurn(t *testing.T) {
	s, _ := setup(t, false)
	id := enroll(t, s, privateSession)
	input := Input{Client: Codex, Session: privateSession, Turn: "one", Call: "same-call", Tool: "shell", ToolPhase: "after"}
	observe(t, s, input, Tool)
	observe(t, s, input, Tool)
	input.Turn = "two"
	observe(t, s, input, Tool)
	if got := read(t, s, id, nil); got.Through != 3 || len(got.Activity) != 3 {
		t.Fatalf("the same native call identity across two turns produced %d activity positions", got.Through)
	}
}

func TestDispatchLinksChildAtObservedCursorAndKeepsRepeatedStops(t *testing.T) {
	s, _ := setup(t, false)
	id := enroll(t, s, privateSession)
	parent := Input{Client: Codex, Session: privateSession, Actor: "parent", Role: "coder"}
	child := Input{Client: Codex, Session: privateSession, Actor: "child", Role: "reviewer", Turn: "first"}
	observe(t, s, parent, Start)
	dispatch := parent
	dispatch.Target, dispatch.Call = child.Actor, "dispatch-first"
	dispatch.Tool, dispatch.ToolPhase = "spawn_agent", "after"
	observe(t, s, dispatch, Dispatch)
	observe(t, s, child, Start)
	observe(t, s, child, Stop)
	child.Turn = "second"
	observe(t, s, child, Stop)
	beforeDispatch := uint64(2)
	beforeStart := uint64(3)
	before := read(t, s, id, &beforeDispatch)
	if len(before.Snapshot.Agents) != 1 {
		t.Fatalf("future dispatch leaked into earlier cursor: %+v", before.Snapshot)
	}
	linked := read(t, s, id, &beforeStart)
	link := linked.Activity[2]
	if link.Tool != "agent" || link.ToolPhase != "after" || len(linked.Snapshot.Agents) != 2 {
		t.Fatalf("dispatch proof missing at its observed cursor: %+v", linked)
	}
	for _, agent := range linked.Snapshot.Agents {
		if agent.ID == link.Target && (agent.ParentID != link.Actor || agent.Role != "" || agent.StartObserved || agent.Status == replay.Started) {
			t.Fatalf("dispatch reported unobserved lifecycle or role data: %+v", agent)
		}
	}
	latest := read(t, s, id, nil)
	if latest.Through != 6 || len(latest.Snapshot.Issues) != 0 || agentStatus(latest, link.Target) != replay.Stopped {
		t.Fatalf("repeated native stop observations incorrect: %+v", latest)
	}
}

func TestUnenrolledMarkersExpireDuringCleanupAndStayExpired(t *testing.T) {
	s, _ := setup(t, false)
	ctx := context.Background()
	start := s.now()
	input := Input{Client: Codex, Session: fixtureCodexSession(start, 31)}
	observe(t, s, input, Startup)
	if count := admissionCount(t, s); count != 1 || len(list(t, s)) != 0 {
		t.Fatalf("fresh startup created %d admission markers; want one marker and no recording", count)
	}
	s.now = func() time.Time { return start.Add(10 * time.Minute) }
	if err := s.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	if count := admissionCount(t, s); count != 0 {
		t.Fatalf("expired unenrolled startup retained %d admission markers", count)
	}
	s.now = func() time.Time { return start.Add(time.Minute) }
	observe(t, s, input, Startup)
	if _, err := s.IssueEnrollment(ctx, input.Session, privateTurn, privateCall); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("clock rollback revived an expired startup: %v", err)
	}
	if count := admissionCount(t, s); count != 0 {
		t.Fatalf("replayed startup recreated %d admission markers", count)
	}
}

func TestOldAndOpaqueCodexStartupOrResumeLeaveNoAdmission(t *testing.T) {
	s, _ := setup(t, false)
	ctx := context.Background()
	now := s.now()
	oldID := fixtureCodexSession(now.Add(-31*24*time.Hour), 32)
	for _, input := range []Input{
		{Client: Codex, Kind: Startup, Session: oldID},
		{Client: Codex, Kind: Resume, Session: oldID},
		{Client: Codex, Kind: Startup, Session: fixtureCodexSession(now.Add(-2*time.Second), 35)},
		{Client: Codex, Kind: Startup, Session: "e5bdc42c-18ca-4feb-8dd9-9222bbbe5479"},
		{Client: Codex, Kind: Startup, Session: fixtureCodexSession(now.Add(time.Minute), 33)},
	} {
		observe(t, s, input, input.Kind)
		if _, err := s.IssueEnrollment(ctx, input.Session, privateTurn, privateCall); !errors.Is(err, ErrNotEligible) {
			t.Fatalf("uncertain startup produced a receipt: %v", err)
		}
		if count := admissionCount(t, s); count != 0 {
			t.Fatalf("uncertain startup stored %d admission markers", count)
		}
	}
}

func TestExpiredEndedRecordingDropsAdmissionAndRejectsDuplicateStartup(t *testing.T) {
	s, config := setup(t, false)
	ctx := context.Background()
	start := s.now()
	input := Input{Client: Codex, Session: fixtureCodexSession(start, 34), Project: privateProject}
	id := enroll(t, s, input.Session)
	observe(t, s, input, SessionEnd)
	if got := read(t, s, id, nil); !got.Session.Ended {
		t.Fatal("end observation was not recorded")
	}
	s.now = func() time.Time { return start.Add(30 * 24 * time.Hour) }
	if err := s.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	if count := admissionCount(t, s); count != 0 {
		t.Fatalf("expired ended session retained %d former admission markers", count)
	}
	assertFilesExclude(t, config.Root, id)
	observe(t, s, input, Startup)
	if _, err := s.IssueEnrollment(ctx, input.Session, privateTurn, privateCall); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("expired session startup produced a fresh receipt: %v", err)
	}
	if _, err := s.Read(ctx, id, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired recording remained visible after retry: %v", err)
	}
}

func fixtureCodexSession(created time.Time, ordinal int) string {
	prefix := fmt.Sprintf("%012x", created.UnixMilli())
	return fmt.Sprintf("%s-%s-7000-8000-%012x", prefix[:8], prefix[8:], ordinal)
}

func admissionCount(t *testing.T, s *Store) int {
	t.Helper()
	var count int
	err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		return db.QueryRowContext(ctx, "SELECT count(*) FROM admissions").Scan(&count)
	})
	if err != nil && !errors.Is(err, errNoDatabase) {
		t.Fatal(err)
	}
	return count
}

func TestClaudeEnrollmentRequiresPrivateBoundSingleUseReceipt(t *testing.T) {
	s, config := setup(t, true)
	ctx := context.Background()
	input := Input{Client: Claude, Session: "CLAUDE_SESSION_CANARY_4595", Project: privateProject, Call: "CLAUDE_CALL_CANARY_8763"}
	observe(t, s, input, Startup)
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("static Claude marker enrolled without proof: %v", err)
	}
	old, err := s.IssueClaudeEnrollment(ctx, input.Session, input.Call)
	if err != nil || len(old) != 43 {
		t.Fatalf("issue Claude receipt: %v, size %d", err, len(old))
	}
	s.now = func() time.Time { return syntheticTime.Add(5 * time.Minute) }
	input.Receipt = old
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("expired Claude receipt was accepted: %v", err)
	}
	input.Receipt, err = s.IssueClaudeEnrollment(ctx, input.Session, input.Call)
	if err != nil {
		t.Fatal(err)
	}
	wrongCall := input
	wrongCall.Call = "wrong-call"
	if err := observeErr(s, wrongCall, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("Claude receipt accepted for a different native call: %v", err)
	}
	wrongSession := input
	wrongSession.Session = "wrong-session"
	observe(t, s, wrongSession, Startup)
	if err := observeErr(s, wrongSession, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("Claude receipt accepted for a different native session: %v", err)
	}
	results := make(chan error, 8)
	for range cap(results) {
		go func() { results <- observeErr(s, input, Enroll) }()
	}
	accepted := 0
	for range cap(results) {
		switch err := <-results; {
		case err == nil:
			accepted++
		case errors.Is(err, ErrNotEligible):
		default:
			t.Fatalf("Claude concurrent enrollment: %v", err)
		}
	}
	if summaries := list(t, s); accepted != 1 || len(summaries) != 1 || summaries[0].Through != 1 {
		t.Fatalf("Claude receipt accepted %d times at recording state %+v", accepted, summaries)
	}
	observe(t, s, Input{Client: Claude, Session: input.Session, ToolPhase: "after", Call: input.Call, Details: []Detail{{OutputDetail, input.Receipt}}}, Tool)
	assertFilesExclude(t, config.Root, old, input.Receipt, input.Session, input.Call)
}

func TestCodexFallbackRoleJoinsDispatchAndNativeLifecycle(t *testing.T) {
	s, config := setup(t, false)
	id := enroll(t, s, privateSession)
	dispatch := Input{
		Client: Codex, Session: privateSession, Actor: "caller", Role: "lookup", Target: "fallback-child",
		TargetRole: "coder_pro", Call: "fallback-call", Tool: "spawn_agent", ToolPhase: "after",
		Details: []Detail{{Kind: MessageDetail, Text: "PRIVATE_ASSIGNMENT_BODY"}},
	}
	observe(t, s, dispatch, Dispatch)
	child := Input{Client: Codex, Session: privateSession, Actor: dispatch.Target, Parent: dispatch.Actor}
	observe(t, s, child, Start)
	observe(t, s, child, Stop)
	before := uint64(1)
	if got := read(t, s, id, &before); len(got.Snapshot.Agents) != 0 {
		t.Fatalf("future fallback assignment leaked into earlier cursor: %+v", got.Snapshot)
	}
	atDispatch := uint64(2)
	linked := read(t, s, id, &atDispatch)
	if linked.Activity[1].Kind != string(Dispatch) || linked.Activity[1].Role != "" {
		t.Errorf("fallback must be projected as a dispatch without misattributing its role to the caller: %+v", linked.Activity[1])
	}
	if len(linked.Snapshot.Agents) != 1 || linked.Snapshot.Agents[0].Role != "coder_pro" || linked.Snapshot.Agents[0].StartObserved {
		t.Errorf("fallback assignment at dispatch: %+v", linked.Snapshot)
	}
	latest := read(t, s, id, nil)
	if len(latest.Snapshot.Agents) != 1 || latest.Snapshot.Agents[0].Role != "coder_pro" ||
		latest.Snapshot.Agents[0].Status != replay.Stopped || !latest.Snapshot.Agents[0].StartObserved {
		t.Errorf("fallback assignment after lifecycle events: %+v", latest.Snapshot)
	}
	assertFilesExclude(t, config.Root, dispatch.Details[0].Text)
}

func TestRecordingSessionPagesReachEveryStoredSession(t *testing.T) {
	store, cfg := setup(t, false)
	ctx := context.Background()
	fixtureTime := store.now()
	seedPagedSessions(t, cfg, 1, 4000, fixtureTime)
	selected := fmt.Sprintf("%064x", 4000)
	cursor := ""
	seen := map[string]bool{}
	for page := 0; ; page++ {
		result, err := store.ListPage(ctx, cursor, selected)
		rows, hasMore, selection := result.Sessions, result.HasMore, result.Selected
		if err != nil || len(rows) == 0 || len(rows) > 128 {
			t.Fatalf("page %d materialized %d rows: %v", page, len(rows), err)
		}
		if selection == nil || selection.ID != selected {
			t.Fatalf("page %d did not resolve the selected session outside the page: %+v", page, selection)
		}
		for _, row := range rows {
			if seen[row.ID] {
				t.Fatalf("page %d repeated %s", page, row.ID)
			}
			if want := fmt.Sprintf("%064x", len(seen)+1); row.ID != want {
				t.Fatalf("tie order mismatch: got %s, want %s", row.ID, want)
			}
			seen[row.ID] = true
		}
		if !hasMore {
			break
		}
		cursor = SessionCursor(rows[len(rows)-1])
	}
	if len(seen) != 4000 {
		t.Fatalf("pagination reached %d of 4000 sessions", len(seen))
	}
}

func seedPagedSessions(t *testing.T, cfg state.Config, first, count int, at time.Time) {
	t.Helper()
	ctx := context.Background()
	if err := state.WithActive(ctx, cfg, func([32]byte) error {
		db, err := openDatabase(ctx, cfg.Root, true)
		if err != nil {
			return err
		}
		defer db.Close()
		return transact(ctx, db, func(tx *sql.Tx) error {
			for i := first; i < first+count; i++ {
				if _, err := tx.ExecContext(ctx, "INSERT INTO sessions VALUES(?,?,?,?,?,1,0)",
					fmt.Sprintf("%064x", i), "project", Codex, at.UnixNano(), at.UnixNano()); err != nil {
					return err
				}
			}
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRecordingSessionPageFollowsCurrentOrderAndExpiry(t *testing.T) {
	store, cfg := setup(t, false)
	ctx := context.Background()
	at := store.now()
	seedPagedSessions(t, cfg, 1, 200, at)
	first, err := store.ListPage(ctx, "", "")
	if err != nil || len(first.Sessions) != 128 || !first.HasMore || first.Selected != nil {
		t.Fatalf("first page: count %d, more %t, selected %v, err %v", len(first.Sessions), first.HasMore, first.Selected, err)
	}
	edge := SessionCursor(first.Sessions[127])
	seedPagedSessions(t, cfg, 201, 1, at.Add(time.Second))
	seedPagedSessions(t, cfg, 202, 1, at)
	seedPagedSessions(t, cfg, 203, 1, at.Add(-time.Second))
	id := func(n int) string { return fmt.Sprintf("%064x", n) }
	if err := state.WithActive(ctx, cfg, func([32]byte) error {
		db, err := openDatabase(ctx, cfg.Root, false)
		if err != nil {
			return err
		}
		defer db.Close()
		_, err = db.ExecContext(ctx, "UPDATE sessions SET last_activity=? WHERE id=?", at.Add(2*time.Second).UnixNano(), id(129))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	next, err := store.ListPage(ctx, edge, id(129))
	if err != nil || next.HasMore || next.Selected == nil || !next.Selected.LastActivity.Equal(at.Add(2*time.Second)) ||
		len(next.Sessions) != 73 || next.Sessions[0].ID != id(130) || next.Sessions[71].ID != id(202) || next.Sessions[72].ID != id(203) {
		t.Fatalf("keyset continuation did not follow the current sort position: count %d more %t selected %v err %v", len(next.Sessions), next.HasMore, next.Selected, err)
	}
	all, err := store.List(ctx)
	if err != nil || len(all) != 203 || all[0].ID != id(129) || all[1].ID != id(201) {
		t.Errorf("existing full list changed: count %d, err %v", len(all), err)
	}
	store.now = func() time.Time { return at.Add(30 * 24 * time.Hour) }
	expired, err := store.ListPage(ctx, edge, id(203))
	if err != nil || len(expired.Sessions) != 0 || expired.Selected != nil || expired.HasMore {
		t.Errorf("expired page or selection was exposed: %+v %v", expired, err)
	}
}

func TestRecordingSessionPageRejectsNoncanonicalSelectors(t *testing.T) {
	store, _ := setup(t, false)
	ctx := context.Background()
	id := strings.Repeat("a", 64)
	for _, cursor := range []string{"-0:" + id, "01:" + id, "+1:" + id, "9223372036854775808:" + id, "1:" + strings.ToUpper(id), "1:" + id + ":extra", "1:" + id[:63], "1:", "1"} {
		if _, err := store.ListPage(ctx, cursor, ""); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("accepted malformed cursor %q: %v", cursor, err)
		}
	}
	if _, err := store.ListPage(ctx, "", strings.ToUpper(id)); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("accepted malformed selected ID: %v", err)
	}
	page, err := store.ListPage(ctx, "-1:"+id, id)
	if err != nil || page.Sessions == nil || len(page.Sessions) != 0 || page.HasMore || page.Selected != nil {
		t.Errorf("absent database and canonical cursor: %+v %v", page, err)
	}
}

func TestCodexFallbackDoesNotReplayNativeOnlyJiraWriter(t *testing.T) {
	store, cfg := setup(t, false)
	id := enroll(t, store, privateSession)
	observe(t, store, Input{Client: Codex, Session: privateSession, Target: "direct", TargetRole: "jira_writer", Tool: "spawn_agent", ToolPhase: "after", Call: "direct-call"}, Dispatch)
	observe(t, store, Input{Client: Codex, Session: privateSession, Target: "older", TargetRole: "coder_pro", Tool: "spawn_agent", ToolPhase: "after", Call: "historic-call"}, Dispatch)
	observe(t, store, Input{Client: Codex, Session: privateSession, Actor: "native", Role: "jira_writer"}, Start)
	ctx := context.Background()
	if err := state.WithActive(ctx, cfg, func([32]byte) error {
		db, err := openDatabase(ctx, cfg.Root, false)
		if err != nil {
			return err
		}
		defer db.Close()
		var kind, role string
		if err := db.QueryRowContext(ctx, "SELECT kind, role FROM activity WHERE session_id=? AND sequence=2", id).Scan(&kind, &role); err != nil {
			return err
		}
		if kind != string(Dispatch) || role != "" {
			t.Errorf("native-only assignment was stored as kind %q, role %q", kind, role)
		}
		result, err := db.ExecContext(ctx, "UPDATE activity SET role=? WHERE kind=? AND role=?", "jira_writer", assignedDispatch, "coder_pro")
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil || count != 1 {
			return fmt.Errorf("historic fixture could not find its assigned row: %d %v", count, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	view := read(t, store, id, nil)
	if len(view.Activity) != 4 || len(view.Snapshot.Agents) != 3 {
		t.Fatalf("lost dispatch or native lifecycle: %+v", view)
	}
	for i := 1; i <= 2; i++ {
		dispatch := view.Activity[i]
		if dispatch.Kind != string(Dispatch) || dispatch.Target == "" || dispatch.Text != "" {
			t.Errorf("fallback dispatch was not preserved as metadata: %+v", dispatch)
		}
		for _, agent := range view.Snapshot.Agents {
			if agent.ID == dispatch.Target && agent.Role != "" {
				t.Errorf("dispatch at %d acquired a native-only identity: %+v", i, agent)
			}
		}
	}
	nativeID := view.Activity[3].Actor
	for _, agent := range view.Snapshot.Agents {
		if agent.ID == nativeID && (agent.Role != "jira_writer" || agent.Status != replay.Started) {
			t.Errorf("actual Jira writer lifecycle was suppressed: %+v", agent)
		}
	}
}
