package schedule

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const label = "io.agent-crew.visualizer.test"

var (
	errFakeUnavailable = errors.New("connection failed")
	errFakeStartAck    = errors.New("activation acknowledgement lost")
	errFakeStop        = errors.New("stop failed")
)

type fakeManager struct {
	calls                                      int
	dir, foreign                               string
	timerActive                                bool
	unavailable, loseStart, loseStop, failStop bool
	mutations                                  []string
	beforePrint                                func()
	loadedArguments                            []string
	alterLoaded                                func([]string) []string
	alterPrint                                 func(string) string
}

func (f *fakeManager) run(_ context.Context, program string, args ...string) (string, error) {
	f.calls++
	if f.unavailable {
		return "no user manager", errFakeUnavailable
	}
	if program != "/bin/launchctl" {
		return "", errors.New("unexpected launchctl executable")
	}
	switch args[0] {
	case "print-disabled":
		return "disabled services = {\n}\n", nil
	case "print":
		if fn := f.beforePrint; fn != nil {
			f.beforePrint = nil
			defer fn()
		}
		if !f.timerActive && f.foreign == "" {
			return "Could not find service \"" + label + "\" in domain for user gui: 501\n", errors.New("not found")
		}
		path := filepath.Join(f.dir, label+".plist")
		if f.foreign != "" {
			path = f.foreign
		}
		printed := fakeLaunchdPrint(args[1], path, f.loadedArguments)
		if f.alterPrint != nil {
			printed = f.alterPrint(printed)
		}
		return printed, nil
	case "bootstrap":
		plist, err := os.ReadFile(args[2])
		if err != nil {
			return "", err
		}
		var job struct {
			Arguments []string `xml:"dict>array>string"`
		}
		if err := xml.Unmarshal(plist, &job); err != nil {
			return "", err
		}
		f.loadedArguments = job.Arguments
		if f.alterLoaded != nil {
			f.loadedArguments = f.alterLoaded(f.loadedArguments)
		}
		f.mutations = append(f.mutations, args[0])
		f.timerActive = true
		if f.loseStart {
			return "", errFakeStartAck
		}
		return "", nil
	case "bootout":
		f.mutations = append(f.mutations, args[0])
		if f.failStop {
			return "", errFakeStop
		}
		f.timerActive = false
		if f.loseStop {
			return "", errors.New("bootout acknowledgement lost")
		}
		return "", nil
	}
	return "", errors.New("unexpected manager command")
}

func fakeLaunchdPrint(service, path string, args []string) string {
	var program string
	if len(args) != 0 {
		program = args[0]
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s = {\n\tactive count = 0\n\tpath = %s\n\ttype = LaunchAgent\n\tstate = not running\n\n\tprogram = %s\n\targuments = {\n", service, path, program)
	for _, arg := range args {
		fmt.Fprintf(&out, "\t\t%s\n", arg)
	}
	out.WriteString("\t}\n\n")
	out.WriteString(strings.ReplaceAll(launchdPrintTail, "LABEL", service[strings.LastIndex(service, "/")+1:]))
	return out.String()
}

// launchdPrintTail follows the layout that `launchctl print` gave on macOS 27
// for a LaunchAgent with StartCalendarInterval. Event triggers open with "=> {".
const launchdPrintTail = "\tinherited environment = {\n" +
	"\t\tSSH_AUTH_SOCK => /var/run/com.apple.launchd.fixture/Listeners\n" +
	"\t}\n\n" +
	"\tdefault environment = {\n" +
	"\t\tPATH => /usr/bin:/bin:/usr/sbin:/sbin\n" +
	"\t}\n\n" +
	"\tenvironment = {\n" +
	"\t\tXPC_SERVICE_NAME => LABEL\n" +
	"\t}\n\n" +
	"\tdomain = gui/501 [100002]\n" +
	"\tasid = 100002\n" +
	"\tminimum runtime = 10\n" +
	"\texit timeout = 5\n" +
	"\truns = 1\n" +
	"\tlast exit code = 0\n\n" +
	"\tevent triggers = {\n" +
	"\t\tLABEL.268435470 => {\n" +
	"\t\t\tkeepalive = 0\n" +
	"\t\t\tservice = LABEL\n" +
	"\t\t\tstream = com.apple.launchd.calendarinterval\n" +
	"\t\t\tmonitor = com.apple.UserEventAgent-Aqua\n" +
	"\t\t\tdescriptor = {\n" +
	"\t\t\t\t\"Minute\" => 0\n" +
	"\t\t\t}\n" +
	"\t\t}\n" +
	"\t}\n\n" +
	"\tevent channels = {\n" +
	"\t\t\"com.apple.launchd.calendarinterval\" = {\n" +
	"\t\t\tport = 0xb0563\n" +
	"\t\t\tactive = 0\n" +
	"\t\t\tmanaged = 1\n" +
	"\t\t}\n" +
	"\t}\n\n" +
	"\tresource coalition = {\n" +
	"\t\tID = 12459\n" +
	"\t\tname = LABEL\n" +
	"\t}\n\n" +
	"\tspawn type = background (5)\n" +
	"\tjetsam priority = 40\n" +
	"\tjetsam memory limit (active, soft) = 30 MB\n" +
	"\tcpumon = default\n\n" +
	"\tproperties = runatload | inferred program\n" +
	"}\n"

func fixture(t *testing.T) (Config, *fakeManager, []string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		Root:       filepath.Join(home, `recordings & <test> "%seq% $TOKEN \ files`),
		Binary:     filepath.Join(home, `binary with %space $HOME`),
		Generation: "another-generation-42",
		Label:      label,
		Platform:   "darwin",
		HomeDir:    home,
	}
	if err := os.WriteFile(cfg.Binary, []byte("test binary"), 0o700); err != nil {
		t.Fatal(err)
	}
	uid := 501
	cfg.UID = &uid
	manager := &fakeManager{dir: filepath.Join(home, "Library", "LaunchAgents")}
	cfg.Run = manager.run
	return cfg, manager, []string{filepath.Join(manager.dir, label+".plist")}
}

func requireScheduler(t *testing.T, cfg Config) *Scheduler {
	t.Helper()
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func requireAbsent(t *testing.T, paths []string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("expected absent artifact %s, got %v", path, err)
		}
	}
}

func TestInstallVerifyAndRemove(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t)
	s := requireScheduler(t, cfg)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	if !manager.timerActive {
		t.Fatal("install did not activate the hourly job")
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	checkLaunchAgent(t, files[0], cfg)
	unrelated := filepath.Join(manager.dir, "unrelated")
	if err := os.WriteFile(unrelated, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	mutations := len(manager.mutations)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	if len(manager.mutations) != mutations {
		t.Fatal("install retried an active schedule")
	}
	manager.loseStop = true
	if err := s.Remove(ctx); err != nil {
		t.Fatal(err)
	}
	if manager.timerActive {
		t.Fatal("remove left a managed job running")
	}
	requireAbsent(t, files)
	mutations = len(manager.mutations)
	if err := s.Remove(ctx); err != nil {
		t.Fatal(err)
	}
	if len(manager.mutations) != mutations {
		t.Fatal("remove retried an absent schedule")
	}
	if data, err := os.ReadFile(unrelated); err != nil || string(data) != "keep" {
		t.Fatalf("remove disturbed unrelated file: %s, %v", data, err)
	}
}

func checkLaunchAgent(t *testing.T, path string, cfg Config) {
	t.Helper()
	plist := readFile(t, path)
	var document struct {
		Strings   []string `xml:"dict>string"`
		Arguments []string `xml:"dict>array>string"`
	}
	if err := xml.Unmarshal([]byte(plist), &document); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(document.Strings, []string{cfg.Label}) ||
		!slices.Equal(document.Arguments, []string{cfg.Binary, "cleanup", "--root", cfg.Root, "--generation", cfg.Generation}) {
		t.Fatalf("unexpected launchd invocation: %#v", document)
	}
	if !strings.Contains(plist, "<key>StartCalendarInterval</key>") ||
		!strings.Contains(plist, "<key>Minute</key><integer>0</integer>") ||
		!strings.Contains(plist, "<key>RunAtLoad</key><true/>") {
		t.Fatalf("launchd job is missing hourly or login execution: %s", plist)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCollisionPreservesUnrelatedEntries(t *testing.T) {
	for _, kind := range []string{"file", "symlink", "directory", "runtime", "different generation"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			cfg, manager, files := fixture(t)
			target := filepath.Join(cfg.HomeDir, "unrelated")
			if err := os.WriteFile(target, []byte("independent"), 0o600); err != nil {
				t.Fatal(err)
			}
			folder := manager.dir
			if kind == "directory" {
				folder = filepath.Dir(folder)
			}
			if err := os.MkdirAll(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			var err error
			switch kind {
			case "file":
				err = os.WriteFile(files[0], []byte("unrelated job"), 0o600)
			case "symlink":
				err = os.Symlink(target, files[0])
			case "directory":
				err = os.Symlink(cfg.HomeDir, manager.dir)
			case "runtime":
				manager.foreign = "/Library/LaunchAgents/" + cfg.Label + ".plist"
			case "different generation":
				if err := requireScheduler(t, cfg).Install(ctx); err != nil {
					t.Fatal(err)
				}
				cfg.Generation = "a-distinct-generation"
			}
			if err != nil {
				t.Fatal(err)
			}
			mutations := len(manager.mutations)
			s := requireScheduler(t, cfg)
			if err := s.Install(ctx); err == nil {
				t.Fatal("install accepted a foreign job or path")
			}
			if kind != "runtime" {
				if err := s.Remove(ctx); err == nil {
					t.Fatal("remove accepted a foreign job or path")
				}
			}
			if len(manager.mutations) != mutations {
				t.Fatal("collision triggered a manager mutation")
			}
			if data := readFile(t, target); data != "independent" {
				t.Fatalf("foreign entry changed: %s", data)
			}
		})
	}
}

func TestInstallRollsBackLostActivationAcknowledgement(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t)
	s := requireScheduler(t, cfg)
	manager.loseStart = true
	if err := s.Install(ctx); !errors.Is(err, errFakeStartAck) {
		t.Fatalf("wanted the activation error, got %v", err)
	}
	if manager.timerActive {
		t.Fatal("rollback left a running job")
	}
	requireAbsent(t, files)
	manager.loseStart = false
	if err := s.Install(ctx); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
}

func TestRecoveryPreservesOwnershipWhenRollbackCannotStopJob(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t)
	s := requireScheduler(t, cfg)
	manager.loseStart = true
	manager.failStop = true
	if err := s.Install(ctx); !errors.Is(err, errFakeStartAck) || !errors.Is(err, errFakeStop) {
		t.Fatalf("wanted the activation and recovery errors, got %v", err)
	}
	for _, path := range files {
		if _, err := os.Lstat(path); err != nil {
			t.Fatalf("rollback lost ownership evidence at %s: %v", path, err)
		}
	}
	manager.failStop = false
	if err := s.Remove(ctx); err != nil {
		t.Fatalf("recovery removal failed: %v", err)
	}
	requireAbsent(t, files)
}

func TestVerifyRejectsDriftAndInstallRepairsMissingDefinition(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t)
	s := requireScheduler(t, cfg)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err == nil {
		t.Fatal("verification accepted a schedule missing its definition")
	}
	if err := s.Install(ctx); err != nil {
		t.Fatalf("retry did not restore the missing definition: %v", err)
	}
	edited := readFile(t, files[0]) + "<!-- edited -->"
	if err := os.WriteFile(files[0], []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err == nil {
		t.Fatal("verification accepted an edited definition")
	}
	if err := s.Remove(ctx); err == nil {
		t.Fatal("remove accepted an edited definition")
	}
	if !manager.timerActive {
		t.Fatal("remove stopped the job of an edited definition")
	}
	if readFile(t, files[0]) != edited {
		t.Fatal("remove changed an edited definition")
	}
}

func TestUnavailableManagerDoesNotInstallFiles(t *testing.T) {
	cfg, manager, files := fixture(t)
	manager.unavailable = true
	s := requireScheduler(t, cfg)
	if err := s.Install(context.Background()); !errors.Is(err, errFakeUnavailable) || strings.Contains(err.Error(), "no user manager") {
		t.Fatalf("wanted a useful user-manager error, got %v", err)
	}
	requireAbsent(t, files)
}

func TestRejectsUnsafeConfiguration(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"relative root":        func(c *Config) { c.Root = "relative/path" },
		"filesystem root":      func(c *Config) { c.Root = "/" },
		"binary newline":       func(c *Config) { c.Binary += "\nmore" },
		"label traversal":      func(c *Config) { c.Label = "../job" },
		"label switch":         func(c *Config) { c.Label = "-job" },
		"generation control":   func(c *Config) { c.Generation = "first\x00second" },
		"unsupported platform": func(c *Config) { c.Platform = "linux" },
	} {
		t.Run(name, func(t *testing.T) {
			cfg, _, _ := fixture(t)
			change(&cfg)
			if _, err := New(cfg); err == nil {
				t.Fatal("accepted unsafe scheduler configuration")
			}
		})
	}
}

func TestRemoveAbsentScheduleIsHarmless(t *testing.T) {
	cfg, manager, files := fixture(t)
	manager.unavailable = true
	if err := requireScheduler(t, cfg).Remove(context.Background()); err != nil {
		t.Fatalf("absent schedule removal failed: %v", err)
	}
	if manager.calls != 0 {
		t.Fatal("removing a never-installed schedule contacted the manager")
	}
	requireAbsent(t, files)
}

func TestInstallPreservesAConcurrentFile(t *testing.T) {
	cfg, manager, files := fixture(t)
	if err := os.MkdirAll(manager.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	manager.beforePrint = func() {
		if err := os.WriteFile(files[0], []byte("unrelated job"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := requireScheduler(t, cfg).Install(context.Background()); err == nil {
		t.Fatal("install did not report a competing write")
	}
	if got := readFile(t, files[0]); got != "unrelated job" {
		t.Errorf("install changed the competing file: %q", got)
	}
	if entries, err := os.ReadDir(manager.dir); err != nil || len(entries) != 1 {
		t.Errorf("install left its own files: %v, %v", entries, err)
	}
	if len(manager.mutations) != 0 {
		t.Fatal("file collision triggered a manager mutation")
	}
}

func TestInstallRejectsMissingExecutable(t *testing.T) {
	cfg, manager, files := fixture(t)
	if err := os.Remove(cfg.Binary); err != nil {
		t.Fatal(err)
	}
	if err := requireScheduler(t, cfg).Install(context.Background()); err == nil {
		t.Fatal("install accepted a missing cleanup executable")
	}
	requireAbsent(t, files)
	if len(manager.mutations) != 0 {
		t.Fatal("missing cleanup executable triggered a manager mutation")
	}
}

// holdInstall starts an install and returns while it holds the folder lock in
// the manager. Close resume to let it finish, then read its result.
func holdInstall(t *testing.T) (s *Scheduler, files []string, resume chan struct{}, result chan error) {
	t.Helper()
	cfg, manager, files := fixture(t)
	var calls sync.Mutex // The race detector does not see the folder lock.
	entered := make(chan struct{})
	resume = make(chan struct{})
	result = make(chan error, 1)
	cfg.Run = func(ctx context.Context, program string, args ...string) (string, error) {
		select {
		case <-entered:
		default:
			close(entered)
		}
		select {
		case <-resume:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		calls.Lock()
		defer calls.Unlock()
		return manager.run(ctx, program, args...)
	}
	s = requireScheduler(t, cfg)
	go func() { result <- s.Install(context.Background()) }()
	select {
	case <-entered:
	case err := <-result:
		t.Fatalf("install exited before entering the manager: %v", err)
	}
	return s, files, resume, result
}

func TestConcurrentRemovalWaitsForInstall(t *testing.T) {
	s, files, resume, result := holdInstall(t)
	removed := make(chan error, 1)
	go func() { removed <- s.Remove(context.Background()) }()
	select {
	case err := <-removed:
		t.Errorf("removal did not wait for the install: %v", err)
		removed <- err
	case <-time.After(100 * time.Millisecond):
	}
	close(resume)
	if err := <-result; err != nil {
		t.Fatalf("install failed: %v", err)
	}
	if err := <-removed; err != nil {
		t.Fatalf("removal failed after waiting: %v", err)
	}
	requireAbsent(t, files)
}

func TestConcurrentRemovalReportsBusyDuringInstall(t *testing.T) {
	s, files, resume, result := holdInstall(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := s.Remove(ctx)
	close(resume)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "lock scheduler directory") {
		t.Errorf("concurrent removal did not report a busy scheduler: %v", err)
	}
	if err := <-result; err != nil {
		t.Fatalf("install failed: %v", err)
	}
	if err := s.Remove(context.Background()); err != nil {
		t.Fatalf("removal retry failed: %v", err)
	}
	requireAbsent(t, files)
}

func TestConcurrentRemovalStopsWaitingAfterFiveSeconds(t *testing.T) {
	s, _, resume, result := holdInstall(t)
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err := s.Remove(context.Background())
		if waited := time.Since(start); waited != 5*time.Second || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("removal waited %v for a held folder: %v", waited, err)
		}
	})
	close(resume)
	if err := <-result; err != nil {
		t.Fatalf("install failed: %v", err)
	}
}

func TestConfirmRemovalChecksGenuinelyAbsentJob(t *testing.T) {
	cfg, manager, files := fixture(t)
	cfg.ConfirmRemoval = true
	s := requireScheduler(t, cfg)
	if err := s.Remove(context.Background()); err != nil {
		t.Fatalf("removing a genuinely absent job: %v", err)
	}
	if manager.calls == 0 || len(manager.mutations) != 0 {
		t.Fatal("removing a genuinely absent job must query the manager without mutations")
	}
	requireAbsent(t, files)
	manager.unavailable = true
	if err := s.Remove(context.Background()); err == nil || !strings.Contains(err.Error(), "retry disable") {
		t.Fatalf("wanted actionable incomplete removal when the manager is unavailable, got %v", err)
	}
}

func TestDiscoverGenerationRequiresExactLocalDefinition(t *testing.T) {
	cfg, manager, files := fixture(t)
	cfg.Generation = "0123456789abcdef0123456789abcdef"
	job := requireScheduler(t, cfg)
	if _, found, err := DiscoverGeneration(cfg); err != nil || found || manager.calls != 0 {
		t.Fatalf("pristine discovery = found %t, err %v, manager calls %d", found, err, manager.calls)
	}
	if err := job.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	initial := readFile(t, files[0])
	want := cfg.Generation
	cfg.Generation = ""
	calls := manager.calls
	if generation, found, err := DiscoverGeneration(cfg); err != nil || !found || generation != want {
		t.Errorf("owned discovery = %q %t %v", generation, found, err)
	}
	for _, change := range []struct {
		name string
		edit func(Config) Config
	}{
		{"wrong root", func(c Config) Config { c.Root += " other"; return c }},
		{"wrong binary", func(c Config) Config { c.Binary += " other"; return c }},
	} {
		t.Run(change.name, func(t *testing.T) {
			if _, found, err := DiscoverGeneration(change.edit(cfg)); err == nil || found {
				t.Errorf("discovery accepted a different command: %t %v", found, err)
			}
		})
	}
	for _, edit := range []struct{ name, contents string }{
		{"uppercase", strings.Replace(initial, want, strings.ToUpper(want), 1)},
		{"zero", strings.Replace(initial, want, strings.Repeat("0", 32), 1)},
		{"extra bytes", initial + " "},
		{"unexpected argument", strings.Replace(initial, "<string>cleanup</string>", "<string>otherxx</string>", 1)},
	} {
		t.Run(edit.name, func(t *testing.T) {
			if err := os.WriteFile(files[0], []byte(edit.contents), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, found, err := DiscoverGeneration(cfg); err == nil || found {
				t.Errorf("discovery accepted modified bytes: %t %v", found, err)
			}
			if got := readFile(t, files[0]); got != edit.contents {
				t.Error("discovery rewrote a modified artifact")
			}
		})
	}
	target := filepath.Join(cfg.HomeDir, "elsewhere")
	if err := os.WriteFile(target, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[0]); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, files[0]); err != nil {
		t.Fatal(err)
	}
	if _, found, err := DiscoverGeneration(cfg); err == nil || found {
		t.Errorf("discovery followed a symbolic link: %t %v", found, err)
	}
	if manager.calls != calls {
		t.Errorf("discovery called the manager: %d calls, expected %d", manager.calls, calls)
	}
}

func TestLaunchdRestoredDefinitionCannotOwnDifferentLoadedGeneration(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t)
	if err := requireScheduler(t, cfg).Install(ctx); err != nil {
		t.Fatal(err)
	}
	restored := cfg
	restored.Generation = "restored-previous-generation"
	stale := launchdDefinition(manager.dir, restored).contents
	if err := os.WriteFile(files[0], []byte(stale), 0o600); err != nil {
		t.Fatal(err)
	}
	check := requireScheduler(t, restored)
	mutations := len(manager.mutations)
	for _, operation := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"verify", check.Verify}, {"ensure active", check.Install}, {"remove", check.Remove},
	} {
		if err := operation.run(ctx); err == nil || strings.Contains(err.Error(), cfg.Generation) || strings.Contains(err.Error(), cfg.Root) {
			t.Errorf("%s did not report a sanitized ownership failure: %v", operation.name, err)
		}
	}
	if len(manager.mutations) != mutations || !manager.timerActive {
		t.Errorf("ownership mismatch touched the loaded job: %v", manager.mutations)
	}
	if data, err := os.ReadFile(files[0]); err != nil || string(data) != stale {
		t.Errorf("ownership mismatch touched the restored artifact: %v", err)
	}
	manager.loadedArguments = cleanupArguments(restored)
	if err := check.Remove(ctx); err != nil {
		t.Errorf("matching loaded command did not resolve retry: %v", err)
	}
}

func TestLaunchdLoadedCommandMustBeCompleteAndUnambiguous(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(string, Config) string
	}{
		{"program mismatch", func(out string, cfg Config) string {
			return strings.Replace(out, "\tprogram = "+cfg.Binary, "\tprogram = /unknown", 1)
		}},
		{"first argument mismatch", func(out string, cfg Config) string {
			return strings.Replace(out, "\t\t"+cfg.Binary+"\n", "\t\t/unknown\n", 1)
		}},
		{"root mismatch", func(out string, cfg Config) string {
			return strings.Replace(out, "\t\t"+cfg.Root+"\n", "\t\t/unknown\n", 1)
		}},
		{"generation missing", func(out string, cfg Config) string { return strings.Replace(out, "\t\t"+cfg.Generation+"\n", "", 1) }},
		{"path nested only", func(out string, cfg Config) string {
			line := "\tpath = " + launchdDefinition(filepath.Join(cfg.HomeDir, "Library", "LaunchAgents"), cfg).path + "\n"
			return strings.Replace(out, line, "\tevent triggers = {\n\t"+line+"\t}\n", 1)
		}},
		{"path nested in event trigger", func(out string, cfg Config) string {
			line := "\tpath = " + launchdDefinition(filepath.Join(cfg.HomeDir, "Library", "LaunchAgents"), cfg).path + "\n"
			return strings.Replace(strings.Replace(out, line, "", 1), "\t\t\tkeepalive = 0\n", "\t\t\tkeepalive = 0\n\t\t"+line, 1)
		}},
		{"program nested only", func(out string, cfg Config) string {
			return strings.Replace(out, "\tprogram = "+cfg.Binary+"\n", "\tinherited environment = {\n\t\tprogram = "+cfg.Binary+"\n\t}\n", 1)
		}},
		{"program duplicated", func(out string, cfg Config) string {
			return strings.Replace(out, "\tprogram = "+cfg.Binary+"\n", "\tprogram = "+cfg.Binary+"\n\tprogram = "+cfg.Binary+"\n", 1)
		}},
		{"arguments extra", func(out string, cfg Config) string {
			return strings.Replace(out, "\t\t"+cfg.Generation+"\n", "\t\t"+cfg.Generation+"\n\t\textra\n", 1)
		}},
		{"arguments duplicated", func(out string, cfg Config) string {
			return strings.Replace(out, "\tproperties = ", "\targuments = {\n\t}\n\tproperties = ", 1)
		}},
		{"arguments malformed", func(out string, cfg Config) string {
			return strings.Replace(out, "\targuments = {", "\targuments = { unsupported", 1)
		}},
		{"order mismatch", func(out string, cfg Config) string {
			return strings.Replace(out, "\t\t--root\n\t\t"+cfg.Root, "\t\t"+cfg.Root+"\n\t\t--root", 1)
		}},
		{"trailing response", func(out string, cfg Config) string { return out + "unexpected diagnostic\n" }},
		{"path duplicate", func(out string, cfg Config) string {
			return strings.Replace(out, "\ttype = LaunchAgent", "\tpath = /unknown\n\ttype = LaunchAgent", 1)
		}},
		{"unclosed nesting", func(out string, cfg Config) string {
			return strings.Replace(out, "\t\t\t}\n\t\t}\n\t}\n", "\t\t\t}\n\t}\n", 1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			cfg, manager, files := fixture(t)
			s := requireScheduler(t, cfg)
			if err := s.Install(ctx); err != nil {
				t.Fatal(err)
			}
			initial := readFile(t, files[0])
			before := len(manager.mutations)
			manager.alterPrint = func(out string) string { return tc.change(out, cfg) }
			if err := s.Verify(ctx); err == nil || strings.Contains(err.Error(), "/unknown") {
				t.Errorf("unverified command was accepted or exposed: %v", err)
			}
			if err := s.Remove(ctx); err == nil {
				t.Error("unverified command was removed")
			}
			if len(manager.mutations) != before || !manager.timerActive {
				t.Errorf("proof failure touched loaded registration: %v", manager.mutations)
			}
			if got, err := os.ReadFile(files[0]); err != nil || string(got) != initial {
				t.Errorf("proof failure touched persistent definition: %v", err)
			}
			manager.alterPrint = nil
			if err := s.Remove(ctx); err != nil {
				t.Errorf("exact command with spaces could not be removed: %v", err)
			}
		})
	}
}

func TestLaunchdBootstrapRollbackPreservesUnverifiedRegistration(t *testing.T) {
	ctx := context.Background()
	for _, loseAck := range []bool{false, true} {
		t.Run(fmt.Sprintf("lost-ack=%t", loseAck), func(t *testing.T) {
			cfg, manager, files := fixture(t)
			manager.loseStart = loseAck
			manager.alterLoaded = func(args []string) []string { args[5] = "different-generation"; return args }
			s := requireScheduler(t, cfg)
			if err := s.Install(ctx); err == nil {
				t.Error("install confirmed a conflicting bootstrap")
			}
			if !slices.Equal(manager.mutations, []string{"bootstrap"}) || !manager.timerActive {
				t.Errorf("bootstrap recovery removed an unverified job: %v", manager.mutations)
			}
			if _, err := os.Stat(files[0]); err != nil {
				t.Errorf("bootstrap recovery removed evidence: %v", err)
			}
		})
	}
}

func TestLaunchdAbsenceRequiresExpectedServiceDiagnostic(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, suffix string
		want                 bool
	}{
		{name: "plain", want: true},
		{name: "known prelude", prefix: "Bad request.\n", want: true},
		{name: "unrelated diagnostic", prefix: "Connection reset.\n"},
		{name: "contradictory readback", suffix: "gui/501/" + label + " = {\n}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			cfg, manager, _ := fixture(t)
			if err := requireScheduler(t, cfg).Install(ctx); err != nil {
				t.Fatal(err)
			}
			// Keep the verified definition, but simulate an unloaded job
			// and a disappeared worker during orphan recovery.
			manager.timerActive = false
			if err := os.Remove(cfg.Binary); err != nil {
				t.Fatal(err)
			}
			cfg.Run = func(ctx context.Context, program string, args ...string) (string, error) {
				out, err := manager.run(ctx, program, args...)
				if args[0] == "print" && err != nil {
					return tc.prefix + out + tc.suffix, err
				}
				return out, err
			}
			s := requireScheduler(t, cfg)
			before := len(manager.mutations)
			if err := s.VerifyRemoval(ctx); (err == nil) != tc.want {
				t.Errorf("read-only removal proof: %v, want success %t", err, tc.want)
			}
			if len(manager.mutations) != before {
				t.Errorf("read-only proof mutated a job: %v", manager.mutations)
			}
		})
	}
}
