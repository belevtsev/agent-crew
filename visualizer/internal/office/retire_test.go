package office

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func requireNoOfficeFiles(t *testing.T, root string, except ...string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "lifecycle.lock" && !slices.Contains(except, entry.Name()) {
			t.Errorf("%s remains", entry.Name())
		}
	}
}

func TestCleanupNeverDeletesOnLostEvidence(t *testing.T) {
	for name, lose := range map[string]func(t *testing.T, f *officeFixture, config string, hour int){
		"reinstalled": func(t *testing.T, f *officeFixture, config string, hour int) {
			if hour == 2 {
				claudeRecord(t, config, claudeInstall{"user", secondInstall})
			}
		},
		"gone for days": func(t *testing.T, f *officeFixture, config string, hour int) {
			if hour == 1 {
				claudeRecord(t, config)
			}
		},
		"gone and clock jump": func(t *testing.T, f *officeFixture, config string, hour int) {
			if hour == 1 {
				claudeRecord(t, config)
				f.now = f.now.Add(48 * time.Hour)
			}
		},
		"folder unreadable": func(t *testing.T, f *officeFixture, config string, hour int) {
			if hour == 1 {
				if err := os.Chmod(filepath.Join(config, "plugins"), 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(filepath.Join(config, "plugins"), 0o700) })
			}
		},
		"record unreadable": func(t *testing.T, f *officeFixture, config string, hour int) {
			if hour == 1 {
				if err := os.WriteFile(filepath.Join(config, "plugins", "installed_plugins.json"), []byte("{"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			recordOfficeFixture(t, svc, f.ctx, "record")
			generation, calls := f.job.job.Generation, len(f.job.calls)
			for hour := range 75 {
				lose(t, f, filepath.Join(f.home, ".claude"), hour)
				if err := svc.cleanup(f.ctx, generation); err != nil {
					t.Fatal(err)
				}
				f.now = f.now.Add(time.Hour)
			}
			requireRowsOnDisk(t, root, 1)
			if journal, err := svc.journal(); err != nil || journal.Stopping || journal.Generation != generation || len(f.job.calls) != calls {
				t.Errorf("journal = %+v, %v, job calls %v", journal, err, f.job.calls[calls:])
			}
			if status, err := svc.Status(f.ctx); err != nil || status.Recording != Paused {
				t.Errorf("status = %+v, %v", status, err)
			}
		})
	}
}

func TestCleanupKeepsRecordingsWithoutTheirActivation(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	generation, calls := f.job.job.Generation, len(f.job.calls)
	if err := os.Remove(filepath.Join(root, "activation.json")); err != nil {
		t.Fatal(err)
	}
	removeBinding(t, root)
	for range 3 {
		if err := svc.cleanup(f.ctx, generation); err != nil {
			t.Fatal(err)
		}
		f.now = f.now.Add(31 * 24 * time.Hour)
	}
	requireRowsOnDisk(t, root, 1)
	if journal, err := svc.journal(); err != nil || journal.Stopping || journal.Generation != generation || len(f.job.calls) != calls {
		t.Errorf("journal = %+v, %v, job calls %v", journal, err, f.job.calls[calls:])
	}
}

func TestCleanupRemovesInterruptedCopies(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	generation, calls := f.job.job.Generation, len(f.job.calls)
	leftover := filepath.Join(root, ".office-123")
	if err := os.WriteFile(leftover, []byte("copy"), 0o600); err != nil {
		t.Fatal(err)
	}
	unlock, err := svc.lockSwitch(f.ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.cleanup(f.ctx, generation); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(leftover); err != nil {
		t.Errorf("the job removed a copy that another change can be writing: %v", err)
	}
	unlock()
	if err := svc.cleanup(f.ctx, secondGeneration); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(leftover); err != nil {
		t.Errorf("a job of another generation removed the copy: %v", err)
	}
	if err := svc.cleanup(f.ctx, generation); err != nil {
		t.Error(err)
	}
	if _, err := os.Lstat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the interrupted copy remains: %v", err)
	}
	requireState(t, svc, On, "")
	requireRowsOnDisk(t, root, 1)
	if len(f.job.calls) != calls {
		t.Errorf("job calls = %v", f.job.calls[calls:])
	}
}

func TestCleanupFinishesInterruptedDisable(t *testing.T) {
	for _, revoked := range []bool{false, true} {
		t.Run(fmt.Sprintf("revoked=%t", revoked), func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			recordOfficeFixture(t, svc, f.ctx, "record")
			journal, err := svc.journal()
			if err != nil {
				t.Fatal(err)
			}
			journal.Stopping = true
			if err := svc.saveJournal(journal); err != nil {
				t.Fatal(err)
			}
			if revoked {
				if _, err := state.RevokeForSetup(f.ctx, root); err != nil {
					t.Fatal(err)
				}
			}
			if err := svc.cleanup(f.ctx, secondGeneration); err != nil {
				t.Fatal(err)
			}
			requireState(t, svc, Stopping, "")
			f.job.calls = nil
			f.job.onUnregister = func() error {
				if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("the definition was removed before the recordings: %v", err)
				}
				if journal, err := svc.journal(); err != nil || !journal.Stopping {
					t.Errorf("journal during removal = %+v, %v", journal, err)
				}
				return nil
			}
			ctx, cancel := context.WithCancel(f.ctx)
			defer cancel()
			f.job.onBootout = func() error {
				requireNoOfficeFiles(t, root)
				if _, err := svc.lockSwitch(f.ctx, false); !errors.Is(err, errBusy) {
					t.Errorf("another change could start before the job ended: %v", err)
				}
				return nil
			}
			svc.now = func() time.Time { return f.now }
			if err := svc.cleanup(ctx, journal.Generation); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(f.job.calls, []string{"unregister", "bootout"}) {
				t.Errorf("job calls = %v", f.job.calls)
			}
			requireState(t, svc, Off, "")
		})
	}
}

const secondGeneration = "fedcba9876543210fedcba9876543210"

func TestFinalBootoutIgnoresCancellation(t *testing.T) {
	f := newFixture(t)
	svc, _ := enabled(t, f, recording.Claude)
	journal, err := svc.journal()
	if err != nil {
		t.Fatal(err)
	}
	journal.Stopping = true
	if err := svc.saveJournal(journal); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(f.ctx)
	// launchd sends SIGTERM to the job that asks for its own removal.
	f.job.onUnregister = func() error { return nil }
	done := false
	f.job.onBootout = func() error { done = true; return nil }
	// The switch is clear when the signal arrives; only the bootout is left.
	service := *svc
	service.newJob = func(cfg schedule.Config) (cleanupJob, error) {
		if j, err := svc.journal(); err == nil && j.Generation == "" {
			cancel()
		}
		return f.job.factory(cfg)
	}
	if err := service.cleanup(ctx, journal.Generation); err != nil || !done || ctx.Err() == nil {
		t.Errorf("cleanup = %v, bootout %t, canceled %v", err, done, ctx.Err())
	}
}

func TestEmptyUnconfirmedInstallRetires(t *testing.T) {
	config := func(f *officeFixture) string { return filepath.Join(f.home, ".claude") }
	for _, test := range []struct {
		name    string
		change  func(t *testing.T, f *officeFixture, root string)
		retires bool
	}{
		{"same install", func(*testing.T, *officeFixture, string) {}, false},
		{"never confirmed", func(t *testing.T, _ *officeFixture, root string) { removeBinding(t, root) }, true},
		{"reinstalled", func(t *testing.T, f *officeFixture, _ string) {
			claudeRecord(t, config(f), claudeInstall{"user", secondInstall})
		}, true},
		{"uninstalled", func(t *testing.T, f *officeFixture, _ string) { claudeRecord(t, config(f)) }, true},
		{"record unreadable", func(t *testing.T, f *officeFixture, _ string) {
			if err := os.WriteFile(filepath.Join(config(f), "plugins", "installed_plugins.json"), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"journal missing", func(t *testing.T, f *officeFixture, root string) {
			claudeRecord(t, config(f))
			if err := os.Remove(filepath.Join(root, journalName)); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"count failed", func(t *testing.T, f *officeFixture, root string) {
			claudeRecord(t, config(f))
			if err := os.WriteFile(filepath.Join(root, state.DatabaseName), []byte("damaged"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			callHook(t, svc, f.ctx, startup("not recorded", "startup"))
			generation := f.job.job.Generation
			test.change(t, f, root)
			f.job.calls = nil

			unlock, err := svc.lockSwitch(f.ctx, true)
			if err != nil {
				t.Fatal(err)
			}
			if err := svc.cleanup(f.ctx, generation); err != nil && test.name != "count failed" || len(f.job.calls) != 0 {
				t.Errorf("job run during another change = %v, calls %v", err, f.job.calls)
			}
			unlock()

			if err := svc.cleanup(f.ctx, generation); err != nil && test.name != "count failed" {
				t.Fatal(err)
			}
			if retired := len(f.job.calls) != 0; retired != test.retires {
				t.Errorf("retired = %t, calls %v", retired, f.job.calls)
			}
			if test.retires {
				requireState(t, svc, Off, "")
				requireNoOfficeFiles(t, root)
			}
		})
	}
}

// Each step leaves what a job killed right after it would leave.
func TestRetireCrashPoints(t *testing.T) {
	steps := []struct {
		name string
		run  func(svc *Service, ctx context.Context, root, generation string) error
	}{
		{"journal", func(svc *Service, _ context.Context, _, generation string) error {
			return svc.saveJournal(lifecycleJournal{Generation: generation, Stopping: true})
		}},
		{"purge", func(svc *Service, ctx context.Context, _, generation string) error { return svc.purge(ctx, generation) }},
		{"definition", func(svc *Service, ctx context.Context, _, generation string) error {
			job, err := svc.job(generation)
			if err != nil {
				return err
			}
			return job.Unregister(ctx)
		}},
		{"revocation", func(_ *Service, ctx context.Context, root, generation string) error {
			return state.RetireSetupRevocation(ctx, root, generation)
		}},
		{"install files", func(svc *Service, _ context.Context, _, _ string) error { return svc.removeInstallFiles() }},
		{"worker", func(svc *Service, _ context.Context, _, _ string) error {
			return svc.removePrivateFile(workerName, 0o700)
		}},
		{"switch", func(svc *Service, _ context.Context, _, _ string) error {
			return svc.removePrivateFile(journalName, 0o600)
		}},
	}
	for last, step := range steps {
		for _, action := range []string{"status", "enable", "disable", "retry", "job"} {
			if action == "job" && last >= 5 {
				continue // The program is gone.
			}
			t.Run(step.name+"/"+action, func(t *testing.T) {
				f, manager := orphanOfficeFixture(t)
				svc, root := orphanTestService(t, f, manager, recording.Claude, "cache")
				if _, err := svc.SetEnabled(f.ctx, true); err != nil {
					t.Fatal(err)
				}
				recordOfficeFixture(t, svc, f.ctx, "record")
				job := manager.jobs[len(manager.jobs)-1]
				for _, done := range steps[:last+1] {
					if err := done.run(svc, f.ctx, root, job.Generation); err != nil {
						t.Fatalf("%s: %v", done.name, err)
					}
				}
				var status Status
				var err error
				want := Off
				switch action {
				case "status":
					status, err = svc.Status(f.ctx)
					if last < 6 {
						want = Stopping
					}
				case "enable":
					want = On
					status, err = svc.SetEnabled(f.ctx, true)
				case "disable":
					status, err = svc.SetEnabled(f.ctx, false)
				case "retry":
					status, err = svc.RetryCleanup(f.ctx)
				case "job":
					err = svc.cleanup(f.ctx, job.Generation)
					if err == nil {
						status, err = svc.Status(f.ctx)
					}
				}
				if err != nil || status.Recording != want {
					t.Fatalf("status = %+v, %v; want %s", status, err, want)
				}
				loaded := manager.loaded[job.Label]
				switch {
				case want == On:
					if !loaded || manager.loadedConfig[job.Label].Generation == job.Generation {
						t.Errorf("enable did not replace the job: loaded %t", loaded)
					}
				case want == Off && last < 6:
					if loaded {
						t.Error("the job is still loaded")
					}
					requireNoOfficeFiles(t, root)
				}
			})
		}
	}
}

// Enabling can be killed after the job is loaded and before recording starts.
func TestInterruptedEnableRetiresOnlyWithoutADatabase(t *testing.T) {
	for _, test := range []struct {
		name, phase, database string
		bound, installed      bool
		retires               bool
	}{
		{name: "before the installation record", retires: true},
		{name: "before the commit", bound: true, retires: true},
		{name: "during the commit", bound: true, phase: "pending-prefix", retires: true},
		{name: "still installed", bound: true, installed: true},
		{name: "database remains", bound: true, database: state.DatabaseName},
		{name: "journal remains", bound: true, database: state.DatabaseName + "-journal"},
		{name: "write-ahead log remains", bound: true, database: state.DatabaseName + "-wal"},
		{name: "shared memory remains", bound: true, database: state.DatabaseName + "-shm"},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := f.service(t, recording.Claude, "cache")
			f.job.install = errors.New("killed")
			f.job.beforeInstall = func() {
				if err := svc.cleanup(f.ctx, f.job.job.Generation); err != nil || !slices.Equal(f.job.calls, []string{"install"}) {
					t.Errorf("job run while enabling = %v, calls %v", err, f.job.calls)
				}
			}
			if _, err := svc.SetEnabled(f.ctx, true); err == nil {
				t.Fatal("expected interrupted startup")
			}
			generation := f.job.job.Generation
			if test.bound {
				current, err := svc.install()
				if err != nil {
					t.Fatal(err)
				}
				if err := svc.saveBinding(generation, current); err != nil {
					t.Fatal(err)
				}
			}
			if test.phase != "" {
				writeInterruptedOffice(t, root, generation, test.phase)
			}
			if !test.installed {
				claudeRecord(t, filepath.Join(f.home, ".claude"))
			}
			database := filepath.Join(root, test.database)
			if test.database != "" {
				if err := os.WriteFile(database, []byte("rows"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			f.job.calls = nil
			if err := svc.cleanup(f.ctx, generation); err != nil {
				t.Fatal(err)
			}
			if test.retires {
				if !slices.Equal(f.job.calls, []string{"unregister", "bootout"}) {
					t.Errorf("job calls = %v", f.job.calls)
				}
				requireState(t, svc, Off, "")
				requireNoOfficeFiles(t, root)
				return
			}
			if journal, err := svc.journal(); err != nil || journal.Stopping || journal.Generation != generation || len(f.job.calls) != 0 {
				t.Errorf("journal = %+v, %v, job calls %v", journal, err, f.job.calls)
			}
			if test.database != "" {
				if got, err := os.ReadFile(database); err != nil || string(got) != "rows" {
					t.Errorf("remaining file = %q, %v", got, err)
				}
			}
		})
	}
}

func TestFailedFinalBootoutIsRepairedByTheNextEnable(t *testing.T) {
	f, manager := orphanOfficeFixture(t)
	svc, root := orphanTestService(t, f, manager, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	job := manager.jobs[len(manager.jobs)-1]
	removeBinding(t, root)
	manager.failBootout = true
	if err := svc.cleanup(f.ctx, job.Generation); err == nil || !manager.loaded[job.Label] {
		t.Fatalf("cleanup hid the failed bootout: %v", err)
	}
	requireState(t, svc, Off, "")
	manager.failBootout = false
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || status.Recording != On || manager.loadedConfig[job.Label].Generation == job.Generation {
		t.Errorf("enable = %+v, %v", status, err)
	}
}

func TestDamagedInstallFilesNeverBlockTheSwitch(t *testing.T) {
	f := newFixture(t)
	target := filepath.Join(t.TempDir(), "unrelated")
	if err := os.WriteFile(target, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, damage := range map[string]func(path string) error{
		"shared mode": func(path string) error { return os.Chmod(path, 0o644) },
		"symlink":     func(path string) error { return errors.Join(os.Remove(path), os.Symlink(target, path)) },
		"hard link":   func(path string) error { return os.Link(path, path+".extra") },
		"contents":    func(path string) error { return os.WriteFile(path, []byte(`{"version":1}`), 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			svc, root := enabled(t, f, recording.Claude)
			path := filepath.Join(root, bindingName)
			for _, resume := range []bool{true, false} {
				if err := errors.Join(damage(path), os.WriteFile(filepath.Join(root, ".office-123"), []byte("copy"), 0o700)); err != nil {
					t.Fatal(err)
				}
				requireState(t, svc, Paused, ReasonNotConfirmed)
				want := Off
				if resume {
					want = On
				}
				if status, err := svc.SetEnabled(f.ctx, resume); err != nil || status.Recording != want {
					t.Errorf("switch to %t = %+v, %v", resume, status, err)
				}
				_ = os.Remove(path + ".extra")
			}
			requireNoOfficeFiles(t, root)
			if got, err := os.ReadFile(target); err != nil || string(got) != "keep" {
				t.Errorf("a linked file changed: %q, %v", got, err)
			}
		})
	}
}

func TestBlockedCheckDoesNotStopTurningOff(t *testing.T) {
	f, manager := orphanOfficeFixture(t)
	svc, _ := orphanTestService(t, f, manager, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	checking := *svc
	checking.newJob = func(cfg schedule.Config) (cleanupJob, error) {
		cfg.Platform = "darwin"
		cfg.Run = func(context.Context, string, ...string) (string, error) {
			close(entered)
			<-release
			return "", errors.New("late reply")
		}
		return schedule.New(cfg)
	}
	result := make(chan CleanupCheck, 1)
	go func() { result <- checking.CheckCleanup(f.ctx) }()
	select {
	case <-entered:
	case got := <-result:
		t.Fatalf("the check returned %q before asking the manager", got)
	case <-time.After(5 * time.Second):
		t.Fatal("the check did not ask the manager")
	}
	if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Recording != Off {
		t.Errorf("turning off during a check = %+v, %v", status, err)
	}
	close(release)
	if got := <-result; got != CheckUnknown {
		t.Errorf("check of a removed job = %q", got)
	}
}

func TestCheckCleanupReportsTheJob(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	if got := svc.CheckCleanup(f.ctx); got != CheckUnknown || len(f.job.calls) != 0 {
		t.Errorf("check while off = %q, calls %v", got, f.job.calls)
	}
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		err  error
		want CleanupCheck
	}{
		{nil, CheckOK},
		{errors.New("cleanup timer is inactive"), CheckFailed},
		{fmt.Errorf("print: %w", schedule.ErrUnverified), CheckUnknown},
		{fmt.Errorf("folder: %w", schedule.ErrUnsafeFolder), CheckUnknown},
		{fmt.Errorf("%w: %w", schedule.ErrUnsafeFolder, os.ErrPermission), CheckFailed},
		{context.DeadlineExceeded, CheckUnknown},
	} {
		f.job.verify = test.err
		if got := svc.CheckCleanup(f.ctx); got != test.want {
			t.Errorf("check with %v = %q, want %q", test.err, got, test.want)
		}
	}
	f.job.verify = nil
	removeBinding(t, root)
	if got := svc.CheckCleanup(f.ctx); got != CheckOK {
		t.Errorf("check while paused = %q", got)
	}
}

func TestCheckRefreshesAnOutdatedWorker(t *testing.T) {
	script := func(version, comment string) string {
		return "#!/bin/sh\necho '" + version + "'\n# " + comment + "\n"
	}
	for _, test := range []struct {
		name, worker, version string
		busy, refreshed       bool
	}{
		{"older worker", script("v2.9.12", "old"), "v3.0.0", false, true},
		{"same version, other content", script("v3.0.0", "old"), "v3.0.0", false, true},
		{"newer worker", script("v3.0.1", "newer"), "v3.0.0", false, false},
		{"unreadable version", script("development", "old"), "v3.0.0", false, true},
		{"broken worker", "#!/bin/sh\nexit 3\n", "v3.0.0", false, true},
		{"development build", script("v3.0.0", "newer"), "development", false, false},
		{"missing worker", "", "v3.0.0", false, true},
		{"silent worker", "#!/bin/sh\nexec sleep 20\n", "v3.0.0", false, false},
		{"another change running", script("v2.9.12", "old"), "v3.0.0", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Claude)
			svc.version = test.version
			current := filepath.Join(f.home, "current crew")
			if err := os.WriteFile(current, []byte(script(test.version, "current")), 0o700); err != nil {
				t.Fatal(err)
			}
			svc.executable = func() (string, error) { return current, nil }
			worker := filepath.Join(root, workerName)
			if err := os.WriteFile(worker, []byte(test.worker), 0o700); err != nil {
				t.Fatal(err)
			}
			if test.worker == "" {
				if err := os.Remove(worker); err != nil {
					t.Fatal(err)
				}
			}
			if test.busy {
				unlock, err := svc.lockSwitch(f.ctx, true)
				if err != nil {
					t.Fatal(err)
				}
				defer unlock()
			}
			svc.CheckCleanup(f.ctx)
			want := test.worker
			if test.refreshed {
				want = script(test.version, "current")
			}
			if got, err := os.ReadFile(worker); err != nil || string(got) != want {
				t.Errorf("worker = %q, %v", got, err)
			}
		})
	}
}

// A worker beside a first save that was cut short would block every switch.
func TestCheckLeavesAnInterruptedEnableAlone(t *testing.T) {
	for _, phase := range []string{"empty", "generation", "key", "complete"} {
		for name, change := range map[string]func(*Service, string) (Status, error){
			"enable":  func(s *Service, _ string) (Status, error) { return s.SetEnabled(t.Context(), true) },
			"retry":   func(s *Service, _ string) (Status, error) { return s.RetryCleanup(t.Context()) },
			"disable": func(s *Service, _ string) (Status, error) { return s.SetEnabled(t.Context(), false) },
			"hourly job": func(s *Service, generation string) (Status, error) {
				if err := s.cleanup(t.Context(), generation); err != nil {
					return Status{}, err
				}
				return s.Status(t.Context())
			},
		} {
			t.Run(phase+"/"+name, func(t *testing.T) {
				f := newFixture(t)
				svc, root := f.service(t, recording.Codex, "cache")
				generation := writeInitialOfficeScratch(t, svc, root, phase)
				requireState(t, svc, Stopping, "")
				svc.CheckCleanup(f.ctx)
				if _, err := os.Lstat(filepath.Join(root, workerName)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("the check installed the worker: %v", err)
				}
				want := Off
				if name == "enable" {
					want = On
				}
				if status, err := change(svc, generation); err != nil || status.Recording != want {
					t.Errorf("%s = %+v, %v", name, status, err)
				}
				if status, err := svc.SetEnabled(f.ctx, true); err != nil || status.Recording != On {
					t.Errorf("enable afterwards = %+v, %v", status, err)
				}
			})
		}
	}
}
