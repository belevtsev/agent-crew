package state

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestPurgeResidualRepairsEachOwnedFileAndIsRepeatable(t *testing.T) {
	ctx := context.Background()
	for _, name := range databaseFiles {
		t.Run(name, func(t *testing.T) {
			root := disabledRoot(t)
			writeFixture(t, root, name)
			writeFixture(t, root, "unrelated-settings.json")
			if err := PurgeResidualIfInactive(ctx, root); err != nil {
				t.Fatal(err)
			}
			assertFiles(t, root, lockName, "unrelated-settings.json")
			if err := PurgeResidualIfInactive(ctx, root); err != nil {
				t.Fatalf("repeat purge: %v", err)
			}
			if err := CheckRecordingsPurged(ctx, root); err != nil {
				t.Fatalf("clean root rejected: %v", err)
			}
		})
	}
}

func TestPurgeResidualProtectsNewerGenerationAndUnsafeFiles(t *testing.T) {
	ctx := context.Background()
	t.Run("new preparation", func(t *testing.T) {
		root := disabledRoot(t)
		if _, err := prepare(ctx, root); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if err := PurgeResidualIfInactive(ctx, root); !errors.Is(err, ErrPreparationPending) {
			t.Fatalf("purge with a new preparation = %v", err)
		}
		assertFiles(t, root, lockName, preparedName, DatabaseName)
	})
	t.Run("new activation", func(t *testing.T) {
		root := disabledRoot(t)
		if _, err := activate(ctx, root); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if err := PurgeResidualIfInactive(ctx, root); !errors.Is(err, ErrAlreadyActive) {
			t.Fatalf("purge with a new activation = %v", err)
		}
		assertFiles(t, root, lockName, activationName, revocationPendingName, DatabaseName)
	})
	t.Run("symlink and regular payload", func(t *testing.T) {
		root := disabledRoot(t)
		victim := writeFixture(t, t.TempDir(), "outside-file")
		if err := os.Symlink(victim, filepath.Join(root, DatabaseName+"-wal")); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if err := PurgeResidualIfInactive(ctx, root); err == nil {
			t.Fatal("purge accepted a symbolic link as a recording sidecar")
		}
		assertFiles(t, root, lockName, DatabaseName, DatabaseName+"-wal")
		if got, err := os.ReadFile(victim); err != nil || string(got) != "synthetic state" {
			t.Fatalf("external file changed: %v", err)
		}
		if err := os.Remove(filepath.Join(root, DatabaseName+"-wal")); err != nil {
			t.Fatal(err)
		}
		if err := PurgeResidualIfInactive(ctx, root); err != nil {
			t.Fatalf("retry after removing unsafe file: %v", err)
		}
		assertFiles(t, root, lockName)
	})
	t.Run("symlink root", func(t *testing.T) {
		root := disabledRoot(t)
		writeFixture(t, root, DatabaseName)
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(root, link); err != nil {
			t.Fatal(err)
		}
		if err := PurgeResidualIfInactive(ctx, link); err == nil {
			t.Fatal("purge followed a symbolic link state root")
		}
		assertFiles(t, root, lockName, DatabaseName)
	})
	t.Run("missing lock", func(t *testing.T) {
		root := disabledRoot(t)
		writeFixture(t, root, DatabaseName+"-shm")
		if err := os.Remove(filepath.Join(root, lockName)); err != nil {
			t.Fatal(err)
		}
		if err := PurgeResidualIfInactive(ctx, root); !errors.Is(err, ErrLifecycleLockMissing) {
			t.Fatalf("purge without coordination = %v", err)
		}
		assertFiles(t, root, DatabaseName+"-shm")
	})
}

func TestCheckRecordingsPurgedRejectsResidualsWithoutChangingThem(t *testing.T) {
	ctx := context.Background()
	for _, name := range databaseFiles {
		t.Run(name, func(t *testing.T) {
			root := disabledRoot(t)
			path := writeFixture(t, root, name)
			if got, err := InspectLifecycle(ctx, root); err != nil || got != (Lifecycle{}) {
				t.Fatalf("expected inactive control: %+v, %v", got, err)
			}
			if err := CheckRecordingsPurged(ctx, root); !errors.Is(err, ErrRecordingFilesRemain) {
				t.Fatalf("completed cleanup with residual file = %v", err)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "synthetic state" {
				t.Fatalf("status changed recording file: %v", err)
			}
		})
	}
}

func TestInactiveCleanupChecksLeavePristineRootUntouched(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	for range 2 {
		if err := CheckRecordingsPurged(ctx, root); err != nil {
			t.Fatal(err)
		}
		if err := PurgeResidualIfInactive(ctx, root); err != nil {
			t.Fatal(err)
		}
		if err := DiscardUnpublished(ctx, root, strings.Repeat("1", 32)); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(root); errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
			continue
		}
		assertFiles(t, root)
	}
}

func TestDiscardUnpublishedRequiresExactGenerationAndRetainsProofOnFailure(t *testing.T) {
	ctx := context.Background()
	t.Run("matches and retries", func(t *testing.T) {
		root := disabledRoot(t)
		config, err := prepare(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		prepared, err := os.ReadFile(filepath.Join(root, preparedName))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, pendingName), prepared, 0o600); err != nil {
			t.Fatal(err)
		}
		unsafeSidecar := filepath.Join(root, DatabaseName+"-shm")
		if err := os.Mkdir(unsafeSidecar, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := DiscardUnpublished(ctx, root, config.Generation); err == nil {
			t.Fatal("unsafe sidecar reported successful discard")
		}
		assertFiles(t, root, lockName, preparedName, DatabaseName, pendingName, DatabaseName+"-shm")
		if err := os.Remove(unsafeSidecar); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := DiscardUnpublished(ctx, root, config.Generation); err != nil {
				t.Fatalf("discard retry: %v", err)
			}
			assertFiles(t, root, lockName)
		}
	})
	t.Run("another preparation", func(t *testing.T) {
		root := disabledRoot(t)
		old, err := prepare(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		if err := DiscardUnpublished(ctx, root, old.Generation); err != nil {
			t.Fatal(err)
		}
		if _, err := prepare(ctx, root); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName+"-wal")
		if err := DiscardUnpublished(ctx, root, old.Generation); !errors.Is(err, ErrPreparationMismatch) {
			t.Fatalf("discard with a different preparation = %v", err)
		}
		assertFiles(t, root, lockName, preparedName, DatabaseName+"-wal")
	})
	t.Run("published generation", func(t *testing.T) {
		root := disabledRoot(t)
		config, err := activate(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if err := DiscardUnpublished(ctx, root, config.Generation); !errors.Is(err, ErrAlreadyActive) {
			t.Fatalf("discard with a published generation = %v", err)
		}
		assertFiles(t, root, lockName, activationName, revocationPendingName, DatabaseName)
	})
	t.Run("lost preparation identity", func(t *testing.T) {
		root := disabledRoot(t)
		writeFixture(t, root, DatabaseName+"-journal")
		if err := DiscardUnpublished(ctx, root, strings.Repeat("1", 32)); !errors.Is(err, ErrPreparationMismatch) {
			t.Fatalf("discard residuals with unknown preparation = %v", err)
		}
		assertFiles(t, root, lockName, DatabaseName+"-journal")
	})
}

func TestPrepareWithGenerationReservesCallerStagedIdentity(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	for _, invalid := range []string{"", "xyz", strings.Repeat("0", 32), strings.Repeat("A", 32)} {
		if _, err := PrepareWithGeneration(ctx, root, invalid); err == nil {
			t.Errorf("accepted invalid staged generation length %d", len(invalid))
		}
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid staged generation created state: %v", err)
	}
	generation := strings.Repeat("1", 32)
	config, err := PrepareWithGeneration(ctx, root, generation)
	if err != nil || config.Generation != generation {
		t.Fatalf("reserve exact staged generation = %+v, %v", config, err)
	}
	first, err := readActivation(root, preparedName)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := PrepareWithGeneration(ctx, root, generation); err != nil || again != config {
		t.Fatalf("retry exact staging operation = %+v, %v", again, err)
	}
	if _, err := PrepareWithGeneration(ctx, root, strings.Repeat("2", 32)); !errors.Is(err, ErrPreparationPending) {
		t.Fatalf("different staged generation overwrote preparation: %v", err)
	}
	if got, err := readActivation(root, preparedName); err != nil || got != first {
		t.Fatalf("retries changed prepared identity data: %v", err)
	}
	if err := Commit(ctx, config); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareWithGeneration(ctx, root, generation); !errors.Is(err, ErrAlreadyActive) {
		t.Fatalf("staged generation took over published activation: %v", err)
	}
}

func disabledRoot(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := deactivate(ctx, config); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeFixture(t *testing.T, root, name string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, []byte("synthetic state"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertFiles(t *testing.T, root string, expected ...string) {
	t.Helper()
	files, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(expected) {
		t.Fatalf("got files %v, want %v", files, expected)
	}
	for _, name := range expected {
		if _, err := os.Lstat(filepath.Join(root, name)); err != nil {
			t.Fatalf("expected %s: %v", name, err)
		}
	}
}

func TestDiscardUnpublishedRecoversExactUnpublishedTemporaryState(t *testing.T) {
	ctx := context.Background()
	for _, example := range []struct {
		name string
		edit func(*testing.T, string, string) string
		ok   bool
	}{
		{"exact stage", func(_ *testing.T, _, generation string) string { return generation }, true},
		{"different stage", func(_ *testing.T, _, _ string) string { return strings.Repeat("2", 32) }, false},
		{"torn stage", func(t *testing.T, root, generation string) string {
			writeFixture(t, root, pendingName)
			return generation
		}, false},
	} {
		t.Run(example.name, func(t *testing.T) {
			root := disabledRoot(t)
			config, err := PrepareWithGeneration(ctx, root, strings.Repeat("1", 32))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(filepath.Join(root, preparedName), filepath.Join(root, pendingName)); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, DatabaseName+"-wal")
			generation := example.edit(t, root, config.Generation)
			err = DiscardUnpublished(ctx, root, generation)
			if example.ok {
				if err != nil {
					t.Fatalf("discard exact temporary stage: %v", err)
				}
				assertFiles(t, root, lockName)
				if err := DiscardUnpublished(ctx, root, generation); err != nil {
					t.Fatalf("retry exact temporary stage discard: %v", err)
				}
			} else {
				if err == nil {
					t.Fatal("discard accepted unproven temporary stage")
				}
				assertFiles(t, root, lockName, pendingName, DatabaseName+"-wal")
			}
		})
	}
}

func TestDiscardUnpublishedRecoversOnlyEmptyPendingWithoutRecordingPayload(t *testing.T) {
	ctx := context.Background()
	generation := strings.Repeat("1", 32)
	for _, sidecar := range []string{"", DatabaseName, DatabaseName + "-journal", DatabaseName + "-wal", DatabaseName + "-shm"} {
		name := sidecar
		if name == "" {
			name = "no recording payload"
		}
		t.Run(name, func(t *testing.T) {
			root := disabledRoot(t)
			if err := os.WriteFile(filepath.Join(root, pendingName), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if sidecar != "" {
				writeFixture(t, root, sidecar)
				if err := DiscardUnpublished(ctx, root, generation); err == nil {
					t.Fatal("empty pending file authorized deleting recording payload")
				}
				assertFiles(t, root, lockName, pendingName, sidecar)
				return
			}
			for range 2 {
				if err := DiscardUnpublished(ctx, root, generation); err != nil {
					t.Fatalf("recover empty unpublished temporary file: %v", err)
				}
				assertFiles(t, root, lockName)
			}
		})
	}
}

func TestPurgeResidualProtectsProvisionalWithoutPrepared(t *testing.T) {
	ctx := context.Background()
	for _, pending := range []string{"valid", "malformed", "empty"} {
		t.Run(pending, func(t *testing.T) {
			root := disabledRoot(t)
			var data []byte
			switch pending {
			case "valid":
				data = []byte(preparationFixture(t, filepath.Join(t.TempDir(), "other-state")).data)
			case "malformed":
				data = []byte("partial activation")
			}
			path := filepath.Join(root, pendingName)
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, DatabaseName)
			for range 2 {
				if err := PurgeResidualIfInactive(ctx, root); err == nil {
					t.Error("purged recording data with independent provisional evidence")
				}
				if _, err := PrepareWithGeneration(ctx, root, strings.Repeat("1", 32)); err == nil {
					t.Error("preparation replaced independent provisional evidence")
				}
				if err := CheckRecordingsPurged(ctx, root); err == nil {
					t.Error("provisional evidence classified as fully inactive")
				}
				assertFiles(t, root, lockName, pendingName, DatabaseName)
				if got, err := os.ReadFile(path); err != nil || string(got) != string(data) {
					t.Fatalf("provisional evidence changed: %v", err)
				}
			}
		})
	}
}

func TestDiscardUnpublishedPreservesUnverifiedProvisionalWithMatchingPrepared(t *testing.T) {
	ctx := context.Background()
	for _, pending := range []string{"missing generation", "different generation", "same generation with different key"} {
		t.Run(pending, func(t *testing.T) {
			root := disabledRoot(t)
			prepared := preparationFixture(t, root)
			path := filepath.Join(root, pendingName)
			var pendingData string
			switch pending {
			case "missing generation":
				pendingData = "partial activation"
			case "different generation":
				pendingData = preparationFixture(t, filepath.Join(t.TempDir(), "other-state")).data
			case "same generation with different key":
				other := preparationFixture(t, filepath.Join(t.TempDir(), "other-state"))
				pendingData = strings.Replace(other.data, other.generation, prepared.generation, 1)
			}
			if err := os.WriteFile(path, []byte(pendingData), 0o600); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, DatabaseName)
			if err := DiscardUnpublished(ctx, root, prepared.generation); err == nil {
				t.Error("discarded a provisional file that did not match the preparation")
			}
			assertFiles(t, root, lockName, preparedName, pendingName, DatabaseName)
			if got, err := os.ReadFile(path); err != nil || string(got) != pendingData {
				t.Fatalf("provisional evidence changed: %v", err)
			}
		})
	}
}

func TestRevokeForSetupPreservesIndependentEvidence(t *testing.T) {
	ctx := context.Background()
	for _, alongside := range []string{"provisional only", "prepared and provisional"} {
		t.Run(alongside, func(t *testing.T) {
			root := disabledRoot(t)
			active, err := activate(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			fixtures := map[string]preparedFixture{pendingName: preparationFixture(t, filepath.Join(t.TempDir(), "other-state"))}
			if alongside == "prepared and provisional" {
				fixtures[preparedName] = preparationFixture(t, filepath.Join(t.TempDir(), "other-state"))
			}
			for name, fixture := range fixtures {
				if err := os.WriteFile(filepath.Join(root, name), []byte(fixture.data), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range databaseFiles {
				writeFixture(t, root, name)
			}
			before, err := InspectLifecycle(ctx, root)
			if err != nil || before.Active.Generation != active.Generation {
				t.Errorf("inspect published generation: %+v, %v", before, err)
			}
			for attempt := range 3 {
				after, _ := RevokeForSetup(ctx, root)
				if after.Active.Present() || !after.RevocationDurable || after.RevokedGeneration != active.Generation {
					t.Errorf("attempt %d failed to record exact revocation: %+v", attempt, after)
				}
				for name, fixture := range fixtures {
					if got, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(got) != fixture.data {
						t.Fatalf("attempt %d changed %s evidence: %v", attempt, name, err)
					}
				}
				if after.Prepared.Generation != fixtures[preparedName].generation || after.Provisional.Generation != fixtures[pendingName].generation {
					t.Errorf("attempt %d lost independent identities: %+v", attempt, after)
				}
				for _, name := range databaseFiles {
					if _, err := os.Stat(filepath.Join(root, name)); !errors.Is(err, os.ErrNotExist) {
						t.Errorf("attempt %d left published SQLite file %s: %v", attempt, name, err)
					}
				}
			}
			if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
				t.Fatalf("recording lookup after revocation: %v", err)
			}
			if err := RetireSetupRevocation(ctx, root, active.Generation); err == nil {
				t.Fatal("retired the published generation's proof with unrelated preparation present")
			}
		})
	}
}

func TestInspectLifecycleDistinguishesMissingEmptyAndInvalidEvidence(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "missing")
	if got, err := InspectLifecycle(ctx, root); err != nil || got.Active.Present() || got.Prepared.Present() || got.Provisional.Present() || got.RevokedGeneration != "" {
		t.Fatalf("pristine root: %+v, %v", got, err)
	}
	if _, err := os.Lstat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("inspection created the root: %v", err)
	}
	root = disabledRoot(t)
	writeFixture(t, root, preparedName)
	if err := os.WriteFile(filepath.Join(root, pendingName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := InspectLifecycle(ctx, root)
	if err != nil || got.Active.Present() || !got.Prepared.Present() || got.Prepared.Generation != "" || got.Prepared.Err == nil ||
		!got.Provisional.Present() || !got.Provisional.Empty || got.Provisional.Err != nil {
		t.Fatalf("did not retain separate invalid and empty evidence: %+v, %v", got, err)
	}
	if err := os.Chmod(filepath.Join(root, pendingName), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = InspectLifecycle(ctx, root)
	if err != nil || !got.Provisional.Present() || got.Provisional.Empty || got.Provisional.Err == nil {
		t.Fatalf("unsafe provisional file passed as an empty private file: %+v, %v", got, err)
	}
}

func TestSetupRevocationRetainsProofAfterPurgeFailure(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	active, err := readActivation(root, activationName)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, DatabaseName)
	sidecar := filepath.Join(root, DatabaseName+"-wal")
	if err := os.Mkdir(sidecar, 0o700); err != nil {
		t.Fatal(err)
	}
	revoked, err := RevokeForSetup(ctx, root)
	if err == nil || revoked.RevokedGeneration != config.Generation || revoked.Active.Present() {
		t.Errorf("failed purge must still durably deactivate the exact generation: %+v, %v", revoked, err)
	}
	if raw, err := os.ReadFile(filepath.Join(root, activationName)); err != nil || strings.Contains(string(raw), active.Key) {
		t.Errorf("revocation left the activation key: %v", err)
	}
	if _, err := activate(ctx, root); err == nil {
		t.Error("enable overwrote a revocation before cleanup")
	}
	if err := Commit(ctx, config); err == nil {
		t.Error("commit republished a revoked generation")
	}
	if err := RetireSetupRevocation(ctx, root, config.Generation); err == nil {
		t.Error("retired revocation proof with residual SQLite files")
	}
	if err := os.Remove(sidecar); err != nil {
		t.Fatal(err)
	}
	other := preparationFixture(t, filepath.Join(t.TempDir(), "other-state"))
	if err := os.WriteFile(filepath.Join(root, pendingName), []byte(other.data), 0o600); err != nil {
		t.Fatal(err)
	}
	if after, err := RevokeForSetup(ctx, root); err == nil || after.RevokedGeneration != config.Generation || after.Provisional.Generation != other.generation {
		t.Errorf("retry with unrelated pending evidence: %+v, %v", after, err)
	}
	assertFiles(t, root, lockName, activationName, DatabaseName, pendingName)
	if err := os.Remove(filepath.Join(root, pendingName)); err != nil {
		t.Fatal(err)
	}
	if after, err := RevokeForSetup(ctx, root); err != nil || after.RevokedGeneration != config.Generation {
		t.Errorf("retry purge for the exact inactive generation: %+v, %v", after, err)
	}
	assertFiles(t, root, lockName, activationName)
	if err := RetireSetupRevocation(ctx, root, other.generation); err == nil {
		t.Error("retired revocation proof for a different generation")
	}
	assertFiles(t, root, lockName, activationName)
	for range 2 {
		if err := RetireSetupRevocation(ctx, root, config.Generation); err != nil {
			t.Fatalf("retire exact purged generation: %v", err)
		}
	}
	assertFiles(t, root, lockName)
	fresh, err := activate(ctx, root)
	if err != nil || fresh.Generation == config.Generation {
		t.Fatalf("admit a fresh generation after exact cleanup: %+v, %v", fresh, err)
	}
}

func TestSetupRevocationWaitsForRecordingLifecycleLock(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	active, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- WithActive(ctx, active, func([32]byte) error {
			close(entered)
			<-release
			return os.WriteFile(filepath.Join(root, DatabaseName), []byte("last write"), 0o600)
		})
	}()
	<-entered
	blocked, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	if after, err := RevokeForSetup(blocked, root); !errors.Is(err, context.DeadlineExceeded) || after.RevokedGeneration != "" {
		t.Errorf("revocation bypassed an active writer: %+v, %v", after, err)
	}
	cancel()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if after, err := RevokeForSetup(ctx, root); err != nil || after.RevokedGeneration != active.Generation {
		t.Errorf("revocation after writer release: %+v, %v", after, err)
	}
	if err := WithActive(ctx, active, func([32]byte) error {
		t.Error("stale recording callback ran after revocation")
		return nil
	}); !errors.Is(err, ErrInactive) {
		t.Errorf("old recording configuration after revocation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("last coordinated write was not purged: %v", err)
	}
}

type preparedFixture struct {
	generation string
	data       string
}

func preparationFixture(t *testing.T, root string) preparedFixture {
	t.Helper()
	config, err := prepare(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, preparedName))
	if err != nil {
		t.Fatal(err)
	}
	return preparedFixture{generation: config.Generation, data: string(data)}
}

func TestCheckRevokedRecordingsPurgedRequiresExactCleanTombstone(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	active, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckRevokedRecordingsPurged(ctx, root, active.Generation); err == nil {
		t.Error("accepted a live generation as purged")
	}
	if _, err := RevokeForSetup(ctx, root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, activationName)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckRevokedRecordingsPurged(ctx, root, active.Generation); err != nil {
		t.Errorf("rejected an exact clean revocation: %v", err)
	}
	other := preparationFixture(t, filepath.Join(t.TempDir(), "other-state"))
	if err := CheckRevokedRecordingsPurged(ctx, root, other.generation); err == nil {
		t.Error("accepted a different revoked generation")
	}
	db := writeFixture(t, root, DatabaseName)
	if err := CheckRevokedRecordingsPurged(ctx, root, active.Generation); !errors.Is(err, ErrRecordingFilesRemain) {
		t.Errorf("accepted residual SQLite: %v", err)
	}
	assertFiles(t, root, activationName, lockName, DatabaseName)
	if err := os.Remove(db); err != nil {
		t.Fatal(err)
	}
	pending := filepath.Join(root, pendingName)
	if err := os.WriteFile(pending, []byte(other.data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckRevokedRecordingsPurged(ctx, root, active.Generation); !errors.Is(err, ErrPreparationPending) {
		t.Errorf("accepted independent provisional evidence: %v", err)
	}
	assertFiles(t, root, activationName, lockName, pendingName)
	if got, err := os.ReadFile(path); err != nil || string(got) != string(before) {
		t.Fatalf("read-only validation changed revocation: %v", err)
	}
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	if err := RetireSetupRevocation(ctx, root, active.Generation); err != nil {
		t.Fatal(err)
	}
	if err := CheckRevokedRecordingsPurged(ctx, root, active.Generation); err == nil {
		t.Error("accepted the absence of an exact revocation")
	}
	assertFiles(t, root, lockName)
}

func TestSetupRevocationReusesReservedGenerationProof(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, revocationPendingName)
	reserved, err := os.Open(path)
	if err != nil {
		t.Fatalf("published activation without preallocated revocation: %v", err)
	}
	defer reserved.Close()
	original, err := reserved.Stat()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), config.Generation) || strings.Contains(string(raw), "\"key\"") {
		t.Fatalf("preallocated proof must contain only the revocation identity: %v", err)
	}
	after, err := RevokeForSetup(ctx, root)
	if err != nil || !after.RevocationDurable || after.RevokedGeneration != config.Generation {
		t.Fatalf("revoke using preallocated identity: %+v, %v", after, err)
	}
	tombstone, err := os.Stat(filepath.Join(root, activationName))
	if err != nil || !os.SameFile(original, tombstone) {
		t.Fatalf("revocation did not publish the reserved inode: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reservation remained after its atomic publication: %v", err)
	}
}

func TestSetupRevocationRecoversActivationWithoutReservedProof(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := removeIfPresent(filepath.Join(root, revocationPendingName)); err != nil {
		t.Fatal(err)
	}
	after, err := RevokeForSetup(ctx, root)
	if err != nil || !after.RevocationDurable || after.RevokedGeneration != config.Generation {
		t.Fatalf("revoke activation without a reservation: %+v, %v", after, err)
	}
}

func TestInspectLifecycleDistinguishesMissingAndInvalidRevocationReserve(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := InspectLifecycle(ctx, root); err != nil || got.RevocationReserve.Generation != config.Generation {
		t.Errorf("published generation has no observed matching reservation: %+v, %v", got, err)
	}
	path := filepath.Join(root, revocationPendingName)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got, err := InspectLifecycle(ctx, root); err != nil || got.RevocationReserve.Present() {
		t.Errorf("missing reservation was reported: %+v, %v", got, err)
	}
	writeFixture(t, root, revocationPendingName)
	if got, err := InspectLifecycle(ctx, root); err != nil || got.RevocationReserve.Err == nil {
		t.Errorf("damaged reservation was indistinguishable from a missing one: %+v, %v", got, err)
	}
}

func TestSetupRevocationStopsCaptureWhenReserveCannotBeWritten(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, revocationPendingName)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	activePath := filepath.Join(root, activationName)
	liveInfo, err := os.Stat(activePath)
	if err != nil {
		t.Fatal(err)
	}
	oldActivation, err := os.ReadFile(activePath)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, DatabaseName)
	after, err := RevokeForSetup(ctx, root)
	if !errors.Is(err, ErrDeferredRevocation) || !strings.Contains(err.Error(), "recording is stopped") ||
		after.Active.Present() || after.RevocationDurable || after.DeferredRevocation.Generation != config.Generation {
		t.Errorf("revoke with blocked reservation: %+v, %v", after, err)
	}
	if strings.Contains(ErrDeferredRevocation.Error(), "recording is stopped") {
		t.Error("read-only key cleanup diagnostic cannot attest to a directory sync")
	}
	if _, err := os.Stat(activePath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("activation path remained visible after fallback: %v", err)
	}
	heldInfo, err := os.Lstat(filepath.Join(root, deferredRevocationName))
	if err != nil || !os.SameFile(liveInfo, heldInfo) || !heldInfo.Mode().IsRegular() || heldInfo.Mode().Perm() != 0o600 {
		t.Errorf("fallback did not retain the original private inode: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("fallback left SQLite data: %v", err)
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Errorf("recording can still load the revoked activation: %v", err)
	}
	if err := WithActive(ctx, config, func([32]byte) error {
		t.Error("recording callback ran after revocation")
		return nil
	}); !errors.Is(err, ErrInactive) {
		t.Errorf("revoked configuration stayed usable by a running recorder: %v", err)
	}
	if err := CheckRevokedRecordingsPurged(ctx, root, config.Generation); err == nil {
		t.Error("deferred evidence was accepted as completed state cleanup")
	}
	if err := RetireSetupRevocation(ctx, root, config.Generation); err == nil {
		t.Error("retired unsanitized revocation evidence")
	}
	if _, err := activate(ctx, root); !errors.Is(err, ErrRevocationPending) {
		t.Errorf("deferred revocation did not prevent a new publication: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	after, err = RevokeForSetup(ctx, root)
	if err != nil || after.DeferredRevocation.Present() || !after.RevocationDurable ||
		after.RevokedGeneration != config.Generation {
		t.Errorf("retry did not sanitize the exact proof: %+v, %v", after, err)
	}
	if got, err := os.ReadFile(activePath); err != nil || string(got) == string(oldActivation) || strings.Contains(string(got), "\"key\"") {
		t.Errorf("retry retained the activation key: %v", err)
	}
	assertFiles(t, root, lockName, activationName)
	if err := CheckRevokedRecordingsPurged(ctx, root, config.Generation); err != nil {
		t.Fatalf("sanitized tombstone failed independent check: %v", err)
	}
}

func TestRetireSetupRevocationClearsOnlyExactUnusedReservation(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	prepared, err := prepare(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := withLockedDirectory(ctx, root, false, func(dir int) error {
		return reserveSetupRevocationAt(dir, prepared.Generation)
	}); err != nil {
		t.Fatal(err)
	}
	if err := RetireSetupRevocation(ctx, root, prepared.Generation); !errors.Is(err, ErrPreparationPending) {
		t.Errorf("unused reservation was accepted before its preparation was discarded: %v", err)
	}
	if err := DiscardUnpublished(ctx, root, prepared.Generation); err != nil {
		t.Fatal(err)
	}
	other := preparationFixture(t, filepath.Join(t.TempDir(), "other-state"))
	if err := RetireSetupRevocation(ctx, root, other.generation); !errors.Is(err, ErrRevocationPending) {
		t.Errorf("another setup generation could retire the reservation: %v", err)
	}
	assertFiles(t, root, lockName, revocationPendingName)
	for range 2 {
		if err := RetireSetupRevocation(ctx, root, prepared.Generation); err != nil {
			t.Fatalf("retire exact unused reservation: %v", err)
		}
		assertFiles(t, root, lockName)
	}
}

func TestRecordingRequiresTheMatchingRevocationReserve(t *testing.T) {
	ctx := context.Background()
	for name, reserve := range map[string]string{
		"missing":            "",
		"damaged":            "synthetic state",
		"another generation": `{"generation":"` + strings.Repeat("c", 32) + `","revoked":true}`,
		"not revoked":        `{"generation":"` + strings.Repeat("1", 32) + `","key":"` + strings.Repeat("2", 64) + `"}`,
		"restored":           "",
	} {
		t.Run(name, func(t *testing.T) {
			root := disabledRoot(t)
			config, err := PrepareWithGeneration(ctx, root, strings.Repeat("1", 32))
			if err == nil {
				err = Commit(ctx, config)
			}
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, activationName)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case name == "restored":
				if _, err := RevokeForSetup(ctx, root); err != nil {
					t.Fatal(err)
				}
				err = os.WriteFile(path, content, 0o600)
			case reserve == "":
				err = os.Remove(filepath.Join(root, revocationPendingName))
			default:
				err = os.WriteFile(filepath.Join(root, revocationPendingName), []byte(reserve), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
				t.Errorf("load = %v", err)
			}
			if _, err := ActivatedAt(ctx, config); !errors.Is(err, ErrInactive) {
				t.Errorf("opening a recording store = %v", err)
			}
			assertInactive(t, config)
			if err := Commit(ctx, config); !errors.Is(err, ErrInactive) {
				t.Errorf("repeated commit = %v", err)
			}
			assertInactive(t, config)
			if got, err := InspectLifecycle(ctx, root); err != nil || got.Active.Generation != config.Generation {
				t.Errorf("deletion lost the activation: %+v, %v", got, err)
			}
			if reserve != "" {
				return
			}
			writeFixture(t, root, DatabaseName)
			if err := deactivate(ctx, config); err != nil {
				t.Errorf("delete = %v", err)
			}
			assertFiles(t, root, lockName)
		})
	}
}

func TestUnpublishedVerdictChecksKeyAndReservation(t *testing.T) {
	ctx := context.Background()
	for _, variant := range []string{"exact", "different key", "different reserve"} {
		t.Run(variant, func(t *testing.T) {
			root := disabledRoot(t)
			config, err := prepare(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			prepared, err := readActivation(root, preparedName)
			if err != nil {
				t.Fatal(err)
			}
			switch variant {
			case "different key":
				prepared.Key = strings.Repeat("b", 64)
			case "different reserve":
				if err := withLockedDirectory(ctx, root, false, func(dir int) error {
					return reserveSetupRevocationAt(dir, strings.Repeat("c", 32))
				}); err != nil {
					t.Fatal(err)
				}
			}
			writeActivationTestDocument(t, root, pendingName, prepared)
			got, err := InspectLifecycle(ctx, root)
			want := ""
			if variant == "exact" {
				want = config.Generation
			}
			if err != nil || got.UnpublishedGeneration != want {
				t.Errorf("wrong unpublished proof: %+v, %v", got, err)
			}
		})
	}
}

func TestRevokeForSetupPreservesForeignReservation(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	foreign := activation{Generation: strings.Repeat("c", 32), Revoked: true}
	writeActivationTestDocument(t, root, revocationPendingName, foreign)
	path := filepath.Join(root, revocationPendingName)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, DatabaseName)
	for range 2 {
		got, err := RevokeForSetup(ctx, root)
		if err == nil || !got.CaptureStopDurable || got.RevocationDurable || got.Active.Present() || got.DeferredRevocation.Generation != config.Generation {
			t.Errorf("foreign reservation prevents completion, not capture isolation: %+v, %v", got, err)
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != string(before) {
			t.Fatalf("foreign reservation changed: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, DatabaseName)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("published recording data survived independent revocation: %v", err)
		}
	}
}

func TestRevokeForSetupReportsUnconfirmedIsolationAfterRename(t *testing.T) {
	ctx := context.Background()
	for _, fallback := range []bool{false, true} {
		root := disabledRoot(t)
		if _, err := activate(ctx, root); err != nil {
			t.Fatal(err)
		}
		if fallback {
			path := filepath.Join(root, revocationPendingName)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(path, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		db := writeFixture(t, root, DatabaseName)
		syncFailure := errors.New("synthetic post-rename directory sync failure")
		called := false
		got, err := revokeForSetup(ctx, root, func(int) error {
			called = true
			return syncFailure
		})
		if !called || !errors.Is(err, syncFailure) || !errors.Is(err, ErrCaptureRevocationUncertain) ||
			errors.Is(err, ErrDeferredRevocation) || got.CaptureStopDurable || got.RevocationDurable {
			t.Errorf("fallback %t: declared capture durably stopped after a failed sync: %+v, %v", fallback, got, err)
		}
		if _, err := os.Stat(db); err != nil {
			t.Errorf("fallback %t: purged SQLite before durable isolation: %v", fallback, err)
		}
	}
}

func writeActivationTestDocument(t *testing.T, root, name string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestScopedKeylessReservePublicationAndAliasRecovery(t *testing.T) {
	for _, scenario := range []string{"created", "partial", "synced", "linked", "copied", "malformed", "foreign"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			root := disabledRoot(t)
			config, err := prepare(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			wanted := activation{Generation: config.Generation, Revoked: true}
			data := activationBytes(wanted)
			name := reserveStagePrefix + config.Generation
			switch scenario {
			case "created":
				data = nil
			case "partial":
				data = data[:len(data)/2]
			case "malformed":
				data = []byte("not a keyless reserve")
			case "foreign":
				name = reserveStagePrefix + strings.Repeat("1", 32)
			}
			stage, final := filepath.Join(root, name), filepath.Join(root, revocationPendingName)
			if err := os.WriteFile(stage, data, 0600); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "linked":
				if err := os.Link(stage, final); err != nil {
					t.Fatal(err)
				}
			case "copied":
				if err := os.WriteFile(final, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			err = withLockedDirectory(ctx, root, false, func(dir int) error {
				return reserveSetupRevocationAt(dir, config.Generation)
			})
			switch scenario {
			case "copied", "malformed", "foreign":
				if err == nil {
					t.Error("unrelated reservation was accepted")
				}
				if actual, err := os.ReadFile(stage); err != nil || string(actual) != string(data) {
					t.Errorf("unrelated reservation evidence was changed: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("could not recover reservation publication: %v", err)
			}
			if actual, err := readActivation(root, activationName); !errors.Is(err, ErrInactive) || actual.Generation != "" {
				t.Errorf("reservation unexpectedly activated capture: %v", err)
			}
			if _, err := os.Stat(stage); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("reservation staging was left after publication: %v", err)
			}
			raw, err := os.ReadFile(final)
			if err != nil || string(raw) != string(activationBytes(wanted)) {
				t.Fatalf("final reservation is not the exact verified keyless proof: %v", err)
			}
		})
	}
}

func TestMaintenanceFinishesOnlyItsOwnRevocation(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := activate(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, DatabaseName)
	if _, err := revokeForSetup(ctx, root, func(int) error { return unix.ENOSPC }); !errors.Is(err, ErrCaptureRevocationUncertain) {
		t.Fatalf("failed directory sync acknowledged revocation: %v", err)
	}
	prune := func(string) error {
		t.Error("pruned a revoked generation instead of deleting it")
		return nil
	}
	if err := MaintainGeneration(ctx, root, strings.Repeat("4", 32), prune); err != nil {
		t.Errorf("stale job = %v", err)
	}
	assertFiles(t, root, lockName, activationName, DatabaseName)
	if err := MaintainGeneration(ctx, root, config.Generation, prune); err != nil {
		t.Errorf("job of the revoked generation = %v", err)
	}
	assertFiles(t, root, lockName, activationName)
}

func TestReserveStageProtectsMissingLifecycleLock(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	stage := reserveStagePrefix + strings.Repeat("1", 32)
	if err := os.WriteFile(filepath.Join(root, stage), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := activate(context.Background(), root); !errors.Is(err, ErrLifecycleLockMissing) {
		t.Fatalf("scratch allowed replacing a missing lifecycle lock: %v", err)
	}
	assertFiles(t, root, stage)
}

// A reserve without its activation can still name the recordings to delete, but
// only for a stopping request.
func TestReserveWithoutActivationAllowsOnlyAStoppingRequest(t *testing.T) {
	ctx := context.Background()
	foreign := activation{Generation: strings.Repeat("c", 32), Revoked: true}
	write := func(t *testing.T, root, name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	remove := func(t *testing.T, root, name string) {
		t.Helper()
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		name    string
		change  func(t *testing.T, root, generation string)
		allowed bool
	}{
		{"reserve", func(*testing.T, string, string) {}, true},
		{"linked stage", func(t *testing.T, root, generation string) {
			if err := os.Link(filepath.Join(root, revocationPendingName), filepath.Join(root, reserveStagePrefix+generation)); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"partial stage", func(t *testing.T, root, generation string) {
			remove(t, root, revocationPendingName)
			write(t, root, reserveStagePrefix+generation, activationBytes(activation{Generation: generation, Revoked: true})[:35])
		}, true},
		{"foreign reserve", func(t *testing.T, root, _ string) {
			write(t, root, revocationPendingName, activationBytes(foreign))
		}, false},
		{"damaged reserve", func(t *testing.T, root, _ string) { write(t, root, revocationPendingName, []byte("{")) }, false},
		{"foreign stage", func(t *testing.T, root, _ string) {
			write(t, root, reserveStagePrefix+foreign.Generation, nil)
		}, false},
		{"extra link", func(t *testing.T, root, _ string) {
			if err := os.Link(filepath.Join(root, revocationPendingName), filepath.Join(root, "extra")); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"preparation", func(t *testing.T, root, generation string) {
			write(t, root, preparedName, activationBytes(activation{Generation: generation, Key: strings.Repeat("b", 64)}))
		}, false},
		{"preparation with an unfamiliar member", func(t *testing.T, root, generation string) {
			write(t, root, preparedName, []byte(`{"generation":"`+generation+`","key":"`+strings.Repeat("b", 64)+`","other":true}`))
		}, false},
		{"pending", func(t *testing.T, root, _ string) { write(t, root, pendingName, nil) }, false},
		{"deferred revocation", func(t *testing.T, root, generation string) {
			write(t, root, deferredRevocationName, activationBytes(activation{Generation: generation, Key: strings.Repeat("b", 64)}))
		}, false},
		{"missing lifecycle lock", func(t *testing.T, root, _ string) { remove(t, root, lockName) }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := disabledRoot(t)
			config, err := activate(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			remove(t, root, activationName)
			writeFixture(t, root, DatabaseName)
			test.change(t, root, config.Generation)
			before := readFiles(t, root)
			if err := ReconcileOfficePreparation(ctx, root, config.Generation, false); err == nil {
				t.Error("enabling accepted recordings without their activation")
			}
			if err := CheckOfficePreparation(ctx, root, config.Generation); err == nil {
				t.Error("the check accepted recordings without their activation")
			}
			if err := ReconcileOfficePreparation(ctx, root, strings.Repeat("d", 32), true); err == nil {
				t.Error("another generation was accepted")
			}
			if after := readFiles(t, root); !maps.Equal(after, before) {
				t.Errorf("a refusal changed the files: %q, want %q", after, before)
			}
			err = ReconcileOfficePreparation(ctx, root, config.Generation, true)
			if !test.allowed {
				if err == nil {
					t.Error("stopping accepted contradictory evidence")
				}
				if after := readFiles(t, root); !maps.Equal(after, before) {
					t.Errorf("a refusal changed the files: %q, want %q", after, before)
				}
				return
			}
			if err != nil {
				t.Fatalf("stopping could not use the reserve: %v", err)
			}
			assertFiles(t, root, lockName, revocationPendingName, DatabaseName)
			database := filepath.Join(root, DatabaseName)
			target := writeFixture(t, t.TempDir(), "unrelated")
			remove(t, root, DatabaseName)
			if err := os.Symlink(target, database); err != nil {
				t.Fatal(err)
			}
			if err := PurgeResidualIfInactive(ctx, root); err == nil {
				t.Error("a linked database was accepted")
			}
			assertFiles(t, root, lockName, revocationPendingName, DatabaseName)
			remove(t, root, DatabaseName)
			writeFixture(t, root, DatabaseName)
			if err := errors.Join(PurgeResidualIfInactive(ctx, root), RetireSetupRevocation(ctx, root, config.Generation)); err != nil {
				t.Fatal(err)
			}
			assertFiles(t, root, lockName)
		})
	}
}

func readFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(data)
	}
	return files
}
