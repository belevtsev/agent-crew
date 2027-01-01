package state

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

var ErrRecordingFilesRemain = errors.New("visualizer recording files remain")
var ErrPreparationMismatch = errors.New("visualizer has no matching unpublished generation")
var ErrRevocationPending = errors.New("visualizer has a revoked generation awaiting setup cleanup")
var ErrCaptureRevocationUncertain = errors.New("visualizer capture revocation is unconfirmed and recording may resume after interruption")

// ErrDeferredRevocation reports private activation key cleanup is pending.
// Read-only callers can observe it without attesting to directory durability.
var ErrDeferredRevocation = errors.New("private activation key cleanup is pending")

const (
	revocationPendingName = ".activation.revoking"
	// This slot can hold a private activation key. A new name would orphan it.
	deferredRevocationName = ".activation.revoked-legacy"
	reserveStagePrefix     = ".activation.reserve-"
)

// PurgeResidualIfInactive removes recording files from the verified local
// state directory only while no activation or preparation evidence exists.
func PurgeResidualIfInactive(ctx context.Context, root string) error {
	return withCleanupDirectory(ctx, root, func(dir int) error {
		if err := requireInactiveAt(dir); err != nil {
			return err
		}
		return purgeRecordingFilesAt(dir, databaseFiles[:])
	})
}

// CheckRecordingsPurged verifies that neither a generation nor any of its
// recording files remain, leaving the state directory untouched.
func CheckRecordingsPurged(ctx context.Context, root string) error {
	return withCleanupDirectory(ctx, root, func(dir int) error {
		if err := requireInactiveAt(dir); err != nil {
			return err
		}
		return requireNoRecordingFilesAt(dir, databaseFiles[:])
	})
}

// CheckNoRecordingFiles verifies that no database file remains, whatever the
// lifecycle evidence says. It changes nothing.
func CheckNoRecordingFiles(ctx context.Context, root string) error {
	return withCleanupDirectory(ctx, root, func(dir int) error {
		return requireNoRecordingFilesAt(dir, databaseFiles[:])
	})
}

// DiscardUnpublished removes an exact preparation and its data. The caller
// must verify its durable staging proof and establish that no native cleanup
// still depends on this preparation.
func DiscardUnpublished(ctx context.Context, root, generation string) error {
	if !validStagedGeneration(generation) {
		return errors.New("invalid visualizer activation generation")
	}
	return withCleanupDirectory(ctx, root, func(dir int) error {
		if err := requireNoActivationAt(dir); err != nil {
			return err
		}
		reserved, reserveErr := readActivationDocumentAt(dir, revocationPendingName)
		if !errors.Is(reserveErr, ErrInactive) && (reserveErr != nil || !reserved.Revoked || reserved.Generation != generation) {
			return errors.Join(ErrRevocationPending, reserveErr)
		}
		prepared, preparedErr := readActivationAt(dir, preparedName)
		pending, pendingErr := readActivationAt(dir, pendingName)
		switch {
		case preparedErr != nil && !errors.Is(preparedErr, ErrInactive):
			return preparedErr
		case preparedErr == nil && prepared.Generation != generation:
			return ErrPreparationMismatch
		case pendingErr == nil && (pending.Generation != generation ||
			(preparedErr == nil && !samePreparation(prepared, pending))):
			return ErrPreparationMismatch
		}
		emptyPending := pendingErr != nil && !errors.Is(pendingErr, ErrInactive) && emptyPrivatePendingAt(dir)
		switch {
		case emptyPending:
			// Only the verified stage with no payload can account for the
			// empty file created before any identity was written.
			if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil {
				return err
			}
		case pendingErr != nil && !errors.Is(pendingErr, ErrInactive):
			return pendingErr
		case preparedErr != nil && pendingErr != nil:
			err := requireNoRecordingFilesAt(dir, databaseFiles[:])
			if errors.Is(err, ErrRecordingFilesRemain) {
				return ErrPreparationMismatch
			}
			if err != nil {
				return err
			}
			return syncCleanupDirectory(dir)
		default:
			// Keep exact generation evidence until deletion is durable.
			if err := purgeRecordingFilesAt(dir, databaseFiles[:]); err != nil {
				return err
			}
		}
		if pendingErr == nil || emptyPending {
			if err := removePreparationAt(dir, pendingName); err != nil {
				return err
			}
		}
		if preparedErr == nil {
			return removePreparationAt(dir, preparedName)
		}
		return nil
	})
}

func samePreparation(prepared, pending activation) bool {
	return prepared.Generation == pending.Generation && prepared.Key == pending.Key
}

func emptyPrivatePendingAt(dir int) bool {
	var info unix.Stat_t
	return unix.Fstatat(dir, pendingName, &info, unix.AT_SYMLINK_NOFOLLOW) == nil &&
		privateScratch(info) && info.Nlink == 1 && info.Size == 0
}

func privateScratch(info unix.Stat_t) bool {
	return info.Mode&unix.S_IFMT == unix.S_IFREG && info.Mode&0o7777 == 0o600 && int(info.Uid) == os.Geteuid()
}

// Scratch names carry their generation. Inspect the whole private
// directory so a foreign scratch cannot disappear when the active slot is gone.
func lifecycleScratchAt(dir int) (reserve string, err error) {
	fd, err := unix.Openat(dir, ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", err
	}
	file := os.NewFile(uintptr(fd), "visualizer state")
	defer file.Close()
	for {
		names, err := file.Readdirnames(64)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		for _, name := range names {
			if strings.HasPrefix(name, reserveStagePrefix) {
				if reserve != "" {
					return "", ErrRevocationPending
				}
				reserve = name
			}
		}
		if errors.Is(err, io.EOF) {
			return reserve, nil
		}
	}
}

func requireNoScratchAt(dir int) error {
	reserve, err := lifecycleScratchAt(dir)
	if err == nil && reserve != "" {
		err = ErrPreparationPending
	}
	return err
}

func readScratchAt(dir int, name string, create bool) (*os.File, unix.Stat_t, []byte, error) {
	var info unix.Stat_t
	flags := 0
	if create {
		flags = unix.O_CREAT | unix.O_EXCL
	}
	file, err := privateFileAt(dir, name, flags, true)
	if err != nil {
		return nil, info, nil, err
	}
	if err := unix.Fstat(int(file.Fd()), &info); err != nil || !privateScratch(info) || info.Size > 1024 {
		file.Close()
		return nil, info, nil, ErrPreparationMismatch
	}
	data, err := io.ReadAll(io.LimitReader(file, 1025))
	if err != nil || len(data) > 1024 {
		file.Close()
		return nil, info, nil, ErrPreparationMismatch
	}
	return file, info, data, nil
}

func sameScratchAt(dir int, name string, info unix.Stat_t) bool {
	var named unix.Stat_t
	return unix.Fstatat(dir, name, &named, unix.AT_SYMLINK_NOFOLLOW) == nil &&
		privateScratch(named) && named.Dev == info.Dev && named.Ino == info.Ino && named.Nlink == info.Nlink
}

func removeVerifiedScratchAt(dir int, name string, info unix.Stat_t) error {
	if !sameScratchAt(dir, name, info) {
		return ErrPreparationMismatch
	}
	return removePreparationAt(dir, name)
}

func activationBytes(document activation) []byte {
	data, _ := json.Marshal(document)
	return append(data, '\n')
}

func persistStage(file *os.File, data []byte) error {
	// Truncate first so an interrupted rewrite is always a prefix of one
	// valid record.
	if err := file.Truncate(0); err != nil {
		return err
	}
	if _, err := file.WriteAt(data, 0); err != nil {
		return err
	}
	return file.Sync()
}

func removePreparationAt(dir int, evidence string) error {
	if err := unix.Unlinkat(dir, evidence, 0); err != nil {
		return errors.New("cannot discard visualizer preparation")
	}
	return syncCleanupDirectory(dir)
}

func withCleanupDirectory(ctx context.Context, root string, operation func(int) error) error {
	root, err := absoluteRoot(root)
	if err != nil {
		return err
	}
	err = withLockedDirectory(ctx, root, false, operation)
	if errors.Is(err, ErrInactive) {
		return nil
	}
	return err
}

func requireInactiveAt(dir int) error {
	if err := requireNoActivationAt(dir); err != nil {
		return err
	}
	return errors.Join(requireNoPreparationAt(dir, preparedName), requireNoPreparationAt(dir, pendingName), requireNoScratchAt(dir))
}

func requireNoActivationAt(dir int) error {
	if err := requireNoDeferredRevocationAt(dir); err != nil {
		return err
	}
	_, err := readActivationAt(dir, activationName)
	if err == nil {
		return ErrAlreadyActive
	}
	if errors.Is(err, ErrInactive) {
		return nil
	}
	return err
}

func requireNoDeferredRevocationAt(dir int) error {
	var info unix.Stat_t
	err := unix.Fstatat(dir, deferredRevocationName, &info, unix.AT_SYMLINK_NOFOLLOW)
	switch {
	case err == nil:
		return ErrRevocationPending
	case errors.Is(err, os.ErrNotExist):
		return nil
	default:
		return errors.New("cannot inspect deferred visualizer revocation")
	}
}

func requireNoRecordingFilesAt(dir int, files []string) error {
	for _, name := range files {
		var info unix.Stat_t
		err := unix.Fstatat(dir, name, &info, unix.AT_SYMLINK_NOFOLLOW)
		if err == nil {
			return ErrRecordingFilesRemain
		}
		if !errors.Is(err, os.ErrNotExist) {
			return errors.New("cannot inspect visualizer recording files")
		}
	}
	return nil
}

func purgeRecordingFilesAt(dir int, files []string) error {
	// Preflight every exact name. A symbolic link, directory or foreign file
	// is damaged state and is left for explicit recovery.
	for _, name := range files {
		var info unix.Stat_t
		err := unix.Fstatat(dir, name, &info, unix.AT_SYMLINK_NOFOLLOW)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || info.Mode&unix.S_IFMT != unix.S_IFREG || int(info.Uid) != os.Geteuid() {
			return errors.New("cannot safely remove visualizer recording files")
		}
	}
	var removeErr error
	for _, name := range files {
		if err := unix.Unlinkat(dir, name, 0); err != nil && !errors.Is(err, os.ErrNotExist) {
			removeErr = errors.New("cannot remove visualizer recording files")
		}
	}
	if err := errors.Join(removeErr, syncCleanupDirectory(dir)); err != nil {
		return err
	}
	return requireNoRecordingFilesAt(dir, files)
}

func syncCleanupDirectory(dir int) error {
	if err := unix.Fsync(dir); err != nil {
		return errors.New("cannot persist visualizer state directory")
	}
	return nil
}

func validStagedGeneration(generation string) bool {
	return isHex(generation, 16) && generation == strings.ToLower(generation) && generation != strings.Repeat("0", 32)
}

// Lifecycle captures the on-disk activation, preparation and revocation
// identities. UnpublishedGeneration identifies an exact preparation without
// conflicting evidence. CaptureStopDurable requires a successful directory
// sync during explicit revocation. DeferredRevocation still needs key cleanup.
type Lifecycle struct {
	UnpublishedGeneration                 string
	CaptureStopDurable                    bool
	RevocationReserve, DeferredRevocation LifecycleEvidence
	Active, Prepared, Provisional         LifecycleEvidence
	ReservationStage                      LifecycleEvidence
	RevokedGeneration                     string
	RevocationDurable                     bool
}

// LifecycleEvidence describes one slot. A zero value means the slot is absent.
// Empty describes a private, singly linked, zero-length slot.
type LifecycleEvidence struct {
	Generation string
	Err        error
	Empty      bool
}

func (e LifecycleEvidence) Present() bool {
	return e.Generation != "" || e.Err != nil || e.Empty
}

// InspectLifecycle reads the activation slots under a single lifecycle lock.
func InspectLifecycle(ctx context.Context, root string) (Lifecycle, error) {
	var observed Lifecycle
	err := withCleanupDirectory(ctx, root, func(dir int) error {
		observed = inspectLifecycleAt(dir)
		return nil
	})
	return observed, err
}

func inspectLifecycleAt(dir int) Lifecycle {
	active, activeErr := readActivationDocumentAt(dir, activationName)
	prepared, preparedErr := readActivationAt(dir, preparedName)
	pending, pendingErr := readActivationAt(dir, pendingName)
	reserved, reserveErr := readActivationDocumentAt(dir, revocationPendingName)
	if reserveErr == nil && !reserved.Revoked {
		reserved, reserveErr = activation{}, errors.New("invalid visualizer revocation reservation")
	}
	deferred, deferredErr := readActivationDocumentAt(dir, deferredRevocationName)
	if deferredErr == nil && deferred.Revoked {
		deferred, deferredErr = activation{}, errors.New("invalid deferred visualizer revocation")
	}
	observed := Lifecycle{
		Active:             lifecycleEvidence(active, activeErr),
		Prepared:           lifecycleEvidence(prepared, preparedErr),
		Provisional:        lifecycleEvidence(pending, pendingErr),
		RevocationReserve:  lifecycleEvidence(reserved, reserveErr),
		DeferredRevocation: lifecycleEvidence(deferred, deferredErr),
	}
	if activeErr == nil && active.Revoked {
		observed.Active = LifecycleEvidence{}
		observed.RevokedGeneration = active.Generation
	}
	if observed.Provisional.Err != nil && emptyPrivatePendingAt(dir) {
		observed.Provisional = LifecycleEvidence{Empty: true}
	}
	var reserveInfo unix.Stat_t
	if reserveErr != nil && unix.Fstatat(dir, revocationPendingName, &reserveInfo, unix.AT_SYMLINK_NOFOLLOW) == nil &&
		privateScratch(reserveInfo) && reserveInfo.Nlink == 1 && reserveInfo.Size == 0 {
		observed.RevocationReserve = LifecycleEvidence{Empty: true}
	}
	reserveStage, scratchErr := lifecycleScratchAt(dir)
	if scratchErr != nil {
		observed.ReservationStage.Err = scratchErr
	}
	if reserveStage != "" {
		gen := strings.TrimPrefix(reserveStage, reserveStagePrefix)
		if validStagedGeneration(gen) {
			observed.ReservationStage.Generation = gen
		} else {
			observed.ReservationStage.Err = ErrRevocationPending
		}
	}
	if !observed.Active.Present() && observed.RevokedGeneration == "" && !observed.DeferredRevocation.Present() &&
		preparedErr == nil && (errors.Is(pendingErr, ErrInactive) || pendingErr == nil && samePreparation(prepared, pending)) &&
		(!observed.RevocationReserve.Present() || observed.RevocationReserve.Generation == prepared.Generation) {
		observed.UnpublishedGeneration = prepared.Generation
	}
	return observed
}

func lifecycleEvidence(document activation, err error) LifecycleEvidence {
	if errors.Is(err, ErrInactive) {
		return LifecycleEvidence{}
	}
	return LifecycleEvidence{Generation: document.Generation, Err: err}
}

// ReconcileOfficePreparation repairs interrupted publication for an exact
// generation recorded by the Office. It never publishes an activation.
// A stopping journal also permits recovery after preparation was discarded.
func ReconcileOfficePreparation(ctx context.Context, root, generation string, stopping bool) error {
	return officePreparation(ctx, root, generation, stopping, true)
}

// CheckOfficePreparation checks whether a journaled unpublished generation can
// be removed without changing its evidence. The Office holds its switch lock.
func CheckOfficePreparation(ctx context.Context, root, generation string) error {
	return officePreparation(ctx, root, generation, true, false)
}

func officePreparation(ctx context.Context, root, generation string, stopping, repair bool) error {
	if !validStagedGeneration(generation) {
		return ErrPreparationMismatch
	}
	return withCleanupDirectory(ctx, root, func(dir int) error {
		if err := requireNoActivationAt(dir); err != nil {
			return err
		}
		stage, err := lifecycleScratchAt(dir)
		if err != nil || stage != "" && stage != reserveStagePrefix+generation {
			return errors.Join(ErrPreparationMismatch, err)
		}
		prepared, prepErr := readOfficeActivationSlot(dir, preparedName, 1, !stopping)
		havePreparation := prepErr == nil
		if havePreparation && (prepared.Generation != generation || prepared.Revoked || prepared.ActivatedAtMS < 0) {
			return ErrPreparationMismatch
		}
		if prepErr != nil && !errors.Is(prepErr, os.ErrNotExist) {
			return prepErr
		}
		wanted := activation{Generation: generation, Revoked: true}
		links := uint64(1)
		if stage != "" {
			links = 2
		}
		reserved, reserveErr := readOfficeActivationSlot(dir, revocationPendingName, links, !stopping)
		haveReserve := reserveErr == nil
		if haveReserve && reserved != wanted || reserveErr != nil && !errors.Is(reserveErr, os.ErrNotExist) {
			return errors.Join(ErrRevocationPending, reserveErr)
		}
		pending, info, data, err := readScratchAt(dir, pendingName, false)
		if err == nil {
			defer pending.Close()
			if !havePreparation {
				// Prepare writes this private slot before any worker or
				// reserve can exist. Discard its unpublished key and let
				// a later Prepare create a new one.
				if haveReserve || stage != "" || info.Nlink != 1 || !officeInitialSavePrefix(generation, data) {
					return ErrPreparationMismatch
				}
				var worker unix.Stat_t
				if err := unix.Fstatat(dir, "crew", &worker, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, os.ErrNotExist) {
					return errors.Join(ErrPreparationMismatch, err)
				}
				if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil || !repair {
					return err
				}
				return removeVerifiedScratchAt(dir, pendingName, info)
			}
			// Commit writes this slot only after completing the keyless
			// reserve. The original preparation still proves its key.
			if !haveReserve || stage != "" || info.Nlink != 1 || !officeCommitPrefix(prepared, data) {
				return ErrPreparationMismatch
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if !haveReserve && stage == "" {
			if !repair {
				return requireNoRecordingFilesAt(dir, databaseFiles[:])
			}
			return nil
		}
		if !havePreparation && !stopping {
			return ErrPreparationMismatch
		}
		// Without a preparation, the reserve is what a lost activation leaves
		// beside its recordings. Only an actual stop may then remove them.
		if havePreparation || !repair {
			if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil {
				return err
			}
		}
		if !repair {
			if stage == "" {
				return nil
			}
			file, info, prefix, err := readScratchAt(dir, stage, false)
			if err != nil {
				return err
			}
			defer file.Close()
			expected := activationBytes(wanted)
			if haveReserve {
				if info.Nlink != 2 || !sameScratchAt(dir, revocationPendingName, info) || !bytes.Equal(prefix, expected) {
					return ErrRevocationPending
				}
			} else if info.Nlink != 1 || !bytes.HasPrefix(expected, prefix) {
				return ErrRevocationPending
			}
			return nil
		}
		if err := reserveSetupRevocationAt(dir, generation); err != nil {
			return err
		}
		if pending != nil {
			return removeVerifiedScratchAt(dir, pendingName, info)
		}
		return nil
	})
}

func officeInitialSavePrefix(generation string, data []byte) bool {
	header := []byte(fmt.Sprintf(`{"generation":%q,"key":"`, generation))
	if bytes.HasPrefix(header, data) {
		return true
	}
	tail, ok := bytes.CutPrefix(data, header)
	if !ok {
		return false
	}
	key := tail[:min(len(tail), 64)]
	for _, digit := range key {
		if (digit < '0' || digit > '9') && (digit < 'a' || digit > 'f') {
			return false
		}
	}
	return bytes.HasPrefix([]byte("\"}\n"), tail[len(key):])
}

// officeCommitPrefix checks a complete or torn write of the prepared
// document. The publication timestamp is the only field Commit can add.
func officeCommitPrefix(prepared activation, data []byte) bool {
	prepared.ActivatedAtMS = 0
	prefix := append(bytes.TrimSuffix(activationBytes(prepared), []byte("}\n")), []byte(`,"activated_at_ms":`)...)
	if bytes.HasPrefix(prefix, data) {
		return true
	}
	tail, ok := bytes.CutPrefix(data, prefix)
	if !ok {
		return false
	}
	digits, _, _ := bytes.Cut(tail, []byte("}"))
	stamp, err := strconv.ParseInt(string(digits), 10, 64)
	if err != nil || stamp <= 0 {
		return false
	}
	prepared.ActivatedAtMS = stamp
	return bytes.HasPrefix(activationBytes(prepared), data)
}

// readOfficeActivationSlot reads a private slot. An exact read also refuses any
// bytes this build would not write. A stop needs only the parsed identity.
func readOfficeActivationSlot(dir int, name string, links uint64, exact bool) (activation, error) {
	file, err := privateFileAt(dir, name, 0, false)
	if err != nil {
		return activation{}, err
	}
	defer file.Close()
	var info unix.Stat_t
	if err := unix.Fstat(int(file.Fd()), &info); err != nil || !privateScratch(info) || uint64(info.Nlink) != links {
		return activation{}, ErrPreparationMismatch
	}
	document, err := readActivationDocument(file)
	if err != nil || !exact {
		return document, err
	}
	expected := activationBytes(document)
	actual := make([]byte, len(expected))
	if info.Size != int64(len(expected)) {
		return activation{}, ErrPreparationMismatch
	}
	if _, err := file.ReadAt(actual, 0); err != nil || !bytes.Equal(actual, expected) {
		return activation{}, errors.Join(ErrPreparationMismatch, err)
	}
	return document, nil
}

// CheckRecoverableOfficeActivation verifies a journal-less live generation
// for the Office's removal controls without changing any lifecycle files.
func CheckRecoverableOfficeActivation(ctx context.Context, config Config) error {
	if !validStagedGeneration(config.Generation) {
		return ErrPreparationMismatch
	}
	root, err := absoluteRoot(config.Root)
	if err != nil {
		return err
	}
	return withLockedDirectory(ctx, root, false, func(dir int) error {
		active, err := readOfficeActivationSlot(dir, activationName, 1, true)
		if err != nil || active.Generation != config.Generation || active.Revoked || active.ActivatedAtMS <= 0 {
			return errors.Join(ErrPreparationMismatch, err)
		}
		reserved, err := readOfficeActivationSlot(dir, revocationPendingName, 1, true)
		if err != nil || reserved != (activation{Generation: active.Generation, Revoked: true}) {
			return errors.Join(ErrPreparationMismatch, err)
		}
		return errors.Join(requireNoDeferredRevocationAt(dir), requireNoPreparationAt(dir, preparedName),
			requireNoPreparationAt(dir, pendingName), requireNoScratchAt(dir))
	})
}

// MaintainGeneration permits only retention on a matching live generation,
// or completion of the local purge for a matching revocation. The caller
// cannot use it to obtain an activation key or an admitted recording store.
func MaintainGeneration(ctx context.Context, root, generation string, prune func(string) error) error {
	root, err := absoluteRoot(root)
	if err != nil {
		return err
	}
	if !validStagedGeneration(generation) {
		return nil
	}
	return withCleanupDirectory(ctx, root, func(dir int) error {
		lifecycle := inspectLifecycleAt(dir)
		if lifecycle.Active.Err != nil {
			return lifecycle.Active.Err
		}
		if lifecycle.Active.Present() {
			if lifecycle.Active.Generation != generation {
				return nil
			}
			if lifecycle.DeferredRevocation.Present() {
				return errors.Join(ErrRevocationPending, lifecycle.DeferredRevocation.Err)
			}
			return prune(root)
		}
		if lifecycle.RevokedGeneration != "" {
			if lifecycle.RevokedGeneration != generation {
				return nil
			}
		} else if lifecycle.DeferredRevocation.Generation != generation {
			return nil
		}
		if lifecycle.DeferredRevocation.Present() && lifecycle.DeferredRevocation.Generation != generation ||
			lifecycle.RevocationReserve.Present() && lifecycle.RevocationReserve.Generation != generation ||
			lifecycle.ReservationStage.Present() && lifecycle.ReservationStage.Generation != generation {
			return ErrRevocationPending
		}
		if err := syncCleanupDirectory(dir); err != nil {
			return err
		}
		return purgeRevokedRecordingsAt(dir, lifecycle, false)
	})
}

// RevokeForSetup atomically replaces the observed live activation with its
// generation proof. Its returned snapshot reflects the resulting activation,
// the original reservation and both preparation slots. RevocationDurable
// confirms a durable keyless record and can accompany a purge error.
// InspectLifecycle leaves that flag false.
func RevokeForSetup(ctx context.Context, root string) (Lifecycle, error) {
	return revokeForSetup(ctx, root, syncCleanupDirectory)
}

func revokeForSetup(ctx context.Context, root string, syncIsolation func(int) error) (Lifecycle, error) {
	var observed Lifecycle
	err := withCleanupDirectory(ctx, root, func(dir int) error {
		observed = inspectLifecycleAt(dir)
		if observed.Active.Err != nil {
			return observed.Active.Err
		}
		fresh := observed.Active.Present()
		if observed.DeferredRevocation.Present() {
			if fresh {
				return errors.Join(ErrRevocationPending, observed.DeferredRevocation.Err)
			}
			return finishDeferredRevocationAt(dir, &observed, false, syncIsolation)
		}
		if fresh {
			if err := publishSetupRevocationAt(dir, observed.Active.Generation); err != nil {
				if moveErr := unix.Renameat(dir, activationName, dir, deferredRevocationName); moveErr != nil {
					return errors.Join(err, errors.New("cannot isolate visualizer activation for deferred revocation"))
				}
				observed.DeferredRevocation, observed.Active = observed.Active, LifecycleEvidence{}
				return finishDeferredRevocationAt(dir, &observed, true, syncIsolation)
			}
			observed.RevokedGeneration = observed.Active.Generation
			observed.Active = LifecycleEvidence{}
			observed.ReservationStage = LifecycleEvidence{}
		}
		if observed.RevokedGeneration == "" {
			return nil
		}
		if err := syncIsolation(dir); err != nil {
			return errors.Join(ErrCaptureRevocationUncertain, err)
		}
		observed.CaptureStopDurable = true
		observed.RevocationDurable = true
		return purgeRevokedRecordingsAt(dir, observed, fresh)
	})
	if observed.CaptureStopDurable && observed.DeferredRevocation.Generation != "" && !observed.RevocationDurable {
		err = errors.Join(fmt.Errorf("visualizer recording is stopped and %w", ErrDeferredRevocation), err)
	}
	return observed, err
}

func finishDeferredRevocationAt(dir int, observed *Lifecycle, fresh bool, syncIsolation func(int) error) error {
	deferred := observed.DeferredRevocation
	if deferred.Err != nil || (observed.RevokedGeneration != "" && observed.RevokedGeneration != deferred.Generation) {
		return errors.Join(ErrRevocationPending, deferred.Err)
	}
	if err := syncIsolation(dir); err != nil {
		return errors.Join(ErrCaptureRevocationUncertain, err)
	}
	observed.CaptureStopDurable = true
	purgeErr := purgeRevokedRecordingsAt(dir, *observed, fresh)
	if observed.RevokedGeneration == "" {
		if err := publishSetupRevocationAt(dir, deferred.Generation); err != nil {
			return errors.Join(ErrRevocationPending, purgeErr, err)
		}
		observed.ReservationStage = LifecycleEvidence{}
		observed.RevokedGeneration = deferred.Generation
		if err := syncCleanupDirectory(dir); err != nil {
			return errors.Join(purgeErr, err)
		}
	}
	if err := unix.Unlinkat(dir, deferredRevocationName, 0); err != nil {
		return errors.Join(purgeErr, errors.New("cannot remove deferred visualizer activation key"))
	}
	if err := syncCleanupDirectory(dir); err != nil {
		return errors.Join(purgeErr, err)
	}
	observed.DeferredRevocation = LifecycleEvidence{}
	observed.RevocationDurable = true
	return purgeErr
}

func purgeRevokedRecordingsAt(dir int, observed Lifecycle, fresh bool) error {
	if !fresh && (observed.Prepared.Present() || observed.Provisional.Present()) {
		// With no live generation to establish payload ownership, leave
		// residual SQLite files for explicit recovery of the staged state.
		return errors.Join(ErrPreparationPending, observed.Prepared.Err, observed.Provisional.Err)
	}
	return purgeRecordingFilesAt(dir, databaseFiles[:])
}

func publishSetupRevocationAt(dir int, generation string) error {
	if err := reserveSetupRevocationAt(dir, generation); err != nil {
		return err
	}
	if err := unix.Renameat(dir, revocationPendingName, dir, activationName); err != nil {
		return errors.New("cannot publish visualizer revocation")
	}
	return nil
}

// reserveSetupRevocationAt publishes a complete keyless record without
// overwriting the final slot. An interrupted link leaves two names for the
// same verified record.
func reserveSetupRevocationAt(dir int, generation string) error {
	wanted := activation{Generation: generation, Revoked: true}
	stageName, err := lifecycleScratchAt(dir)
	if err != nil {
		return err
	}
	expectedName := reserveStagePrefix + generation
	if stageName != "" && stageName != expectedName {
		return ErrRevocationPending
	}
	reserved, reserveErr := readActivationDocumentAt(dir, revocationPendingName)
	if reserveErr == nil {
		if reserved != wanted {
			return ErrRevocationPending
		}
		if stageName == "" {
			file, info, _, err := readScratchAt(dir, revocationPendingName, false)
			if err != nil {
				return err
			}
			if info.Nlink != 1 {
				file.Close()
				return ErrRevocationPending
			}
			if err := errors.Join(file.Sync(), file.Close()); err != nil {
				return err
			}
			return syncCleanupDirectory(dir)
		}
	} else if !errors.Is(reserveErr, ErrInactive) {
		return errors.Join(ErrRevocationPending, reserveErr)
	}
	create := stageName == ""
	if create {
		stageName = expectedName
	}
	stage, info, data, err := readScratchAt(dir, stageName, create)
	if err != nil {
		return err
	}
	defer stage.Close()
	if reserveErr == nil {
		if info.Nlink != 2 || !sameScratchAt(dir, revocationPendingName, info) || !bytes.Equal(data, activationBytes(wanted)) {
			return ErrRevocationPending
		}
	} else {
		if info.Nlink != 1 || !bytes.HasPrefix(activationBytes(wanted), data) {
			return ErrRevocationPending
		}
		if err := persistStage(stage, activationBytes(wanted)); err != nil {
			return errors.Join(errors.New("cannot persist visualizer revocation reservation"), err)
		}
		if err := syncCleanupDirectory(dir); err != nil {
			return err
		}
		if !sameScratchAt(dir, stageName, info) {
			return ErrRevocationPending
		}
		if err := unix.Linkat(dir, stageName, dir, revocationPendingName, 0); err != nil {
			return errors.Join(errors.New("cannot publish visualizer revocation reservation"), err)
		}
		info.Nlink++
	}
	if !sameScratchAt(dir, revocationPendingName, info) || !sameScratchAt(dir, stageName, info) {
		return ErrRevocationPending
	}
	if err := errors.Join(stage.Sync(), syncCleanupDirectory(dir)); err != nil {
		return err
	}
	return removeVerifiedScratchAt(dir, stageName, info)
}

// CheckRevokedRecordingsPurged verifies the exact revocation and the absence
// of preparation and recording files without changing the state directory.
func CheckRevokedRecordingsPurged(ctx context.Context, root, generation string) error {
	if !isHex(generation, 16) {
		return errors.New("invalid visualizer activation generation")
	}
	var present bool
	err := withCleanupDirectory(ctx, root, func(dir int) error {
		observed, err := checkSetupRevocationAt(dir, generation)
		present = observed.RevokedGeneration == generation
		return err
	})
	if err != nil {
		return err
	}
	if !present {
		return errors.New("visualizer has no matching revoked generation")
	}
	return nil
}

// RetireSetupRevocation removes matching proof and unused reservations after
// the caller establishes that setup cleanup is complete. An absent proof is a
// successful repeat only if no activation, preparation, or SQLite files exist.
func RetireSetupRevocation(ctx context.Context, root, generation string) error {
	if !isHex(generation, 16) {
		return errors.New("invalid visualizer activation generation")
	}
	return withCleanupDirectory(ctx, root, func(dir int) error {
		observed, err := checkSetupRevocationAt(dir, generation)
		if err != nil {
			return err
		}
		if observed.RevocationReserve.Present() {
			if err := unix.Unlinkat(dir, revocationPendingName, 0); err != nil {
				return errors.New("cannot retire the unused visualizer revocation reservation")
			}
		}
		if observed.RevokedGeneration != "" {
			if err := unix.Unlinkat(dir, activationName, 0); err != nil {
				return errors.New("cannot retire visualizer revocation")
			}
		}
		return syncCleanupDirectory(dir)
	})
}

func checkSetupRevocationAt(dir int, generation string) (Lifecycle, error) {
	observed := inspectLifecycleAt(dir)
	switch {
	case observed.Active.Err != nil:
		return observed, observed.Active.Err
	case observed.Active.Present():
		return observed, ErrAlreadyActive
	case observed.DeferredRevocation.Present():
		return observed, errors.Join(ErrRevocationPending, observed.DeferredRevocation.Err)
	case observed.RevokedGeneration != "" && observed.RevokedGeneration != generation:
		return observed, ErrRevocationPending
	case observed.RevocationReserve.Present() && observed.RevocationReserve.Generation != generation:
		return observed, errors.Join(ErrRevocationPending, observed.RevocationReserve.Err)
	case observed.Prepared.Present() || observed.Provisional.Present() || observed.ReservationStage.Present():
		return observed, errors.Join(ErrPreparationPending, observed.Prepared.Err, observed.Provisional.Err,
			observed.ReservationStage.Err)
	}
	if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil {
		return observed, err
	}
	return observed, nil
}
