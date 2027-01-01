package schedule

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

const managerOutputLimit = 64 << 10

var (
	errManagerOutputLimit = errors.New("manager command output exceeded its limit")
	errUncertain          = errors.New("manager command completion could not be confirmed")
)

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

// runManager starts the manager command directly. A helper started from this
// program's own file would fail once an update or teardown deleted that file.
func runManager(ctx context.Context, program string, args ...string) (string, error) {
	executable, err := exec.LookPath(program)
	if err != nil {
		return "", err
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return "", err
	}
	defer reader.Close()
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	command := exec.CommandContext(ctx, executable, args...)
	command.Stdout, command.Stderr = writer, writer
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	err = command.Start()
	writer.Close()
	if err != nil {
		return "", err
	}
	out := &managerOutput{data: make([]byte, 0, managerOutputLimit)}
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		if _, err := io.Copy(out, reader); err != nil {
			stop(err)
		}
	}()
	err = command.Wait()
	if !closedWithin(drained, 100*time.Millisecond) {
		// Something the command left behind still holds the pipe.
		_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		if !closedWithin(drained, time.Second) {
			return "", errors.Join(errUncertain, err)
		}
	}
	if cause := context.Cause(ctx); cause != nil {
		return "", cause
	}
	return out.String(), err
}

func closedWithin(done <-chan struct{}, limit time.Duration) bool {
	select {
	case <-done:
		return true
	case <-time.After(limit):
		return false
	}
}

func discardManagerOutput(err error) bool {
	return errors.Is(err, errManagerOutputLimit) || errors.Is(err, errUncertain) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}

type managerFailure struct {
	operation string
	cause     error
}

func (e managerFailure) Unwrap() error        { return e.cause }
func (e managerFailure) Is(target error) bool { return target == ErrUnverified }

func (e managerFailure) Error() string {
	var exited *exec.ExitError
	switch {
	case errors.Is(e.cause, context.DeadlineExceeded):
		return e.operation + " timed out"
	case errors.Is(e.cause, context.Canceled):
		return e.operation + " was canceled"
	case errors.Is(e.cause, errManagerOutputLimit):
		return e.operation + " returned too much output"
	case errors.Is(e.cause, errUncertain):
		return e.operation + " could not confirm that the command closed its output pipes and terminated"
	case errors.Is(e.cause, os.ErrNotExist), errors.Is(e.cause, exec.ErrNotFound):
		return e.operation + " is unavailable"
	case errors.As(e.cause, &exited) && exited.ExitCode() >= 0:
		return fmt.Sprintf("%s exited with status %d", e.operation, exited.ExitCode())
	default:
		return e.operation + " failed"
	}
}
