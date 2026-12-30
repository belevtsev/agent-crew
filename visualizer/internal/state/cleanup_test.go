package state

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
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
		if _, err := Prepare(ctx, root, false); err != nil {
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
		if _, err := Enable(ctx, root, false); err != nil {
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
			if err := CheckInactive(ctx, root); err != nil {
				t.Fatalf("expected inactive control: %v", err)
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
		config, err := Prepare(ctx, root, false)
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
		old, err := Prepare(ctx, root, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := Abort(ctx, old); err != nil {
			t.Fatal(err)
		}
		if _, err := Prepare(ctx, root, true); err != nil {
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
		config, err := Enable(ctx, root, false)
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
		if _, err := PrepareWithGeneration(ctx, root, false, invalid); err == nil {
			t.Errorf("accepted invalid staged generation length %d", len(invalid))
		}
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid staged generation created state: %v", err)
	}
	generation := strings.Repeat("1", 32)
	config, err := PrepareWithGeneration(ctx, root, false, generation)
	if err != nil || config.Generation != generation {
		t.Fatalf("reserve exact staged generation = %+v, %v", config, err)
	}
	first, err := readActivation(root, preparedName)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := PrepareWithGeneration(ctx, root, false, generation); err != nil || again != config {
		t.Fatalf("retry exact staging operation = %+v, %v", again, err)
	}
	if _, err := PrepareWithGeneration(ctx, root, true, generation); !errors.Is(err, ErrPreparationPending) {
		t.Fatalf("generation collision with a different capture mode = %v", err)
	}
	if _, err := PrepareWithGeneration(ctx, root, false, strings.Repeat("2", 32)); !errors.Is(err, ErrPreparationPending) {
		t.Fatalf("different staged generation overwrote preparation: %v", err)
	}
	if got, err := readActivation(root, preparedName); err != nil || got != first {
		t.Fatalf("retries changed prepared identity data: %v", err)
	}
	if err := Commit(ctx, config); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareWithGeneration(ctx, root, false, generation); !errors.Is(err, ErrAlreadyActive) {
		t.Fatalf("staged generation took over published activation: %v", err)
	}
}

func disabledRoot(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	if _, err := Enable(ctx, root, false); err != nil {
		t.Fatal(err)
	}
	if err := Disable(ctx, root); err != nil {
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
			config, err := PrepareWithGeneration(ctx, root, false, strings.Repeat("1", 32))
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

func TestRevokePublishedIfMatchesPreservesUnrelatedPreparation(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	active, err := Enable(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	prepared := restoreUnrelatedPreparation(t, root)
	for _, name := range databaseFiles {
		writeFixture(t, root, name)
	}
	revoked, err := RevokePublishedIfMatches(ctx, root, active.Generation)
	if err != nil || !revoked {
		t.Fatalf("revoke matching active generation = %t, %v", revoked, err)
	}
	assertFiles(t, root, lockName, preparedName, pendingName)
	for _, name := range []string{preparedName, pendingName} {
		if contents, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(contents) != prepared {
			t.Fatalf("independent preparation evidence changed: %v", err)
		}
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Fatalf("published generation still active after revoke: %v", err)
	}
	if err := CheckInactive(ctx, root); !errors.Is(err, ErrPreparationPending) {
		t.Fatalf("prepared generation lost after active-only revoke: %v", err)
	}
}

func TestRevokePublishedIfMatchesRequiresExactActiveProof(t *testing.T) {
	ctx := context.Background()
	t.Run("new activation", func(t *testing.T) {
		root := disabledRoot(t)
		old, err := Enable(ctx, root, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := Disable(ctx, root); err != nil {
			t.Fatal(err)
		}
		if _, err := Enable(ctx, root, false); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if revoked, err := RevokePublishedIfMatches(ctx, root, old.Generation); revoked || !errors.Is(err, ErrInactive) {
			t.Fatalf("revoke stale generation = %t, %v", revoked, err)
		}
		assertFiles(t, root, lockName, activationName, revocationPendingName, DatabaseName)
	})
	t.Run("unpublished only", func(t *testing.T) {
		root := disabledRoot(t)
		prepared, err := Prepare(ctx, root, false)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if revoked, err := RevokePublishedIfMatches(ctx, root, prepared.Generation); revoked || !errors.Is(err, ErrInactive) {
			t.Fatalf("revoke unpublished generation = %t, %v", revoked, err)
		}
		assertFiles(t, root, lockName, preparedName, DatabaseName)
	})
	t.Run("no lifecycle lock", func(t *testing.T) {
		root := disabledRoot(t)
		config, err := Enable(ctx, root, false)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, DatabaseName)
		if err := os.Remove(filepath.Join(root, lockName)); err != nil {
			t.Fatal(err)
		}
		if revoked, err := RevokePublishedIfMatches(ctx, root, config.Generation); revoked || !errors.Is(err, ErrLifecycleLockMissing) {
			t.Fatalf("revoke without lifecycle lock = %t, %v", revoked, err)
		}
		assertFiles(t, root, activationName, revocationPendingName, DatabaseName)
	})
}

func TestRevokePublishedIfMatchesReportsPartialPurge(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config, err := Enable(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	restoreUnrelatedPreparation(t, root)
	invalidSidecar := DatabaseName + "-wal"
	if err := os.Mkdir(filepath.Join(root, invalidSidecar), 0o700); err != nil {
		t.Fatal(err)
	}
	if revoked, err := RevokePublishedIfMatches(ctx, root, config.Generation); !revoked || err == nil {
		t.Fatalf("revoke before unsafe SQLite purge = %t, %v", revoked, err)
	}
	assertFiles(t, root, lockName, preparedName, pendingName, invalidSidecar)
	if revoked, err := RevokePublishedIfMatches(ctx, root, config.Generation); revoked || !errors.Is(err, ErrInactive) {
		t.Fatalf("unattributed retry after partial revocation = %t, %v", revoked, err)
	}
}

func restoreUnrelatedPreparation(t *testing.T, root string) string {
	t.Helper()
	otherRoot := filepath.Join(t.TempDir(), "other-state")
	if _, err := Prepare(context.Background(), otherRoot, true); err != nil {
		t.Fatal(err)
	}
	evidence, err := os.ReadFile(filepath.Join(otherRoot, preparedName))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{preparedName, pendingName} {
		if err := os.WriteFile(filepath.Join(root, name), evidence, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return string(evidence)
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
				if _, err := PrepareWithGeneration(ctx, root, false, strings.Repeat("1", 32)); err == nil {
					t.Error("preparation replaced independent provisional evidence")
				}
				if _, err := Enable(ctx, root, false); err == nil {
					t.Error("enable replaced independent provisional evidence")
				}
				if err := CheckInactive(ctx, root); err == nil {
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
			active, err := Enable(ctx, root, false)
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
	config, err := Enable(ctx, root, false)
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
	if _, err := Enable(ctx, root, false); err == nil {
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
	fresh, err := Enable(ctx, root, false)
	if err != nil || fresh.Generation == config.Generation {
		t.Fatalf("admit a fresh generation after exact cleanup: %+v, %v", fresh, err)
	}
}

func TestSetupRevocationWaitsForRecordingLifecycleLock(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	active, err := Enable(ctx, root, false)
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
	config, err := Prepare(context.Background(), root, false)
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
	active, err := Enable(ctx, root, false)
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
	for _, mode := range []string{"enable", "commit"} {
		t.Run(mode, func(t *testing.T) {
			root := disabledRoot(t)
			var config Config
			var err error
			switch mode {
			case "enable":
				config, err = Enable(ctx, root, false)
			case "commit":
				config, err = Prepare(ctx, root, false)
				if err == nil {
					err = Commit(ctx, config)
				}
			}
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
		})
	}
}

func TestSetupRevocationRecoversLegacyActivationWithoutReservedProof(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := Enable(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := removeIfPresent(filepath.Join(root, revocationPendingName)); err != nil {
		t.Fatal(err)
	}
	after, err := RevokeForSetup(ctx, root)
	if err != nil || !after.RevocationDurable || after.RevokedGeneration != config.Generation {
		t.Fatalf("revoke legacy activation without a reservation: %+v, %v", after, err)
	}
}

func TestInspectLifecycleDistinguishesMissingAndInvalidRevocationReserve(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := Enable(ctx, root, false)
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
		t.Errorf("legacy generation reported a reservation: %+v, %v", got, err)
	}
	writeFixture(t, root, revocationPendingName)
	if got, err := InspectLifecycle(ctx, root); err != nil || got.RevocationReserve.Err == nil {
		t.Errorf("damaged reservation was indistinguishable from a legacy layout: %+v, %v", got, err)
	}
}

func TestSetupLegacyRevocationStopsCaptureWhenReserveCannotBeWritten(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := Enable(ctx, root, false)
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
		t.Errorf("legacy revoke with blocked reservation: %+v, %v", after, err)
	}
	if strings.Contains(ErrDeferredRevocation.Error(), "recording is stopped") {
		t.Error("read-only key cleanup diagnostic cannot attest to a directory sync")
	}
	if _, err := os.Stat(activePath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("legacy activation path remained visible after fallback: %v", err)
	}
	heldInfo, err := os.Lstat(filepath.Join(root, deferredRevocationName))
	if err != nil || !os.SameFile(liveInfo, heldInfo) || !heldInfo.Mode().IsRegular() || heldInfo.Mode().Perm() != 0o600 {
		t.Errorf("legacy fallback did not retain the original private inode: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("legacy fallback left SQLite data: %v", err)
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Errorf("recording can still load the legacy activation: %v", err)
	}
	if err := WithActive(ctx, config, func([32]byte) error {
		t.Error("recording callback ran after legacy revocation")
		return nil
	}); !errors.Is(err, ErrInactive) {
		t.Errorf("legacy configuration stayed usable by a running recorder: %v", err)
	}
	if err := CheckRevokedRecordingsPurged(ctx, root, config.Generation); err == nil {
		t.Error("legacy evidence was accepted as completed state cleanup")
	}
	if err := RetireSetupRevocation(ctx, root, config.Generation); err == nil {
		t.Error("retired unsanitized legacy revocation evidence")
	}
	if _, err := Enable(ctx, root, false); !errors.Is(err, ErrRevocationPending) {
		t.Errorf("legacy hold did not prevent a new publication: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	after, err = RevokeForSetup(ctx, root)
	if err != nil || after.DeferredRevocation.Present() || !after.RevocationDurable ||
		after.RevokedGeneration != config.Generation {
		t.Errorf("retry did not sanitize exact legacy proof: %+v, %v", after, err)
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
	prepared, err := Prepare(ctx, root, false)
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

func TestRecordingAdmissionRejectsRestoredActivationDuringCleanup(t *testing.T) {
	ctx := context.Background()
	for _, phase := range []string{"staged", "observing", "pending", "complete", "claimed", "incoming pending", "incoming observation", "wrong generation", "invalid"} {
		t.Run(phase, func(t *testing.T) {
			root := disabledRoot(t)
			config, err := Enable(ctx, root, false)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, activationName)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := RevokeForSetup(ctx, root); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, content, 0o600); err != nil {
				t.Fatal(err)
			}
			generation, wirePhase := config.Generation, phase
			switch phase {
			case "wrong generation":
				generation, wirePhase = strings.Repeat("1", 32), "registered"
			case "claimed":
				wirePhase = "registered"
				writeFixture(t, root, "setup.authority-claimed.json")
			case "incoming pending":
				wirePhase = "registered"
				writeFixture(t, root, "setup.incoming-pending")
			case "incoming observation":
				wirePhase = "registered"
				writeFixture(t, root, "setup.incoming-observations.json")
			}
			writeRecordingAuthorityFixture(t, root, generation, wirePhase)
			if phase == "invalid" {
				writeFixture(t, root, "setup.authority.json")
			}
			lifecycle, err := InspectLifecycle(ctx, root)
			if err != nil || lifecycle.Active.Generation != config.Generation {
				t.Fatalf("disable lost raw activation inspection: %+v, %v", lifecycle, err)
			}
			if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
				t.Errorf("restored active was readable: %v", err)
			}
			if _, err := ActivatedAt(ctx, config); !errors.Is(err, ErrInactive) {
				t.Errorf("restored active still allowed opening a recording store: %v", err)
			}
			if err := WithActive(ctx, config, func([32]byte) error {
				t.Error("existing recording store callback ran")
				return nil
			}); !errors.Is(err, ErrInactive) {
				t.Errorf("existing store activation was not rejected: %v", err)
			}
		})
	}
}

func TestArmSetupRegistrationPublishesManagedActivationAndRequiresExactAdmission(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := Prepare(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	writeRecordingAuthorityFixture(t, root, config.Generation, "registered")
	preparedPath := filepath.Join(root, preparedName)
	preparedBefore, err := os.ReadFile(preparedPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ArmSetupRegistration(ctx, config); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(preparedPath); err != nil || string(body) != string(preparedBefore) {
		t.Errorf("arming altered the existing preparation: %v", err)
	}
	before, err := InspectLifecycle(ctx, root)
	if err != nil || before.RevocationReserve.Generation != config.Generation || before.UnpublishedGeneration != config.Generation {
		t.Errorf("did not arm an exact unpublished setup: %+v, %v", before, err)
	}
	authority := filepath.Join(root, "setup.authority.json")
	if err := os.Remove(authority); err != nil {
		t.Fatal(err)
	}
	if err := Commit(ctx, config); !errors.Is(err, ErrInactive) {
		t.Fatalf("managed publication succeeded without admission authority: %v", err)
	}
	writeRecordingAuthorityFixture(t, root, config.Generation, "registered")
	if err := Commit(ctx, config); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, activationName)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded, err := Load(ctx, root); err != nil || loaded != config {
		t.Fatalf("registered generation with exact reserve could not record: %+v, %v", loaded, err)
	}
	if err := os.Remove(authority); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Errorf("missing managed authority permitted recording: %v", err)
	}
	if observed, err := InspectLifecycle(ctx, root); err != nil || !observed.Active.SetupManaged || !observed.RevocationReserve.SetupManaged {
		t.Errorf("legacy migration could not distinguish managed evidence: %+v, %v", observed, err)
	}
	writeRecordingAuthorityFixture(t, root, config.Generation, "registered")
	if _, err := RevokeForSetup(ctx, root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Errorf("same-generation restore after consuming its reserve could record: %v", err)
	}
}

func TestUnpublishedVerdictChecksKeyModeAndReservation(t *testing.T) {
	ctx := context.Background()
	for _, variant := range []string{"exact", "different key", "different mode", "different reserve"} {
		t.Run(variant, func(t *testing.T) {
			root := disabledRoot(t)
			config, err := Prepare(ctx, root, false)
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
			case "different mode":
				prepared.Detailed = true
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

func TestRevokeForSetupDiscardsOnlyAnExactInterruptedModeUpdate(t *testing.T) {
	ctx := context.Background()
	for _, variant := range []string{"exact", "different key", "different boundary", "staged evidence present"} {
		t.Run(variant, func(t *testing.T) {
			root := disabledRoot(t)
			if _, err := Enable(ctx, root, false); err != nil {
				t.Fatal(err)
			}
			pending, err := readActivation(root, activationName)
			if err != nil {
				t.Fatal(err)
			}
			pending.Detailed = true
			switch variant {
			case "different key":
				pending.Key = strings.Repeat("b", 64)
			case "different boundary":
				pending.ActivatedAtMS++
			case "staged evidence present":
				writeFixture(t, root, preparedName)
			}
			writeActivationTestDocument(t, root, pendingName, pending)
			got, err := RevokeForSetup(ctx, root)
			if err != nil || !got.RevocationDurable || got.Provisional.Present() != (variant != "exact") {
				t.Errorf("revoke returned wrong evidence: %+v, %v", got, err)
			}
			_, err = os.Lstat(filepath.Join(root, pendingName))
			if variant == "exact" && !errors.Is(err, os.ErrNotExist) || variant != "exact" && err != nil {
				t.Errorf("wrong mode update file outcome: %v", err)
			}
		})
	}
}

func TestRevokeForSetupPreservesForeignReservation(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := Enable(ctx, root, false)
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
		if _, err := Enable(ctx, root, false); err != nil {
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

func writeRecordingAuthorityFixture(t *testing.T, root, generation, phase string) {
	t.Helper()
	record := map[string]string{"generation": generation, "phase": phase}
	if phase == "observing" || phase == "pending" {
		record["epoch"] = strings.Repeat("d", 32)
	}
	if phase == "pending" || phase == "complete" {
		record["observations_sha256"] = strings.Repeat("b", 64)
	}
	if phase == "registered" || phase == "complete" {
		record["binding"] = strings.Repeat("a", 64)
		record["registration_root"] = root
	}
	writeActivationTestDocument(t, root, "setup.authority.json", record)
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

func TestRecordingAdmissionLegacyBeforeAuthorityAndAfterRevocation(t *testing.T) {
	ctx := context.Background()
	root := disabledRoot(t)
	config, err := Enable(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	reserve := filepath.Join(root, revocationPendingName)
	if err := os.Remove(reserve); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(ctx, root); err != nil || got != config {
		t.Fatalf("genuine pre-authority legacy activation could not record: %+v, %v", got, err)
	}
	// A legacy registration may be adopted before an observation write
	// fails. A restored activation cannot rely on that surviving phase.
	writeActivationTestDocument(t, root, "setup.authority.json", map[string]any{
		"generation": config.Generation, "phase": "registered", "legacy": true,
	})
	path := filepath.Join(root, activationName)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RevokeForSetup(ctx, root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(ctx, root); !errors.Is(err, ErrInactive) {
		t.Errorf("surviving legacy registered authority admitted a restored activation: %v", err)
	}
}

func TestScopedCaptureStageRecoveryAtPublicationBoundaries(t *testing.T) {
	for _, scenario := range []string{"created", "partial", "synced", "new-request", "foreign-generation", "foreign-key", "malformed", "extra-link"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			root := disabledRoot(t)
			before, err := Enable(ctx, root, true)
			if err != nil {
				t.Fatal(err)
			}
			original, err := readActivation(root, activationName)
			if err != nil {
				t.Fatal(err)
			}
			update := original
			update.Detailed = false
			name := captureStagePrefix + original.Generation + "-" + strconv.FormatInt(original.ActivatedAtMS, 10)
			if scenario == "foreign-generation" {
				name = captureStagePrefix + strings.Repeat("1", 32) + "-" + strconv.FormatInt(original.ActivatedAtMS, 10)
			}
			if scenario == "foreign-key" {
				update.Key = strings.Repeat("1", 64)
			}
			data := activationBytes(update)
			switch scenario {
			case "created":
				data = nil
			case "partial":
				data = data[:len(data)/2]
			case "malformed":
				data = []byte("not a staged activation")
			}
			stage := filepath.Join(root, name)
			if err := os.WriteFile(stage, data, 0600); err != nil {
				t.Fatal(err)
			}
			if scenario == "extra-link" {
				if err := os.Link(stage, filepath.Join(root, "unrelated-link")); err != nil {
					t.Fatal(err)
				}
			}
			assertInactive(t, before)
			wantDetailed := scenario == "new-request"
			result, err := Enable(ctx, root, wantDetailed)
			switch scenario {
			case "foreign-generation", "foreign-key", "malformed", "extra-link":
				if err == nil {
					t.Errorf("unrelated scratch accepted: %#v", result)
				}
				if actual, err := os.ReadFile(stage); err != nil || string(actual) != string(data) {
					t.Errorf("unrelated staging was changed: %v", err)
				}
				return
			}
			if err != nil || result.Generation != before.Generation || result.Detailed != wantDetailed {
				t.Fatalf("staged capture update did not resume with the latest mode: %#v, %v", result, err)
			}
			if published, err := readActivation(root, activationName); err != nil || published.Key != original.Key ||
				published.ActivatedAtMS != original.ActivatedAtMS {
				t.Errorf("published update changed the generation key or activation boundary: %v", err)
			}
			if _, err := os.Stat(stage); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("staging file left behind: %v", err)
			}
		})
	}
}

func TestScopedKeylessReservePublicationAndAliasRecovery(t *testing.T) {
	for _, scenario := range []string{"created", "partial", "synced", "linked", "copied", "malformed", "foreign"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			root := disabledRoot(t)
			config, err := Prepare(ctx, root, false)
			if err != nil {
				t.Fatal(err)
			}
			wanted := activation{Generation: config.Generation, Revoked: true, SetupManaged: true}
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
			err = ArmSetupRegistration(ctx, config)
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

func TestBoundRevocationKeepsCaptureStageUntilIsolationIsDurable(t *testing.T) {
	for _, scenario := range []string{"scoped", "legacy-complete", "both-empty", "both-complete"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			root := disabledRoot(t)
			config, err := Enable(ctx, root, true)
			if err != nil {
				t.Fatal(err)
			}
			current, err := readActivation(root, activationName)
			if err != nil {
				t.Fatal(err)
			}
			binding := strings.Repeat("1", 64)
			writeActivationTestDocument(t, root, setupAuthorityName, map[string]any{
				"generation": config.Generation, "phase": "pending", "binding": binding,
				"registration_root": root, "epoch": strings.Repeat("2", 32), "observations_sha256": strings.Repeat("3", 64),
			})
			current.Detailed = false
			name := captureStagePrefix + current.Generation + "-" + strconv.FormatInt(current.ActivatedAtMS, 10)
			if scenario != "legacy-complete" {
				data := activationBytes(current)
				if err := os.WriteFile(filepath.Join(root, name), data[:len(data)/2], 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch scenario {
			case "legacy-complete", "both-complete":
				// Use a different JSON field order to model a verified older
				// payload rather than assuming the new writer's encoding.
				writeActivationTestDocument(t, root, pendingName, map[string]any{
					"generation": current.Generation, "key": current.Key, "detailed": false, "activated_at_ms": current.ActivatedAtMS,
				})
			case "both-empty":
				if err := os.WriteFile(filepath.Join(root, pendingName), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			writeFixture(t, root, DatabaseName)
			state, err := revokeWithSetup(ctx, root, config.Generation, binding, func(int) error { return unix.ENOSPC })
			if !errors.Is(err, ErrCaptureRevocationUncertain) || state.CaptureStopDurable {
				t.Fatalf("failed directory sync acknowledged revocation: %#v, %v", state, err)
			}
			if _, err := os.Stat(filepath.Join(root, DatabaseName)); err != nil {
				t.Fatalf("failed sync discarded recordings: %v", err)
			}
			if _, stageErr := os.Stat(filepath.Join(root, name)); stageErr != nil {
				if _, legacyErr := os.Stat(filepath.Join(root, pendingName)); legacyErr != nil {
					t.Fatal("failed sync discarded both capture vetoes")
				}
			}
			prunes := 0
			prune := func(string) error { prunes++; return nil }
			if err := MaintainGeneration(ctx, root, strings.Repeat("4", 32), prune); err != nil || prunes != 0 {
				t.Fatalf("stale job touched durably isolated stage: %v, prunes=%d", err, prunes)
			}
			if err := MaintainGeneration(ctx, root, config.Generation, prune); err != nil || prunes != 1 {
				t.Fatalf("hourly maintenance could not expire behind the real interrupted isolation: %v, prunes=%d", err, prunes)
			}
			state, err = RevokeBoundSetup(ctx, root, config.Generation, binding)
			if err != nil || !state.RevocationDurable {
				t.Fatalf("retry after sync failure did not complete bound revocation: %#v, %v", state, err)
			}
			for _, path := range []string{name, pendingName, DatabaseName} {
				if _, err := os.Stat(filepath.Join(root, path)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("completed revocation left %s: %v", path, err)
				}
			}
		})
	}
}

func TestScopedScratchProtectsMissingLifecycleLock(t *testing.T) {
	for _, name := range []string{
		captureStagePrefix + strings.Repeat("1", 32) + "-1",
		reserveStagePrefix + strings.Repeat("1", 32),
	} {
		t.Run(name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "state")
			if err := os.Mkdir(root, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Enable(context.Background(), root, false); !errors.Is(err, ErrLifecycleLockMissing) {
				t.Fatalf("scratch allowed replacing a missing lifecycle lock: %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, lockName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("initialized a different lifecycle lock over surviving scratch: %v", err)
			}
		})
	}
}

func TestRetirementRevalidatesCaptureAfterIsolation(t *testing.T) {
	for _, scenario := range []string{"changed-bytes", "replaced-inode", "replaced-name", "replaced-link"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			root := disabledRoot(t)
			config, err := Enable(ctx, root, true)
			if err != nil {
				t.Fatal(err)
			}
			current, err := readActivation(root, activationName)
			if err != nil {
				t.Fatal(err)
			}
			binding := strings.Repeat("1", 64)
			writeActivationTestDocument(t, root, setupAuthorityName, map[string]any{
				"generation": config.Generation, "phase": "pending", "binding": binding,
				"registration_root": root, "epoch": strings.Repeat("2", 32), "observations_sha256": strings.Repeat("3", 64),
			})
			current.Detailed = false
			path := filepath.Join(root, captureStagePrefix+current.Generation+"-"+strconv.FormatInt(current.ActivatedAtMS, 10))
			data := activationBytes(current)
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			lifecycle, err := revokeWithSetup(ctx, root, config.Generation, binding, func(dir int) error {
				_, err := os.Stat(filepath.Join(root, deferredRevocationName))
				if err != nil {
					t.Errorf("verified scratch lost its live-key proof before isolation sync: %v", err)
				}
				switch scenario {
				case "changed-bytes":
					if current.Key[0] == '1' {
						current.Key = strings.Repeat("2", 64)
					} else {
						current.Key = strings.Repeat("1", 64)
					}
					data = activationBytes(current)
				case "replaced-inode", "replaced-name", "replaced-link":
					other := filepath.Join(root, "unrelated-private-file")
					if err := os.Rename(path, other); err != nil {
						return err
					}
					if scenario == "replaced-name" {
						path += "1"
					}
					if scenario == "replaced-link" {
						if err := os.Symlink(other, path); err != nil {
							return err
						}
						return syncCleanupDirectory(dir)
					}
				}
				if err := os.WriteFile(path, data, 0600); err != nil {
					return err
				}
				return syncCleanupDirectory(dir)
			})
			if err != nil || !lifecycle.RevocationDurable || lifecycle.DeferredRevocation.Present() ||
				!lifecycle.CaptureStage.Present() {
				t.Fatalf("revocation lost the contradictory stage or retained a key for it: %#v, %v", lifecycle, err)
			}
			for range 2 {
				if _, err := RevokeBoundSetup(ctx, root, config.Generation, binding); !errors.Is(err, ErrPreparationPending) {
					t.Errorf("repeat revocation accepted replaced scratch: %v", err)
				}
				if got, err := os.ReadFile(path); err != nil || string(got) != string(data) {
					t.Fatalf("repeat revocation removed or changed unverified evidence: %v", err)
				}
			}
		})
	}
}
