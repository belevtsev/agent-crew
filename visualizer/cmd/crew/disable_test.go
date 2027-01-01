package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func runCrew(t *testing.T, crew, home string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), crew, args...)
	cmd.Env = append(os.Environ(), "HOME="+home, "CLAUDE_PLUGIN_DATA="+claudeData(home))
	var out, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	return out.String(), stderr.String(), err
}

func TestDisableFromTheLeftoverWorker(t *testing.T) {
	crew := buildCrewWithFakeOfficeJob(t)
	for client, name := range map[string]string{"codex": "Codex", "claude": "Claude Code"} {
		t.Run(client, func(t *testing.T) {
			home := t.TempDir()
			root := filepath.Join(home, ".local", "state", "agent-crew-office", client)
			seedOfficeRecording(t, root, recording.Client(client))
			cfg, err := state.Load(t.Context(), root)
			if err != nil {
				t.Fatal(err)
			}
			writeActiveJournal(t, root, cfg.Generation)
			// The plugin is gone. Only the hourly job's program is left.
			program, err := os.ReadFile(crew)
			if err != nil {
				t.Fatal(err)
			}
			worker := filepath.Join(root, "crew")
			if err := os.WriteFile(worker, program, 0o700); err != nil {
				t.Fatal(err)
			}

			out, stderr, err := runCrew(t, worker, home, "disable", "--client", client)
			want := "Turning off deletes all saved " + name + " recordings. Run again with --delete-recordings to confirm.\n"
			if err == nil || out != "" || stderr != want {
				t.Errorf("unconfirmed disable = %q, %q, %v", out, stderr, err)
			}
			if journal, err := os.ReadFile(filepath.Join(root, "cleanup.generation")); err != nil || !strings.HasPrefix(string(journal), "active\n") {
				t.Errorf("unconfirmed disable changed the switch: %q, %v", journal, err)
			}
			if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); err != nil {
				t.Errorf("unconfirmed disable touched the recordings: %v", err)
			}

			disable := []string{"disable", "--client", client, "--delete-recordings"}
			out, stderr, err = runCrew(t, worker, home, disable...) // The fixture loses the first reply.
			if err == nil || out != "" || stderr != "The hourly cleanup job could not be checked. Try again, or see the visualizer guide.\n" {
				t.Errorf("failed disable = %q, %q, %v", out, stderr, err)
			}
			for _, program := range []string{worker, crew} { // The second run finds it already off.
				out, stderr, err = runCrew(t, program, home, disable...)
				if err != nil || out != "Recording is off. All saved "+name+" recordings are deleted.\n" || stderr != "" {
					t.Errorf("disable = %q, %q, %v", out, stderr, err)
				}
			}
			for _, name := range []string{state.DatabaseName, "cleanup.generation", "crew"} {
				if _, err := os.Stat(filepath.Join(root, name)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s remains: %v", name, err)
				}
			}
		})
	}
}

func TestPaneAlwaysReportsTheSwitch(t *testing.T) {
	crew := buildCrewWithFakeOfficeJob(t)
	home := t.TempDir()
	root := seedActiveOffice(t, home)
	pane := func(action string) (map[string]any, error) {
		t.Helper()
		out, stderr, err := runCrew(t, crew, home, "pane", "--client", "claude", "--action", action)
		var got map[string]any
		if decodeErr := json.Unmarshal([]byte(out), &got); decodeErr != nil {
			t.Fatalf("%s = %q, %q: %v", action, out, stderr, decodeErr)
		}
		return got, err
	}
	if got, err := pane("status"); err != nil || got["recording"] != "on" || got["reason"] != "" || got["frame"] == nil || got["cleanup_check"] != nil {
		t.Errorf("status = %v, %v", got, err)
	}
	if got, err := pane("check"); err != nil || got["recording"] != "on" || got["cleanup_check"] != "failed" || got["frame"] != nil {
		t.Errorf("check = %v, %v", got, err)
	}

	// The build looks up the account's real home, which is not this one.
	got, err := pane("enable")
	if err == nil || got["recording"] != "on" {
		t.Errorf("enable from another home = %v, %v", got, err)
	}
	if err := os.Remove(filepath.Join(root, "install.binding")); err != nil {
		t.Fatal(err)
	}
	if got, err := pane("enable"); err == nil || got["recording"] != "paused" || got["reason"] != "home_mismatch" || got["frame"] != nil {
		t.Errorf("resume from another home = %v, %v", got, err)
	}
	if got, err := pane("status"); err != nil || got["recording"] != "paused" || got["reason"] != "not_confirmed" {
		t.Errorf("paused status = %v, %v", got, err)
	}

	if err := os.Chmod(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := pane("status"); err != nil || got["recording"] != "unknown" || got["reason"] != "state_dir_unsafe" || got["enabled"] != false {
		t.Errorf("unreadable status = %v, %v", got, err)
	}
	if got, err := pane("disable"); err == nil || got["recording"] != "unknown" || got["reason"] != "state_dir_unsafe" {
		t.Errorf("refused disable = %v, %v", got, err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	damageDatabase(t, root)
	if got, err := pane("status"); err != nil || got["recording"] != "unknown" || got["reason"] != "record_damaged" {
		t.Errorf("status with a damaged database = %v, %v", got, err)
	}
}
