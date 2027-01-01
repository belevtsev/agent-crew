package schedule

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	firstGeneration  = "0123456789abcdef0123456789abcdef"
	secondGeneration = "fedcba9876543210fedcba9876543210"
)

// loadedWithoutDefinition leaves a launchd job whose plist is gone.
func loadedWithoutDefinition(t *testing.T) (Config, *fakeManager, []string) {
	t.Helper()
	cfg, manager, files := fixture(t)
	cfg.Generation, cfg.ConfirmRemoval = firstGeneration, true
	if err := requireScheduler(t, cfg).Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[0]); err != nil {
		t.Fatal(err)
	}
	manager.mutations = nil
	return cfg, manager, files
}

func TestLaunchdJobWithoutDefinitionIsOwned(t *testing.T) {
	ctx := context.Background()
	t.Run("install replaces it", func(t *testing.T) {
		cfg, manager, files := loadedWithoutDefinition(t)
		cfg.Generation = secondGeneration
		if err := requireScheduler(t, cfg).Install(ctx); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(manager.mutations, []string{"bootout", "bootstrap"}) || !slices.Contains(manager.loadedArguments, secondGeneration) {
			t.Errorf("mutations %v, loaded %v", manager.mutations, manager.loadedArguments)
		}
		if _, err := os.Stat(files[0]); err != nil {
			t.Error(err)
		}
	})
	t.Run("remove stops it", func(t *testing.T) {
		cfg, manager, _ := loadedWithoutDefinition(t)
		cfg.Generation = secondGeneration
		if err := requireScheduler(t, cfg).Remove(ctx); err != nil || manager.timerActive {
			t.Errorf("remove = %v, loaded %t", err, manager.timerActive)
		}
	})
	t.Run("folder missing", func(t *testing.T) {
		cfg, manager, _ := loadedWithoutDefinition(t)
		if err := os.Remove(manager.dir); err != nil {
			t.Fatal(err)
		}
		if err := requireScheduler(t, cfg).Remove(ctx); err != nil || manager.timerActive {
			t.Errorf("remove = %v, loaded %t", err, manager.timerActive)
		}
	})
	for name, change := range map[string]func([]string){
		"program":          func(args []string) { args[0] = "/unknown" },
		"root":             func(args []string) { args[3] = "/unknown" },
		"order":            func(args []string) { args[2], args[4] = args[4], args[2] },
		"zero generation":  func(args []string) { args[5] = strings.Repeat("0", 32) },
		"other generation": func(args []string) { args[5] = "another-generation" },
	} {
		t.Run("refuses a different "+name, func(t *testing.T) {
			cfg, manager, files := loadedWithoutDefinition(t)
			change(manager.loadedArguments)
			s := requireScheduler(t, cfg)
			for operation, err := range map[string]error{
				"install": s.Install(ctx), "remove": s.Remove(ctx), "unregister": s.Unregister(ctx), "bootout": s.Bootout(ctx),
			} {
				if !errors.Is(err, ErrUnverified) {
					t.Errorf("%s = %v", operation, err)
				}
			}
			if len(manager.mutations) != 0 || !manager.timerActive {
				t.Errorf("a foreign job was changed: %v", manager.mutations)
			}
			requireAbsent(t, files)
		})
	}
	t.Run("refuses a different path", func(t *testing.T) {
		cfg, manager, _ := loadedWithoutDefinition(t)
		manager.foreign = "/unknown/job.plist"
		if err := requireScheduler(t, cfg).Remove(ctx); !errors.Is(err, ErrUnverified) || len(manager.mutations) != 0 {
			t.Errorf("remove = %v, mutations %v", err, manager.mutations)
		}
	})
}

func TestUnregisterLeavesTheRunningJobForBootout(t *testing.T) {
	ctx := context.Background()
	cfg, manager, files := fixture(t)
	cfg.Generation, cfg.ConfirmRemoval = firstGeneration, true
	s := requireScheduler(t, cfg)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	other := cfg
	other.Generation = secondGeneration
	if err := requireScheduler(t, other).Unregister(ctx); err == nil {
		t.Error("unregistered a definition of another generation")
	}
	manager.mutations = nil
	for range 2 {
		if err := s.Unregister(ctx); err != nil {
			t.Fatal(err)
		}
		requireAbsent(t, files)
		if len(manager.mutations) != 0 || !manager.timerActive {
			t.Fatalf("unregister stopped the running job: %v", manager.mutations)
		}
	}
	for range 2 {
		if err := s.Bootout(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if manager.timerActive || !slices.Equal(manager.mutations, []string{"bootout"}) {
		t.Errorf("bootout mutations = %v", manager.mutations)
	}
}

func TestVerifyDoesNotHoldTheFolderLock(t *testing.T) {
	ctx := context.Background()
	cfg, manager, _ := fixture(t)
	cfg.Generation = firstGeneration
	s := requireScheduler(t, cfg)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	blocked := cfg
	blocked.Run = func(ctx context.Context, program string, args ...string) (string, error) {
		if args[0] == "print" {
			close(entered)
			<-release
			return "", errFakeUnavailable
		}
		return manager.run(ctx, program, args...)
	}
	verified := make(chan error, 1)
	go func() { verified <- requireScheduler(t, blocked).Verify(ctx) }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("verify did not reach the manager")
	}
	if err := s.Remove(ctx); err != nil {
		t.Errorf("a running check blocked removal: %v", err)
	}
	close(release)
	if err := <-verified; !errors.Is(err, ErrUnverified) {
		t.Errorf("failed manager call = %v", err)
	}
}

func TestSchedulerErrorsNameTheirCause(t *testing.T) {
	ctx := context.Background()
	cfg, _, files := fixture(t)
	s := requireScheduler(t, cfg)
	if err := s.Verify(ctx); err == nil || errors.Is(err, ErrUnverified) || errors.Is(err, ErrUnsafeFolder) {
		t.Errorf("a missing job is a definite failure, got %v", err)
	}
	folder := filepath.Dir(files[0])
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(folder, 0o770); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{"install": s.Install(ctx), "verify": s.Verify(ctx), "remove": s.Remove(ctx)} {
		if !errors.Is(err, ErrUnsafeFolder) {
			t.Errorf("%s in a shared folder = %v", name, err)
		}
	}
}

// A folder left behind by root also refuses new files.
func TestInstallInAnUnwritableFolderNamesTheFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to every folder")
	}
	ctx := context.Background()
	cfg, _, files := fixture(t)
	folder := filepath.Dir(files[0])
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(folder, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
	if err := requireScheduler(t, cfg).Install(ctx); !errors.Is(err, ErrUnsafeFolder) || !errors.Is(err, fs.ErrPermission) {
		t.Errorf("install = %v, want an unsafe folder without permission", err)
	}
	if err := os.Chmod(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := requireScheduler(t, cfg).Install(ctx); err != nil {
		t.Errorf("install after the repair = %v", err)
	}
}

func TestDeniedFolderAccessNamesTheFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can use every folder")
	}
	ctx := context.Background()
	discover := func(s *Scheduler, cfg Config) error { _, _, err := DiscoverGeneration(cfg); return err }
	install := func(s *Scheduler, _ Config) error { return s.Install(ctx) }
	remove := func(s *Scheduler, _ Config) error { return s.Remove(ctx) }
	unregister := func(s *Scheduler, _ Config) error { return s.Unregister(ctx) }
	for _, test := range []struct {
		name      string
		installed bool
		folder    string
		mode      os.FileMode
		call      func(*Scheduler, Config) error
	}{
		{"create", false, "Library", 0o555, install},
		{"open", false, "Library/LaunchAgents", 0o300, install},
		{"discover", false, "Library/LaunchAgents", 0o600, discover},
		{"remove", true, "Library/LaunchAgents", 0o555, remove},
		{"remove without search", true, "Library/LaunchAgents", 0o600, remove},
		{"unregister", true, "Library/LaunchAgents", 0o555, unregister},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg, _, files := fixture(t)
			s := requireScheduler(t, cfg)
			if test.installed {
				if err := s.Install(ctx); err != nil {
					t.Fatal(err)
				}
			}
			folder := filepath.Join(cfg.HomeDir, test.folder)
			if err := os.MkdirAll(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(folder, test.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
			if err := test.call(s, cfg); !errors.Is(err, ErrUnsafeFolder) || !errors.Is(err, fs.ErrPermission) {
				t.Errorf("error = %v, want an unsafe folder without permission", err)
			}
			if err := os.Chmod(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(files[0]); (err == nil) != test.installed {
				t.Errorf("definition after the failure: %v", err)
			}
			if err := s.Remove(ctx); err != nil {
				t.Errorf("remove after the repair = %v", err)
			}
			requireAbsent(t, files)
		})
	}
}

// An unreadable definition says nothing about its folder.
func TestUnreadableDefinitionDoesNotNameTheFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every file")
	}
	ctx := context.Background()
	cfg, _, files := fixture(t)
	s := requireScheduler(t, cfg)
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(files[0], 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(ctx); !errors.Is(err, fs.ErrPermission) || errors.Is(err, ErrUnsafeFolder) {
		t.Errorf("remove = %v, want only a permission error", err)
	}
}
