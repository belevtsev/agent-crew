package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestCrewFixedCommands(t *testing.T) {
	ctx := context.Background()
	for _, args := range [][]string{
		{"mcp", "--client", "other"},
		{"hook", "--client", "codex", "--root", "/tmp/private"},
		{"pane", "--client", "codex", "--action", "enable"},
		{"pane", "--client", "claude", "--action", "unknown"},
		{"cleanup", "--root", "/tmp/private", "--generation", "aabbcc"},
	} {
		if err := run(ctx, args, strings.NewReader(""), &bytes.Buffer{}); err == nil {
			t.Errorf("unexpected success for %v", args)
		}
	}
	var out bytes.Buffer
	if err := run(ctx, []string{"--version"}, strings.NewReader(""), &out); err != nil || out.String() != version+"\n" {
		t.Errorf("version = %q, %v", out.String(), err)
	}
}

func TestCrewMCPRegistersPlanInBothIntegratedRuntimes(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "fixture-claude-session")
	for _, test := range []struct {
		client recording.Client
		name   string
	}{
		{recording.Codex, "codex-mcp-client"},
		{recording.Claude, "claude-code"},
	} {
		t.Run(string(test.client), func(t *testing.T) {
			input := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":%q,"version":"1"}}}`, test.name) + "\n" +
				`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
				`{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n"
			// Listing tools only exercises CLI wiring and does not access the
			// user's environment, recording state, or native scheduler.
			var out bytes.Buffer
			if err := serveMCP(context.Background(), &office.Service{}, test.client, strings.NewReader(input), &out); err != nil {
				t.Fatal(err)
			}
			var reply struct {
				Result struct {
					Tools []struct{ Name string }
				}
			}
			decoder := json.NewDecoder(&out)
			if err := decoder.Decode(&reply); err != nil {
				t.Fatal(err)
			}
			if err := decoder.Decode(&reply); err != nil {
				t.Fatal(err)
			}
			if tools := reply.Result.Tools; len(tools) < 2 || tools[0].Name != "begin" || tools[1].Name != "plan" {
				t.Errorf("integrated runtime must register begin and plan in order, got %#v", tools)
			}
		})
	}
}

func TestCrewNativeSupervisorRunsOnlyTheFixture(t *testing.T) {
	root := t.TempDir()
	crew := filepath.Join(root, "crew")
	if out, err := exec.Command("go", "build", "-o", crew, ".").CombinedOutput(); err != nil {
		t.Fatalf("build crew: %v\n%s", err, out)
	}
	completion, writeCompletion, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer completion.Close()
	defer writeCompletion.Close()
	owner, writeOwner, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	defer writeOwner.Close()

	var output bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, crew, "--agent-crew-internal-native-supervisor", "/bin/echo", "fake manager response")
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.ExtraFiles = []*os.File{writeCompletion, owner}
	command.Stdout = &output
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	writeCompletion.Close()
	owner.Close()
	result, readErr := io.ReadAll(completion)
	writeOwner.Close()
	_ = command.Wait()
	if readErr != nil || string(result) != "0\n" || output.String() != "fake manager response\n" {
		t.Fatalf("supervised fixture output = %q, completion = %q, err = %v", output.String(), result, readErr)
	}
}

type sourceEdit struct{ file, old, new string }

// buildCrew builds the program with test-only source edits. Paths are relative
// to this folder. Each edit must match, so a test cannot lose its seam.
func buildCrew(t *testing.T, edits ...sourceEdit) string {
	t.Helper()
	fixture := t.TempDir()
	crew := filepath.Join(fixture, "crew")
	replaced := map[string]string{}
	for _, edit := range edits {
		path, err := filepath.Abs(edit.file)
		if err != nil {
			t.Fatal(err)
		}
		copied, seen := replaced[path]
		if !seen {
			copied = filepath.Join(fixture, strconv.Itoa(len(replaced))+".go")
			replaced[path] = copied
		} else {
			path = copied
		}
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(source), edit.old) != 1 {
			t.Fatalf("the test overlay could not replace %q", edit.old)
		}
		if err := os.WriteFile(copied, []byte(strings.Replace(string(source), edit.old, edit.new, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	overlayData, err := json.Marshal(map[string]any{"Replace": replaced})
	if err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(fixture, "overlay.json")
	if err := os.WriteFile(overlay, overlayData, 0o600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("go", "build", "-overlay="+overlay, "-o", crew, ".").CombinedOutput(); err != nil {
		t.Fatalf("build crew with test edits: %v\n%s", err, output)
	}
	return crew
}

const lifecycleSource = "../../internal/office/lifecycle.go"

func buildCrewWithFakeOfficeJob(t *testing.T) string {
	t.Helper()
	return buildCrew(t, sourceEdit{lifecycleSource, "{ return schedule.New(cfg) }", `{ return officeTestJob{cfg}, nil }

type officeTestJob struct{ config schedule.Config }
func (officeTestJob) Install(context.Context) error { return errors.New("test should never install a job") }
func (j officeTestJob) Remove(context.Context) error {
	if _, err := os.Stat(filepath.Join(j.config.Root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		return errors.New("fixture refuses to stop the job before the data is removed")
	}
	name := filepath.Join(j.config.Root, "fake-removal")
	if previous, err := os.ReadFile(name); err == nil && string(previous) == j.config.Generation {
		return nil
	}
	if err := os.WriteFile(name, []byte(j.config.Generation), 0o600); err != nil {
		return err
	}
	return errors.New("fixture manager lost the first acknowledgement")
}
func (officeTestJob) Verify(context.Context) error     { return errors.New("cleanup timer is inactive") }
func (officeTestJob) Unregister(context.Context) error { return errors.New("only the hourly job unregisters itself") }
func (officeTestJob) Bootout(context.Context) error    { return errors.New("only the hourly job ends itself") }
`})
}

// seedActiveOffice leaves Claude recording on for the plugin in this home.
func seedActiveOffice(t *testing.T, home string) string {
	t.Helper()
	root := filepath.Join(home, ".local", "state", "agent-crew-office", "claude")
	seedOfficeRecording(t, root, recording.Claude)
	cfg, err := state.Load(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	writeOfficeFixture(t, root, "cleanup.generation", "active\n"+cfg.Generation)
	const installedAt = "2026-12-31T09:18:09.182Z"
	config := filepath.Join(home, ".claude")
	if err := os.MkdirAll(filepath.Join(config, "plugins"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeOfficeFixture(t, filepath.Join(config, "plugins"), "installed_plugins.json",
		fmt.Sprintf(`{"version":2,"plugins":{"agent-crew@agent-crew":[{"scope":"user","installedAt":%q}]}}`, installedAt))
	writeOfficeFixture(t, root, "install.binding",
		fmt.Sprintf(`{"version":1,"generation":%q,"client":"claude","config":%q,"claude":[{"scope":"user","installed_at":%q}]}`, cfg.Generation, config, installedAt))
	return root
}

func TestCrewNativeOfficeCanFinishCleanupAfterMissingJournal(t *testing.T) {
	crew := buildCrewWithFakeOfficeJob(t)
	for _, client := range []string{"codex", "claude"} {
		for _, worker := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/worker=%t", client, worker), func(t *testing.T) {
				home := t.TempDir()
				root := filepath.Join(home, ".local", "state", "agent-crew-office", client)
				seedOfficeRecording(t, root, recording.Client(client))
				if worker {
					if err := os.WriteFile(filepath.Join(root, "crew"), []byte("unused test worker"), 0o700); err != nil {
						t.Fatal(err)
					}
				}
				status := callOfficeTestCommand(t, crew, home, client, "status")
				if status["enabled"] != false || status["cleanupConfirmed"] != false || status["frame"] != nil {
					t.Errorf("missing journal must show off with pending cleanup: %#v", status)
				}
				for _, name := range []string{"cleanup.generation", "fake-removal"} {
					if _, err := os.Stat(filepath.Join(root, name)); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("status changed %s: %v", name, err)
					}
				}
				callOfficeTestCommand(t, crew, home, client, "disable")
				if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("disable failed to purge the recording: %v", err)
				}
				status = callOfficeTestCommand(t, crew, home, client, "status")
				if status["enabled"] != false || status["cleanupConfirmed"] != false {
					t.Errorf("manager failure was not retryable: %#v", status)
				}
				callOfficeTestCommand(t, crew, home, client, "disable")
				status = callOfficeTestCommand(t, crew, home, client, "status")
				if status["enabled"] != false || status["cleanupConfirmed"] != true {
					t.Errorf("retry did not confirm cleanup: %#v", status)
				}
			})
		}
	}
}

func seedOfficeRecording(t *testing.T, root string, client recording.Client) {
	t.Helper()
	ctx := context.Background()
	cfg, err := state.Enable(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(time.Second)
	store, err := recording.OpenWithClock(ctx, cfg, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	input := recording.Input{Client: client, Session: "fixture", Kind: recording.Startup}
	if client == recording.Codex {
		issued := fmt.Sprintf("%012x", now.UnixMilli())
		input.Session = issued[:8] + "-" + issued[8:] + "-7000-8000-000000000001"
		input.Turn = "fixture-turn"
	}
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
	input.Call = "fixture-call"
	if client == recording.Codex {
		input.Receipt, err = store.IssueEnrollment(ctx, input.Session, input.Turn, input.Call)
	} else {
		input.Receipt, err = store.IssueClaudeEnrollment(ctx, input.Session, input.Call)
	}
	if err != nil {
		t.Fatal(err)
	}
	input.Project, input.Kind = "/synthetic/project", recording.Enroll
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
}

func callOfficeTestCommand(t *testing.T, crew, home, client, action string) map[string]any {
	t.Helper()
	args := []string{"pane", "--client", "claude", "--action", action}
	var input string
	if client == "codex" {
		args = []string{"mcp", "--client", "codex"}
		method, body := "office_status", "{}"
		if action == "disable" {
			method, body = "settings_update", `{"set":{"visualization":false}}`
		}
		if action == "retry-cleanup" {
			method = "office_retry_cleanup"
		}
		input = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"codex-mcp-client","version":"1"}}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
			fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":%s,"_meta":{"threadId":"fixture-thread"}}}`, method, body) + "\n"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, crew, args...)
	cmd.Env = append(os.Environ(), "HOME="+home)
	cmd.Stdin = strings.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil && action == "status" {
		t.Errorf("status command failed: %v, stderr %q", err, stderr.String())
	}
	if client == "codex" {
		decoder := json.NewDecoder(bytes.NewReader(output))
		var reply struct {
			Result struct{ StructuredContent map[string]any }
		}
		if err := decoder.Decode(&reply); err != nil {
			t.Fatalf("MCP initialize output unreadable: %v", err)
		}
		if err := decoder.Decode(&reply); err != nil {
			t.Fatalf("MCP tool output unreadable: %v", err)
		}
		return reply.Result.StructuredContent
	}
	var status map[string]any
	if err := json.Unmarshal(output, &status); err != nil && action == "status" {
		t.Errorf("Claude status output unreadable: %v", err)
	}
	if status != nil {
		status["cleanupConfirmed"] = status["cleanup_confirmed"]
	}
	return status
}

func TestCrewNativeOfficeGuardedCleanup(t *testing.T) {
	crew := buildCrewWithFakeOfficeJob(t)
	for _, client := range []string{"codex", "claude"} {
		for _, scenario := range []string{"missing-journal", "first-save", "stale"} {
			t.Run(client+"/"+scenario, func(t *testing.T) {
				home := t.TempDir()
				root := filepath.Join(home, ".local", "state", "agent-crew-office", client)
				var generation string
				if scenario == "first-save" {
					generation = "1029384756abcdef1029384756abcdef"
					if err := os.MkdirAll(root, 0o700); err != nil {
						t.Fatal(err)
					}
					writeOfficeFixture(t, root, "lifecycle.lock", "")
					writeOfficeFixture(t, root, "cleanup.generation", "active\n"+generation)
					writeOfficeFixture(t, root, ".activation.pending", `{"generation":"1029384756abcdef1029384756abcdef","detailed":false,"key":"abc`)
				} else {
					seedOfficeRecording(t, root, recording.Client(client))
					cfg, err := state.Load(context.Background(), root)
					if err != nil {
						t.Fatal(err)
					}
					generation = cfg.Generation
					if scenario == "stale" {
						writeOfficeFixture(t, root, "cleanup.generation", "active\n"+generation)
					}
				}
				retry := callOfficeTestCommand(t, crew, home, client, "retry-cleanup")
				if scenario == "stale" {
					// This program is not in a plugin folder.
					for name, status := range map[string]map[string]any{
						"retry": retry, "status": callOfficeTestCommand(t, crew, home, client, "status"),
					} {
						if status["recording"] != "paused" || status["reason"] != "install_unverified" ||
							status["enabled"] != false || status["cleanupConfirmed"] != false {
							t.Errorf("%s of a stale window did not report the paused switch: %#v", name, status)
						}
					}
					if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); err != nil {
						t.Errorf("stale retry touched the live database: %v", err)
					}
					if _, err := os.Stat(filepath.Join(root, "fake-removal")); !errors.Is(err, os.ErrNotExist) {
						t.Errorf("stale retry touched the scheduled job: %v", err)
					}
					return
				}
				if retry["enabled"] != false || retry["cleanupConfirmed"] != false {
					t.Errorf("retry failure did not return off with cleanup pending: %#v", retry)
				}
				if got, err := os.ReadFile(filepath.Join(root, "fake-removal")); err != nil || string(got) != generation {
					t.Errorf("retry did not reach job cleanup for the exact generation: %q %v", got, err)
				}
				status := callOfficeTestCommand(t, crew, home, client, "status")
				if status["enabled"] != false || status["cleanupConfirmed"] != false {
					t.Errorf("first removal failure did not remain pending: %#v", status)
				}
				retry = callOfficeTestCommand(t, crew, home, client, "retry-cleanup")
				if retry["enabled"] != false || retry["cleanupConfirmed"] != true {
					t.Errorf("successful retry did not confirm cleanup: %#v", retry)
				}
				status = callOfficeTestCommand(t, crew, home, client, "status")
				if status["enabled"] != false || status["cleanupConfirmed"] != true {
					t.Errorf("second retry did not confirm cleanup: %#v", status)
				}
			})
		}
	}
}

func writeOfficeFixture(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
