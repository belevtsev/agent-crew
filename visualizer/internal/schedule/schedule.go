// Package schedule owns a single per-user visualizer cleanup job.
package schedule

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Config identifies the job and the exact cleanup command. Keep these values
// stable across retries and removal. Label must be unique in the user manager.
type Config struct {
	Root, Binary, Generation, Label string

	// ConfirmRemoval requires manager confirmation when no job files remain.
	// Set it when recovering or removing a job with a setup receipt.
	ConfirmRemoval bool

	// Platform and UID default to the current OS and user ID. Only darwin has a
	// scheduler. Tests on another OS name it to check the macOS definition.
	Platform string
	UID      *int
	// HomeDir overrides the current user's home.
	HomeDir string
	// Run receives a program and distinct arguments and returns combined output.
	// An override must honor cancellation. The default bounds output from both
	// streams.
	Run func(context.Context, string, ...string) (string, error)
}

// Scheduler manages the job associated with one configuration.
type Scheduler struct {
	label, binary, dir, domain string
	run                        func(context.Context, string, ...string) (string, error)
	definition                 artifact
	cleanupArgs                []string
	confirmRemoval             bool
}

var (
	labelPattern      = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,126}[a-z0-9])?$`)
	generationPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)
	errIncomplete     = errors.New("cleanup job files are incomplete")

	// ErrUnsafeFolder reports a scheduler folder that other users can change or
	// that this user cannot write to.
	ErrUnsafeFolder = errors.New("unsafe scheduler directory")
	// ErrUnverified reports that the manager did not answer or described a
	// job that is not ours. It says nothing about whether our job runs.
	ErrUnverified = errors.New("cleanup job could not be verified")

	discoveryGeneration = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// DiscoverGeneration finds an orphaned macOS job by its local LaunchAgent
// definition. It trusts only the exact generated contents for the configured
// label, root and executable. It never calls the manager or creates files.
func DiscoverGeneration(cfg Config) (generation string, found bool, err error) {
	if cfg.Platform == "" {
		cfg.Platform = runtime.GOOS
	}
	if cfg.Platform != "darwin" {
		return "", false, nil
	}
	cfg.Generation = noGeneration
	s, err := New(cfg)
	if err != nil {
		return "", false, err
	}
	artifact := s.definition
	if _, err := os.Lstat(artifact.path); errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	} else if err != nil {
		return "", false, err
	}
	// The definition is published complete, so reading it needs no lock.
	err = func() error {
		if err := secureDirectory(s.dir, false); err != nil {
			return err
		}
		witness, err := os.Lstat(artifact.path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		unowned := fmt.Errorf("unowned scheduler entry at %q", artifact.path)
		if !witness.Mode().IsRegular() || !trustedFile(witness) {
			return unowned
		}
		file, err := openNoFollow(artifact.path)
		if err != nil {
			return err
		}
		defer file.Close()
		opened, err := file.Stat()
		if err != nil || !os.SameFile(witness, opened) || !trustedFile(opened) {
			return errors.Join(unowned, err)
		}
		data, err := io.ReadAll(io.LimitReader(file, int64(len(artifact.contents))+1))
		if err != nil {
			return err
		}
		const field = "<string>--generation</string><string>"
		prefix, _, ok := strings.Cut(artifact.contents, field+noGeneration+"</string>")
		if !ok || len(data) != len(artifact.contents) {
			return unowned
		}
		start := len(prefix) + len(field)
		cfg.Generation = string(data[start : start+len(noGeneration)])
		if cfg.Generation == noGeneration || !discoveryGeneration.MatchString(cfg.Generation) ||
			launchdDefinition(s.dir, cfg).contents != string(data) {
			return unowned
		}
		generation, found = cfg.Generation, true
		return nil
	}()
	return generation, found, err
}

// New validates the configuration without changing files or the user manager.
func New(cfg Config) (*Scheduler, error) {
	if !validPath(cfg.Root) || !validPath(cfg.Binary) {
		return nil, errors.New("cleanup root and executable must be clean absolute paths")
	}
	if !labelPattern.MatchString(cfg.Label) || !generationPattern.MatchString(cfg.Generation) {
		return nil, errors.New("invalid cleanup job label or generation")
	}
	if cfg.Platform == "" {
		cfg.Platform = runtime.GOOS
	}
	if cfg.Platform != "darwin" {
		return nil, fmt.Errorf("scheduled cleanup is unavailable on %s", cfg.Platform)
	}

	home, err := homeDirectory(cfg.HomeDir)
	if err != nil {
		return nil, err
	}
	uid := os.Getuid()
	if cfg.UID != nil {
		uid = *cfg.UID
	}
	if uid < 0 {
		return nil, errors.New("invalid launchd user ID")
	}
	s := &Scheduler{
		label: cfg.Label, binary: cfg.Binary, domain: fmt.Sprintf("gui/%d", uid),
		dir: filepath.Join(home, "Library", "LaunchAgents"),
		run: cfg.Run, cleanupArgs: cleanupArguments(cfg), confirmRemoval: cfg.ConfirmRemoval,
	}
	if s.run == nil {
		s.run = runManager
	}
	s.definition = launchdDefinition(s.dir, cfg)
	return s, nil
}

func validPath(path string) bool {
	return filepath.IsAbs(path) && path != string(filepath.Separator) && filepath.Clean(path) == path &&
		utf8.ValidString(path) && !strings.ContainsFunc(path, func(r rune) bool {
		return unicode.IsControl(r) || r == '\uFFFE' || r == '\uFFFF'
	})
}

func homeDirectory(home string) (string, error) {
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the current user's home directory: %w", err)
		}
	}
	if !validPath(home) {
		return "", errors.New("scheduler home must be a clean absolute path")
	}
	return home, nil
}

// Install establishes a persistent hourly job and verifies its activation.
// On failure it rolls back the registration and files created by this attempt
// when their ownership and stopped state can be verified.
func (s *Scheduler) Install(ctx context.Context) error {
	if err := s.checkExecutable(); err != nil {
		return err
	}
	return s.withDirectory(ctx, true, nil, func() error {
		return s.install(ctx)
	})
}

func (s *Scheduler) install(ctx context.Context) error {
	present, err := s.definition.check()
	if err != nil {
		return err
	}
	loaded, err := s.inspect(ctx, present)
	if err != nil {
		return err
	}
	if err := s.checkEnabled(ctx); err != nil {
		return err
	}
	if loaded && present {
		return nil
	}
	if loaded {
		// The running job lost its definition. Replace it.
		if err := s.stop(ctx, present); err != nil {
			return err
		}
	}
	created := !present
	if created {
		if err := s.definition.create(); errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("%w: %w", ErrUnsafeFolder, err)
		} else if err != nil {
			return err
		}
	}
	if err = s.start(ctx); err == nil {
		err = s.verify(ctx)
	}
	if err == nil {
		return nil
	}

	// Continue recovery if the original operation failed because its context
	// was cancelled. Keep the owned file if stopping the job cannot be confirmed.
	// A failed acknowledgement can follow a successful start.
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	present, checkErr := s.definition.check()
	if checkErr != nil {
		return errors.Join(err, fmt.Errorf("recover cleanup registration: %w", checkErr))
	}
	if stopErr := s.stop(recovery, present); stopErr != nil {
		return errors.Join(err, fmt.Errorf("recover cleanup registration: %w", stopErr))
	}
	if created {
		if removeErr := s.definition.remove(); removeErr != nil {
			return errors.Join(err, fmt.Errorf("recover cleanup files: %w", removeErr))
		}
	}
	return err
}

// Verify checks the exact owned files and active job in the user manager. It
// takes no lock, so a slow manager cannot make another change fail as busy.
func (s *Scheduler) Verify(ctx context.Context) error {
	if err := s.checkExecutable(); err != nil {
		return err
	}
	return s.verify(ctx)
}

func (s *Scheduler) verify(ctx context.Context) error {
	present, err := s.definition.check()
	if err != nil {
		return err
	}
	if !present {
		return errIncomplete
	}
	loaded, err := s.inspect(ctx, present)
	if err != nil {
		return err
	}
	if !loaded {
		return errors.New("cleanup timer is inactive")
	}
	return s.checkEnabled(ctx)
}

// VerifyRemoval checks that a newly discovered definition still belongs to
// this job and is absent from the manager or matches its loaded command. An
// orphan's worker file need not still exist. Remove repeats the checks.
func (s *Scheduler) VerifyRemoval(ctx context.Context) error {
	return s.withDirectory(ctx, false, func() error { return errIncomplete }, func() error {
		present, err := s.definition.check()
		if err != nil {
			return err
		}
		if !present {
			return errIncomplete
		}
		_, err = s.inspect(ctx, present)
		return err
	})
}

// Remove stops and verifies the owned job before deleting its scheduler files.
// It leaves ownership evidence in place when the job cannot be stopped.
// A caller with a setup receipt must configure ConfirmRemoval to check for
// an active registration even when all files are gone.
func (s *Scheduler) Remove(ctx context.Context) error {
	confirmMissing := func() error {
		if s.confirmRemoval {
			if err := s.stop(ctx, false); err != nil {
				return fmt.Errorf("cannot confirm removal of cleanup job %q; check the user service manager and retry disable: %w", s.label, err)
			}
		}
		return nil
	}
	return s.withDirectory(ctx, false, confirmMissing, func() error {
		present, err := s.definition.check()
		if err != nil {
			return err
		}
		if !present {
			return confirmMissing()
		}
		if err := s.stop(ctx, present); err != nil {
			return err
		}
		return s.definition.remove()
	})
}

// Unregister deletes the owned definition but leaves the loaded job, so the
// job itself can call it. Bootout then ends that job.
func (s *Scheduler) Unregister(ctx context.Context) error {
	missing := func() error {
		_, err := s.inspect(ctx, false)
		return err
	}
	return s.withDirectory(ctx, false, missing, func() error {
		present, err := s.definition.check()
		if err != nil {
			return err
		}
		if _, err := s.inspect(ctx, present); err != nil {
			return err
		}
		return s.definition.remove()
	})
}

// Bootout stops a job that Unregister left without a definition.
func (s *Scheduler) Bootout(ctx context.Context) error { return s.stop(ctx, false) }

func (s *Scheduler) checkExecutable() error {
	info, err := os.Lstat(s.binary)
	if err != nil {
		return fmt.Errorf("inspect cleanup executable: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("cleanup executable %q must be a regular executable file", s.binary)
	}
	return nil
}

func (s *Scheduler) invoke(ctx context.Context, program string, args ...string) (string, error) {
	command, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := s.run(command, program, args...)
	if len(out) > managerOutputLimit {
		err = errors.Join(err, errManagerOutputLimit)
	}
	if discardManagerOutput(err) {
		out = ""
	}
	if err == nil {
		return out, nil
	}
	return out, managerFailure{operation: filepath.Base(program) + " " + args[0], cause: err}
}
