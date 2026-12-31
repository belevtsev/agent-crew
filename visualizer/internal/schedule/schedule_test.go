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
	"strconv"
	"strings"
	"testing"
)

const label = "io.agent-crew.visualizer.test"

var (
	errFakeUnavailable = errors.New("connection failed")
	errFakeStartAck    = errors.New("activation acknowledgement lost")
	errFakeStop        = errors.New("stop failed")
)

type fakeManager struct {
	calls                                              int
	platform, dir, foreign                             string
	timerActive, workerActive                          bool
	unavailable, loseStart, loseStop, failStop, dropIn bool
	mutations                                          []string
	beforeShow                                         func()
	missingWorker                                      bool
	loadedArguments                                    []string
	alterLoaded                                        func([]string) []string
	alterPrint                                         func(string) string
}

func (f *fakeManager) run(_ context.Context, program string, args ...string) (string, error) {
	f.calls++
	if f.unavailable {
		return "no user manager", errFakeUnavailable
	}
	switch f.platform {
	case "darwin":
		if program != "/bin/launchctl" {
			return "", errors.New("unexpected launchctl executable")
		}
		switch args[0] {
		case "print-disabled":
			return "disabled services = {\n}\n", nil
		case "print":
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
				return "", errors.New("bootout failed")
			}
			f.timerActive = false
			if f.loseStop {
				return "", errors.New("bootout acknowledgement lost")
			}
			return "", nil
		}
	case "linux":
		if program != "systemctl" || args[0] != "--user" {
			return "", errors.New("expected systemctl --user")
		}
		switch args[1] {
		case "show":
			if f.beforeShow != nil && args[len(args)-1] == label+".service" {
				fn := f.beforeShow
				f.beforeShow = nil
				defer fn()
			}
			unit := args[len(args)-1]
			path := filepath.Join(f.dir, unit)
			load := "loaded"
			if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) || f.missingWorker && unit == label+".service" {
				load, path = "not-found", ""
			}
			if unit == label+".timer" && f.foreign != "" {
				load, path = "loaded", f.foreign
			}
			active := "inactive"
			if unit == label+".timer" && f.timerActive || unit == label+".service" && f.workerActive {
				active = "active"
			}
			dropIn := ""
			if f.dropIn {
				dropIn = "/etc/systemd/user/something.conf"
			}
			return "LoadState=" + load + "\nActiveState=" + active + "\nFragmentPath=" + path + "\nDropInPaths=" + dropIn + "\n", nil
		case "daemon-reload":
			f.mutations = append(f.mutations, args[1])
			return "", nil
		case "start":
			f.mutations = append(f.mutations, args[1]+" "+args[2])
			f.timerActive = true
			if f.loseStart {
				f.workerActive = true
				return "", errFakeStartAck
			}
			return "", nil
		case "stop":
			f.mutations = append(f.mutations, args[1]+" "+args[2])
			if f.failStop {
				return "", errFakeStop
			}
			if args[2] == label+".timer" {
				f.timerActive = false
			} else {
				f.workerActive = false
			}
			if f.loseStop {
				return "", errors.New("stop acknowledgement lost")
			}
			return "", nil
		}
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

func fixture(t *testing.T, platform string) (Config, *fakeManager, []string) {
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
		Platform:   platform,
		HomeDir:    home,
		ConfigDir:  filepath.Join(home, "xdg"),
	}
	if err := os.WriteFile(cfg.Binary, []byte("test binary"), 0o700); err != nil {
		t.Fatal(err)
	}
	uid := 501
	cfg.UID = &uid
	manager := &fakeManager{platform: platform}
	var names []string
	if platform == "darwin" {
		manager.dir = filepath.Join(home, "Library", "LaunchAgents")
		names = []string{label + ".plist"}
	} else {
		manager.dir = filepath.Join(cfg.ConfigDir, "systemd", "user")
		names = []string{label + ".service", label + ".timer", filepath.Join("timers.target.wants", label+".timer")}
	}
	cfg.Run = manager.run
	for i, name := range names {
		names[i] = filepath.Join(manager.dir, name)
	}
	return cfg, manager, names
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
	for _, platform := range []string{"darwin", "linux"} {
		t.Run(platform, func(t *testing.T) {
			ctx := context.Background()
			cfg, manager, files := fixture(t, platform)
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
			if platform == "darwin" {
				checkLaunchAgent(t, files[0], cfg)
			} else {
				checkSystemdUnits(t, files, cfg)
			}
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
			manager.workerActive = platform == "linux"
			manager.loseStop = true
			if err := s.Remove(ctx); err != nil {
				t.Fatal(err)
			}
			if manager.timerActive || manager.workerActive {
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
		})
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

func checkSystemdUnits(t *testing.T, files []string, cfg Config) {
	t.Helper()
	escape := func(s string) string { return strconv.Quote(strings.ReplaceAll(s, "%", "%%")) }
	want := "ExecStart=:" + strings.Join([]string{escape(cfg.Binary), `"cleanup"`, `"--root"`, escape(cfg.Root), `"--generation"`, escape(cfg.Generation)}, " ")
	if service := readFile(t, files[0]); !strings.Contains(service, want+"\n") {
		t.Fatalf("incorrect systemd argv: %s", service)
	}
	timer := readFile(t, files[1])
	for _, setting := range []string{"OnCalendar=hourly", "Persistent=true", "Unit=" + cfg.Label + ".service", "WantedBy=timers.target"} {
		if !strings.Contains(timer, setting+"\n") {
			t.Errorf("missing systemd timer setting %q", setting)
		}
	}
	if target, err := os.Readlink(files[2]); err != nil || target != "../"+cfg.Label+".timer" {
		t.Fatalf("unexpected timer enrollment: %q, %v", target, err)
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
	for _, kind := range []string{"file", "symlink", "directory", "runtime", "enable link", "different generation"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			cfg, manager, files := fixture(t, "linux")
			target := filepath.Join(cfg.HomeDir, "unrelated")
			if err := os.WriteFile(target, []byte("independent"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(manager.dir, 0o700); err != nil {
				t.Fatal(err)
			}
			var err error
			switch kind {
			case "file":
				err = os.WriteFile(files[0], []byte("unrelated unit"), 0o600)
			case "symlink":
				err = os.Symlink(target, files[0])
			case "directory":
				err = os.Symlink(cfg.HomeDir, filepath.Dir(files[2]))
			case "runtime":
				manager.foreign = "/etc/systemd/user/" + cfg.Label + ".timer"
			case "enable link":
				if err := os.MkdirAll(filepath.Dir(files[2]), 0o700); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(target, files[2])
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
	for _, platform := range []string{"darwin", "linux"} {
		t.Run(platform, func(t *testing.T) {
			ctx := context.Background()
			cfg, manager, files := fixture(t, platform)
			s := requireScheduler(t, cfg)
			manager.loseStart = true
			if err := s.Install(ctx); !errors.Is(err, errFakeStartAck) {
				t.Fatalf("wanted the activation error, got %v", err)
			}
			if manager.timerActive || manager.workerActive {
				t.Fatal("rollback left a running job")
			}
			requireAbsent(t, files)
			manager.loseStart = false
			if err := s.Install(ctx); err != nil {
				t.Fatalf("retry failed: %v", err)
			}
		})
	}
}

func TestRecoveryPreservesOwnershipWhenRollbackCannotStopJob(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t, "linux")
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

func TestVerifyRejectsDriftAndInstallRepairsMissingEnrollment(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t, "linux")
	s := requireScheduler(t, cfg)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[2]); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err == nil {
		t.Fatal("verification accepted a schedule missing boot enrollment")
	}
	if err := s.Install(ctx); err != nil {
		t.Fatalf("retry did not restore missing enrollment: %v", err)
	}
	manager.dropIn = true
	if err := s.Verify(ctx); err == nil {
		t.Fatal("verification accepted a job with a manager override")
	}
	if err := s.Remove(ctx); err == nil {
		t.Fatal("remove accepted a job with a manager override")
	}
	if !manager.timerActive {
		t.Fatal("remove stopped the overridden job")
	}
}

func TestUnavailableManagerDoesNotInstallFiles(t *testing.T) {
	for _, platform := range []string{"darwin", "linux"} {
		t.Run(platform, func(t *testing.T) {
			cfg, manager, files := fixture(t, platform)
			manager.unavailable = true
			s := requireScheduler(t, cfg)
			if err := s.Install(context.Background()); !errors.Is(err, errFakeUnavailable) || strings.Contains(err.Error(), "no user manager") {
				t.Fatalf("wanted a useful user-manager error, got %v", err)
			}
			requireAbsent(t, files)
		})
	}
}

func TestRejectsUnsafeConfiguration(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"relative root":        func(c *Config) { c.Root = "relative/path" },
		"filesystem root":      func(c *Config) { c.Root = "/" },
		"binary newline":       func(c *Config) { c.Binary += "\nmore" },
		"label traversal":      func(c *Config) { c.Label = "../job" },
		"label switch":         func(c *Config) { c.Label = "-job" },
		"generation control":   func(c *Config) { c.Generation = "first\x00second" },
		"unsupported platform": func(c *Config) { c.Platform = "plan9" },
	} {
		t.Run(name, func(t *testing.T) {
			cfg, _, _ := fixture(t, "linux")
			change(&cfg)
			if _, err := New(cfg); err == nil {
				t.Fatal("accepted unsafe scheduler configuration")
			}
		})
	}
}

func TestRemoveAbsentScheduleIsHarmless(t *testing.T) {
	cfg, manager, files := fixture(t, "linux")
	manager.unavailable = true
	if err := requireScheduler(t, cfg).Remove(context.Background()); err != nil {
		t.Fatalf("absent schedule removal failed: %v", err)
	}
	if manager.calls != 0 {
		t.Fatal("removing a never-installed schedule contacted the manager")
	}
	requireAbsent(t, files)
}

func TestInstallPreservesAConcurrentFileAndRollsBackItsOwnWrite(t *testing.T) {
	cfg, manager, files := fixture(t, "linux")
	manager.beforeShow = func() {
		if err := os.WriteFile(files[1], []byte("unrelated unit"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := requireScheduler(t, cfg).Install(context.Background()); err == nil {
		t.Fatal("install did not report a competing write")
	}
	if got := readFile(t, files[1]); got != "unrelated unit" {
		t.Errorf("install changed the competing file: %q", got)
	}
	requireAbsent(t, []string{files[0], files[2]})
	if len(manager.mutations) != 0 {
		t.Fatal("file collision triggered a manager mutation")
	}
}

func TestInstallRejectsMissingExecutable(t *testing.T) {
	cfg, manager, files := fixture(t, "linux")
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

func TestInstallRejectsUnresolvedCleanupService(t *testing.T) {
	cfg, manager, files := fixture(t, "linux")
	manager.missingWorker = true
	if err := requireScheduler(t, cfg).Install(context.Background()); err == nil {
		t.Fatal("install accepted a timer whose cleanup service the manager could not load")
	}
	requireAbsent(t, files)
}

func TestConcurrentRemovalReportsBusyDuringInstall(t *testing.T) {
	cfg, manager, files := fixture(t, "linux")
	entered := make(chan struct{})
	resume := make(chan struct{})
	result := make(chan error, 1)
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
		return manager.run(ctx, program, args...)
	}
	s := requireScheduler(t, cfg)
	go func() { result <- s.Install(context.Background()) }()
	select {
	case <-entered:
	case err := <-result:
		t.Fatalf("install exited before entering the manager: %v", err)
	}
	err := s.Remove(context.Background())
	close(resume)
	if err == nil || !strings.Contains(err.Error(), "lock scheduler directory") {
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

// macOS can prove ownership without the definition. See
// TestLaunchdJobWithoutDefinitionIsOwned.
func TestConfirmRemovalRejectsLoadedJobWithoutArtifacts(t *testing.T) {
	for _, platform := range []string{"linux"} {
		for _, removeDirectory := range []bool{false, true} {
			t.Run(platform+"/directoryRemoved="+strconv.FormatBool(removeDirectory), func(t *testing.T) {
				ctx := context.Background()
				cfg, manager, files := fixture(t, platform)
				if err := requireScheduler(t, cfg).Install(ctx); err != nil {
					t.Fatal(err)
				}
				if removeDirectory {
					if err := os.RemoveAll(manager.dir); err != nil {
						t.Fatal(err)
					}
				} else {
					for _, file := range files {
						if err := os.Remove(file); err != nil {
							t.Fatal(err)
						}
					}
				}
				cfg.ConfirmRemoval = true
				mutations := len(manager.mutations)
				s := requireScheduler(t, cfg)
				err := s.Remove(ctx)
				if err == nil || !strings.Contains(err.Error(), "retry disable") {
					t.Fatalf("wanted actionable incomplete removal, got %v", err)
				}
				if !manager.timerActive || len(manager.mutations) != mutations {
					t.Fatal("removal mutated a job without file ownership")
				}
				manager.timerActive = false
				if err := s.Remove(ctx); err != nil {
					t.Fatalf("retry after the user manager no longer reports the job: %v", err)
				}
				requireAbsent(t, files)
			})
		}
	}
}

func TestConfirmRemovalChecksGenuinelyAbsentJob(t *testing.T) {
	for _, platform := range []string{"darwin", "linux"} {
		t.Run(platform, func(t *testing.T) {
			cfg, manager, files := fixture(t, platform)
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
		})
	}
}

func TestManagerReadbackDoesNotDiscloseUnrecognizedState(t *testing.T) {
	ctx := context.Background()
	cfg, manager, _ := fixture(t, "linux")
	if err := requireScheduler(t, cfg).Install(ctx); err != nil {
		t.Fatal(err)
	}
	cfg.Run = func(ctx context.Context, program string, args ...string) (string, error) {
		out, err := manager.run(ctx, program, args...)
		return strings.ReplaceAll(out, "ActiveState=active", "ActiveState=private-readback-input"), err
	}
	err := requireScheduler(t, cfg).Verify(ctx)
	if err == nil || !strings.Contains(err.Error(), "active state") {
		t.Fatalf("expected an active state readback error, got %v", err)
	}
	if strings.Contains(err.Error(), "private-readback-input") {
		t.Fatal("readback error disclosed unrecognized output")
	}
}

func TestDiscoverGenerationRequiresExactLocalDefinition(t *testing.T) {
	cfg, manager, files := fixture(t, "darwin")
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
	cfg, manager, files := fixture(t, "darwin")
	if err := requireScheduler(t, cfg).Install(ctx); err != nil {
		t.Fatal(err)
	}
	restored := cfg
	restored.Generation = "restored-previous-generation"
	stale := launchdFiles(manager.dir, restored)[0].contents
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
			line := "\tpath = " + launchdFiles(filepath.Join(cfg.HomeDir, "Library", "LaunchAgents"), cfg)[0].path + "\n"
			return strings.Replace(out, line, "\tevent triggers = {\n\t"+line+"\t}\n", 1)
		}},
		{"path nested in event trigger", func(out string, cfg Config) string {
			line := "\tpath = " + launchdFiles(filepath.Join(cfg.HomeDir, "Library", "LaunchAgents"), cfg)[0].path + "\n"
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
			cfg, manager, files := fixture(t, "darwin")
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
			cfg, manager, files := fixture(t, "darwin")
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
			cfg, manager, _ := fixture(t, "darwin")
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
