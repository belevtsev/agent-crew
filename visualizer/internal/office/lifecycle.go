package office

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
	"golang.org/x/sys/unix"
)

const (
	journalName     = "cleanup.generation"
	workerName      = "crew"
	planTitleSuffix = "\nplan-titles-v1"
)

var errUnexpectedFile = errors.New("Agent Crew cleanup path occupied by an unexpected file")

type lifecycleJournal struct {
	Generation string
	Stopping   bool
	PlanTitles bool
}

func newNativeJob(cfg schedule.Config) (cleanupJob, error) { return schedule.New(cfg) }
func accountHome() (string, error)                         { return lookupHome() }

func currentInstall(client recording.Client, executable func() (string, error)) (install, error) {
	return findInstall(client, executable)
}

func (s *Service) job(generation string) (cleanupJob, error) {
	return s.newJob(s.jobConfig(generation))
}

func (s *Service) jobConfig(generation string) schedule.Config {
	return schedule.Config{
		Root: s.root, Binary: filepath.Join(s.root, workerName), Generation: generation,
		Label: "com.belevtsev.agent-crew.office." + string(s.client), ConfirmRemoval: true,
		HomeDir: s.home, ConfigDir: filepath.Join(s.home, ".config"),
	}
}

func (s *Service) discoverJob() (string, bool, error) {
	return schedule.DiscoverGeneration(s.jobConfig(""))
}

func (s *Service) SetEnabled(ctx context.Context, enabled bool) (Status, error) {
	if !enabled {
		return s.withSwitch(ctx, false, func() error {
			journal, err := s.journal()
			if err != nil || journal.Generation == "" {
				journal, err = s.recoverJournal(ctx, err)
			}
			if err != nil {
				return err
			}
			return s.disable(ctx, journal)
		})
	}
	current, err := s.checkProfile()
	if err != nil {
		return s.switchResult(ctx, err)
	}
	return s.withSwitch(ctx, true, func() error {
		status, err := s.Status(ctx)
		if status.Recording == Unknown {
			// Only an explicit deletion may repair a damaged switch.
			return errors.Join(err, errors.New("could not verify the Agent Crew recording switch"))
		}
		journal, err := s.journal()
		if err != nil {
			return err
		}
		return s.enable(ctx, journal, current)
	})
}

// RetryCleanup finishes a pending stop only after checking the switch under
// the same lock as enable and disable. An old UI may reach this operation
// after a different caller has already started a new generation.
func (s *Service) RetryCleanup(ctx context.Context) (Status, error) {
	return s.withSwitch(ctx, false, func() error {
		status, err := s.Status(ctx)
		if err != nil || status.Recording == On || status.Recording == Off || status.Recording == Paused {
			return err
		}
		journal, err := s.journal()
		if err == nil && journal.Generation == "" {
			journal, err = s.recoverJournal(ctx, nil)
		}
		if err != nil || journal.Generation == "" {
			return errors.Join(err, errors.New("could not verify the pending Agent Crew cleanup"))
		}
		observed, err := s.cleanupEvidence(ctx, journal.Generation, false)
		if err != nil {
			return err
		}
		if observed.Active.Present() {
			cfg := state.Config{Root: s.root, Generation: journal.Generation}
			if err := state.CheckRecoverableOfficeActivation(ctx, cfg); err != nil {
				return err
			}
		}
		return s.disable(ctx, journal)
	})
}

// withSwitch changes the switch under its lock and reports the state after it.
func (s *Service) withSwitch(ctx context.Context, create bool, operation func() error) (Status, error) {
	if err := s.checkRoot(create); errors.Is(err, os.ErrNotExist) && !create {
		// Status never creates the root. Mutation may recreate it for an
		// owned job, then checks current evidence again under the switch lock.
		if _, found, err := s.discoverJob(); err != nil || !found {
			return s.switchResult(ctx, err)
		}
		if err := s.checkRoot(true); err != nil {
			return s.switchResult(ctx, err)
		}
	} else if err != nil {
		return s.switchResult(ctx, err)
	}
	unlock, err := s.lockSwitch(ctx, true)
	if err != nil {
		return s.switchResult(ctx, err)
	}
	defer unlock()
	return s.switchResult(ctx, operation())
}

func (s *Service) switchResult(ctx context.Context, err error) (Status, error) {
	// Return observable state even when the manager fails or the caller
	// cancels after a partial transition. Keep errors for the caller.
	status, statusErr := s.Status(context.WithoutCancel(ctx))
	if err != nil && status.Recording != On && status.Recording != Unknown {
		status.Reason = ReasonFor(err)
	}
	return status, errors.Join(err, statusErr)
}

func (s *Service) enable(ctx context.Context, journal lifecycleJournal, current install) error {
	if journal.Generation == "" {
		var err error
		journal, err = s.recoverOrphan(ctx)
		if err != nil {
			return err
		}
	}
	if journal.Generation != "" && !journal.Stopping {
		observed, err := state.InspectLifecycle(ctx, s.root)
		if err != nil {
			return err
		}
		journal.Stopping = revoked(observed, journal.Generation)
	}
	if journal.Stopping {
		if err := s.disable(ctx, journal); err != nil {
			return err
		}
		journal = lifecycleJournal{}
	}
	if journal.Generation == "" {
		if err := state.CheckRecordingsPurged(ctx, s.root); err != nil {
			return fmt.Errorf("could not confirm that the Agent Crew recording directory is clear: %w", err)
		}
		var generation [16]byte
		if _, err := rand.Read(generation[:]); err != nil {
			return errors.New("could not create an Agent Crew recording generation")
		}
		journal.Generation = hex.EncodeToString(generation[:])
		// Only a newly allocated generation opts into saving confirmed
		// coordinator plan titles. Repeating enable keeps the old consent.
		journal.PlanTitles = true
		if err := s.saveJournal(journal); err != nil {
			return err
		}
	}
	cfg, err := state.Load(ctx, s.root)
	if errors.Is(err, state.ErrInactive) {
		if err := state.ReconcileOfficePreparation(ctx, s.root, journal.Generation, false); err != nil {
			return err
		}
		cfg, err = state.PrepareWithGeneration(ctx, s.root, false, journal.Generation)
	}
	if err != nil {
		return err
	}
	if cfg.Generation != journal.Generation || cfg.Detailed {
		return errors.New("could not confirm the Agent Crew recording generation")
	}
	if err := s.installWorker(); err != nil {
		return err
	}
	job, err := s.job(cfg.Generation)
	if err == nil {
		err = job.Install(ctx)
	}
	if err != nil {
		return fmt.Errorf("%w. Retry turning on recording: %w", errJob, err)
	}
	if err := s.saveBinding(cfg.Generation, current); err != nil {
		return fmt.Errorf("could not save the Agent Crew installation record: %w", err)
	}
	return state.Commit(ctx, cfg)
}

func (s *Service) disable(ctx context.Context, journal lifecycleJournal) error {
	if journal.Generation == "" {
		return state.CheckRecordingsPurged(ctx, s.root)
	}
	var journalErr error
	if !journal.Stopping {
		journal.Stopping = true
		// Local revocation and job removal can still proceed if this write
		// fails. Retain the state revocation proof for a later retry.
		journalErr = s.saveJournal(journal)
	}
	if err := s.stopGeneration(ctx, journal.Generation, cleanupJob.Remove); err != nil || journalErr != nil {
		return errors.Join(journalErr, err)
	}
	return s.clearSwitch(ctx, journal.Generation)
}

// retire is disable for the hourly job itself. Ending the job also ends this
// process, so that comes last, when nothing else is left to do.
func (s *Service) retire(ctx context.Context, journal lifecycleJournal) error {
	if !journal.Stopping {
		journal.Stopping = true
		if err := s.saveJournal(journal); err != nil {
			return err
		}
	}
	if err := s.stopGeneration(ctx, journal.Generation, cleanupJob.Unregister); err != nil {
		return err
	}
	if err := s.clearSwitch(ctx, journal.Generation); err != nil {
		return err
	}
	job, err := s.job(journal.Generation)
	if err == nil {
		err = job.Bootout(context.WithoutCancel(ctx))
	}
	return err
}

func (s *Service) stopGeneration(ctx context.Context, generation string, remove func(cleanupJob, context.Context) error) error {
	if err := s.purge(ctx, generation); err != nil {
		return fmt.Errorf("could not confirm Agent Crew recording deletion. Retry turning off recording: %w", err)
	}
	job, err := s.job(generation)
	if err == nil {
		err = remove(job, ctx)
	}
	if err != nil {
		return fmt.Errorf("%w. Retry turning off recording: %w", errJob, err)
	}
	return nil
}

func (s *Service) clearSwitch(ctx context.Context, generation string) error {
	if err := state.RetireSetupRevocation(ctx, s.root, generation); err != nil {
		return err
	}
	if err := s.removeInstallFiles(); err != nil {
		return err
	}
	if err := s.removePrivateFile(workerName, 0o700); err != nil {
		return err
	}
	return s.removePrivateFile(journalName, 0o600)
}

func (s *Service) recoverJournal(ctx context.Context, journalErr error) (lifecycleJournal, error) {
	observed, err := state.InspectLifecycle(ctx, s.root)
	if err != nil {
		return lifecycleJournal{}, errors.Join(journalErr, err)
	}
	if observed.Active.Present() {
		config := state.Config{Root: s.root, Generation: observed.Active.Generation}
		if err := state.CheckRecoverableOfficeActivation(ctx, config); err != nil {
			return lifecycleJournal{}, errors.Join(journalErr, err)
		}
	}
	for _, candidate := range []string{observed.Active.Generation, observed.RevokedGeneration,
		observed.DeferredRevocation.Generation, observed.UnpublishedGeneration, observed.RevocationReserve.Generation} {
		if validGeneration(candidate) {
			// The exact lifecycle evidence will be checked again before
			// the recovered generation can be used for teardown.
			return lifecycleJournal{Generation: candidate}, nil
		}
	}
	if journalErr != nil {
		return lifecycleJournal{}, journalErr
	}
	return s.recoverOrphan(ctx)
}

// recoverOrphan establishes durable authority before the owned definition can
// be removed. A lost removal reply can then be retried even after its file
// disappears.
func (s *Service) recoverOrphan(ctx context.Context) (lifecycleJournal, error) {
	if err := state.CheckRecordingsPurged(ctx, s.root); err != nil {
		return lifecycleJournal{}, err
	}
	generation, found, err := s.orphanedJob()
	if err != nil || !found {
		return lifecycleJournal{}, err
	}
	job, err := s.job(generation)
	if err != nil {
		return lifecycleJournal{}, err
	}
	verify, ok := job.(interface{ VerifyRemoval(context.Context) error })
	if !ok {
		return lifecycleJournal{}, errors.New("could not verify the discovered Agent Crew cleanup job")
	}
	if err := verify.VerifyRemoval(ctx); err != nil {
		return lifecycleJournal{}, fmt.Errorf("could not verify the discovered Agent Crew cleanup job: %w", err)
	}
	journal := lifecycleJournal{Generation: generation, Stopping: true}
	if err := s.saveJournal(journal); err != nil {
		return lifecycleJournal{}, err
	}
	return journal, nil
}

func (s *Service) orphanedJob() (string, bool, error) {
	generation, found, err := s.discoverJob()
	if err != nil {
		return "", false, fmt.Errorf("%w: %w", errJob, err)
	}
	worker := verifyPrivateFile(filepath.Join(s.root, workerName), 0o700)
	if !errors.Is(worker, os.ErrNotExist) && (worker != nil || !found) {
		return "", false, errors.Join(worker, errJob)
	}
	return generation, found, nil
}

func (s *Service) cleanupEvidence(ctx context.Context, generation string, repair bool) (state.Lifecycle, error) {
	observed, err := state.InspectLifecycle(ctx, s.root)
	if err != nil {
		return observed, err
	}
	if !observed.Active.Present() && !observed.DeferredRevocation.Present() && observed.RevokedGeneration == "" {
		if !repair {
			return observed, state.CheckOfficePreparation(ctx, s.root, generation)
		}
		if err := state.ReconcileOfficePreparation(ctx, s.root, generation, true); err != nil {
			return observed, err
		}
		observed, err = state.InspectLifecycle(ctx, s.root)
		if err != nil {
			return observed, err
		}
	}
	for _, slot := range []state.LifecycleEvidence{
		observed.Active, observed.Prepared, observed.Provisional, observed.RevocationReserve,
		observed.DeferredRevocation, observed.CaptureStage, observed.ReservationStage,
	} {
		if slot.Present() && (slot.Generation != generation || slot.Err != nil) {
			return observed, errors.Join(errors.New("could not confirm the Agent Crew recording generation to remove"), slot.Err)
		}
	}
	if observed.RevokedGeneration != "" && observed.RevokedGeneration != generation {
		return observed, errors.New("could not confirm the revoked Agent Crew recording generation")
	}
	return observed, nil
}

func (s *Service) purge(ctx context.Context, generation string) error {
	observed, err := s.cleanupEvidence(ctx, generation, true)
	if err != nil {
		return err
	}
	switch {
	case observed.Active.Present(), observed.DeferredRevocation.Present(), observed.RevokedGeneration != "":
		if _, err := state.RevokeForSetup(ctx, s.root); err != nil {
			return err
		}
		return state.CheckRevokedRecordingsPurged(ctx, s.root, generation)
	case observed.Prepared.Present() || observed.Provisional.Present():
		if err := state.DiscardUnpublished(ctx, s.root, generation); err != nil {
			return err
		}
	default:
		if err := state.PurgeResidualIfInactive(ctx, s.root); err != nil {
			return err
		}
	}
	return state.CheckRecordingsPurged(ctx, s.root)
}

func (s *Service) checkRoot(create bool) error {
	info, err := os.Lstat(s.home)
	if err != nil || !trustedDir(info, false) {
		return fmt.Errorf("Agent Crew requires a user-owned home directory: %w", errStateDir)
	}
	parent := s.home
	for i, name := range []string{".local", "state", "agent-crew-office", string(s.client)} {
		path := filepath.Join(parent, name)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) && create {
			if err := os.Mkdir(path, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
				return errors.New("could not create the Agent Crew recording directory")
			}
			if err := syncDir(parent); err != nil {
				return err
			}
			info, err = os.Lstat(path)
		}
		if err != nil {
			return err
		}
		if !trustedDir(info, i >= 2) {
			return errStateDir
		}
		parent = path
	}
	return nil
}

func trustedDir(info os.FileInfo, private bool) bool {
	if info == nil || !info.IsDir() {
		return false
	}
	mode := info.Mode().Perm()
	sys, ok := info.Sys().(*syscall.Stat_t)
	return ok && sys.Uid == uint32(os.Geteuid()) && mode&0o022 == 0 && (!private || mode == 0o700)
}

// lockSwitch returns errBusy at once if it should not wait for another change.
func (s *Service) lockSwitch(ctx context.Context, wait bool) (func(), error) {
	fd, err := unix.Open(s.root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, errors.New("could not open the Agent Crew control lock")
	}
	unlock := func() { _ = unix.Close(fd) }
	var info unix.Stat_t
	if unix.Fstat(fd, &info) != nil || info.Uid != uint32(os.Geteuid()) || info.Mode&0o777 != 0o700 {
		unlock()
		return nil, errStateDir
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			unlock()
			return nil, err
		}
		err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return unlock, nil
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EINTR) {
			unlock()
			return nil, errors.New("could not lock the Agent Crew recording switch")
		}
		if !wait {
			unlock()
			return nil, errBusy
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}

func validGeneration(gen string) bool {
	_, err := hex.DecodeString(gen)
	return err == nil && len(gen) == 32 && gen == strings.ToLower(gen) && gen != strings.Repeat("0", 32)
}

func (s *Service) journal() (lifecycleJournal, error) {
	if err := s.checkRoot(false); errors.Is(err, os.ErrNotExist) {
		return lifecycleJournal{}, nil
	} else if err != nil {
		return lifecycleJournal{}, err
	}
	path := filepath.Join(s.root, journalName)
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, os.ErrNotExist) {
		return lifecycleJournal{}, nil
	}
	if err != nil {
		return lifecycleJournal{}, errors.New("could not read the Agent Crew cleanup record")
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	var info unix.Stat_t
	if err := unix.Fstat(fd, &info); err != nil || !privateFile(&info, 0o600) {
		return lifecycleJournal{}, errors.New("Agent Crew cleanup record is not private to this user")
	}
	raw, err := io.ReadAll(io.LimitReader(file, 42+int64(len(planTitleSuffix))))
	record, planTitles := strings.CutSuffix(string(raw), planTitleSuffix)
	intent, generation, ok := strings.Cut(record, "\n")
	if err != nil || !ok || (intent != "active" && intent != "stopping") || !validGeneration(generation) {
		return lifecycleJournal{}, errors.New("could not verify the Agent Crew cleanup record")
	}
	return lifecycleJournal{Generation: generation, Stopping: intent == "stopping", PlanTitles: planTitles}, nil
}

func (s *Service) saveJournal(journal lifecycleJournal) error {
	intent := "active"
	if journal.Stopping {
		intent = "stopping"
	}
	record := intent + "\n" + journal.Generation
	if journal.PlanTitles {
		record += planTitleSuffix
	}
	if err := s.publishPrivateFile(journalName, 0o600, strings.NewReader(record)); err != nil {
		return fmt.Errorf("could not save the Agent Crew cleanup record: %w", err)
	}
	return nil
}

func (s *Service) installWorker() error {
	path, err := s.executable()
	if err != nil {
		return errors.New("could not locate the Agent Crew executable for scheduled cleanup")
	}
	source, err := os.Open(path)
	if err != nil {
		return errors.New("could not read the Agent Crew executable for scheduled cleanup")
	}
	defer source.Close()
	if info, err := source.Stat(); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return errors.New("Agent Crew cleanup needs a regular executable file")
	}
	if err := s.publishPrivateFile(workerName, 0o700, source); err != nil {
		return fmt.Errorf("could not prepare the Agent Crew cleanup executable: %w", err)
	}
	return nil
}

func (s *Service) publishPrivateFile(name string, mode uint32, source io.Reader) error {
	if err := verifyPrivateFile(filepath.Join(s.root, name), mode); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.publishFile(name, mode, source)
}

// publishFile replaces whatever file or link has this name.
func (s *Service) publishFile(name string, mode uint32, source io.Reader) error {
	file, err := os.CreateTemp(s.root, ".office-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = file.Chmod(os.FileMode(mode))
	if err == nil {
		_, err = io.Copy(file, source)
	}
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), filepath.Join(s.root, name)); err != nil {
		return err
	}
	return syncDir(s.root)
}

func (s *Service) removePrivateFile(name string, mode uint32) error {
	path := filepath.Join(s.root, name)
	if err := verifyPrivateFile(path, mode); errors.Is(err, os.ErrNotExist) {
		return syncDir(s.root)
	} else if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	return syncDir(s.root)
}

// removeInstallFiles removes the installation record and interrupted copies
// whatever their mode. The directory is private and links are not followed.
func (s *Service) removeInstallFiles() error {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return errors.New("could not list the Agent Crew recording directory")
	}
	for _, entry := range entries {
		if entry.Name() != bindingName && !strings.HasPrefix(entry.Name(), ".office-") {
			continue
		}
		if err := os.Remove(filepath.Join(s.root, entry.Name())); err != nil {
			return err
		}
	}
	return syncDir(s.root)
}

func verifyPrivateFile(path string, mode uint32) error {
	var info unix.Stat_t
	if err := unix.Lstat(path, &info); err != nil {
		return err
	}
	if !privateFile(&info, mode) {
		return errUnexpectedFile
	}
	return nil
}

func privateFile(info *unix.Stat_t, mode uint32) bool {
	return info.Mode&unix.S_IFMT == unix.S_IFREG && uint32(info.Mode)&0o777 == mode &&
		info.Uid == uint32(os.Geteuid()) && info.Nlink == 1
}

func syncDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
