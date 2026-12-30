package nativeproc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestMain(m *testing.M) {
	if IsSupervisor(os.Args[1:]) {
		os.Exit(RunSupervisor(os.Args[2:]))
	}
	if len(os.Args) == 2 && os.Args[1] == "--fixture-detach-with-stdout" {
		child := exec.Command("/bin/sleep", "1.5")
		child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		child.Stdout = os.Stdout
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) == 5 && os.Args[1] == "--fixture-overflow-detach" {
		if runOverflowFixture(os.Args[2], os.Args[3], os.Args[4]) != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) == 5 && os.Args[1] == "--fixture-cancel-drain" {
		if runCancelDrainFixture(os.Args[2], os.Args[3], os.Args[4]) != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) == 4 && os.Args[1] == "--fixture-detached-late-writer" {
		if runLateWriter(os.Args[2], os.Args[3]) != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestConfirmGroupStopHoldsCallerUntilQuiescence(t *testing.T) {
	var quiet atomic.Bool
	began := make(chan struct{}, 1)
	returned := make(chan error, 1)
	go func() {
		returned <- confirmGroupStop(func() {}, func() (bool, error) {
			select {
			case began <- struct{}{}:
			default:
			}
			return !quiet.Load(), nil
		}, 10*time.Millisecond)
	}()
	<-began
	defer quiet.Store(true)
	select {
	case err := <-returned:
		t.Fatalf("caller could release maintenance locks before group quiescence: %v", err)
	case <-time.After(70 * time.Millisecond):
	}
	quiet.Store(true)
	select {
	case err := <-returned:
		if !errors.Is(err, ErrUncertain) {
			t.Fatalf("late group termination must retain repair evidence: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("caller remained blocked after group quiescence")
	}
}

func TestRunLeavesAnIndependentProcessGroupAlone(t *testing.T) {
	root := t.TempDir()
	independentMarker := filepath.Join(root, "independent-command-finished")
	independent := exec.Command("/bin/sh", "-c", `read -r signal && printf independent > "$1"`, "independent-group-fixture", independentMarker)
	independent.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	signal, err := independent.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := independent.Start(); err != nil {
		t.Fatal(err)
	}
	defer independent.Process.Kill()
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	if err := Run(ctx, "/bin/sh", []string{"-c", `/bin/sleep 2 & wait`}, Options{Dir: root}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("owned group did not complete cancellation: %v", err)
	}
	if _, err := signal.Write([]byte("continue\n")); err != nil {
		t.Fatal(err)
	}
	_ = signal.Close()
	if err := independent.Wait(); err != nil {
		t.Fatalf("independent process group was disturbed: %v", err)
	}
	if data, err := os.ReadFile(independentMarker); err != nil || string(data) != "independent" {
		t.Fatalf("independent process group did not complete: %q, %v", data, err)
	}
}

func TestRunHoldsMaintenanceDuringUnconfirmedPipeDrain(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = Run(ctx, executable, []string{"--fixture-detach-with-stdout"}, Options{
		Env: append(os.Environ(), "GORACE=atexit_sleep_ms=0"), Stdout: io.Discard,
	})
	if !errors.Is(err, ErrUncertain) || time.Since(started) < 1350*time.Millisecond {
		t.Fatalf("caller could release maintenance while a descendant retained the output pipe: %v after %v", err, time.Since(started))
	}
}

const overflowPrivate = "fixture-private-do-not-echo"

func runOverflowFixture(stream, permit, evidence string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	output := os.Stdout
	if stream == "stderr" {
		output = os.Stderr
	}
	child := exec.Command(executable, "--fixture-detached-late-writer", permit, evidence)
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	child.Stdout = output
	if err := child.Start(); err != nil {
		return err
	}
	chunk := bytes.Repeat([]byte(overflowPrivate), 1024)
	for i := 0; i < 64; i++ {
		if _, err := output.Write(chunk); err != nil {
			return err
		}
	}
	return nil
}

func runCancelDrainFixture(permit, evidence, foreground string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	child := exec.Command(executable, "--fixture-detached-late-writer", permit, evidence)
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	child.Stdout = os.Stdout
	if err := child.Start(); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(os.Stdout, "fixture foreground output"); err != nil {
		return err
	}
	return os.WriteFile(foreground, []byte(strconv.Itoa(os.Getppid())), 0600)
}

func runLateWriter(permit, evidence string) error {
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(permit); err == nil {
			if err := os.WriteFile(evidence, []byte("old detached write"), 0600); err != nil {
				return err
			}
			_, err := os.Stdout.WriteString(overflowPrivate)
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
	return errors.New("overflow fixture was not released")
}

var errFixtureOutputLimit = errors.New("fixture capture limit exceeded")

type cappedTestOutput struct {
	rejected        chan struct{}
	size            int
	callsAfterError int
	failed          bool
}

func (w *cappedTestOutput) Write(data []byte) (int, error) {
	if w.failed {
		w.callsAfterError++
		return 0, errFixtureOutputLimit
	}
	if w.size+len(data) > 64<<10 {
		w.failed = true
		close(w.rejected)
		return 0, errFixtureOutputLimit
	}
	w.size += len(data)
	return len(data), nil
}

func TestOverflowDoesNotCompleteUntilDetachedWriterReleasesPipe(t *testing.T) {
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			permit, evidence := filepath.Join(root, "permit"), filepath.Join(root, "external-write")
			defer os.WriteFile(permit, nil, 0600)
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			sink := &cappedTestOutput{rejected: make(chan struct{})}
			returned := make(chan error, 1)
			go func() {
				returned <- Run(ctx, executable, []string{"--fixture-overflow-detach", stream, permit, evidence}, Options{
					Dir: root, Env: append(os.Environ(), "GORACE=atexit_sleep_ms=0"), Stdout: sink, Stderr: sink,
				})
			}()
			select {
			case <-sink.rejected:
			case err := <-returned:
				t.Fatalf("fixture returned before the capture limit: %v", err)
			case <-time.After(3 * time.Second):
				t.Fatal("fixture did not reach the capture limit")
			}
			select {
			case err := <-returned:
				t.Fatalf("overflow released maintenance while detached %s remained open: %v", stream, err)
			case <-time.After(1250 * time.Millisecond):
			}
			if err := os.WriteFile(permit, nil, 0600); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-returned:
				if !errors.Is(err, ErrUncertain) || !errors.Is(err, errFixtureOutputLimit) || strings.Contains(err.Error(), overflowPrivate) {
					t.Fatalf("expected sanitized overflow and uncertainty evidence: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("maintenance did not finish after the inherited pipe closed")
			}
			if data, err := os.ReadFile(evidence); err != nil || string(data) != "old detached write" {
				t.Fatalf("maintenance returned before the detached action finished: %v", err)
			}
			if sink.size > 64<<10 || sink.callsAfterError != 0 {
				t.Fatalf("native output reached the rejected sink after capture overflow: bytes %d, additional calls %d", sink.size, sink.callsAfterError)
			}
		})
	}
}

func TestCancellationDuringDrainKeepsMaintenanceUntilDetachedPipeCloses(t *testing.T) {
	for _, test := range []struct {
		name      string
		hold      time.Duration
		uncertain bool
	}{
		{"within-limit", 30 * time.Millisecond, false},
		{"past-limit", shutdownLimit + 100*time.Millisecond, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkCancellationDuringDrain(t, test.hold, test.uncertain)
		})
	}
}

func checkCancellationDuringDrain(t *testing.T, hold time.Duration, uncertain bool) {
	t.Helper()
	root := t.TempDir()
	permit := filepath.Join(root, "permit")
	evidence := filepath.Join(root, "external-write")
	foreground := filepath.Join(root, "foreground-supervisor-pid")
	defer os.WriteFile(permit, nil, 0600)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	returned := make(chan error, 1)
	go func() {
		returned <- Run(ctx, executable, []string{"--fixture-cancel-drain", permit, evidence, foreground}, Options{
			Dir: root, Env: append(os.Environ(), "GORACE=atexit_sleep_ms=0"), Stdout: io.Discard,
		})
	}()
	// A reaped supervisor proves finish has already received foreground
	// completion and is waiting only for the detached child's pipe.
	deadline := time.Now().Add(3 * time.Second)
	for {
		select {
		case err := <-returned:
			t.Fatalf("maintenance returned before the detached pipe closed: %v", err)
		default:
		}
		pidData, err := os.ReadFile(foreground)
		if err == nil {
			if pid, err := strconv.Atoi(string(pidData)); err == nil && pid > 1 && errors.Is(unix.Kill(pid, 0), unix.ESRCH) {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("supervisor did not report and reap the foreground process")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-returned:
		t.Fatalf("cancellation released maintenance before detached pipe closure: %v", err)
	case <-time.After(hold):
	}
	if err := os.WriteFile(permit, nil, 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-returned:
		if !errors.Is(err, context.Canceled) || errors.Is(err, ErrUncertain) != uncertain {
			t.Fatalf("maintenance lost cancellation after foreground exit: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("maintenance remained blocked after detached pipe closure")
	}
	if data, err := os.ReadFile(evidence); err != nil || string(data) != "old detached write" {
		t.Fatalf("detached process was disturbed while finishing its write: %v", err)
	}
	if err := Run(context.Background(), "/usr/bin/true", nil, Options{Dir: root}); err != nil {
		t.Fatalf("clean retry after cancellation failed: %v", err)
	}
}
