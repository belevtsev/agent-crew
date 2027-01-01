package office

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// CheckCleanup asks the user manager about the hourly job. It can take half a
// minute, so Status never calls it.
func (s *Service) CheckCleanup(ctx context.Context) CleanupCheck {
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	journal, err := s.journal()
	if err != nil || journal.Generation == "" || journal.Stopping {
		return CheckUnknown
	}
	s.refreshWorker(ctx, journal)
	job, err := s.job(journal.Generation)
	if err == nil {
		err = job.Verify(ctx)
	}
	if current, journalErr := s.journal(); journalErr != nil || current != journal {
		return CheckUnknown
	}
	switch {
	case err == nil:
		return CheckOK
	case ctx.Err() != nil, errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, schedule.ErrUnverified),
		// Without access to the folder macOS cannot be expected to run the job.
		errors.Is(err, schedule.ErrUnsafeFolder) && !errors.Is(err, os.ErrPermission):
		return CheckUnknown
	}
	return CheckFailed
}

// refreshWorker gives the hourly job this build's program after an update. It
// changes nothing on doubt, because the installed program still works. While
// recording is not on for this generation, only enable may add the program.
func (s *Service) refreshWorker(ctx context.Context, journal lifecycleJournal) {
	unlock, err := s.lockSwitch(ctx, false)
	if err != nil {
		return
	}
	defer unlock()
	if current, err := s.journal(); err != nil || current != journal {
		return
	}
	if cfg, err := state.Load(ctx, s.root); err != nil || cfg.Generation != journal.Generation {
		return
	}
	worker := filepath.Join(s.root, workerName)
	if err := verifyPrivateFile(worker, 0o700); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	} else if err == nil {
		program, err := s.executable()
		if err != nil || sameContents(program, worker) {
			return
		}
		installed, err := workerVersion(ctx, worker)
		if err != nil || slices.Compare(parseVersion(s.version), installed) < 0 {
			return
		}
	}
	_ = s.installWorker()
}

// workerVersion fails only if the program does not answer in time.
func workerVersion(ctx context.Context, path string) ([]int, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, path, "--version")
	command.WaitDelay = 100 * time.Millisecond
	output, err := command.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, nil
	}
	return parseVersion(strings.TrimSpace(string(output))), nil
}

// parseVersion returns nil, the lowest version, for anything but vX.Y.Z.
func parseVersion(text string) []int {
	var major, minor, patch int
	if _, err := fmt.Sscanf(text, "v%d.%d.%d", &major, &minor, &patch); err != nil ||
		text != fmt.Sprintf("v%d.%d.%d", major, minor, patch) {
		return nil
	}
	return []int{major, minor, patch}
}

func sameContents(a, b string) bool {
	first, err := os.Open(a)
	if err != nil {
		return false
	}
	defer first.Close()
	second, err := os.Open(b)
	if err != nil {
		return false
	}
	defer second.Close()
	left, right := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, leftErr := io.ReadFull(first, left)
		m, rightErr := io.ReadFull(second, right)
		if !bytes.Equal(left[:n], right[:m]) {
			return false
		}
		if leftErr != nil || rightErr != nil {
			ended := func(err error) bool { return err == io.EOF || err == io.ErrUnexpectedEOF }
			return ended(leftErr) && ended(rightErr)
		}
	}
}
