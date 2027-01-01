package recording

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestClaudeStartupRetriesDoNotExtendEligibilityAndResumeRevokesReceipt(t *testing.T) {
	s, _ := setup(t)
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

func TestOtherDatabaseVersionsAreRefusedUnchanged(t *testing.T) {
	// Version 0 with tables is not a new database.
	for _, version := range []int{0, 1, 2, 99} {
		t.Run(fmt.Sprint("version ", version), func(t *testing.T) {
			s, config := setup(t)
			ctx := context.Background()
			id := enroll(t, s, privateSession)
			if err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
				_, err := db.ExecContext(ctx, fmt.Sprint("PRAGMA user_version=", version))
				return err
			}); err != nil {
				t.Fatal(err)
			}
			before := databaseBytes(t, config)
			for _, operation := range []struct {
				name string
				run  func() error
			}{
				{"startup", func() error { return observeErr(s, Input{Client: Claude, Session: "claude"}, Startup) }},
				{"list", func() error { _, err := s.List(ctx); return err }},
				{"read", func() error { _, err := s.Read(ctx, id, nil); return err }},
				{"count", func() error { _, err := SessionCount(ctx, config.Root, config.Generation); return err }},
				{"clock", func() error { _, err := ClockAhead(ctx, config.Root, config.Generation, syntheticTime); return err }},
				{"maintain", func() error {
					return MaintainGenerationWithClock(ctx, config.Root, config.Generation, func() time.Time { return syntheticTime.Add(31 * 24 * time.Hour) })
				}},
			} {
				if err := operation.run(); !errors.Is(err, ErrUnsupportedDatabase) {
					t.Errorf("%s = %v, want %v", operation.name, err, ErrUnsupportedDatabase)
				}
				if !bytes.Equal(before, databaseBytes(t, config)) {
					t.Fatalf("%s changed the database", operation.name)
				}
			}
		})
	}
}

func TestStartupCreatesTheWholeDatabaseWithoutText(t *testing.T) {
	s, _ := setup(t)
	observe(t, s, Input{Client: Claude, Session: "claude"}, Startup)
	var tables, columns string
	err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		return errors.Join(
			db.QueryRowContext(ctx, "SELECT group_concat(name, ' ') FROM (SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name)").Scan(&tables),
			db.QueryRowContext(ctx, "SELECT group_concat(name, ' ') FROM pragma_table_info('activity')").Scan(&columns),
		)
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "activity admissions agent_settings model_usage office_agent_links office_calls office_plan_receipts office_plans receipts recording_clock sessions"; tables != want {
		t.Errorf("tables = %s, want %s", tables, want)
	}
	if want := "session_id sequence source at kind actor parent target role tool tool_phase"; columns != want {
		t.Errorf("activity columns = %s, want %s", columns, want)
	}
}

func TestMalformedProjectClaimCannotConsumeEnrollment(t *testing.T) {
	s, _ := setup(t)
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
	s, _ := setup(t)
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
	if closure.Kind != string(Resume) || closure.Sequence != cursor+1 || !closure.At.Equal(closureTime) || closure.Tool != "" {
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
				s, _ := setup(t)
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
