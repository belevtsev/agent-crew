package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// hookInput opens a pipe or, as Claude Code does, a socket pair.
func hookInput(t *testing.T, socket bool) (child, writer *os.File) {
	t.Helper()
	if !socket {
		child, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		return child, writer
	}
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range fds {
		syscall.CloseOnExec(fd)
	}
	return os.NewFile(uintptr(fds[0]), "child"), os.NewFile(uintptr(fds[1]), "writer")
}

// runHook returns the error of the client's write, the exit error and all output.
func runHook(t *testing.T, crew, home, client string, socket bool, input []byte) (writeErr, exitErr error, output string) {
	t.Helper()
	child, writer := hookInput(t, socket)
	var out bytes.Buffer
	command := exec.Command(crew, "hook", "--client", client)
	command.Env = append(os.Environ(), "HOME="+home, "CLAUDE_PLUGIN_DATA="+claudeData(home))
	command.Stdin, command.Stdout, command.Stderr = child, &out, &out
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	child.Close()
	_ = writer.SetWriteDeadline(time.Now().Add(20 * time.Second))
	_, writeErr = writer.Write(input)
	writeErr = errors.Join(writeErr, writer.Close())
	return writeErr, command.Wait(), out.String()
}

func claudeData(home string) string {
	return filepath.Join(home, ".claude", "plugins", "data", "agent-crew-agent-crew")
}

func largeEvent(size int) []byte {
	return []byte(`{"session_id":"one","hook_event_name":"PostToolUse","tool_name":"Read","tool_use_id":"call","tool_response":"` +
		strings.Repeat("x", size) + `"}`)
}

func TestHookDrainsLargeInput(t *testing.T) {
	crew := buildCrew(t)
	home := t.TempDir()
	recordingHome := t.TempDir()
	seedActiveOffice(t, recordingHome)
	for _, socket := range []bool{false, true} {
		for name, home := range map[string]string{"off": home, "too large": recordingHome} {
			writeErr, exitErr, output := runHook(t, crew, home, "claude", socket, largeEvent(8<<20))
			if writeErr != nil || exitErr != nil || output != "" {
				t.Errorf("%s, socket=%t: write error %v, exit %v, output %q", name, socket, writeErr, exitErr, output)
			}
		}
	}
}

// A build without the protection must fail the same check.
func TestHookChecksDetectAnUnprotectedBuild(t *testing.T) {
	undrained := buildCrew(t, sourceEdit{"main.go", "defer drain(input)", "_ = drain"})
	for _, socket := range []bool{false, true} {
		if writeErr, _, _ := runHook(t, undrained, t.TempDir(), "claude", socket, largeEvent(8<<20)); writeErr == nil {
			t.Errorf("a hook that leaves its input unread went unnoticed, socket=%t", socket)
		}
	}
	damaged := t.TempDir()
	damageDatabase(t, seedActiveOffice(t, damaged))
	strict := buildCrew(t, sourceEdit{"main.go", "_ = hook(ctx, client, input)\n\t\treturn nil", "return hook(ctx, client, input)"})
	if _, err, _ := runHook(t, strict, damaged, "claude", false, []byte(sessionStart)); err == nil {
		t.Error("a hook that reports its error went unnoticed")
	}
}

func damageDatabase(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, state.DatabaseName), []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
}

const sessionStart = `{"session_id":"one","hook_event_name":"SessionStart","source":"startup"}`

func TestHookNeverFailsTheClient(t *testing.T) {
	crew := buildCrew(t)
	recordingHome, damaged := t.TempDir(), t.TempDir()
	seedActiveOffice(t, recordingHome)
	damageDatabase(t, seedActiveOffice(t, damaged))
	event := []byte(sessionStart)
	for _, test := range []struct {
		name, home string
		input      []byte
	}{
		{"off", t.TempDir(), event},
		{"valid", recordingHome, event},
		{"empty", recordingHome, nil},
		{"malformed", recordingHome, []byte("{")},
		{"large", recordingHome, largeEvent(2 << 20)},
		{"damaged database", damaged, event},
	} {
		if _, err, output := runHook(t, crew, test.home, "claude", false, test.input); err != nil || output != "" {
			t.Errorf("%s: exit %v, output %q", test.name, err, output)
		}
	}
	const decode = "event, receipt, err := host.DecodePluginObservation(s.client, input)"
	panics := buildCrew(t, sourceEdit{"../../internal/office/service.go", decode, decode + "\n\tif s != nil {\n\t\tpanic(\"injected\")\n\t}"})
	if writeErr, err, output := runHook(t, panics, recordingHome, "claude", false, largeEvent(2<<20)); writeErr != nil || err != nil || output != "" {
		t.Errorf("panic: write error %v, exit %v, output %q", writeErr, err, output)
	}
}
