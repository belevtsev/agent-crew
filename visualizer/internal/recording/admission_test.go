package recording

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestClaudeStartupRetriesDoNotExtendEligibilityAndResumeRevokesReceipt(t *testing.T) {
	s, _ := setup(t, false)
	ctx := context.Background()
	start := s.now()
	input := Input{Client: Claude, Session: "claude-observed-startup", Project: privateProject, Call: "native-call"}
	observe(t, s, input, Startup)
	s.now = func() time.Time { return start.Add(9 * time.Minute) }
	observe(t, s, input, Startup)
	if _, err := s.IssueClaudeEnrollment(ctx, input.Session, input.Call); err != nil {
		t.Fatalf("Claude receipt before original deadline: %v", err)
	}
	s.now = func() time.Time { return start.Add(10 * time.Minute) }
	if _, err := s.IssueClaudeEnrollment(ctx, input.Session, input.Call); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("duplicate Claude startup extended original eligibility: %v", err)
	}
	if count := admissionCount(t, s); count != 0 {
		t.Fatalf("failed enrollment did not remove %d expired admission markers", count)
	}

	input.Session = "second-claude-start"
	observe(t, s, input, Startup)
	receipt, err := s.IssueClaudeEnrollment(ctx, input.Session, input.Call)
	if err != nil {
		t.Fatal(err)
	}
	input.Receipt = receipt
	observe(t, s, input, Resume)
	observe(t, s, input, Startup)
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("Claude receipt from before resume enabled recording: %v", err)
	}
	if _, err := s.IssueClaudeEnrollment(ctx, input.Session, input.Call); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("startup replay after resume produced a new receipt: %v", err)
	}
	if got := list(t, s); len(got) != 0 {
		t.Fatalf("Claude resume produced recordings: %+v", got)
	}
}

func TestV1MigrationPreservesRecordingsAndDiscardsLegacyAdmissionIdentities(t *testing.T) {
	const legacySchema = `
CREATE TABLE admissions (id TEXT PRIMARY KEY, pending_until INTEGER NOT NULL) WITHOUT ROWID;
CREATE TABLE receipts (token TEXT PRIMARY KEY, session_id TEXT NOT NULL REFERENCES admissions(id), turn_id TEXT NOT NULL, call_id TEXT NOT NULL, expires_at INTEGER NOT NULL) WITHOUT ROWID;
CREATE INDEX receipts_by_session ON receipts(session_id);
CREATE TABLE sessions (id TEXT PRIMARY KEY REFERENCES admissions(id), project TEXT NOT NULL, client TEXT NOT NULL, started_at INTEGER NOT NULL, last_activity INTEGER NOT NULL, through INTEGER NOT NULL, ended INTEGER NOT NULL) WITHOUT ROWID;
CREATE INDEX sessions_by_activity ON sessions(last_activity, id);
CREATE TABLE activity (session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE, sequence INTEGER NOT NULL, source TEXT NOT NULL, at INTEGER NOT NULL, kind TEXT NOT NULL, actor TEXT NOT NULL, parent TEXT NOT NULL, target TEXT NOT NULL, role TEXT NOT NULL, tool TEXT NOT NULL, tool_phase TEXT NOT NULL, text TEXT NOT NULL, PRIMARY KEY(session_id, sequence), UNIQUE(session_id, source)) WITHOUT ROWID;
PRAGMA user_version=1;
`
	s, config := setup(t, false)
	ctx := context.Background()
	path := filepath.Join(config.Root, state.DatabaseName)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_pragma=foreign_keys(ON)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	exec := func(statement string, parameters ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, statement, parameters...); err != nil {
			t.Fatal(err)
		}
	}
	exec(legacySchema)
	const retiredAdmission = "LEGACY_UNENROLLED_CANARY_8764"
	const retiredReceipt = "LEGACY_RECEIPT_CANARY_4035"
	id := strings.Repeat("1", identityLength)
	at := s.now().UnixNano()
	exec("INSERT INTO admissions VALUES (?,0),(?,?)", id, retiredAdmission, at+int64(time.Hour))
	exec("INSERT INTO receipts VALUES (?,?,'one','two',?)", retiredReceipt, retiredAdmission, at+int64(time.Minute))
	exec("INSERT INTO sessions VALUES (?,'old_project','codex',?,?,1,0)", id, at, at)
	exec("INSERT INTO activity VALUES (?,1,'enroll',?,'enroll','','','','','','','')", id, at)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s, id, nil); got.Through != 1 || len(got.Activity) != 1 {
		t.Fatalf("legacy recording disappeared or lost activity after migration: %+v", got)
	}
	if got := admissionCount(t, s); got != 0 {
		t.Fatalf("migration kept %d legacy admission markers", got)
	}
	assertFilesExclude(t, config.Root, retiredAdmission, retiredReceipt)
}

func TestMalformedProjectClaimCannotConsumeEnrollment(t *testing.T) {
	s, _ := setup(t, false)
	ctx := context.Background()
	input := Input{Client: Codex, Session: privateSession, Turn: privateTurn, Call: privateCall}
	observe(t, s, input, Startup)
	var err error
	input.Receipt, err = s.IssueEnrollment(ctx, input.Session, input.Turn, input.Call)
	if err != nil {
		t.Fatal(err)
	}
	input.Project = "arbitrary-project-claim"
	if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
		t.Fatalf("relative project claim consumed enrollment: %v", err)
	}
	input.Project = privateProject
	observe(t, s, input, Enroll)
	if got := list(t, s); len(got) != 1 || got[0].Through != 1 {
		t.Fatalf("valid project could not complete enrollment after rejected claim: %+v", got)
	}
}

func TestResumeClosureAdvancesCursorWithoutChangingHistoricalView(t *testing.T) {
	s, _ := setup(t, false)
	ctx := context.Background()
	id := enroll(t, s, privateSession)
	lastAccepted := syntheticTime.Add(time.Minute)
	s.now = func() time.Time { return lastAccepted }
	input := Input{Client: Codex, Session: privateSession, Call: "last-enrolled-call", Tool: "shell", ToolPhase: "after"}
	observe(t, s, input, Tool)
	before := read(t, s, id, nil)
	cursor := before.Through
	if cursor != 2 || before.Session.Ended {
		t.Fatalf("initial cursor = %d, ended %t", cursor, before.Session.Ended)
	}
	closureTime := lastAccepted.Add(time.Minute)
	s.now = func() time.Time { return closureTime }
	observe(t, s, input, Resume)
	observe(t, s, input, Resume)
	input.Call = "unrecorded-resumed-tool"
	observe(t, s, input, Tool)
	if after := read(t, s, id, &cursor); !reflect.DeepEqual(before, after) {
		t.Fatalf("cached cursor changed after resume: ended before %t, after %t", before.Session.Ended, after.Session.Ended)
	}
	latest := read(t, s, id, nil)
	if latest.Through != cursor+1 || !latest.Session.Ended || len(latest.Activity) != int(cursor+1) {
		t.Fatalf("latest after resume = through %d, ended %t, activity count %d", latest.Through, latest.Session.Ended, len(latest.Activity))
	}
	closure := latest.Activity[cursor]
	if closure.Kind != string(Resume) || closure.Sequence != cursor+1 || !closure.At.Equal(closureTime) || closure.Tool != "" || closure.Text != "" {
		t.Fatalf("sequenced native resume closure = %+v", closure)
	}
	if rows := list(t, s); len(rows) != 1 || rows[0] != latest.Session || !latest.Session.LastActivity.Equal(lastAccepted) {
		t.Fatalf("resume changed retention or list/view summary: %+v, %+v", rows, latest.Session)
	}
	s.now = func() time.Time { return lastAccepted.Add(30 * 24 * time.Hour) }
	if _, err := s.Read(ctx, id, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("resume closure extended retention: %v", err)
	}
}

func TestObservedClockRollbackInvalidatesPendingEnrollmentAcrossCatchUp(t *testing.T) {
	ctx := context.Background()
	for _, client := range []Client{Codex, Claude} {
		for _, first := range []string{"request proof", "consume proof"} {
			t.Run(string(client)+"/"+first, func(t *testing.T) {
				s, _ := setup(t, false)
				start := s.now()
				session := "synthetic-claude-session"
				if client == Codex {
					session = fixtureCodexSession(start, 101)
				}
				issue := func(session, call string) (string, error) {
					if client == Claude {
						return s.IssueClaudeEnrollment(ctx, session, call)
					}
					return s.IssueEnrollment(ctx, session, privateTurn, call)
				}
				input := Input{Client: client, Session: session, Project: privateProject, Turn: privateTurn, Call: privateCall}
				observe(t, s, input, Startup)
				receipt, err := issue(input.Session, input.Call)
				if err != nil {
					t.Fatalf("issue before rollback: %v", err)
				}
				input.Receipt = receipt
				s.now = func() time.Time { return start.Add(-time.Minute) }
				if first == "request proof" {
					_, err = issue(input.Session, "rollback-call")
				} else {
					err = observeErr(s, input, Enroll)
				}
				if !errors.Is(err, ErrNotEligible) {
					t.Fatalf("%s during clock rollback = %v, want ineligible", first, err)
				}

				s.now = func() time.Time { return start }
				observe(t, s, input, Startup)
				if _, err := issue(input.Session, "catch-up-call"); !errors.Is(err, ErrNotEligible) {
					t.Fatalf("catch-up and duplicate startup restored eligibility: %v", err)
				}
				if err := observeErr(s, input, Enroll); !errors.Is(err, ErrNotEligible) {
					t.Fatalf("catch-up restored old receipt: %v", err)
				}
				if got := list(t, s); len(got) != 0 {
					t.Fatalf("rollback created %d recordings", len(got))
				}

				safeStart := start.Add(time.Second)
				s.now = func() time.Time { return safeStart }
				input.Session = "fresh-claude-session"
				if client == Codex {
					input.Session = fixtureCodexSession(safeStart, 102)
				}
				observe(t, s, input, Startup)
				input.Receipt, err = issue(input.Session, input.Call)
				if err != nil {
					t.Fatalf("issue for new session after clock catch-up: %v", err)
				}
				observe(t, s, input, Enroll)
				if got := list(t, s); len(got) != 1 || got[0].Through != 1 {
					t.Fatalf("new enrollment after clock catch-up: %+v", got)
				}
			})
		}
	}
}
