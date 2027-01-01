package state

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestActivationIsPrivateAndGenerationGuarded(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Fatalf("load absent state: %v", err)
	}
	initial, err := activate(ctx, root)
	if err != nil || initial.Root != root || initial.Generation == "" || initial.RetentionDays != 30 {
		t.Fatalf("enable metadata state = %+v, %v", initial, err)
	}
	if info, err := os.Stat(root); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("private root: %v, %v", info, err)
	}
	loaded, err := Load(ctx, root)
	if err != nil || loaded != initial {
		t.Fatalf("load = %+v, %v", loaded, err)
	}
	var key [32]byte
	if err := WithActive(ctx, initial, func(k [32]byte) error { key = k; return nil }); err != nil || key == [32]byte{} {
		t.Fatalf("active operation could not acquire the current identity key: %v", err)
	}
	if err := Commit(ctx, initial); err != nil {
		t.Fatalf("repeated commit = %v", err)
	}
	if again, err := Load(ctx, root); err != nil || again != initial {
		t.Fatalf("load after a repeated commit = %+v, %v", again, err)
	}
	if err := deactivate(ctx, initial); err != nil {
		t.Fatal(err)
	}
	assertInactive(t, initial)
	fresh, err := activate(ctx, root)
	if err != nil || fresh.Generation == initial.Generation {
		t.Fatalf("enable after disable = %+v, %v", fresh, err)
	}
	assertInactive(t, initial)
	if err := WithActive(ctx, fresh, func(k [32]byte) error {
		if k == key {
			t.Error("re-enabling reused the identity key")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestCommittedDocumentsHoldOnlyTheirOwnMembers(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	current, err := readActivation(root, activationName)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		activationName:        fmt.Sprintf(`{"generation":%q,"key":%q,"activated_at_ms":%d}`, config.Generation, current.Key, current.ActivatedAtMS),
		revocationPendingName: fmt.Sprintf(`{"generation":%q,"revoked":true}`, config.Generation),
	} {
		if got, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(got) != want+"\n" {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestRevocationSerializesAndDeletesRecordingFiles(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatalf("enable for active operation: %v", err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	opResult := make(chan error, 1)
	go func() {
		opResult <- WithActive(ctx, config, func([32]byte) error {
			close(entered)
			<-release
			for _, name := range []string{"recordings.sqlite3", "recordings.sqlite3-journal", "recordings.sqlite3-wal", "recordings.sqlite3-shm"} {
				if err := os.WriteFile(filepath.Join(root, name), []byte("synthetic recording"), 0o600); err != nil {
					return err
				}
			}
			return nil
		})
	}()
	select {
	case <-entered:
	case err := <-opResult:
		t.Fatalf("active operation did not start: %v", err)
	}
	bounded, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	if err := deactivate(bounded, config); !errors.Is(err, context.DeadlineExceeded) {
		close(release)
		<-opResult
		t.Fatalf("revocation completed while an operation held the lock: %v", err)
	}
	close(release)
	if err := <-opResult; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := deactivate(ctx, config); err != nil {
			t.Fatal(err)
		}
	}
	assertInactive(t, config)
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != "lifecycle.lock" {
		t.Fatalf("files after revocation = %v, %v", entries, err)
	}
}

func TestStateRejectsInsecureRoot(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := activate(ctx, root); err == nil {
		t.Error("enable accepted a state root accessible to other users")
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	if _, err := activate(ctx, link); err == nil {
		t.Error("enable followed a symlink state root")
	}
}

// prepare, activate and deactivate use the calls of the Office switch with a
// new generation each time.
func prepare(ctx context.Context, root string) (Config, error) {
	var generation [16]byte
	if _, err := rand.Read(generation[:]); err != nil {
		return Config{}, err
	}
	return PrepareWithGeneration(ctx, root, hex.EncodeToString(generation[:]))
}

func activate(ctx context.Context, root string) (Config, error) {
	config, err := prepare(ctx, root)
	if err != nil {
		return Config{}, err
	}
	return config, Commit(ctx, config)
}

func deactivate(ctx context.Context, config Config) error {
	if _, err := RevokeForSetup(ctx, config.Root); err != nil {
		return err
	}
	return RetireSetupRevocation(ctx, config.Root, config.Generation)
}

func assertInactive(t *testing.T, config Config) {
	t.Helper()
	err := WithActive(context.Background(), config, func([32]byte) error {
		t.Error("stale configuration entered a recording operation")
		return nil
	})
	if !errors.Is(err, ErrInactive) {
		t.Errorf("stale operation = %v", err)
	}
}

func TestPreparedActivationStaysInactiveAndCanBeDiscarded(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	prepared, err := prepare(ctx, root)
	if err != nil || prepared.Generation == "" {
		t.Fatalf("prepare activation = %+v, %v", prepared, err)
	}
	assertInactive(t, prepared)
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Fatalf("load while prepared = %v", err)
	}
	if _, err := prepare(ctx, root); !errors.Is(err, ErrPreparationPending) {
		t.Fatalf("overlapping prepare = %v", err)
	}
	if err := DiscardUnpublished(ctx, root, prepared.Generation); err != nil {
		t.Fatal(err)
	}
	if err := Commit(ctx, prepared); !errors.Is(err, ErrInactive) {
		t.Fatalf("commit after discard = %v", err)
	}
	fresh, err := prepare(ctx, root)
	if err != nil || fresh.Generation == prepared.Generation {
		t.Fatalf("prepare after discard = %+v, %v", fresh, err)
	}
	if err := DiscardUnpublished(ctx, root, prepared.Generation); !errors.Is(err, ErrPreparationMismatch) {
		t.Fatalf("stale discard = %v", err)
	}
	if err := Commit(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	if err := Commit(ctx, fresh); err != nil {
		t.Fatalf("commit retry = %v", err)
	}
	if err := DiscardUnpublished(ctx, root, fresh.Generation); !errors.Is(err, ErrAlreadyActive) {
		t.Fatalf("discard following committed activation = %v", err)
	}
	loaded, err := Load(ctx, root)
	if err != nil || loaded != fresh {
		t.Fatalf("load committed activation = %+v, %v", loaded, err)
	}
	if _, err := prepare(ctx, root); !errors.Is(err, ErrAlreadyActive) {
		t.Fatalf("prepare took over an active installation: %v", err)
	}
}

func TestInactiveOperationsKeepPrecreatedRootAvailableForEnable(t *testing.T) {
	ctx := context.Background()
	operations := []struct {
		name string
		run  func(*testing.T, string) error
		want error
	}{
		{"serve load", func(_ *testing.T, root string) error { _, err := Load(ctx, root); return err }, ErrInactive},
		{"revoke", func(_ *testing.T, root string) error { _, err := RevokeForSetup(ctx, root); return err }, nil},
		{"stale viewer", func(t *testing.T, root string) error {
			return WithActive(ctx, Config{Root: root, Generation: "stale"}, func([32]byte) error {
				t.Error("stale viewer entered an operation")
				return nil
			})
		}, ErrInactive},
	}
	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "precreated")
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := operation.run(t, root); !errors.Is(err, operation.want) {
				t.Fatalf("inactive call = %v, want %v", err, operation.want)
			}
			// Setup only claims an empty directory it has not previously managed.
			files, err := os.ReadDir(root)
			if err != nil || len(files) != 0 {
				t.Fatalf("inactive call left the future setup root nonempty: %v, %v", files, err)
			}
			prepared, err := prepare(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			if err := Commit(ctx, prepared); err != nil {
				t.Fatal(err)
			}
			if got, err := Load(ctx, root); err != nil || got != prepared {
				t.Fatalf("load after activation = %+v, %v", got, err)
			}
		})
	}
}

func TestConcurrentPrepareLoadAndRevokeKeepGenerationGuard(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "precreated")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	prepared := make(chan Config, 1)
	errs := make(chan error, 3)
	go func() {
		<-start
		config, err := prepare(ctx, root)
		prepared <- config
		errs <- err
	}()
	go func() {
		<-start
		_, err := Load(ctx, root)
		switch {
		case errors.Is(err, ErrInactive):
			errs <- nil
		case err == nil:
			errs <- errors.New("load exposed an uncommitted preparation")
		default:
			errs <- err
		}
	}()
	go func() {
		<-start
		_, err := RevokeForSetup(ctx, root)
		errs <- err
	}()
	close(start)
	for range 3 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	config := <-prepared
	assertInactive(t, config)
	if err := DiscardUnpublished(ctx, root, config.Generation); err != nil {
		t.Fatal(err)
	}
	if err := Commit(ctx, config); !errors.Is(err, ErrInactive) {
		t.Fatalf("commit discarded preparation = %v", err)
	}
	fresh, err := prepare(ctx, root)
	if err != nil || fresh.Generation == config.Generation {
		t.Fatalf("prepare fresh generation = %+v, %v", fresh, err)
	}
	if err := Commit(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	assertInactive(t, config)
}

func TestMissingLifecycleLockPreservesRecordingsUntilOriginalLockIsRestored(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()
	root := filepath.Join(base, "state")
	active, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{DatabaseName, DatabaseName + "-journal", DatabaseName + "-wal", DatabaseName + "-shm"}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(root, name), []byte("synthetic recording"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- WithActive(ctx, active, func([32]byte) error {
			close(entered)
			<-release
			return nil
		})
	}()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("recording failed to hold original lock: %v", err)
	}
	released := false
	defer func() {
		if !released {
			close(release)
			<-done
		}
	}()
	currentLock, savedLock := filepath.Join(root, lockName), filepath.Join(base, "saved-lock")
	if err := os.Rename(currentLock, savedLock); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got, err := RevokeForSetup(ctx, root); got != (Lifecycle{}) || !errors.Is(err, ErrLifecycleLockMissing) {
			t.Fatalf("revocation with missing lock = %+v, %v, want explicit non-revocation error", got, err)
		}
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrLifecycleLockMissing) {
		t.Fatalf("load damaged active state = %v", err)
	}
	if _, err := prepare(ctx, root); !errors.Is(err, ErrLifecycleLockMissing) {
		t.Fatalf("prepare over an uncoordinated active recorder = %v", err)
	}
	if _, err := os.Lstat(currentLock); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a replacement lock was created while the original was held: %v", err)
	}
	for _, name := range append([]string{activationName}, names...) {
		if _, err := os.Lstat(filepath.Join(root, name)); err != nil {
			t.Fatalf("pre-revocation failure removed %s: %v", name, err)
		}
	}
	if err := os.Rename(savedLock, currentLock); err != nil {
		t.Fatal(err)
	}
	bounded, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	if got, err := RevokeForSetup(bounded, root); got != (Lifecycle{}) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("revocation while restored original lock is held = %+v, %v", got, err)
	}
	close(release)
	released = true
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := deactivate(ctx, active); err != nil {
		t.Fatalf("revocation after coordination restored = %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != lockName {
		t.Fatalf("files after retry = %v, %v", entries, err)
	}
	fresh, err := prepare(ctx, root)
	if err != nil || fresh.Generation == active.Generation {
		t.Fatalf("prepare after recovery = %+v, %v", fresh, err)
	}
	if err := Commit(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	assertInactive(t, active)
}

func TestMissingLifecycleLockDetectsResidualJournal(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	journal := filepath.Join(root, DatabaseName+"-journal")
	if err := os.WriteFile(journal, []byte("synthetic journal"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RevokeForSetup(ctx, root); !errors.Is(err, ErrLifecycleLockMissing) {
		t.Fatalf("revocation with only a residual journal = %v", err)
	}
	if _, err := prepare(ctx, root); !errors.Is(err, ErrLifecycleLockMissing) {
		t.Fatalf("prepare with only a residual journal = %v", err)
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 1 || files[0].Name() != DatabaseName+"-journal" {
		t.Fatalf("managed files after fail-closed operation = %v, %v", files, err)
	}
}

func TestActivationPersistsFreshnessBoundaryWhenPublished(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	prepared, err := prepare(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	readBoundary := func(name string) int64 {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		var value struct {
			ActivatedAtMS int64 `json:"activated_at_ms"`
		}
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatal(err)
		}
		return value.ActivatedAtMS
	}
	if got := readBoundary(preparedName); got != 0 {
		t.Fatalf("preparation published an activation time: %d", got)
	}
	before := time.Now().UnixMilli()
	if err := Commit(ctx, prepared); err != nil {
		t.Fatal(err)
	}
	committed := readBoundary(activationName)
	if after := time.Now().UnixMilli(); committed < before || committed > after {
		t.Fatalf("committed activation boundary %d outside [%d, %d]", committed, before, after)
	}
	time.Sleep(2 * time.Millisecond)
	if err := Commit(ctx, prepared); err != nil {
		t.Fatal(err)
	}
	if got := readBoundary(activationName); got != committed {
		t.Fatalf("a repeated commit moved freshness boundary from %d to %d", committed, got)
	}
}

func TestCheckRecordingsPurgedDistinguishesPreparedActiveAndEmptyRoots(t *testing.T) {
	ctx := context.Background()
	t.Run("pristine paths stay empty", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "state")
		if err := CheckRecordingsPurged(ctx, root); err != nil {
			t.Fatalf("check missing root: %v", err)
		}
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatalf("inactive check created a missing root: %v", err)
		}
		if err := CheckRecordingsPurged(ctx, root); err != nil {
			t.Fatalf("check pristine directory: %v", err)
		}
		if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
			t.Fatalf("inactive check created state files: %v, %v", files, err)
		}
	})
	t.Run("pending generation", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "state")
		prepared, err := prepare(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
			t.Fatalf("prepared generation exposed as active: %v", err)
		}
		if err := CheckRecordingsPurged(ctx, root); !errors.Is(err, ErrPreparationPending) {
			t.Fatalf("cleanup check with a prepared generation = %v, want pending", err)
		}
		if err := DiscardUnpublished(ctx, root, prepared.Generation); err != nil {
			t.Fatal(err)
		}
		if err := CheckRecordingsPurged(ctx, root); err != nil {
			t.Fatalf("discarded preparation still blocks cleanup: %v", err)
		}
	})
	t.Run("active generation", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "state")
		config, err := activate(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckRecordingsPurged(ctx, root); !errors.Is(err, ErrAlreadyActive) {
			t.Fatalf("cleanup check with an active generation = %v, want active", err)
		}
		if err := deactivate(ctx, config); err != nil {
			t.Fatal(err)
		}
		if err := CheckRecordingsPurged(ctx, root); err != nil {
			t.Fatalf("revoked generation still blocks cleanup: %v", err)
		}
	})
	t.Run("residual state with missing lock", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "state")
		if _, err := prepare(ctx, root); err != nil {
			t.Fatal(err)
		}
		lock := filepath.Join(root, lockName)
		if err := os.Remove(lock); err != nil {
			t.Fatal(err)
		}
		if err := CheckRecordingsPurged(ctx, root); !errors.Is(err, ErrLifecycleLockMissing) {
			t.Fatalf("cleanup check with residual state and missing lock = %v", err)
		}
		if _, err := os.Stat(lock); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("inactive check recreated missing lock: %v", err)
		}
	})
	t.Run("symlink root", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "state")
		link := filepath.Join(base, "link")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(root, link); err != nil {
			t.Fatal(err)
		}
		if err := CheckRecordingsPurged(ctx, link); err == nil {
			t.Fatal("inactive check followed a symbolic link")
		}
	})
}

func TestCheckRecordingsPurgedWaitsForLifecycleLock(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- WithActive(ctx, config, func([32]byte) error {
			close(entered)
			<-release
			return nil
		})
	}()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("recording could not hold lifecycle lock: %v", err)
	}
	bounded, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	observed := CheckRecordingsPurged(bounded, root)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !errors.Is(observed, context.DeadlineExceeded) {
		t.Fatalf("inactive check bypassed active lifecycle lock: %v", observed)
	}
}
