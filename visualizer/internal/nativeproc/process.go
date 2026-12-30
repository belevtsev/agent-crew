// Package nativeproc runs native maintenance commands in an owned Unix process group.
package nativeproc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const (
	supervisorArg = "--agent-crew-internal-native-supervisor"
	shutdownLimit = time.Second
)

// ErrUncertain means that captured output or completion cannot safely be used.
var ErrUncertain = errors.New("native maintenance completion could not be confirmed")

// ExitError carries a native command's exit code. It leaves native output out of errors.
type ExitError struct{ code int }

func (e *ExitError) Error() string {
	return fmt.Sprintf("native command exited with status %d", e.code)
}
func (e *ExitError) ExitCode() int { return e.code }

// Options selects the native working directory, environment, and boundable
// capture writers. A nil output writer discards that stream. The caller owns
// any capture limit and must use writers that do not block indefinitely.
type Options struct {
	Dir            string
	Env            []string
	Stdout, Stderr io.Writer
}

// IsSupervisor identifies the private process-mode entry point. RunSupervisor
// also requires a fresh process group and an inherited completion pipe.
func IsSupervisor(args []string) bool { return len(args) > 0 && args[0] == supervisorArg }

// RunSupervisor is the child entry point used by Run. It never uses a shell.
func RunSupervisor(args []string) int {
	if len(args) == 0 || !filepath.IsAbs(args[0]) || unix.Getpgrp() != os.Getpid() {
		return 2
	}
	const completionFD, ownerFD = 3, 4
	completion := inheritedPipe(completionFD, unix.O_WRONLY)
	owner := inheritedPipe(ownerFD, unix.O_RDONLY)
	if completion == nil || owner == nil {
		return 2
	}
	defer completion.Close()
	defer owner.Close()
	// Neither pipe can be inherited by the native command. If the supervising
	// visualizer process exits, this live group leader can still stop its own
	// group using the owner pipe's EOF.
	unix.CloseOnExec(completionFD)
	unix.CloseOnExec(ownerFD)
	ownerGone := make(chan struct{})
	go func() {
		var unexpected [1]byte
		_, _ = owner.Read(unexpected[:])
		_ = unix.Kill(-os.Getpid(), unix.SIGKILL)
		close(ownerGone)
	}()
	command := exec.Command(args[0], args[1:]...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	code := 0
	if err := command.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else {
			code = 125
		}
	}
	_, _ = fmt.Fprintln(completion, code)
	_ = completion.Close()
	<-ownerGone
	return 2
}

func inheritedPipe(fd int, access int) *os.File {
	file := os.NewFile(uintptr(fd), "native-maintenance-control")
	if file == nil {
		return nil
	}
	info, err := file.Stat()
	flags, flagErr := unix.FcntlInt(file.Fd(), unix.F_GETFL, 0)
	if err != nil || info.Mode()&os.ModeNamedPipe == 0 || flagErr != nil || flags&unix.O_ACCMODE != access {
		_ = file.Close()
		return nil
	}
	return file
}

type capture struct {
	reader, writer *os.File
	output         io.Writer
}

func newCapture(output io.Writer) (capture, error) {
	if output == nil {
		return capture{}, nil
	}
	reader, writer, err := os.Pipe()
	return capture{reader: reader, writer: writer, output: output}, err
}

func (c capture) close() {
	if c.reader != nil {
		_ = c.reader.Close()
		_ = c.writer.Close()
	}
}

// Both outputs share the capture state. One rejection invalidates the native
// result and wakes the group terminator immediately. Keep consuming both
// streams into discard until EOF, including FDs a detached process still owns.
type captureState struct {
	lock     sync.Mutex
	firstErr error
	failed   chan struct{}
}

func (s *captureState) failLocked(err error) {
	if s.firstErr == nil {
		s.firstErr = err
		close(s.failed)
	}
}

type drainingWriter struct {
	state  *captureState
	output io.Writer
}

func (w drainingWriter) Write(data []byte) (int, error) {
	w.state.lock.Lock()
	defer w.state.lock.Unlock()
	if w.state.firstErr == nil {
		written, err := w.output.Write(data)
		if err == nil && written != len(data) {
			err = io.ErrShortWrite
		}
		if err != nil {
			w.state.failLocked(err)
		}
	}
	return len(data), nil
}

func (s *captureState) drain(stream capture, drained chan<- struct{}) {
	for {
		_, err := io.Copy(drainingWriter{state: s, output: stream.output}, stream.reader)
		if err == nil {
			drained <- struct{}{}
			return
		}
		s.lock.Lock()
		s.failLocked(err)
		s.lock.Unlock()
		// A read error is not EOF. Keep the caller's guards and retry the
		// read rather than clearing maintenance with an unconfirmed drain.
		time.Sleep(100 * time.Millisecond)
	}
}

// Run reserves the supervisor PID by leaving it unreaped until after the
// group is terminated. A PID reserved by this child cannot be reused by an
// unrelated group when the parent signals the group, even if the supervisor
// exits before the parent receives its completion frame.
func Run(ctx context.Context, executable string, args []string, options Options) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !filepath.IsAbs(executable) {
		return errors.New("native maintenance executable must be an absolute path")
	}
	// Fail before native profile work if this host cannot inspect groups.
	if live, err := groupAlive(unix.Getpgrp()); err != nil || !live {
		return ErrUncertain
	}
	supervisor, err := os.Executable()
	if err != nil {
		return ErrUncertain
	}
	completion, report, err := os.Pipe()
	if err != nil {
		return ErrUncertain
	}
	defer completion.Close()
	defer report.Close()
	owner, lifetime, err := os.Pipe()
	if err != nil {
		return ErrUncertain
	}
	defer owner.Close()
	defer lifetime.Close()
	stdout, err := newCapture(options.Stdout)
	if err != nil {
		return ErrUncertain
	}
	defer stdout.close()
	stderr, err := newCapture(options.Stderr)
	if err != nil {
		return ErrUncertain
	}
	defer stderr.close()
	command := exec.Command(supervisor, append([]string{supervisorArg, executable}, args...)...)
	command.Dir, command.Env = options.Dir, options.Env
	command.ExtraFiles = []*os.File{report, owner}
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if stdout.writer != nil {
		command.Stdout = stdout.writer
	}
	if stderr.writer != nil {
		command.Stderr = stderr.writer
	}
	if err := command.Start(); err != nil {
		return ErrUncertain
	}
	_ = report.Close()
	_ = owner.Close()

	completed := make(chan error, 1)
	go func() { completed <- readCompletion(completion) }()
	drained := make(chan struct{}, 2)
	output := captureState{failed: make(chan struct{})}
	captures := 0
	for _, stream := range []capture{stdout, stderr} {
		if stream.reader != nil {
			_ = stream.writer.Close()
			captures++
			go output.drain(stream, drained)
		}
	}

	outcome, remaining := awaitCompletion(ctx, completed, drained, output.failed, captures)
	outcome = finish(command, drained, remaining, outcome)
	// Cancellation can arrive while finish holds the locks waiting for a
	// detached capture writer to close its inherited pipe.
	return errors.Join(outcome, output.firstErr, ctx.Err())
}

func readCompletion(completion *os.File) error {
	data, err := io.ReadAll(io.LimitReader(completion, 8))
	codeText, terminated := strings.CutSuffix(string(data), "\n")
	code, parseErr := strconv.Atoi(codeText)
	if err != nil || !terminated || parseErr != nil || code < -1 || code > 255 {
		return ErrUncertain
	}
	if code != 0 {
		return &ExitError{code: code}
	}
	return nil
}

func awaitCompletion(ctx context.Context, completed <-chan error, drained, failed <-chan struct{}, remaining int) (error, int) {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err(), remaining
		case outcome := <-completed:
			if err := ctx.Err(); err != nil {
				return err, remaining
			}
			return outcome, remaining
		case <-failed:
			return nil, remaining
		case <-drained:
			remaining--
		}
	}
}

func finish(command *exec.Cmd, drained <-chan struct{}, remaining int, outcome error) error {
	pid := command.Process.Pid
	// An unreaped supervisor reserves the group number even when every process
	// in that group has exited. Do not reap it while a signal could be needed.
	quiesceErr := confirmGroupStop(
		func() { _ = unix.Kill(-pid, unix.SIGKILL) },
		func() (bool, error) { return groupAlive(pid) },
		shutdownLimit,
	)
	waited := make(chan struct{}, 1)
	go func() { _ = command.Wait(); waited <- struct{}{} }()
	outcome = errors.Join(outcome, quiesceErr)
	timer := time.NewTimer(shutdownLimit)
	defer timer.Stop()
	deadline := timer.C
	for waited != nil || remaining > 0 {
		select {
		case <-waited:
			waited = nil
		case <-drained:
			remaining--
		case <-deadline:
			// A held pipe is evidence that external work may still be
			// running. Keep the caller's guards until capture drains, but
			// do not let delayed output attest to completed maintenance.
			outcome = errors.Join(ErrUncertain, outcome)
			deadline = nil
		}
	}
	return outcome
}

func confirmGroupStop(signal func(), inspect func() (bool, error), limit time.Duration) error {
	deadline := time.Now().Add(limit)
	var outcome error
	for {
		signal()
		alive, err := inspect()
		if err == nil && !alive {
			return outcome
		}
		if time.Now().After(deadline) {
			// Uninterruptible native work, or unavailable proof, outranks a
			// deadline: the caller still holds its maintenance locks here. Keep
			// signaling the owned group and accept no exit until it is quiet.
			// Return uncertainty even after eventual quiescence so callers keep
			// their repair evidence and ignore any native output.
			outcome = ErrUncertain
			time.Sleep(100 * time.Millisecond)
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
}
