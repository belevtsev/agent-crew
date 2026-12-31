package office

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

func requireState(t *testing.T, svc *Service, recording Recording, reason Reason) {
	t.Helper()
	status, err := svc.Status(t.Context())
	on, off := recording == On, recording == Off
	if status.Recording != recording || status.Reason != reason || status.Enabled != on || status.CleanupConfirmed != (on || off) ||
		(err != nil && recording != Unknown) {
		t.Errorf("status = %+v, %v; want %s / %q", status, err, recording, reason)
	}
}

// enabled turns recording on and records one session.
func enabled(t *testing.T, f *officeFixture, client recording.Client) (*Service, string) {
	t.Helper()
	svc, root := f.service(t, client, "cache")
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled {
		t.Fatalf("enable = %+v, %v", status, err)
	}
	return svc, root
}

const (
	firstInstall  = "2026-12-31T09:18:09.182Z"
	secondInstall = "2026-12-31T09:18:18.922Z"
	thirdInstall  = "2026-12-31T09:20:35.912Z"
)

func TestClaudeInstallIdentity(t *testing.T) {
	user, project := claudeInstall{"user", firstInstall}, claudeInstall{"project", secondInstall}
	again := claudeInstall{"user", thirdInstall}
	list := func(entries ...claudeInstall) func(*testing.T, string) {
		return func(t *testing.T, config string) { claudeRecord(t, config, entries...) }
	}
	write := func(contents string) func(*testing.T, string) {
		return func(t *testing.T, config string) {
			if err := os.WriteFile(filepath.Join(config, "plugins", "installed_plugins.json"), []byte(contents), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	remove := func(t *testing.T, config string) {
		if err := os.Remove(filepath.Join(config, "plugins", "installed_plugins.json")); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		name   string
		before []claudeInstall
		change func(*testing.T, string)
		want   Recording
		reason Reason
	}{
		{"unchanged", []claudeInstall{user}, list(user), On, ""},
		{"updated in place", []claudeInstall{user}, write(`{"version":2,"plugins":{"other@x":[{}],"agent-crew@agent-crew":[{"scope":"user","version":"2.3.1","installedAt":"` + firstInstall + `","lastUpdated":"` + thirdInstall + `"}]}}`), On, ""},
		{"reinstalled with kept data", []claudeInstall{user}, list(again), Paused, ReasonInstallChanged},
		{"uninstalled", []claudeInstall{user}, list(), Paused, ReasonPluginRemoved},
		{"record missing", []claudeInstall{user}, remove, Paused, ReasonPluginRemoved},
		{"second project added", []claudeInstall{user}, list(user, project), On, ""},
		{"user scope removed", []claudeInstall{user, project}, list(project), On, ""},
		{"user scope reinstalled", []claudeInstall{user, project}, list(project, again), Paused, ReasonInstallChanged},
		{"both scopes removed", []claudeInstall{user, project}, list(), Paused, ReasonPluginRemoved},
		{"damaged record", []claudeInstall{user}, write(`{"version":2,"plugins":{`), Paused, ReasonInstallUnverified},
		{"new format", []claudeInstall{user}, write(`{"version":3,"plugins":{}}`), Paused, ReasonInstallUnverified},
		{"no plugin list", []claudeInstall{user}, write(`{"version":2}`), Paused, ReasonInstallUnverified},
		{"entry without a time", []claudeInstall{user}, write(`{"version":2,"plugins":{"agent-crew@agent-crew":[{"scope":"user"}]}}`), Paused, ReasonInstallUnverified},
		{"oversized record", []claudeInstall{user}, write(`{"version":2,"plugins":{}}` + strings.Repeat(" ", 1<<20)), Paused, ReasonInstallUnverified},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture(t)
			config := filepath.Join(f.home, ".claude")
			claudeRecord(t, config, test.before...)
			// The program stays in the marketplace folder in every case.
			svc, _ := enabled(t, f, recording.Claude)
			test.change(t, config)
			requireState(t, svc, test.want, test.reason)
		})
	}
}

func TestClaudeConfigFolderComesFromThePluginData(t *testing.T) {
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	config, link := filepath.Join(folder, "custom config"), filepath.Join(folder, "link")
	claudeRecord(t, config, claudeInstall{"user", firstInstall})
	if err := os.Symlink(config, link); err != nil {
		t.Fatal(err)
	}
	find := func(data string) (install, error) {
		t.Setenv("CLAUDE_PLUGIN_DATA", data)
		return findInstall(recording.Claude, nil)
	}
	for _, base := range []string{config, link} {
		got, err := find(filepath.Join(base, "plugins", "data", "agent-crew-agent-crew"))
		if err != nil || got.Config != config || len(got.Claude) != 1 || got.Claude[0] != (claudeInstall{"user", firstInstall}) {
			t.Errorf("install through %s = %+v, %v", base, got, err)
		}
	}
	for _, data := range []string{"", "plugins/data/agent-crew-agent-crew", filepath.Join(config, "plugins", "data", "agent-crew-inline"), config} {
		if got, err := find(data); err == nil || errors.Is(err, errPluginRemoved) {
			t.Errorf("data folder %q = %+v, %v", data, got, err)
		}
	}
}

func TestCodexInstallIdentity(t *testing.T) {
	f := newFixture(t)
	versions := filepath.Join(f.home, ".codex", "plugins", "cache", "agent-crew", "agent-crew")
	program := func(version string) string { return filepath.Join(versions, version, "bin", "crew") }
	add := func(version string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(program(version)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	replaced := 0
	// Keep the old folder, so that its inode is not used again.
	drop := func() {
		t.Helper()
		replaced++
		if err := os.Rename(versions, filepath.Join(f.home, strings.Repeat("old", replaced))); err != nil {
			t.Fatal(err)
		}
	}
	svc, _ := f.service(t, recording.Codex, "cache")
	running := program("2.3.0")
	svc.install = func() (install, error) {
		return findInstall(recording.Codex, func() (string, error) { return running, nil })
	}
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	requireState(t, svc, On, "")

	add("2.3.1")
	if err := os.RemoveAll(filepath.Join(versions, "2.3.0")); err != nil {
		t.Fatal(err)
	}
	requireState(t, svc, On, "") // An open session still runs 2.3.0.
	running = program("2.3.1")
	requireState(t, svc, On, "")

	drop()
	requireState(t, svc, Paused, ReasonPluginRemoved)
	add("2.3.1")
	requireState(t, svc, Paused, ReasonInstallChanged)
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || status.Recording != On {
		t.Errorf("resume = %+v, %v", status, err)
	}
	drop()
	add("2.3.1") // Codex replaces the folder when the same version is added again.
	requireState(t, svc, Paused, ReasonInstallChanged)

	running = filepath.Join(f.home, "development", "crew")
	requireState(t, svc, Paused, ReasonInstallUnverified)
}

// macOS can give the same folder another device number after a restart.
func TestCodexInstallIgnoresTheDeviceNumber(t *testing.T) {
	for _, test := range []struct {
		field   string
		want    Recording
		reason  Reason
		retires bool
	}{
		{"device", On, "", false},
		{"inode", Paused, ReasonInstallChanged, true},
		{"born_ns", Paused, ReasonInstallChanged, true},
	} {
		t.Run(test.field, func(t *testing.T) {
			f := newFixture(t)
			svc, root := enabled(t, f, recording.Codex)
			path := filepath.Join(root, bindingName)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			saved, found := strings.CutSuffix(string(raw), "}}")
			if !found {
				t.Fatalf("unexpected installation record %s", raw)
			}
			// The last of two equal keys counts.
			if err := os.WriteFile(path, []byte(saved+`,"`+test.field+`":1}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			requireState(t, svc, test.want, test.reason)
			f.job.calls = nil
			if err := svc.cleanup(f.ctx, f.job.job.Generation); err != nil {
				t.Fatal(err)
			}
			if retired := len(f.job.calls) != 0; retired != test.retires {
				t.Errorf("retired = %t, calls %v", retired, f.job.calls)
			}
		})
	}
}

func TestOneProfileRecordsAtATime(t *testing.T) {
	f := newFixture(t)
	first, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, first, f.ctx, "record")
	other := filepath.Join(f.home, "other profile")
	claudeRecord(t, other, claudeInstall{"user", firstInstall})
	second, _ := f.service(t, recording.Claude, "cache")
	second.install = func() (install, error) { return installAt(recording.Claude, other) }
	requireState(t, second, Paused, ReasonOtherProfile)
	if status, err := second.SetEnabled(f.ctx, true); err != nil || status.Recording != On {
		t.Fatalf("resume from another profile = %+v, %v", status, err)
	}
	requireState(t, second, On, "")
	requireState(t, first, Paused, ReasonOtherProfile)
	requireRowsOnDisk(t, root, 1)
}

func TestEnableRefusesWithoutAConfirmedProfile(t *testing.T) {
	for reason, change := range map[Reason]func(*Service){
		ReasonHomeMismatch:      func(s *Service) { s.accountHome = func() (string, error) { return t.TempDir(), nil } },
		ReasonPluginRemoved:     func(s *Service) { s.install = func() (install, error) { return install{}, errPluginRemoved } },
		ReasonInstallUnverified: func(s *Service) { s.install = func() (install, error) { return install{}, errors.New("private path") } },
	} {
		t.Run(string(reason), func(t *testing.T) {
			f := newFixture(t)
			svc, root := f.service(t, recording.Claude, "cache")
			change(svc)
			status, err := svc.SetEnabled(f.ctx, true)
			if err == nil || status.Recording != Off || status.Reason != reason || !status.CleanupConfirmed {
				t.Errorf("enable = %+v, %v", status, err)
			}
			if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) || len(f.job.calls) != 0 {
				t.Errorf("a refused enable changed something: %v, %v", err, f.job.calls)
			}
			requireState(t, svc, Off, "")
		})
	}
}

// The hourly job compares its folder as text with the account's own home.
func TestEnableRefusesAnotherSpellingOfTheHome(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	parent := filepath.Join(t.TempDir(), "parent")
	if err := os.Symlink(filepath.Dir(f.home), parent); err != nil {
		t.Fatal(err)
	}
	account := svc.home
	svc.home = filepath.Join(parent, filepath.Base(account))
	svc.root = filepath.Join(svc.home, ".local", "state", "agent-crew-office", "claude")
	status, err := svc.SetEnabled(f.ctx, true)
	if err == nil || status.Recording != Off || status.Reason != ReasonHomeMismatch {
		t.Errorf("enable = %+v, %v", status, err)
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) || len(f.job.calls) != 0 {
		t.Errorf("a refused enable changed something: %v, %v", err, f.job.calls)
	}
	// The account database can hold a path that is not clean.
	svc.accountHome = func() (string, error) { return svc.home + "/", nil }
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || status.Recording != On {
		t.Errorf("enable with the same spelling = %+v, %v", status, err)
	}
}

// The home folder can also be reached under the data volume's path.
func TestAnotherSpellingOfTheHomeCanTurnOff(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS data volume")
	}
	for name, stop := range map[string]func(*Service) (Status, error){
		"disable": func(s *Service) (Status, error) { return s.SetEnabled(t.Context(), false) },
		"retry": func(s *Service) (Status, error) {
			journal, err := s.journal()
			if err != nil {
				return Status{}, err
			}
			journal.Stopping = true
			if err := s.saveJournal(journal); err != nil {
				return Status{}, err
			}
			return s.RetryCleanup(t.Context())
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, manager := orphanOfficeFixture(t)
			account := f.home
			f.home = filepath.Join("/System/Volumes/Data", account)
			manager.root = f.home
			svc, root := orphanTestService(t, f, manager, recording.Claude, "cache")
			if !sameFolder(account, f.home) {
				t.Skip("the temporary folder is not on the data volume")
			}
			if _, err := svc.SetEnabled(f.ctx, true); err != nil {
				t.Fatal(err)
			}
			recordOfficeFixture(t, svc, f.ctx, "record")
			svc.accountHome = func() (string, error) { return account, nil }
			if _, err := svc.SetEnabled(f.ctx, true); ReasonFor(err) != ReasonHomeMismatch {
				t.Errorf("enable again = %v", err)
			}
			requireRowsOnDisk(t, root, 1)
			if status, err := stop(svc); err != nil || status.Recording != Off {
				t.Errorf("%s = %+v, %v", name, status, err)
			}
			requireNoOfficeFiles(t, root)
			if _, err := os.Lstat(manager.path("com.belevtsev.agent-crew.office.claude")); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the job's definition remains: %v", err)
			}
		})
	}
}

// launchd can take the home folder from the account database as it is written.
func TestHourlyJobAcceptsATrailingSlashInTheHome(t *testing.T) {
	f := newFixture(t)
	svc, root := enabled(t, f, recording.Claude)
	recordOfficeFixture(t, svc, f.ctx, "record")
	t.Setenv("HOME", f.home+"/")
	if err := Cleanup(f.ctx, root, f.job.job.Generation); err != nil {
		t.Errorf("cleanup = %v", err)
	}
	requireRowsOnDisk(t, root, 1)
	if journal, err := svc.journal(); err != nil || journal.Stopping || journal.Generation != f.job.job.Generation {
		t.Errorf("journal = %+v, %v", journal, err)
	}
}

func TestAccountHomeIgnoresTheEnvironment(t *testing.T) {
	want, err := lookupHome()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	if got, err := lookupHome(); err != nil || got != want || !filepath.IsAbs(got) {
		t.Errorf("account home = %q, %v; want %q", got, err, want)
	}
}
