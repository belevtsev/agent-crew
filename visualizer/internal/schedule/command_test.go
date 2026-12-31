package schedule

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/nativeproc"
)

func TestMain(m *testing.M) {
	if nativeproc.IsSupervisor(os.Args[1:]) {
		os.Exit(nativeproc.RunSupervisor(os.Args[2:]))
	}
	os.Exit(m.Run())
}

func managerCommand(t *testing.T, script string) (*Scheduler, string) {
	t.Helper()
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	cfg, _, _ := fixture(t, "linux")
	cfg.Run = nil
	path := filepath.Join(cfg.HomeDir, "disposable-manager")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return requireScheduler(t, cfg), path
}

func TestManagerCommandCapsOutputAndAllowsRetry(t *testing.T) {
	chunk := strings.Repeat("synthetic-private-manager-output ", 40)
	s, program := managerCommand(t, `
if [ "$1" = retry ]; then printf 'ready\n'; exit 0; fi
i=0
while [ "$i" -lt 1024 ]; do
    printf '%s' '`+chunk+`'
    i=$((i + 1))
done
`)
	t.Setenv("PATH", filepath.Dir(program))
	program = filepath.Base(program)
	out, err := s.invoke(context.Background(), program, "show")
	if out != "" || err == nil || !strings.Contains(err.Error(), "too much output") {
		t.Fatalf("oversized manager response returned %d bytes, expected a safe output-limit error", len(out))
	}
	if strings.Contains(err.Error(), "synthetic-private-manager-output") {
		t.Fatal("output-limit error disclosed manager output")
	}
	out, err = s.invoke(context.Background(), program, "retry")
	if err != nil || out != "ready\n" {
		t.Fatalf("clean retry returned %q, %v", out, err)
	}
}

func TestManagerCommandSanitizesNonzeroExit(t *testing.T) {
	s, program := managerCommand(t, `printf 'private-diagnostic-input\n' >&2; exit 77`)
	_, err := s.invoke(context.Background(), program, "show")
	if err != nil && strings.Contains(err.Error(), "private-diagnostic-input") {
		t.Fatal("manager error disclosed the command's diagnostic output")
	}
	if err == nil || !strings.Contains(err.Error(), "77") {
		t.Fatalf("wanted the sanitized exit status, got %v", err)
	}
}

// The background process holds the pipe for 20 seconds. The limit sits well
// below that and well above process start-up on a loaded runner.
const pipeWaitLimit = 10 * time.Second

func TestManagerCommandBoundsInheritedPipeWait(t *testing.T) {
	for _, exit := range []string{"0", "17"} {
		t.Run(exit, func(t *testing.T) {
			s, program := managerCommand(t, `
/bin/sleep 20 &
printf 'foreground-response\n'
exit `+exit)
			start := time.Now()
			out, err := s.invoke(context.Background(), program, "show")
			if elapsed := time.Since(start); elapsed >= pipeWaitLimit {
				t.Errorf("inherited output pipe blocked the caller for %s", elapsed)
			}
			if out != "foreground-response\n" {
				t.Fatalf("could not read the completed foreground response: %q, %v", out, err)
			}
			if exit == "0" && err != nil || exit != "0" && (err == nil || !strings.Contains(err.Error(), "status "+exit)) {
				t.Fatalf("did not preserve foreground exit status %s: %v", exit, err)
			}
		})
	}
}

func TestManagerCommandCancellationBoundsInheritedPipeAndAllowsRetry(t *testing.T) {
	s, program := managerCommand(t, `
if [ "$1" = retry ]; then printf 'ready\n'; exit 0; fi
/bin/sleep 20 &
exec /bin/sleep 20
`)
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	defer cancel()
	start := time.Now()
	out, err := s.invoke(ctx, program, "show")
	if elapsed := time.Since(start); elapsed >= pipeWaitLimit {
		t.Errorf("canceled command kept the caller for %s", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) || out != "" {
		t.Fatalf("want the caller deadline and no parseable output, got %d bytes and %v", len(out), err)
	}
	out, err = s.invoke(context.Background(), program, "retry")
	if err != nil || out != "ready\n" {
		t.Fatalf("clean retry returned %q, %v", out, err)
	}
}
