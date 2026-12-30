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
	"time"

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
	revocationPendingName  = ".activation.revoking"
	deferredRevocationName = ".activation.revoked-legacy"
	captureStagePrefix     = ".activation.mode-"
	reserveStagePrefix     = ".activation.reserve-"
	legacyReserveStageName = ".activation.legacy-reserve"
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

// RevokePublishedIfMatches revokes an exact published generation and removes
// its SQLite files. Independent preparation evidence remains available to its
// owning setup. A purge error can accompany a successful revocation.
func RevokePublishedIfMatches(ctx context.Context, root, generation string) (bool, error) {
	if !validStagedGeneration(generation) {
		return false, errors.New("invalid visualizer activation generation")
	}
	root, err := absoluteRoot(root)
	if err != nil {
		return false, err
	}
	revoked := false
	err = withLockedDirectory(ctx, root, false, func(dir int) error {
		active, err := readActivationAt(dir, activationName)
		if err != nil {
			return err
		}
		if active.Generation != generation {
			return ErrInactive
		}
		if err := unix.Unlinkat(dir, activationName, 0); err != nil {
			return errors.New("cannot revoke visualizer activation")
		}
		revoked = true
		revokeErr := syncCleanupDirectory(dir)
		reserved, reserveErr := readActivationDocumentAt(dir, revocationPendingName)
		if reserveErr == nil && reserved.Revoked && reserved.Generation == generation {
			if err := unix.Unlinkat(dir, revocationPendingName, 0); err != nil {
				revokeErr = errors.Join(revokeErr, errors.New("cannot remove the unused visualizer revocation reservation"))
			}
		}
		return errors.Join(revokeErr, purgeRecordingFilesAt(dir, databaseFiles[:]))
	})
	return revoked, err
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
	return prepared.Generation == pending.Generation && prepared.Key == pending.Key && prepared.Detailed == pending.Detailed
}

func emptyPrivatePendingAt(dir int) bool {
	var info unix.Stat_t
	return unix.Fstatat(dir, pendingName, &info, unix.AT_SYMLINK_NOFOLLOW) == nil &&
		privateScratch(info) && info.Nlink == 1 && info.Size == 0
}

func privateScratch(info unix.Stat_t) bool {
	return info.Mode&unix.S_IFMT == unix.S_IFREG && info.Mode&0o7777 == 0o600 && int(info.Uid) == os.Geteuid()
}

// Scratch names carry their purpose and generation. Inspect the whole private
// directory so a foreign scratch cannot disappear when the active slot is gone.
func lifecycleScratchAt(dir int) (mode, reserve string, err error) {
	fd, err := unix.Openat(dir, ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", "", err
	}
	file := os.NewFile(uintptr(fd), "visualizer state")
	defer file.Close()
	for {
		names, err := file.Readdirnames(64)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", "", err
		}
		for _, name := range names {
			switch {
			case strings.HasPrefix(name, captureStagePrefix):
				if mode != "" {
					return "", "", ErrPreparationMismatch
				}
				mode = name
			case strings.HasPrefix(name, reserveStagePrefix) || name == legacyReserveStageName:
				if reserve != "" {
					return "", "", ErrRevocationPending
				}
				reserve = name
			}
		}
		if errors.Is(err, io.EOF) {
			return mode, reserve, nil
		}
	}
}

func requireNoScratchAt(dir int) error {
	mode, reserve, err := lifecycleScratchAt(dir)
	if err == nil && (mode != "" || reserve != "") {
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
	// valid record, even when the newly requested mode differs.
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
	CaptureStage, ReservationStage        LifecycleEvidence
	RevokedGeneration                     string
	RevocationDurable                     bool
}

// LifecycleEvidence describes one slot. A zero value means the slot is absent.
// Empty describes a private, singly linked, zero-length legacy slot.
type LifecycleEvidence struct {
	SetupManaged  bool
	LegacyBinding string
	Generation    string
	Err           error
	Empty         bool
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
	mode, reserveStage, scratchErr := lifecycleScratchAt(dir)
	if scratchErr != nil {
		observed.CaptureStage.Err, observed.ReservationStage.Err = scratchErr, scratchErr
	}
	if mode != "" {
		generation, _, valid := modeStageIdentity(mode)
		if valid {
			observed.CaptureStage.Generation = generation
		} else {
			observed.CaptureStage.Err = ErrPreparationMismatch
		}
	}
	if reserveStage != "" {
		gen := strings.TrimPrefix(reserveStage, reserveStagePrefix)
		if validStagedGeneration(gen) {
			observed.ReservationStage.Generation = gen
		} else if reserveStage == legacyReserveStageName && activeErr == nil && !active.Revoked {
			observed.ReservationStage.Generation = active.Generation
		} else if reserveStage == legacyReserveStageName && deferredErr == nil {
			observed.ReservationStage.Generation = deferred.Generation
		} else {
			observed.ReservationStage.Err = ErrRevocationPending
		}
	}
	emptyCommit := observed.Provisional.Empty && reserveErr == nil && reserved.SetupManaged &&
		reserved.Generation == prepared.Generation && prepared.ActivatedAtMS == 0 &&
		requireNoRecordingFilesAt(dir, databaseFiles[:]) == nil
	if !observed.Active.Present() && observed.RevokedGeneration == "" && !observed.DeferredRevocation.Present() &&
		!observed.CaptureStage.Present() && preparedErr == nil && (errors.Is(pendingErr, ErrInactive) || pendingErr == nil && samePreparation(prepared, pending) || emptyCommit) &&
		(!observed.RevocationReserve.Present() || observed.RevocationReserve.Generation == prepared.Generation) {
		observed.UnpublishedGeneration = prepared.Generation
	}
	return observed
}

func lifecycleEvidence(document activation, err error) LifecycleEvidence {
	if errors.Is(err, ErrInactive) {
		return LifecycleEvidence{}
	}
	return LifecycleEvidence{
		Generation: document.Generation, SetupManaged: document.SetupManaged, LegacyBinding: document.LegacyBinding, Err: err,
	}
}

// ArmSetupRegistration makes a prepared setup identifiable before the caller
// first interacts with native clients. The caller must record registration
// authority before arming and before any operation on native clients.
func ArmSetupRegistration(ctx context.Context, config Config) error {
	root, err := absoluteRoot(config.Root)
	if err != nil {
		return err
	}
	return withLockedDirectory(ctx, root, false, func(dir int) error {
		observed := inspectLifecycleAt(dir)
		if observed.UnpublishedGeneration != config.Generation || observed.Provisional.Present() {
			return ErrPreparationMismatch
		}
		prepared, err := readActivationAt(dir, preparedName)
		if err != nil {
			return err
		}
		if prepared.config(root) != config {
			return ErrPreparationMismatch
		}
		return reserveRevocationAt(dir, config.Generation, true)
	})
}

// ReserveLegacySetup publishes a keyless reservation bound to the verified
// legacy setup witness before the authority becomes necessary for capture.
func ReserveLegacySetup(ctx context.Context, config Config, binding string) error {
	if !isHex(binding, 32) {
		return ErrPreparationMismatch
	}
	return withLockedDirectory(ctx, config.Root, false, func(dir int) error {
		if err := requireNoDeferredRevocationAt(dir); err != nil {
			return err
		}
		current, err := readActivationAt(dir, activationName)
		if err != nil {
			return err
		}
		observed := inspectLifecycleAt(dir)
		reserve := observed.RevocationReserve
		if current.config(config.Root) != config || current.SetupManaged ||
			observed.Prepared.Present() || observed.Provisional.Present() ||
			reserve.Present() && (reserve.SetupManaged || reserve.Generation != config.Generation || reserve.LegacyBinding != binding) {
			return ErrPreparationMismatch
		}
		proof := activation{Generation: config.Generation, Revoked: true, LegacyBinding: binding}
		return publishKeylessReserveAt(dir, proof, false)
	})
}

// RecoverUnpublishedReserve repairs an interrupted reservation for a setup
// whose registered authority and receipt were verified. The legacy final
// slot may be replaced only when it is private, singly linked and empty.
func RecoverUnpublishedReserve(ctx context.Context, root, generation, binding string) error {
	return withLockedDirectory(ctx, root, false, func(dir int) error {
		if !boundAuthorityAt(dir, generation, binding, "registered") {
			return ErrPreparationMismatch
		}
		observed := inspectLifecycleAt(dir)
		prepared, err := readActivationAt(dir, preparedName)
		if err != nil || prepared.Generation != generation || prepared.ActivatedAtMS != 0 ||
			observed.Active.Present() || observed.RevokedGeneration != "" || observed.DeferredRevocation.Present() ||
			observed.Provisional.Present() || observed.CaptureStage.Present() ||
			observed.RevocationReserve.Present() && !observed.RevocationReserve.Empty &&
				(observed.RevocationReserve.Generation != generation || !observed.RevocationReserve.SetupManaged) ||
			observed.ReservationStage.Present() && observed.ReservationStage.Generation != generation {
			return errors.Join(ErrPreparationMismatch, err)
		}
		if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil {
			return err
		}
		return publishKeylessReserveAt(dir, activation{Generation: generation, Revoked: true, SetupManaged: true}, observed.RevocationReserve.Empty)
	})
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
		mode, stage, err := lifecycleScratchAt(dir)
		if err != nil || mode != "" || stage != "" && stage != reserveStagePrefix+generation {
			return errors.Join(ErrPreparationMismatch, err)
		}
		prepared, prepErr := readOfficeActivationSlot(dir, preparedName, 1)
		havePreparation := prepErr == nil
		if havePreparation && (prepared.Generation != generation || prepared.Detailed || prepared.SetupManaged ||
			prepared.Revoked || prepared.LegacyBinding != "" || prepared.ActivatedAtMS < 0) {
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
		reserved, reserveErr := readOfficeActivationSlot(dir, revocationPendingName, links)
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
		if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil {
			return err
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
		if err := publishKeylessReserveAt(dir, wanted, false); err != nil {
			return err
		}
		if pending != nil {
			return removeVerifiedScratchAt(dir, pendingName, info)
		}
		return nil
	})
}

func officeInitialSavePrefix(generation string, data []byte) bool {
	header := []byte(fmt.Sprintf(`{"generation":%q,"detailed":false,"key":"`, generation))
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

func readOfficeActivationSlot(dir int, name string, links uint64) (activation, error) {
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
	if err != nil {
		return activation{}, err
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
		active, err := readOfficeActivationSlot(dir, activationName, 1)
		if err != nil || active.Generation != config.Generation || active.Revoked || active.Detailed ||
			active.SetupManaged || active.ActivatedAtMS <= 0 || active.LegacyBinding != "" {
			return errors.Join(ErrPreparationMismatch, err)
		}
		reserved, err := readOfficeActivationSlot(dir, revocationPendingName, 1)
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
		if lifecycle.Prepared.Present() {
			return ErrPreparationPending
		}
		if err := syncCleanupDirectory(dir); err != nil {
			return err
		}
		if lifecycle.Provisional.Present() || lifecycle.CaptureStage.Present() {
			// A scoped mode update can delay explicit teardown but does
			// not relax the expiry deadline for the known generation. The
			// scheduler never retires the mode update or admits capture.
			if !captureScratchAllowsRetentionAt(dir, lifecycle, generation) {
				return ErrPreparationPending
			}
			return prune(root)
		}
		return purgeRevokedRecordingsAt(dir, lifecycle, false)
	})
}

// RevokeForSetup atomically replaces the observed live activation with its
// generation proof, without consulting setup metadata. Its returned snapshot
// reflects the resulting activation, the original reservation and both
// preparation slots. RevocationDurable confirms a durable keyless record and
// can accompany a purge error. InspectLifecycle leaves that flag false.
func RevokeForSetup(ctx context.Context, root string) (Lifecycle, error) {
	return revokeForSetup(ctx, root, syncCleanupDirectory)
}

// RevokeBoundSetup permits retiring ambiguous legacy mode scratch only after
// setup has committed the exact bound cleanup authority.
func RevokeBoundSetup(ctx context.Context, root, generation, binding string) (Lifecycle, error) {
	return revokeWithSetup(ctx, root, generation, binding, syncCleanupDirectory)
}

func revokeForSetup(ctx context.Context, root string, syncIsolation func(int) error) (Lifecycle, error) {
	return revokeWithSetup(ctx, root, "", "", syncIsolation)
}

func revokeWithSetup(ctx context.Context, root, generation, binding string, syncIsolation func(int) error) (Lifecycle, error) {
	var observed Lifecycle
	err := withCleanupDirectory(ctx, root, func(dir int) error {
		observed = inspectLifecycleAt(dir)
		if observed.Active.Err != nil {
			return observed.Active.Err
		}
		fresh := observed.Active.Present()
		bound := generation != "" && (boundAuthorityAt(dir, generation, binding, "pending") ||
			boundAuthorityAt(dir, generation, binding, "complete"))
		scratch := captureScratchForRevocationAt(dir, observed, generation, bound)
		cleanupBinding := ""
		if bound {
			cleanupBinding = binding
		}
		if observed.DeferredRevocation.Present() {
			if fresh {
				return errors.Join(ErrRevocationPending, observed.DeferredRevocation.Err)
			}
			return finishDeferredRevocationAt(dir, &observed, false, scratch, cleanupBinding, syncIsolation)
		}
		if fresh {
			// Retire an authenticated, key-bearing mode update with the
			// original key still available. Only the private deferred slot
			// can retain it after durable capture isolation.
			needsKey := false
			for _, item := range scratch {
				if item.name != pendingName || len(item.data) != 0 {
					needsKey = true
				}
			}
			var err error
			if !needsKey {
				err = publishSetupRevocationAt(dir, observed.Active.Generation, cleanupBinding)
			}
			if needsKey || err != nil {
				if moveErr := unix.Renameat(dir, activationName, dir, deferredRevocationName); moveErr != nil {
					return errors.Join(err, errors.New("cannot isolate visualizer activation for deferred revocation"))
				}
				observed.DeferredRevocation, observed.Active = observed.Active, LifecycleEvidence{}
				return finishDeferredRevocationAt(dir, &observed, true, scratch, cleanupBinding, syncIsolation)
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
		modeErr := retireCaptureScratchAt(dir, &observed, scratch)
		return errors.Join(modeErr, purgeRevokedRecordingsAt(dir, observed, fresh))
	})
	if observed.CaptureStopDurable && observed.DeferredRevocation.Generation != "" && !observed.RevocationDurable {
		err = errors.Join(fmt.Errorf("visualizer recording is stopped and %w", ErrDeferredRevocation), err)
	}
	return observed, err
}

func finishDeferredRevocationAt(dir int, observed *Lifecycle, fresh bool, scratch []verifiedScratch, binding string, syncIsolation func(int) error) error {
	deferred := observed.DeferredRevocation
	if deferred.Err != nil || (observed.RevokedGeneration != "" && observed.RevokedGeneration != deferred.Generation) {
		return errors.Join(ErrRevocationPending, deferred.Err)
	}
	if err := syncIsolation(dir); err != nil {
		return errors.Join(ErrCaptureRevocationUncertain, err)
	}
	observed.CaptureStopDurable = true
	modeErr := retireCaptureScratchAt(dir, observed, scratch)
	purgeErr := purgeRevokedRecordingsAt(dir, *observed, fresh)
	if modeErr != nil {
		return errors.Join(modeErr, purgeErr)
	}
	if observed.RevokedGeneration == "" {
		if err := publishSetupRevocationAt(dir, deferred.Generation, binding); err != nil {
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

type verifiedScratch struct {
	name string
	info unix.Stat_t
	data []byte
}

func captureScratchForRevocationAt(dir int, observed Lifecycle, generation string, bound bool) []verifiedScratch {
	if observed.Prepared.Present() {
		return nil
	}
	source := activationName
	if observed.DeferredRevocation.Present() {
		source = deferredRevocationName
	}
	active, activeErr := readActivationAt(dir, source)
	exactBound := bound && (activeErr == nil && active.Generation == generation || observed.RevokedGeneration == generation)
	if exactBound && (observed.RevocationReserve.Present() && observed.RevocationReserve.Generation != generation ||
		observed.ReservationStage.Present() && observed.ReservationStage.Generation != generation) {
		exactBound = false
	}
	var scratch []verifiedScratch
	if observed.Provisional.Present() {
		file, info, data, err := readScratchAt(dir, pendingName, false)
		if err == nil {
			defer file.Close()
			document, readErr := readActivationAt(dir, pendingName)
			if info.Nlink == 1 && (len(data) == 0 && exactBound ||
				readErr == nil && activeErr == nil && matchingCaptureUpdate(active, document)) {
				scratch = append(scratch, verifiedScratch{pendingName, info, data})
			}
		}
	}
	mode, _, err := lifecycleScratchAt(dir)
	if err != nil || mode == "" {
		return scratch
	}
	gen, stamp, valid := modeStageIdentity(mode)
	if !valid {
		return scratch
	}
	file, info, data, err := readScratchAt(dir, mode, false)
	if err != nil {
		return scratch
	}
	defer file.Close()
	matches := false
	switch {
	case activeErr == nil && active.Generation == gen && (active.ActivatedAtMS == 0 || active.ActivatedAtMS == stamp):
		active.ActivatedAtMS = stamp
		matches = matchesCaptureStage(data, active)
	}
	if info.Nlink == 1 && matches {
		scratch = append(scratch, verifiedScratch{mode, info, data})
	}
	return scratch
}

// The scheduler may expire rows for an already isolated, matching lifecycle
// even when mode scratch cannot be retired. This test gives no authority to
// remove that scratch or to finish native cleanup.
func captureScratchAllowsRetentionAt(dir int, observed Lifecycle, generation string) bool {
	var deferred activation
	if observed.DeferredRevocation.Present() {
		var err error
		deferred, err = readActivationAt(dir, deferredRevocationName)
		if err != nil || deferred.Generation != generation {
			return false
		}
	}
	mode, _, err := lifecycleScratchAt(dir)
	if err != nil {
		return false
	}
	if observed.Provisional.Present() {
		file, info, data, err := readScratchAt(dir, pendingName, false)
		if err != nil {
			return false
		}
		file.Close()
		if info.Nlink != 1 {
			return false
		}
		if len(data) != 0 {
			document, err := readActivationAt(dir, pendingName)
			if err != nil || document.Generation != generation || document.ActivatedAtMS <= 0 ||
				deferred.Generation != "" && !matchingCaptureUpdate(deferred, document) {
				return false
			}
		}
	}
	if mode != "" {
		gen, stamp, valid := modeStageIdentity(mode)
		if !valid || gen != generation {
			return false
		}
		file, info, data, err := readScratchAt(dir, mode, false)
		if err != nil {
			return false
		}
		file.Close()
		if info.Nlink != 1 {
			return false
		}
		if deferred.Generation != "" {
			if deferred.ActivatedAtMS != 0 && deferred.ActivatedAtMS != stamp {
				return false
			}
			deferred.ActivatedAtMS = stamp
			return matchesCaptureStage(data, deferred)
		}
		return captureStageHasRetentionShape(data, generation, stamp)
	}
	return !observed.CaptureStage.Present()
}

func captureStageHasRetentionShape(data []byte, generation string, stamp int64) bool {
	var complete activation
	if json.Unmarshal(data, &complete) == nil && !complete.Revoked && complete.LegacyBinding == "" &&
		complete.Generation == generation && complete.ActivatedAtMS == stamp && isHex(complete.Key, 32) {
		return true
	}
	for _, detailed := range []bool{false, true} {
		keyPrefix := []byte(fmt.Sprintf(`{"generation":%q,"detailed":%t,"key":"`, generation, detailed))
		if bytes.HasPrefix(keyPrefix, data) {
			return true
		}
		key, ok := bytes.CutPrefix(data, keyPrefix)
		if !ok {
			continue
		}
		key = key[:min(len(key), 64)]
		for _, managed := range []bool{false, true} {
			expected := activation{Generation: generation, Detailed: detailed, SetupManaged: managed,
				ActivatedAtMS: stamp, Key: string(key) + strings.Repeat("0", 64-len(key))}
			if isHex(expected.Key, 32) && bytes.HasPrefix(activationBytes(expected), data) {
				return true
			}
		}
	}
	return false
}

func retireCaptureScratchAt(dir int, observed *Lifecycle, scratch []verifiedScratch) error {
	defer func() {
		// A disappeared name does not prove that no competing scratch or
		// preparation remains. Reinspect before authorizing teardown.
		current := inspectLifecycleAt(dir)
		observed.Prepared = current.Prepared
		observed.Provisional = current.Provisional
		observed.CaptureStage = current.CaptureStage
	}()
	for _, item := range scratch {
		var current unix.Stat_t
		err := unix.Fstatat(dir, item.name, &current, unix.AT_SYMLINK_NOFOLLOW)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !privateScratch(current) || current.Dev != item.info.Dev || current.Ino != item.info.Ino ||
			current.Nlink != 1 || current.Size != int64(len(item.data)) {
			continue
		}
		file, info, data, err := readScratchAt(dir, item.name, false)
		if errors.Is(err, os.ErrNotExist) {
			// The verified scratch no longer exists. Recheck lifecycle
			// on the next operation rather than removing another file.
		} else if errors.Is(err, ErrPreparationMismatch) {
			continue
		} else if err != nil {
			return err
		} else {
			file.Close()
			if info.Dev != item.info.Dev || info.Ino != item.info.Ino || info.Nlink != 1 || !bytes.Equal(data, item.data) {
				// It no longer has the verified identity. Preserve the
				// contradiction, without keeping a deferred key for it.
				continue
			}
			if err := removeVerifiedScratchAt(dir, item.name, info); err != nil {
				return err
			}
		}
	}
	return nil
}

func matchingCaptureUpdate(active, pending activation) bool {
	if active.Generation != pending.Generation || active.Key != pending.Key ||
		active.SetupManaged != pending.SetupManaged {
		return false
	}
	modeChanged := active.ActivatedAtMS > 0 && pending.ActivatedAtMS == active.ActivatedAtMS && pending.Detailed != active.Detailed
	legacyBoundarySet := active.ActivatedAtMS == 0 && pending.ActivatedAtMS > 0
	return modeChanged || legacyBoundarySet
}

func modeStageIdentity(name string) (string, int64, bool) {
	generation, boundary, ok := strings.Cut(strings.TrimPrefix(name, captureStagePrefix), "-")
	stamp, err := strconv.ParseInt(boundary, 10, 64)
	return generation, stamp, ok && validStagedGeneration(generation) && err == nil &&
		stamp > 0 && boundary == strconv.FormatInt(stamp, 10)
}

func matchesCaptureStage(data []byte, expected activation) bool {
	var complete activation
	decoded := json.Unmarshal(data, &complete) == nil
	for _, detailed := range []bool{false, true} {
		expected.Detailed = detailed
		if decoded && complete == expected || bytes.HasPrefix(activationBytes(expected), data) {
			return true
		}
	}
	return false
}

// updateCaptureAt runs under the lifecycle lock. The durable stage name
// denies detailed capture until the exact activation update is published.
func updateCaptureAt(dir int, current activation, detailed bool, binding string) (activation, bool, error) {
	mode, reserveStage, err := lifecycleScratchAt(dir)
	if err != nil || reserveStage != "" {
		return activation{}, false, errors.Join(ErrPreparationPending, err)
	}
	var old unix.Stat_t
	oldErr := unix.Fstatat(dir, pendingName, &old, unix.AT_SYMLINK_NOFOLLOW)
	hasOld := oldErr == nil
	if !hasOld && !errors.Is(oldErr, os.ErrNotExist) {
		return activation{}, false, oldErr
	}
	if mode == "" && !hasOld && current.Detailed == detailed && current.ActivatedAtMS != 0 {
		return activation{}, false, nil
	}
	if err := requireNoPreparationAt(dir, preparedName); err != nil {
		return activation{}, false, err
	}
	reserve, err := readActivationDocumentAt(dir, revocationPendingName)
	if err != nil || !reserve.Revoked || reserve.Generation != current.Generation ||
		reserve.SetupManaged != current.SetupManaged || !recordingAllowedAt(dir, current) {
		return activation{}, false, errors.Join(ErrPreparationPending, err)
	}
	next := current
	next.Detailed = detailed
	if hasOld {
		if !privateScratch(old) || old.Nlink != 1 {
			return activation{}, false, ErrPreparationPending
		}
		pending, err := readActivationAt(dir, pendingName)
		switch {
		case err == nil && matchingCaptureUpdate(current, pending):
			next.ActivatedAtMS = pending.ActivatedAtMS
		case old.Size == 0 && boundAuthorityAt(dir, current.Generation, binding, "registered"):
			// A matching verified setup can replace an ambiguous old intent.
		default:
			return activation{}, false, errors.Join(ErrPreparationPending, err)
		}
	}
	create := mode == ""
	if create {
		if next.ActivatedAtMS == 0 {
			next.ActivatedAtMS = time.Now().UnixMilli()
		}
		mode = captureStagePrefix + current.Generation + "-" + strconv.FormatInt(next.ActivatedAtMS, 10)
	} else {
		generation, boundary, valid := modeStageIdentity(mode)
		if !valid || generation != current.Generation || next.ActivatedAtMS != 0 && boundary != next.ActivatedAtMS {
			return activation{}, false, ErrPreparationMismatch
		}
		next.ActivatedAtMS = boundary
	}
	stage, info, data, err := readScratchAt(dir, mode, create)
	if err != nil {
		return activation{}, false, err
	}
	defer stage.Close()
	if info.Nlink != 1 || !matchesCaptureStage(data, next) {
		return activation{}, false, ErrPreparationMismatch
	}
	// Persist the veto before writing any payload or removing the old veto.
	if err := syncCleanupDirectory(dir); err != nil {
		return activation{}, false, err
	}
	if hasOld {
		if err := removeVerifiedScratchAt(dir, pendingName, old); err != nil {
			return activation{}, false, err
		}
	}
	if err := persistStage(stage, activationBytes(next)); err != nil {
		return activation{}, false, errors.New("cannot persist the pending capture update")
	}
	if !sameScratchAt(dir, mode, info) {
		return activation{}, false, ErrPreparationMismatch
	}
	if err := unix.Renameat(dir, mode, dir, activationName); err != nil {
		return activation{}, false, errors.New("cannot publish the pending capture update")
	}
	return next, true, syncCleanupDirectory(dir)
}

func purgeRevokedRecordingsAt(dir int, observed Lifecycle, fresh bool) error {
	if !fresh && (observed.Prepared.Present() || observed.Provisional.Present() || observed.CaptureStage.Present()) {
		// With no live generation to establish payload ownership, leave
		// residual SQLite files for explicit recovery of the staged state.
		return errors.Join(ErrPreparationPending, observed.Prepared.Err, observed.Provisional.Err)
	}
	return purgeRecordingFilesAt(dir, databaseFiles[:])
}

func publishSetupRevocationAt(dir int, generation, binding string) error {
	if err := reserveForRevocationAt(dir, generation, binding); err != nil {
		return err
	}
	if err := unix.Renameat(dir, revocationPendingName, dir, activationName); err != nil {
		return errors.New("cannot publish visualizer revocation")
	}
	return nil
}

func reserveForRevocationAt(dir int, generation, binding string) error {
	// Reuse the published reserve when it exists. A verified legacy
	// adoption may instead have interrupted its bound reservation while
	// the legacy activation was still live.
	if _, err := readActivationDocumentAt(dir, revocationPendingName); binding != "" && errors.Is(err, ErrInactive) {
		a, authorityErr := readRecordingAuthorityAt(dir)
		_, stage, stageErr := lifecycleScratchAt(dir)
		if authorityErr == nil && a.Legacy && stageErr == nil && stage != "" {
			file, info, prefix, err := readScratchAt(dir, stage, false)
			if err != nil {
				return err
			}
			file.Close()
			proof := activation{Generation: generation, Revoked: true, LegacyBinding: binding}
			if info.Nlink == 1 && bytes.HasPrefix(activationBytes(proof), prefix) {
				return publishKeylessReserveAt(dir, proof, false)
			}
		}
	}
	return reserveSetupRevocationAt(dir, generation)
}

func reserveSetupRevocationAt(dir int, generation string) error {
	return reserveRevocationAt(dir, generation, false)
}

func reserveRevocationAt(dir int, generation string, setupManaged bool) error {
	wanted := activation{Generation: generation, Revoked: true, SetupManaged: setupManaged}
	reserved, err := readActivationDocumentAt(dir, revocationPendingName)
	if err == nil {
		if !reserved.Revoked || reserved.Generation != generation || setupManaged && !reserved.SetupManaged {
			return ErrRevocationPending
		}
		wanted = reserved
	} else if !errors.Is(err, ErrInactive) {
		return errors.Join(ErrRevocationPending, err)
	}
	return publishKeylessReserveAt(dir, wanted, false)
}

// Publish a complete keyless record without overwriting the final slot. An
// interrupted link leaves two names for the same verified record.
func publishKeylessReserveAt(dir int, wanted activation, replaceEmpty bool) error {
	_, stageName, err := lifecycleScratchAt(dir)
	if err != nil {
		return err
	}
	expectedName := reserveStagePrefix + wanted.Generation
	if stageName != "" && stageName != expectedName && (stageName != legacyReserveStageName || wanted.LegacyBinding == "") {
		return ErrRevocationPending
	}
	reserved, reserveErr := readActivationDocumentAt(dir, revocationPendingName)
	var empty unix.Stat_t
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
		if !replaceEmpty || unix.Fstatat(dir, revocationPendingName, &empty, unix.AT_SYMLINK_NOFOLLOW) != nil ||
			!privateScratch(empty) || empty.Nlink != 1 || empty.Size != 0 {
			return errors.Join(ErrRevocationPending, reserveErr)
		}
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
		if empty.Nlink != 0 {
			if err := removeVerifiedScratchAt(dir, revocationPendingName, empty); err != nil {
				return err
			}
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
	case observed.Prepared.Present() || observed.Provisional.Present() ||
		observed.CaptureStage.Present() || observed.ReservationStage.Present():
		return observed, errors.Join(ErrPreparationPending, observed.Prepared.Err, observed.Provisional.Err,
			observed.CaptureStage.Err, observed.ReservationStage.Err)
	}
	if err := requireNoRecordingFilesAt(dir, databaseFiles[:]); err != nil {
		return observed, err
	}
	return observed, nil
}
