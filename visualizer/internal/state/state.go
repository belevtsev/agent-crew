// Package state owns activation and per-operation coordination for recordings.
package state

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"golang.org/x/sys/unix"
)

const (
	DefaultRetentionDays = 30
	DatabaseName         = "recordings.sqlite3"
	activationName       = "activation.json"
	pendingName          = ".activation.pending"
	preparedName         = "prepared.json"
	lockName             = "lifecycle.lock"
	lockTimeout          = 5 * time.Second
)

var (
	ErrInactive             = errors.New("visualizer is inactive")
	ErrAlreadyActive        = errors.New("visualizer is already active")
	ErrPreparationPending   = errors.New("visualizer activation is already pending")
	ErrLifecycleLockMissing = errors.New("visualizer lifecycle lock is missing while recording state remains")
)

type Config struct {
	Root          string
	Generation    string
	Detailed      bool
	RetentionDays int
}

type activation struct {
	Generation    string `json:"generation"`
	Detailed      bool   `json:"detailed"`
	Key           string `json:"key,omitempty"`
	ActivatedAtMS int64  `json:"activated_at_ms,omitempty"`
	Revoked       bool   `json:"revoked,omitempty"`
	SetupManaged  bool   `json:"setup_managed,omitempty"`
	LegacyBinding string `json:"legacy_binding,omitempty"`
}

func (a activation) config(root string) Config {
	return Config{Root: root, Generation: a.Generation, Detailed: a.Detailed, RetentionDays: DefaultRetentionDays}
}

// Enable activates a state root or updates the current generation's capture mode.
func Enable(ctx context.Context, root string, detailed bool) (Config, error) {
	return enable(ctx, root, detailed, "", "")
}

// EnableBound resumes a mode update for an installation whose registration
// and cleanup witness were verified by setup.
func EnableBound(ctx context.Context, config Config, detailed bool, binding string) (Config, error) {
	return enable(ctx, config.Root, detailed, config.Generation, binding)
}

func enable(ctx context.Context, root string, detailed bool, generation, binding string) (Config, error) {
	root, err := absoluteRoot(root)
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = withLockedDirectory(ctx, root, true, func(dir int) error {
		if err := requireNoDeferredRevocationAt(dir); err != nil {
			return err
		}
		current, err := readActivationAt(dir, activationName)
		if err == nil && current.SetupManaged && !recordingAllowedAt(dir, current) {
			return ErrInactive
		}
		if errors.Is(err, ErrInactive) {
			if generation != "" {
				return ErrInactive
			}
			if err := errors.Join(requireNoPreparation(root), requireNoScratchAt(dir)); err != nil {
				return err
			}
			// A previous disable may have committed revocation before interruption.
			if err := resetInactiveData(root); err != nil {
				return err
			}
			current, err = newActivation(detailed)
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			if generation != "" && (current.Generation != generation || !boundAuthorityAt(dir, generation, binding, "registered")) {
				return ErrPreparationMismatch
			}
			resumed, published, err := updateCaptureAt(dir, current, detailed, binding)
			if err != nil {
				return err
			}
			if published {
				config = resumed.config(root)
				return nil
			}
		}
		if err := reserveSetupRevocationAt(dir, current.Generation); err != nil {
			return err
		}
		if current.Detailed != detailed || current.ActivatedAtMS == 0 {
			current.Detailed = detailed
			if current.ActivatedAtMS == 0 {
				current.ActivatedAtMS = time.Now().UnixMilli()
			}
			if err := writeActivation(root, activationName, current); err != nil {
				return err
			}
		}
		config = current.config(root)
		return nil
	})
	return config, err
}

// Load returns the currently active configuration.
func Load(ctx context.Context, root string) (Config, error) {
	return loadActivation(ctx, root, readRecordingActivationAt)
}

// LoadForEnable identifies the existing installation for setup verification
// during an interrupted capture-mode update. Recording clients still use Load
// and must not obtain an active recording lease via this function.
func LoadForEnable(ctx context.Context, root string) (Config, error) {
	return loadActivation(ctx, root, readSetupActivationAt)
}

func loadActivation(ctx context.Context, root string, read func(int) (activation, error)) (Config, error) {
	root, err := absoluteRoot(root)
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = withLockedDirectory(ctx, root, false, func(dir int) error {
		current, err := read(dir)
		if err == nil {
			config = current.config(root)
		}
		return err
	})
	return config, err
}

// CheckInactive verifies that no activation, revocation, or preparation
// evidence exists. It leaves a pristine state root untouched. Callers
// finalizing cleanup must also establish that the recording purge succeeded.
func CheckInactive(ctx context.Context, root string) error {
	return withCleanupDirectory(ctx, root, requireInactiveAt)
}

// Disable revokes the current generation and removes its recording data.
func Disable(ctx context.Context, root string) error {
	_, err := DisableWithOutcome(ctx, root)
	return err
}

// DisableWithOutcome reports whether the activation is absent or was revoked.
// If purge fails after revocation, callers may clean up registrations while
// retaining the state needed to retry the purge.
func DisableWithOutcome(ctx context.Context, root string) (revoked bool, err error) {
	root, err = absoluteRoot(root)
	if err != nil {
		return false, err
	}
	err = withLockedDirectory(ctx, root, false, func(dir int) error {
		if err := requireNoScratchAt(dir); err != nil {
			return err
		}
		if err := removeIfPresent(filepath.Join(root, activationName)); err != nil {
			return errors.New("cannot revoke visualizer activation")
		}
		revoked = true
		// Persist revocation before removing any data. A later retry or enable
		// can finish deleting files after interruption.
		revokeErr := syncRoot(root)
		removeErr := removeRecordingFiles(root)
		return errors.Join(revokeErr, removeErr, syncRoot(root))
	})
	if errors.Is(err, ErrInactive) {
		return true, nil
	}
	return revoked, err
}

// WithActive holds the lifecycle lock from activation validation through the
// end of one operation. The callback must not call another state operation.
func WithActive(ctx context.Context, config Config, operation func([32]byte) error) error {
	return withActivation(ctx, config, func(current activation) error {
		var key [32]byte
		if _, err := hex.Decode(key[:], []byte(current.Key)); err != nil {
			return errors.New("invalid visualizer identity key")
		}
		return operation(key)
	})
}

// ActivatedAt returns the generation's immutable admission boundary. A legacy
// activation without recorded publication time has a zero boundary.
func ActivatedAt(ctx context.Context, config Config) (time.Time, error) {
	var at time.Time
	err := withActivation(ctx, config, func(current activation) error {
		if current.ActivatedAtMS > 0 {
			at = time.UnixMilli(current.ActivatedAtMS).UTC()
		}
		return nil
	})
	return at, err
}

func withActivation(ctx context.Context, config Config, operation func(activation) error) error {
	root, err := absoluteRoot(config.Root)
	if err != nil {
		return err
	}
	return withLockedDirectory(ctx, root, false, func(dir int) error {
		current, err := readRecordingActivationAt(dir)
		if err != nil {
			return err
		}
		if current.config(root) != config {
			return ErrInactive
		}
		return operation(current)
	})
}

func absoluteRoot(root string) (string, error) {
	if root == "" || !filepath.IsAbs(root) {
		return "", errors.New("visualizer state root must be an absolute path")
	}
	return filepath.Clean(root), nil
}

func withLock(ctx context.Context, root string, create bool, operation func() error) error {
	return withLockedDirectory(ctx, root, create, func(int) error { return operation() })
}

func withLockedDirectory(ctx context.Context, root string, create bool, operation func(int) error) error {
	ctx, cancel := context.WithTimeout(ctx, lockTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	if create {
		if err := os.MkdirAll(root, 0o700); err != nil {
			return errors.New("cannot create visualizer state root")
		}
	}
	dir, err := unix.Open(root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, os.ErrNotExist) {
		return ErrInactive
	}
	if err != nil {
		return errors.New("cannot open visualizer state root")
	}
	defer unix.Close(dir)
	var info unix.Stat_t
	if err := unix.Fstat(dir, &info); err != nil || info.Mode&0o777 != 0o700 || int(info.Uid) != os.Geteuid() {
		return errors.New("visualizer state root must be a directory private to this user")
	}

	lock, err := openLifecycleLock(dir, create)
	if err != nil {
		return err
	}
	defer lock.Close()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return operation(dir)
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EINTR) {
			return errors.New("cannot acquire visualizer lifecycle lock")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func openLifecycleLock(dir int, create bool) (*os.File, error) {
	lock, err := privateFileAt(dir, lockName, 0, true)
	if errors.Is(err, os.ErrNotExist) {
		managed, inspectErr := hasManagedState(dir)
		if inspectErr != nil {
			return nil, inspectErr
		}
		switch {
		case managed:
			// A concurrent prepare may have created the lock before publishing
			// state. Missing it again means another process may still hold the
			// original inode. Only that inode can coordinate revocation.
			lock, err = privateFileAt(dir, lockName, 0, true)
			if errors.Is(err, os.ErrNotExist) {
				return nil, ErrLifecycleLockMissing
			}
		case !create:
			return nil, ErrInactive
		default:
			lock, err = privateFileAt(dir, lockName, unix.O_CREAT, true)
		}
	}
	if err != nil {
		return nil, errors.New("cannot open visualizer lifecycle lock")
	}
	return lock, nil
}

func hasManagedState(dir int) (bool, error) {
	for _, name := range append([]string{activationName, preparedName, revocationPendingName, deferredRevocationName}, recordingFiles[:]...) {
		var info unix.Stat_t
		err := unix.Fstatat(dir, name, &info, unix.AT_SYMLINK_NOFOLLOW)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return false, errors.New("cannot inspect visualizer state while opening lifecycle lock")
		}
	}
	mode, reserve, err := lifecycleScratchAt(dir)
	return mode != "" || reserve != "", err
}

func privateFileAt(dir int, path string, flags int, writable bool) (*os.File, error) {
	access := unix.O_RDONLY
	if writable {
		access = unix.O_RDWR
	}
	fd, err := unix.Openat(dir, path, access|flags|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		file.Close()
		return nil, errors.New("visualizer state file must be private and regular")
	}
	return file, nil
}

func newActivation(detailed bool) (activation, error) {
	var entropy [48]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return activation{}, errors.New("cannot generate visualizer activation")
	}
	return activation{
		Generation: hex.EncodeToString(entropy[:16]),
		Key:        hex.EncodeToString(entropy[16:]),
		Detailed:   detailed,
	}, nil
}

func readActivation(root, name string) (activation, error) {
	return readActivationAt(unix.AT_FDCWD, filepath.Join(root, name))
}

func readRecordingActivationAt(dir int) (activation, error) {
	current, err := readSetupActivationAt(dir)
	if err == nil && current.Detailed {
		// The old slot also covered mode updates. Even an empty or partial
		// write can be an interrupted opt-out, so deny detailed capture
		// without treating its contents as a new consent decision.
		var info unix.Stat_t
		if err := unix.Fstatat(dir, pendingName, &info, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, os.ErrNotExist) {
			return activation{}, ErrInactive
		}
		mode, _, err := lifecycleScratchAt(dir)
		if err != nil || mode != "" {
			return activation{}, ErrInactive
		}
	}
	return current, err
}

func readSetupActivationAt(dir int) (activation, error) {
	err := requireNoDeferredRevocationAt(dir)
	if errors.Is(err, ErrRevocationPending) {
		return activation{}, ErrInactive
	}
	if err != nil {
		return activation{}, err
	}
	current, err := readActivationAt(dir, activationName)
	if errors.Is(err, ErrRevocationPending) || err == nil && !recordingAllowedAt(dir, current) {
		return activation{}, ErrInactive
	}
	return current, err
}

// The setup authority wire format is published by setup. Read it directly
// under the lifecycle lock so cached recording clients obey cleanup phases
// without taking the setup lock in the opposite order.
type recordingSetupAuthority struct {
	Generation       string `json:"generation"`
	Phase            string `json:"phase"`
	Binding          string `json:"binding"`
	RegistrationRoot string `json:"registration_root"`
	Legacy           bool   `json:"legacy"`
	Epoch            string `json:"epoch"`
	Observations     string `json:"observations_sha256"`
}

const setupAuthorityName = "setup.authority.json"

func recordingAllowedAt(dir int, active activation) bool {
	for _, name := range []string{"setup.authority-claimed.json", "setup.incoming-pending", "setup.incoming-observations.json", "setup.incoming-callers.json", "setup.incoming-uncertain", "setup.disable-transition.json"} {
		var info unix.Stat_t
		if err := unix.Fstatat(dir, name, &info, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	reserved, reserveErr := readActivationDocumentAt(dir, revocationPendingName)
	if reserveErr == nil && (!reserved.Revoked || reserved.Generation != active.Generation) {
		return false
	}
	authority, err := readRecordingAuthorityAt(dir)
	if errors.Is(err, os.ErrNotExist) {
		// Standalone and pre-authority legacy activations are still readable.
		return !active.SetupManaged && (reserveErr != nil || !reserved.SetupManaged)
	}
	if err != nil || !authority.admits(active.Generation) {
		return false
	}
	// Consuming the reserve leaves the earlier activation unusable.
	return reserveErr == nil
}

func readRecordingAuthorityAt(dir int) (recordingSetupAuthority, error) {
	file, err := privateFileAt(dir, setupAuthorityName, 0, false)
	if err != nil {
		return recordingSetupAuthority{}, err
	}
	defer file.Close()
	var info unix.Stat_t
	const limit = 16 << 10
	if err := unix.Fstat(int(file.Fd()), &info); err != nil || int(info.Uid) != os.Geteuid() ||
		info.Mode&0o7777 != 0o600 || info.Size > limit {
		return recordingSetupAuthority{}, ErrPreparationMismatch
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	var authority recordingSetupAuthority
	if err != nil || len(data) > limit || json.Unmarshal(data, &authority) != nil {
		return recordingSetupAuthority{}, ErrPreparationMismatch
	}
	return authority, nil
}

func boundAuthorityAt(dir int, generation, binding, phase string) bool {
	a, err := readRecordingAuthorityAt(dir)
	return err == nil && isHex(binding, 32) && a.Generation == generation &&
		a.Binding == binding && a.Phase == phase && a.RegistrationRoot != "" &&
		(phase != "registered" || a.admits(generation))
}

func (a recordingSetupAuthority) admits(generation string) bool {
	if !validStagedGeneration(a.Generation) || a.Generation != generation ||
		a.Phase != "registered" || a.Epoch != "" || a.Observations != "" ||
		(a.Binding == "") != (a.RegistrationRoot == "") {
		return false
	}
	if a.Binding == "" {
		return true
	}
	path := a.RegistrationRoot
	return isHex(a.Binding, 32) && a.Binding == strings.ToLower(a.Binding) &&
		filepath.IsAbs(path) && path != "/" && filepath.Clean(path) == path &&
		strings.IndexFunc(path, unicode.IsControl) < 0
}

func readActivationAt(dir int, name string) (activation, error) {
	current, err := readActivationDocumentAt(dir, name)
	if err == nil && current.Revoked {
		if filepath.Base(name) == activationName {
			return activation{}, ErrRevocationPending
		}
		return activation{}, errors.New("invalid visualizer preparation")
	}
	return current, err
}

func readActivationDocumentAt(dir int, name string) (activation, error) {
	file, err := privateFileAt(dir, name, 0, false)
	if errors.Is(err, os.ErrNotExist) {
		return activation{}, ErrInactive
	}
	if err != nil {
		return activation{}, errors.New("cannot read visualizer activation")
	}
	defer file.Close()
	return readActivationDocument(file)
}

func readActivationDocument(file *os.File) (activation, error) {
	var info unix.Stat_t
	if err := unix.Fstat(int(file.Fd()), &info); err != nil || int(info.Uid) != os.Geteuid() {
		return activation{}, errors.New("cannot verify visualizer activation owner")
	}
	const limit = 1024
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	var current activation
	if err != nil || len(data) > limit || json.Unmarshal(data, &current) != nil || !isHex(current.Generation, 16) ||
		(current.Revoked && (current.Key != "" || current.Detailed || current.ActivatedAtMS != 0)) ||
		(!current.Revoked && !isHex(current.Key, 32)) ||
		(current.LegacyBinding != "" && (!current.Revoked || current.SetupManaged ||
			!isHex(current.LegacyBinding, 32) || strings.ToLower(current.LegacyBinding) != current.LegacyBinding)) {
		return activation{}, errors.New("invalid visualizer activation")
	}
	return current, nil
}

func isHex(value string, length int) bool {
	if len(value) != 2*length {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func writeActivation(root, name string, current activation) error {
	pending := filepath.Join(root, pendingName)
	file, err := privateFileAt(unix.AT_FDCWD, pending, unix.O_CREAT|unix.O_EXCL, true)
	if errors.Is(err, os.ErrExist) {
		return ErrPreparationPending
	}
	if err != nil {
		return errors.New("cannot prepare visualizer activation")
	}
	defer removeIfPresent(pending)
	writeErr := json.NewEncoder(file).Encode(current)
	syncErr := file.Sync()
	closeErr := file.Close()
	if errors.Join(writeErr, syncErr, closeErr) != nil {
		return errors.New("cannot persist visualizer activation")
	}
	if err := os.Rename(pending, filepath.Join(root, name)); err != nil {
		return errors.New("cannot publish visualizer activation")
	}
	return syncRoot(root)
}

func removeIfPresent(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

var databaseFiles = [...]string{DatabaseName, DatabaseName + "-journal", DatabaseName + "-wal", DatabaseName + "-shm"}
var recordingFiles = append(databaseFiles[:], pendingName)

func removeRecordingFiles(root string) error {
	var removeErr error
	for _, name := range recordingFiles {
		removeErr = errors.Join(removeErr, removeIfPresent(filepath.Join(root, name)))
	}
	removeErr = errors.Join(removeErr, removeIfPresent(filepath.Join(root, preparedName)),
		removeIfPresent(filepath.Join(root, revocationPendingName)),
		removeIfPresent(filepath.Join(root, deferredRevocationName)))
	if removeErr != nil {
		return errors.New("cannot remove visualizer recording files")
	}
	return nil
}

// Make old data removal durable before any new generation can be published.
func resetInactiveData(root string) error {
	if err := removeRecordingFiles(root); err != nil {
		return err
	}
	return syncRoot(root)
}

func syncRoot(root string) error {
	file, err := os.Open(root)
	if err != nil {
		return errors.New("cannot open visualizer state root for sync")
	}
	defer file.Close()
	if err := file.Sync(); err != nil {
		return errors.New("cannot persist visualizer state directory")
	}
	return nil
}

// Prepare reserves an inactive generation for the installer. Commit publishes
// it after the client integrations and cleanup schedule are ready.
func Prepare(ctx context.Context, root string, detailed bool) (Config, error) {
	return prepare(ctx, root, detailed, "")
}

// PrepareWithGeneration reserves a caller-generated identity after the caller
// durably journals it. An exact retry keeps the original preparation and key.
func PrepareWithGeneration(ctx context.Context, root string, detailed bool, generation string) (Config, error) {
	if !validStagedGeneration(generation) {
		return Config{}, errors.New("invalid visualizer activation generation")
	}
	return prepare(ctx, root, detailed, generation)
}

func prepare(ctx context.Context, root string, detailed bool, generation string) (Config, error) {
	root, err := absoluteRoot(root)
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = withLockedDirectory(ctx, root, true, func(dir int) error {
		if err := requireNoDeferredRevocationAt(dir); err != nil {
			return err
		}
		if _, err := readActivationAt(dir, activationName); err == nil {
			return ErrAlreadyActive
		} else if !errors.Is(err, ErrInactive) {
			return err
		}
		if err := errors.Join(requireNoPreparationAt(dir, pendingName), requireNoScratchAt(dir)); err != nil {
			return err
		}
		if prepared, err := readActivation(root, preparedName); err == nil {
			if prepared.Generation != generation || prepared.Detailed != detailed {
				return ErrPreparationPending
			}
			config = prepared.config(root)
			return syncRoot(root)
		} else if !errors.Is(err, ErrInactive) {
			return err
		}
		if err := resetInactiveData(root); err != nil {
			return err
		}
		current, err := newActivation(detailed)
		if err != nil {
			return err
		}
		if generation != "" {
			current.Generation = generation
		}
		config = current.config(root)
		return writeActivation(root, preparedName, current)
	})
	return config, err
}

func requireNoPreparation(root string) error {
	return errors.Join(
		requireNoPreparationAt(unix.AT_FDCWD, filepath.Join(root, preparedName)),
		requireNoPreparationAt(unix.AT_FDCWD, filepath.Join(root, pendingName)),
	)
}

func requireNoPreparationAt(dir int, name string) error {
	_, err := readActivationAt(dir, name)
	if errors.Is(err, ErrInactive) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrPreparationPending
}

// Commit publishes the prepared generation. Retrying it after publication is
// safe when the current activation still matches the preparation.
func Commit(ctx context.Context, config Config) error {
	root, err := absoluteRoot(config.Root)
	if err != nil {
		return err
	}
	return withLockedDirectory(ctx, root, false, func(dir int) error {
		if err := requireNoDeferredRevocationAt(dir); err != nil {
			return err
		}
		current, err := readActivationAt(dir, activationName)
		if err == nil {
			if current.config(root) == config {
				if current.SetupManaged && !recordingAllowedAt(dir, current) {
					return ErrInactive
				}
				if err := reserveSetupRevocationAt(dir, current.Generation); err != nil {
					return err
				}
				return syncCleanupDirectory(dir)
			}
			return ErrAlreadyActive
		}
		if !errors.Is(err, ErrInactive) {
			return err
		}
		prepared, err := readActivationAt(dir, preparedName)
		if err != nil {
			return err
		}
		if prepared.config(root) != config {
			return ErrInactive
		}
		if err := requireNoPreparationAt(dir, pendingName); err != nil {
			return err
		}
		if err := reserveSetupRevocationAt(dir, prepared.Generation); err != nil {
			return err
		}
		reserved, err := readActivationDocumentAt(dir, revocationPendingName)
		if err != nil {
			return err
		}
		prepared.SetupManaged = prepared.SetupManaged || reserved.SetupManaged
		if prepared.SetupManaged && !recordingAllowedAt(dir, prepared) {
			return ErrInactive
		}
		prepared.ActivatedAtMS = time.Now().UnixMilli()
		if err := writeActivation(root, preparedName, prepared); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(root, preparedName), filepath.Join(root, activationName)); err != nil {
			return errors.New("cannot commit visualizer activation")
		}
		return syncRoot(root)
	})
}

// Abort removes only the exact inactive preparation. Administrators can use
// Disable to clear an abandoned preparation when its handle has been lost.
func Abort(ctx context.Context, config Config) error {
	root, err := absoluteRoot(config.Root)
	if err != nil {
		return err
	}
	return withLock(ctx, root, false, func() error {
		prepared, err := readActivation(root, preparedName)
		if errors.Is(err, ErrInactive) {
			return nil
		}
		if err != nil {
			return err
		}
		if prepared.config(root) != config {
			return ErrInactive
		}
		if err := removeIfPresent(filepath.Join(root, preparedName)); err != nil {
			return errors.New("cannot abandon visualizer activation")
		}
		return syncRoot(root)
	})
}
