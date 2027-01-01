package office

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// removeBinding leaves the recording without an installation record.
func removeBinding(t *testing.T, root string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, bindingName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestRecordingWithoutAnInstallationRecordPausesAndResumesWithRows(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "first")
	callHook(t, svc, f.ctx, startup("waiting", "startup"))
	receipt, err := svc.IssueClaudeReceipt(f.ctx, "waiting", "call")
	if err != nil {
		t.Fatal(err)
	}
	generation := f.job.job.Generation
	removeBinding(t, root)

	requireState(t, svc, Paused, ReasonNotConfirmed)
	callHook(t, svc, f.ctx, claudeBegin("waiting", "call", receipt, "agent-crew"))
	if _, err := svc.IssueClaudeReceipt(f.ctx, "waiting", "other"); !errors.Is(err, state.ErrInactive) {
		t.Errorf("issued a receipt while paused: %v", err)
	}
	requireCount(t, svc, f.ctx, 0)
	for range 29 * 4 {
		f.now = f.now.Add(6 * time.Hour)
		if err := svc.cleanup(f.ctx, generation); err != nil {
			t.Fatal(err)
		}
	}
	requireRowsOnDisk(t, root, 1)
	requireState(t, svc, Paused, ReasonNotConfirmed)

	status, err := svc.SetEnabled(f.ctx, true)
	if err != nil || status.Recording != On || f.job.job.Generation != generation {
		t.Fatalf("resume = %+v, %v, generation %s", status, err, f.job.job.Generation)
	}
	requireCount(t, svc, f.ctx, 1)
	recordOfficeFixture(t, svc, f.ctx, "second")
	requireCount(t, svc, f.ctx, 2)
}

func TestInstallationRecordOfAnotherGenerationIsNotConfirmed(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	path := filepath.Join(root, bindingName)
	binding, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, binding, 0o600); err != nil {
		t.Fatal(err)
	}
	requireState(t, svc, Paused, ReasonNotConfirmed)
}

func TestRetryKeepsPausedAndActiveRecordings(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	for _, want := range []Recording{On, Paused} {
		calls := len(f.job.calls)
		if status, err := svc.RetryCleanup(f.ctx); err != nil || status.Recording != want {
			t.Errorf("retry while %s = %+v, %v", want, status, err)
		}
		if len(f.job.calls) != calls {
			t.Errorf("retry while %s changed the job: %v", want, f.job.calls)
		}
		requireRowsOnDisk(t, root, 1)
		removeBinding(t, root)
	}
	requireState(t, svc, Paused, ReasonNotConfirmed)
	if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Recording != Off {
		t.Errorf("delete while paused = %+v, %v", status, err)
	}
	if status, err := svc.RetryCleanup(f.ctx); err != nil || status.Recording != Off {
		t.Errorf("retry while off = %+v, %v", status, err)
	}
}

func TestRefusedResumeNamesTheCauseOnce(t *testing.T) {
	f, manager := orphanOfficeFixture(t)
	svc, root := orphanTestService(t, f, manager, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	recordOfficeFixture(t, svc, f.ctx, "record")
	removeBinding(t, root)
	folder := filepath.Join(f.home, "Library", "LaunchAgents")
	if err := os.Chmod(folder, 0o770); err != nil {
		t.Fatal(err)
	}
	status, err := svc.SetEnabled(f.ctx, true)
	if err == nil || status.Recording != Paused || status.Reason != ReasonLaunchAgentsUnsafe {
		t.Errorf("resume with a shared LaunchAgents folder = %+v, %v", status, err)
	}
	requireState(t, svc, Paused, ReasonNotConfirmed)
	requireRowsOnDisk(t, root, 1)
	if err := os.Chmod(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || status.Recording != On {
		t.Errorf("resume = %+v, %v", status, err)
	}
	requireRowsOnDisk(t, root, 1)
}

func TestDamagedSwitchOffersOnlyDeletion(t *testing.T) {
	// sidecarOnly leaves one SQLite file without the main database.
	sidecarOnly := func(suffix string, lost ...string) func(t *testing.T, root string) {
		return func(t *testing.T, root string) {
			t.Helper()
			for _, name := range append([]string{state.DatabaseName}, lost...) {
				if err := os.Remove(filepath.Join(root, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(root, state.DatabaseName+suffix), []byte("leftover"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, test := range []struct {
		name   string
		reason Reason
		damage func(t *testing.T, root string)
		empty  bool
	}{
		{"truncated journal", ReasonRecordDamaged, func(t *testing.T, root string) {
			if err := os.WriteFile(filepath.Join(root, journalName), []byte("act"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"journal without consent to save plan titles", ReasonRecordDamaged, func(t *testing.T, root string) {
			path := filepath.Join(root, journalName)
			journal, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(strings.TrimSuffix(string(journal), planTitleSuffix)), 0o600); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"lost revocation reserve", ReasonRecordDamaged, func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, ".activation.revoking")); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"lost revocation reserve before the first recording", ReasonRecordDamaged, func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, ".activation.revoking")); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"lost activation only", ReasonRecordDamaged, func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "activation.json")); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"lost activation and reserve", ReasonRecordDamaged, func(t *testing.T, root string) {
			for _, name := range []string{"activation.json", ".activation.revoking"} {
				if err := os.Remove(filepath.Join(root, name)); err != nil {
					t.Fatal(err)
				}
			}
		}, false},
		{"lost activation, only a rollback journal", ReasonRecordDamaged, sidecarOnly("-journal", "activation.json"), true},
		{"lost activation, only a write-ahead log", ReasonRecordDamaged, sidecarOnly("-wal", "activation.json"), true},
		{"lost activation, only shared memory", ReasonRecordDamaged, sidecarOnly("-shm", "activation.json"), true},
		{"lost activation and reserve, only a write-ahead log", ReasonRecordDamaged, sidecarOnly("-wal", "activation.json", ".activation.revoking"), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			if !test.empty {
				recordOfficeFixture(t, svc, f.ctx, "record")
			}
			test.damage(t, root)
			sidecars := func() string {
				t.Helper()
				var found strings.Builder
				for _, suffix := range []string{"-journal", "-wal", "-shm"} {
					content, err := os.ReadFile(filepath.Join(root, state.DatabaseName+suffix))
					if errors.Is(err, os.ErrNotExist) {
						continue
					}
					if err != nil {
						t.Fatal(err)
					}
					fmt.Fprintf(&found, "%s=%q ", suffix, content)
				}
				return found.String()
			}
			before := sidecars()
			requireState(t, svc, Unknown, test.reason)
			_ = svc.Hook(f.ctx, strings.NewReader(`{"session_id":"other","hook_event_name":"SessionStart","source":"startup"}`))
			if _, err := svc.IssueClaudeReceipt(f.ctx, "other", "call"); err == nil {
				t.Error("a damaged switch recorded a new session")
			}
			for name, change := range map[string]func() (Status, error){
				"enable": func() (Status, error) { return svc.SetEnabled(f.ctx, true) },
				"retry":  func() (Status, error) { return svc.RetryCleanup(f.ctx) },
			} {
				if status, err := change(); err == nil || status.Recording != Unknown || status.Reason != test.reason {
					t.Errorf("%s = %+v, %v", name, status, err)
				}
				if !test.empty {
					requireRowsOnDisk(t, root, 1)
				} else if after := sidecars(); after != before {
					t.Errorf("%s changed the leftover files: %q, want %q", name, after, before)
				}
			}
			if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Recording != Off {
				t.Errorf("delete = %+v, %v", status, err)
			}
			if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("recordings remain: %v", err)
			}
			if after := sidecars(); after != "" {
				t.Errorf("leftover files remain: %q", after)
			}
		})
	}
}

// The user's Delete saved the stopping journal before it was interrupted.
func TestRetryFinishesAnInterruptedDeletionOfADamagedSwitch(t *testing.T) {
	for name, lost := range map[string][]string{
		"reserve":                {".activation.revoking"},
		"activation":             {"activation.json"},
		"activation and reserve": {"activation.json", ".activation.revoking"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			recordOfficeFixture(t, svc, f.ctx, "record")
			for _, file := range lost {
				if err := os.Remove(filepath.Join(root, file)); err != nil {
					t.Fatal(err)
				}
			}
			if status, err := svc.RetryCleanup(f.ctx); err == nil || status.Recording != Unknown {
				t.Errorf("retry before the deletion = %+v, %v", status, err)
			}
			requireRowsOnDisk(t, root, 1)
			if err := svc.saveJournal(lifecycleJournal{Generation: f.job.job.Generation, Stopping: true}); err != nil {
				t.Fatal(err)
			}
			requireState(t, svc, Stopping, "")
			if status, err := svc.RetryCleanup(f.ctx); err != nil || status.Recording != Off {
				t.Errorf("retry = %+v, %v", status, err)
			}
			requireNoOfficeFiles(t, root)
		})
	}
}

func TestRetryRefusesAForeignReserve(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	reserve := filepath.Join(root, ".activation.revoking")
	if err := os.WriteFile(reserve, []byte(`{"generation":"`+secondGeneration+`","revoked":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := svc.saveJournal(lifecycleJournal{Generation: f.job.job.Generation, Stopping: true}); err != nil {
		t.Fatal(err)
	}
	if status, err := svc.RetryCleanup(f.ctx); err == nil || status.Recording != Stopping {
		t.Errorf("retry = %+v, %v", status, err)
	}
	requireRowsOnDisk(t, root, 1)
}

// Deletion must never depend on reading the recordings.
func TestDeleteRemovesRecordingsTheProgramCannotRead(t *testing.T) {
	version := func(number int) func(*testing.T, string) {
		return func(t *testing.T, database string) {
			t.Helper()
			db, err := sql.Open("sqlite", database)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version=%d", number)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, test := range []struct {
		name   string
		damage func(t *testing.T, database string)
		cause  error
	}{
		{"version 2", version(2), recording.ErrUnsupportedDatabase},
		{"version 99", version(99), recording.ErrUnsupportedDatabase},
		{"not a database", func(t *testing.T, database string) {
			if err := os.WriteFile(database, []byte(strings.Repeat("not SQLite ", 512)), 0o600); err != nil {
				t.Fatal(err)
			}
		}, recording.ErrDamagedDatabase},
		// The header names more pages than the file still has.
		{"truncated", func(t *testing.T, database string) {
			if err := os.Truncate(database, 4096); err != nil {
				t.Fatal(err)
			}
		}, recording.ErrDamagedDatabase},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			recordOfficeFixture(t, svc, f.ctx, "record")
			requireCount(t, svc, f.ctx, 1)
			database := filepath.Join(root, state.DatabaseName)
			test.damage(t, database)
			// Files with a member that the program no longer knows stay deletable.
			for _, name := range []string{"activation.json", ".activation.revoking"} {
				path := filepath.Join(root, name)
				metadata, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				extended := strings.Replace(string(metadata), `,"`, `,"detailed":false,"`, 1)
				if err := os.WriteFile(path, []byte(extended), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := svc.List(f.ctx); err == nil || errors.Is(err, state.ErrInactive) {
				t.Fatalf("the damaged recordings were read or recording is off: %v", err)
			}
			before, err := os.ReadFile(database)
			if err != nil {
				t.Fatal(err)
			}
			calls := len(f.job.calls)
			requireState(t, svc, Unknown, ReasonRecordDamaged)
			if err := svc.Hook(f.ctx, strings.NewReader(`{"session_id":"other","hook_event_name":"SessionStart","source":"startup"}`)); !errors.Is(err, test.cause) {
				t.Errorf("hook = %v, want %v", err, test.cause)
			}
			removeBinding(t, root) // A paused recording must not hide the cause.
			requireState(t, svc, Unknown, ReasonRecordDamaged)
			if status, err := svc.SetEnabled(f.ctx, true); err == nil || status.Recording != Unknown || status.Reason != ReasonRecordDamaged {
				t.Errorf("enable = %+v, %v", status, err)
			}
			if status, err := svc.RetryCleanup(f.ctx); err == nil || status.Recording != Unknown || status.Reason != ReasonRecordDamaged {
				t.Errorf("retry = %+v, %v", status, err)
			}
			f.now = f.now.Add(31 * 24 * time.Hour)
			if err := svc.cleanup(f.ctx, f.job.job.Generation); !errors.Is(err, test.cause) {
				t.Errorf("cleanup = %v, want %v", err, test.cause)
			}
			if after, err := os.ReadFile(database); err != nil || string(after) != string(before) {
				t.Errorf("the refused recordings changed: %v", err)
			}
			if len(f.job.calls) != calls {
				t.Errorf("a refused change reached the job: %v", f.job.calls[calls:])
			}
			for _, suffix := range []string{"-journal", "-wal", "-shm"} {
				if err := os.WriteFile(database+suffix, []byte("leftover"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Recording != Off {
				t.Errorf("delete = %+v, %v", status, err)
			}
			for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
				if _, err := os.Lstat(database + suffix); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s remains: %v", filepath.Base(database+suffix), err)
				}
			}
			requireNoOfficeFiles(t, root)
			if !slices.Contains(f.job.calls, "remove") {
				t.Errorf("the cleanup job was not removed: %v", f.job.calls)
			}
		})
	}
}

// A failure that passes must never invite the user to delete good recordings.
func TestPassingDatabaseFailureKeepsRecordingOn(t *testing.T) {
	for _, test := range []struct {
		name string
		fail func(t *testing.T, database string) (release func())
	}{
		{"locked", func(t *testing.T, database string) func() {
			db, err := sql.Open("sqlite", database)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { db.Close() })
			db.SetMaxOpenConns(1)
			if _, err := db.Exec("BEGIN EXCLUSIVE"); err != nil {
				t.Fatal(err)
			}
			return func() {
				if _, err := db.Exec("ROLLBACK"); err != nil {
					t.Fatal(err)
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}},
		// The next write discards what an interrupted one left.
		{"interrupted write", func(t *testing.T, database string) func() {
			if err := os.WriteFile(database+"-journal", []byte("leftover"), 0o600); err != nil {
				t.Fatal(err)
			}
			return func() {}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			recordOfficeFixture(t, svc, f.ctx, "record")
			release := test.fail(t, filepath.Join(root, state.DatabaseName))
			if _, err := recording.ClockAhead(f.ctx, root, f.job.job.Generation, f.now); err == nil || errors.Is(err, recording.ErrDamagedDatabase) {
				t.Errorf("clock = %v, want a failure that is not damage", err)
			}
			requireState(t, svc, On, "")
			release()
			requireCount(t, svc, f.ctx, 1)
		})
	}
}

func TestMissingJournalIsUnknownAndCanBeRetried(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	if err := os.Remove(filepath.Join(root, journalName)); err != nil {
		t.Fatal(err)
	}
	requireState(t, svc, Unknown, ReasonRecordDamaged)
	if status, err := svc.RetryCleanup(f.ctx); err != nil || status.Recording != Off {
		t.Errorf("retry = %+v, %v", status, err)
	}
}

func TestSharedRecordingFolderIsNamed(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	if err := os.Chmod(root, 0o755); err != nil {
		t.Fatal(err)
	}
	requireState(t, svc, Unknown, ReasonStateDirUnsafe)
	for _, on := range []bool{false, true} {
		if status, err := svc.SetEnabled(f.ctx, on); err == nil || status.Recording != Unknown || status.Reason != ReasonStateDirUnsafe {
			t.Errorf("switch to %t = %+v, %v", on, status, err)
		}
	}
}

func TestUnsafeParentOfTheRecordingFolderIsNamed(t *testing.T) {
	for name, breakParent := range map[string]func(*testing.T, string){
		"symlink": func(t *testing.T, local string) {
			if err := os.Rename(local, local+"-real"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(local+"-real", local); err != nil {
				t.Fatal(err)
			}
		},
		"group-writable": func(t *testing.T, local string) {
			if err := os.Chmod(local, 0o775); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			breakParent(t, filepath.Dir(filepath.Dir(filepath.Dir(root))))
			requireState(t, svc, Unknown, ReasonStateDirUnsafe)
			if text := ReasonStateDirUnsafe.Text(); !strings.Contains(text, "a folder above it") {
				t.Errorf("text = %q, want it to cover the parent folders", text)
			}
		})
	}
}

// Each client shows its own copy of the folder sentences.
func TestFolderSentencesMatchInEveryClient(t *testing.T) {
	for _, path := range []string{"../claudemod/register.js", "../viewer/web/app.js"} {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, reason := range []Reason{ReasonLaunchAgentsUnsafe, ReasonStateDirUnsafe} {
			if want := fmt.Sprintf("  %s: %q,", reason, reason.Text()); !strings.Contains(string(source), want) {
				t.Errorf("%s lacks %s", path, want)
			}
		}
	}
}

func TestFailedChangesNameTheirReason(t *testing.T) {
	f := newFixture(t)
	svc, _ := f.service(t, recording.Claude, "cache")
	f.job.install = errors.New("private manager output")
	if status, err := svc.SetEnabled(f.ctx, true); err == nil || status.Recording != Stopping || status.Reason != ReasonJobUnverified {
		t.Errorf("failed install = %+v, %v", status, err)
	}
	requireState(t, svc, Stopping, "")
	f.job.remove = schedule.ErrUnsafeFolder
	if status, err := svc.RetryCleanup(f.ctx); err == nil || status.Recording != Stopping || status.Reason != ReasonLaunchAgentsUnsafe {
		t.Errorf("failed removal = %+v, %v", status, err)
	}
	unlock, err := svc.lockSwitch(f.ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(f.ctx, 50*time.Millisecond)
	defer cancel()
	if status, err := svc.RetryCleanup(ctx); err == nil || status.Recording != Stopping || status.Reason != ReasonBusy {
		t.Errorf("retry behind another change = %+v, %v", status, err)
	}
	unlock()
	f.job.install, f.job.remove = nil, nil
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || status.Recording != On || status.Reason != "" {
		t.Errorf("enable after a pending deletion = %+v, %v", status, err)
	}
}

func TestClockRollbackIsExplainedWhileOn(t *testing.T) {
	f := newFixture(t)
	svc, _ := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	f.now = f.now.Add(-5 * time.Minute)
	requireState(t, svc, On, "")
	f.now = f.now.Add(-time.Second)
	requireState(t, svc, On, ReasonClock)
	requireCount(t, svc, f.ctx, 1)
}

func TestServiceNamesARecordedSession(t *testing.T) {
	f := newFixture(t)
	svc, _ := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	if got, want := svc.RecordingID(f.ctx, "record"), requireCount(t, svc, f.ctx, 1)[0].ID; got != want {
		t.Errorf("recording ID = %q, want %q", got, want)
	}
	if _, err := svc.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	if got := svc.RecordingID(f.ctx, "record"); got != "" {
		t.Errorf("recording ID while off = %q", got)
	}
}
