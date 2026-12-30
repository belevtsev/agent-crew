package schedule

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"

	"github.com/belevtsev/agent-crew/visualizer/internal/nativeproc"
)

const managerOutputLimit = 64 << 10

var errManagerOutputLimit = errors.New("manager command output exceeded its limit")

type managerOutput struct {
	mu   sync.Mutex
	data []byte
}

func (o *managerOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := min(len(p), managerOutputLimit-len(o.data))
	o.data = append(o.data, p[:n]...)
	if n < len(p) {
		return n, errManagerOutputLimit
	}
	return n, nil
}

func (o *managerOutput) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return string(o.data)
}

func runManager(ctx context.Context, program string, args ...string) (string, error) {
	executable, err := exec.LookPath(program)
	if err != nil {
		return "", err
	}
	out := &managerOutput{data: make([]byte, 0, managerOutputLimit)}
	err = nativeproc.Run(ctx, executable, args, nativeproc.Options{Stdout: out, Stderr: out})
	if err != nil {
		// Known nonzero exits may carry a complete manager response reporting
		// an absent job. Incomplete or canceled commands cannot prove absence.
		var exited *nativeproc.ExitError
		if !errors.As(err, &exited) || discardManagerOutput(err) {
			return "", err
		}
	}
	return out.String(), err
}

func discardManagerOutput(err error) bool {
	return errors.Is(err, errManagerOutputLimit) || errors.Is(err, nativeproc.ErrUncertain) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}

type managerFailure struct {
	operation string
	cause     error
}

func (e managerFailure) Unwrap() error { return e.cause }

func (e managerFailure) Error() string {
	var exited *nativeproc.ExitError
	switch {
	case errors.Is(e.cause, context.DeadlineExceeded):
		return e.operation + " timed out"
	case errors.Is(e.cause, context.Canceled):
		return e.operation + " was canceled"
	case errors.Is(e.cause, errManagerOutputLimit):
		return e.operation + " returned too much output"
	case errors.Is(e.cause, nativeproc.ErrUncertain):
		return e.operation + " could not confirm that the command closed its output pipes and terminated"
	case errors.Is(e.cause, os.ErrNotExist), errors.Is(e.cause, exec.ErrNotFound):
		return e.operation + " is unavailable"
	case errors.As(e.cause, &exited) && exited.ExitCode() >= 0:
		return fmt.Sprintf("%s exited with status %d", e.operation, exited.ExitCode())
	default:
		return e.operation + " failed"
	}
}
