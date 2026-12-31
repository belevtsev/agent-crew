package office

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// earlierBuild removes what builds before install.binding did not write.
func earlierBuild(t *testing.T, root string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, bindingName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestExistingInstallPausesAndResumesWithRows(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "first")
	callHook(t, svc, f.ctx, startup("waiting", "startup"))
	receipt, err := svc.IssueClaudeReceipt(f.ctx, "waiting", "call")
	if err != nil {
		t.Fatal(err)
	}
	generation := f.job.job.Generation
	earlierBuild(t, root)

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

// An earlier version could activate detailed capture.
func TestDetailedActivationIsRefusedAndCanBeDeleted(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	path := filepath.Join(root, "activation.json")
	metadata, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	detailed := strings.Replace(string(metadata), `"detailed":false`, `"detailed":true`, 1)
	if detailed == string(metadata) {
		t.Fatal("the activation does not name its capture mode")
	}
	if err := os.WriteFile(path, []byte(detailed), 0o600); err != nil {
		t.Fatal(err)
	}
	if status, err := svc.Status(f.ctx); err == nil || status.Recording != Unknown || status.Reason != ReasonRecordDamaged {
		t.Errorf("status = %+v, %v", status, err)
	}
	callHook(t, svc, f.ctx, startup("other", "startup"))
	requireCount(t, svc, f.ctx, 0)
	if status, err := svc.SetEnabled(f.ctx, true); err == nil || status.Enabled {
		t.Errorf("enable = %+v, %v", status, err)
	}
	requireRowsOnDisk(t, root, 1)
	if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Recording != Off {
		t.Errorf("delete = %+v, %v", status, err)
	}
	if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("recordings remain: %v", err)
	}
}

func TestOlderBinaryGenerationIsNotConfirmed(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	path := filepath.Join(root, bindingName)
	binding, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// An older build turns recording off and on without touching the file.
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
		earlierBuild(t, root)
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
	earlierBuild(t, root)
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
	for _, test := range []struct {
		name   string
		reason Reason
		damage func(t *testing.T, root string)
	}{
		{"truncated journal", ReasonRecordDamaged, func(t *testing.T, root string) {
			if err := os.WriteFile(filepath.Join(root, journalName), []byte("act"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"lost activation", ReasonRecordDamaged, func(t *testing.T, root string) {
			for _, name := range []string{"activation.json", ".activation.revoking"} {
				if err := os.Remove(filepath.Join(root, name)); err != nil {
					t.Fatal(err)
				}
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			recordOfficeFixture(t, svc, f.ctx, "record")
			test.damage(t, root)
			requireState(t, svc, Unknown, test.reason)
			for name, change := range map[string]func() (Status, error){
				"enable": func() (Status, error) { return svc.SetEnabled(f.ctx, true) },
				"retry":  func() (Status, error) { return svc.RetryCleanup(f.ctx) },
			} {
				if status, err := change(); err == nil || status.Recording != Unknown || status.Reason != test.reason {
					t.Errorf("%s = %+v, %v", name, status, err)
				}
				requireRowsOnDisk(t, root, 1)
			}
			if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Recording != Off {
				t.Errorf("delete = %+v, %v", status, err)
			}
			if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("recordings remain: %v", err)
			}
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
