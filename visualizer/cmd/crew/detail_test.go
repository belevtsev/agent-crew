package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestProgramHasNoDetailedCapture(t *testing.T) {
	crew := buildCrew(t)
	symbols, err := exec.Command("go", "tool", "nm", crew).Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range []string{"internal/host.decodeObservation", "internal/recording.(*Store).Observe"} {
		if !strings.Contains(string(symbols), control) {
			t.Fatalf("the symbol table does not list %s, so it cannot prove that other code is absent", control)
		}
	}
	captures := regexp.MustCompile(`internal/(host|recording)\.\S*([dD]etail|hiddenReasoning)\S*`)
	if found := captures.FindAllString(string(symbols), -1); len(found) != 0 {
		t.Errorf("the program contains code that captures prompts or output: %q", found)
	}
}

// Earlier versions could activate detailed capture. The program must not
// record for such an activation or report it as on.
func TestProgramRejectsDetailedActivation(t *testing.T) {
	crew, home := buildCrew(t), t.TempDir()
	t.Setenv("CLAUDE_PLUGIN_DATA", claudeData(home))
	root := seedActiveOffice(t, home)
	database := filepath.Join(root, state.DatabaseName)
	// recorded reports whether a new session's hook changed the database.
	recorded := func(session string) bool {
		t.Helper()
		before, err := os.ReadFile(database)
		if err != nil {
			t.Fatal(err)
		}
		event := strings.Replace(sessionStart, "one", session, 1)
		if writeErr, exitErr, output := runHook(t, crew, home, "claude", false, []byte(event)); writeErr != nil || exitErr != nil || output != "" {
			t.Errorf("hook: write error %v, exit %v, output %q", writeErr, exitErr, output)
		}
		after, err := os.ReadFile(database)
		if err != nil {
			t.Fatal(err)
		}
		return string(after) != string(before)
	}
	if status := callOfficeTestCommand(t, crew, home, "claude", "status"); status["enabled"] != true {
		t.Fatal("a metadata-only activation is not on")
	}
	// The seeded recording is one second ahead of the clock.
	deadline := time.Now().Add(10 * time.Second)
	for attempt := 0; !recorded(fmt.Sprintf("control-%d", attempt)); attempt++ {
		if time.Now().After(deadline) {
			t.Fatal("a metadata-only activation does not record")
		}
		time.Sleep(100 * time.Millisecond)
	}
	path := filepath.Join(root, "activation.json")
	metadata, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	detailed := strings.Replace(string(metadata), `"detailed":false`, `"detailed":true`, 1)
	if detailed == string(metadata) {
		t.Fatal("the activation does not name its capture mode")
	}
	if err := os.WriteFile(path, []byte(detailed), 0o600); err != nil {
		t.Fatal(err)
	}
	if status := callOfficeTestCommand(t, crew, home, "claude", "status"); status["enabled"] != false || status["recording"] != "unknown" {
		t.Errorf("status of a detailed activation = %v", status)
	}
	if recorded("detailed") {
		t.Error("the hook recorded for a detailed activation")
	}
}
