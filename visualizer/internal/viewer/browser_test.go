package viewer

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

func TestViewerRecordedEventLanguageInWebKit(t *testing.T) { runViewerInWebKit(t, "language") }

func TestViewerOfficeMessagesInWebKit(t *testing.T) { runViewerInWebKit(t, "game") }

func TestViewerMetadataOfficeInWebKit(t *testing.T) { runViewerInWebKit(t, "metadata-office") }

func TestViewerSessionPickerInWebKit(t *testing.T) { runViewerInWebKit(t, "session-picker") }

func TestViewerBackgroundRenderingInWebKit(t *testing.T) { runViewerInWebKit(t, "background") }

func TestViewerInWebKit(t *testing.T) { runViewerInWebKit(t, "workspace") }

func TestViewerAgentVisibilityInWebKit(t *testing.T) { runViewerInWebKit(t, "visibility") }

func TestViewerOfficeGlanceInWebKit(t *testing.T) { runViewerInWebKit(t, "glance") }

func TestViewerPixelChromeInWebKit(t *testing.T) { runViewerInWebKit(t, "chrome") }

func TestViewerCharactersInWebKit(t *testing.T) { runViewerInWebKit(t, "characters") }

func TestViewerTransferTraceInWebKit(t *testing.T) { runViewerInWebKit(t, "trace") }

func TestBackgroundFixtureRejectsIncorrectBundleOrLaunchPolicy(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires the Swift macOS fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "swift", "testdata/viewer.swift", "--test-background-launch")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("window-free launch guard failed: %v\n%s", err, output)
	}
	want := []string{
		"healthy\thealthy",
		"missing-agent\tInfo.plist.LSUIElement",
		"false-agent\tInfo.plist.LSUIElement",
		"numeric-agent\tInfo.plist.LSUIElement",
		"string-agent\tInfo.plist.LSUIElement",
		"wrong-package\tInfo.plist.CFBundlePackageType",
		"wrong-executable\tInfo.plist.CFBundleExecutable",
		"regular\tapp.activationPolicy=0",
		"prohibited\tapp.activationPolicy=2",
		"invalid-policy\tapp.activationPolicy=9",
		"active\tapp.isActive",
		"active-regular\tapp.isActive, app.activationPolicy=0",
	}
	got := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(got) != len(want) {
		t.Fatalf("expected %d launch guard results, got %d:\n%s", len(want), len(got), output)
	}
	for i, line := range want {
		if got[i] != line {
			t.Errorf("launch guard report = %q, want %q", got[i], line)
		}
	}
}

func TestBackgroundGuardReportsEveryActivationPredicate(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires the Swift macOS fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "swift", "testdata/viewer.swift", "--test-background-guard")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("window-free fixture failed: %v\n%s", err, output)
	}
	cases := []struct {
		mask      int
		violation string
	}{
		{0, ""},
		{1, "window.styleMask"},
		{2, "window.canBecomeKey"},
		{4, "window.canBecomeMain"},
		{8, "window.isKeyWindow"},
		{16, "window.isMainWindow"},
		{32, "app.isActive"},
		{64, "app.activationPolicy=0"},
		{127, "window.styleMask, window.canBecomeKey, window.canBecomeMain, window.isKeyWindow, window.isMainWindow, app.isActive, app.activationPolicy=0"},
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) != len(cases) {
		t.Fatalf("expected %d reports, got %d:\n%s", len(cases), len(lines), output)
	}
	for i, tc := range cases {
		want := strconv.Itoa(tc.mask) + "\t"
		if tc.violation == "" {
			want += "healthy"
		} else {
			want += "Background WebKit guard failed before local keyboard delivery (scenario native, viewer.swift:321): " + tc.violation
		}
		if lines[i] != want {
			t.Errorf("fixture %d report = %q, want %q", tc.mask, lines[i], want)
		}
	}
}

func compileViewerFixture(t *testing.T) string {
	t.Helper()
	contents := filepath.Join(t.TempDir(), "ViewerFixture.app", "Contents")
	macOS := filepath.Join(contents, "MacOS")
	if err := os.MkdirAll(macOS, 0700); err != nil {
		t.Fatal(err)
	}
	const info = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
  <dict>
    <key>CFBundleExecutable</key><string>ViewerFixture</string>
    <key>CFBundleIdentifier</key><string>local.agentcrew.viewerfixture</string>
    <key>CFBundlePackageType</key><string>APPL</string>
    <key>LSUIElement</key><true/>
  </dict>
</plist>
`
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(info), 0600); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(macOS, "ViewerFixture")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "swiftc", "testdata/viewer.swift", "-o", executable)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("compile background WebKit bundle: %v\n%s", err, output)
	}
	return executable
}

func runViewerInWebKit(t *testing.T, scenario string) {
	t.Helper()
	if runtime.GOOS != "darwin" || os.Getenv("AGENT_CREW_WEBKIT_TEST") != "1" {
		t.Skip("requires macOS Swift and a GUI session; opt in with AGENT_CREW_WEBKIT_TEST=1")
	}
	executable := compileViewerFixture(t)
	metadata := scenario == "metadata-office" || strings.HasPrefix(scenario, "native")
	reader := &workflowReader{roster: scenario == "characters", language: scenario == "language", game: scenario == "game", sessionPicker: scenario == "session-picker", metadata: metadata, glance: scenario == "glance" || scenario == "visibility" || scenario == "game" || metadata}
	reader.latest.Store(83)
	if reader.metadata {
		reader.latest.Store(86)
	}
	if reader.roster {
		reader.latest.Store(uint64(len(characterRoles) + 1))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, executable)
	command.Env = append(os.Environ(), "AGENT_CREW_TEST_SCENARIO="+scenario)
	if strings.HasPrefix(scenario, "native") {
		command.Env = append(command.Env, "AGENT_CREW_TEST_HOST_FILE="+nativeHostFile(t, reader, scenario))
	} else {
		client := testServer(t, reader)
		command.Env = append(command.Env, "AGENT_CREW_TEST_URL="+client.origin+"/#token="+client.token)
	}
	command.Stderr = os.Stderr
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(stdout)
	backgroundVerified := false
	for scanner.Scan() {
		t.Log(scanner.Text())
		switch scanner.Text() {
		case "Background WebKit window verified":
			backgroundVerified = true
		case "Poll background", "Live focus set":
			reader.latest.Store(84)
		case "Poll metadata":
			reader.latest.Store(87)
		case "End badge fixture":
			reader.latest.Store(88)
		case "Replay pinned":
			reader.latest.Store(85)
		case "Reorder sessions":
			reader.reordered.Store(true)
		case "Disconnect viewer":
			reader.availability.Store(viewerDisconnected)
		case "Reconnect viewer":
			reader.availability.Store(viewerAvailable)
		case "Remove sessions":
			reader.availability.Store(viewerEmpty)
		case "Restore sessions":
			reader.availability.Store(viewerAvailable)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Error(err)
	}
	if err := command.Wait(); err != nil {
		t.Fatal(err)
	}
	if !backgroundVerified {
		t.Fatal("native WebKit did not attest that its window stayed in the background")
	}
}

const (
	viewerAvailable int32 = iota
	viewerDisconnected
	viewerEmpty
)

type workflowReader struct {
	roster        bool
	language      bool
	game          bool
	glance        bool
	sessionPicker bool
	metadata      bool
	reordered     atomic.Bool
	latest        atomic.Uint64
	availability  atomic.Int32
}

func (r *workflowReader) List(context.Context) ([]recording.Summary, error) {
	switch r.availability.Load() {
	case viewerDisconnected:
		return nil, errors.New("synthetic transient request failure")
	case viewerEmpty:
		return nil, nil
	}
	first := r.summary(r.latest.Load())
	if !r.sessionPicker {
		return []recording.Summary{first}, nil
	}
	second := r.summary(12)
	second.ID = "session-B"
	second.Client = recording.Codex
	if r.reordered.Load() {
		return []recording.Summary{second, first}, nil
	}
	return []recording.Summary{first, second}, nil
}

func (r *workflowReader) summary(cursor uint64) recording.Summary {
	summary := recording.Summary{
		ID: "session-A", Project: "preview-project", Client: recording.Claude,
		Ended:     r.glance && !r.metadata && !r.game && cursor >= 88,
		StartedAt: time.Unix(1, 0).UTC(), Through: cursor,
	}
	if r.sessionPicker {
		summary.Project = strings.Repeat("a", 64)
	}
	if r.metadata {
		summary.Client = recording.Codex
	}
	if cursor > 0 {
		summary.LastActivity = time.Unix(int64(cursor), 0).UTC()
	}
	return summary
}

func (r *workflowReader) Read(_ context.Context, id string, through *uint64) (recording.View, error) {
	if id != "session-A" && !(r.sessionPicker && id == "session-B") {
		return recording.View{}, recording.ErrNotFound
	}
	cursor := r.latest.Load()
	if id == "session-B" {
		cursor = 12
	}
	if through != nil {
		cursor = *through
	}
	view := recording.View{Session: r.summary(cursor), Through: cursor}
	view.Session.ID = id
	if id == "session-B" {
		view.Session.Client = recording.Codex
	}
	if r.game {
		switch cursor {
		case 83:
			view.RecordedTokens = "9007199254740993"
		case 10:
			view.RecordedTokens = "0"
		}
	}
	if r.roster {
		return characterRoster(view), nil
	}
	appendEvent := func(item recording.Activity) {
		if item.Sequence <= cursor {
			item.At = time.Unix(int64(item.Sequence), 0).UTC()
			if r.metadata {
				item.Text = ""
			}
			view.Activity = append(view.Activity, item)
		}
	}
	for _, event := range []recording.Activity{
		{Sequence: 1, Kind: "startup"},
		{Sequence: 2, Kind: "dispatch", Target: "lead-hidden-identifier"},
		{Sequence: 3, Kind: "start", Actor: "lead-hidden-identifier", Role: "architect"},
		{Sequence: 4, Kind: "dispatch", Actor: "lead-hidden-identifier", Target: "reviewer-a", Role: "architect", Text: "Original layout check. " + hostile},
		{Sequence: 5, Kind: "start", Actor: "reviewer-a", Parent: "lead-hidden-identifier", Role: "reviewer"},
		{Sequence: 6, Kind: "dispatch", Actor: "lead-hidden-identifier", Target: "reviewer-b", Role: "architect"},
		{Sequence: 7, Kind: "start", Actor: "reviewer-b", Parent: "lead-hidden-identifier", Role: "reviewer"},
		{Sequence: 8, Kind: "start", Actor: "orphan", Parent: "missing-parent-id", Role: "context_explorer"},
		{Sequence: 9, Kind: "handoff", Actor: "reviewer-b", Target: "unknown-target", Text: "Outgoing excerpt"},
		{Sequence: 10, Kind: "handoff", Target: "orphan", Text: "Confirm viewport layouts."},
		{Sequence: 11, Kind: "dispatch"},
		{Sequence: 12, Kind: "start", Actor: "coder", Role: "coder"},
		{Sequence: 13, Kind: "start", Actor: "verifier", Role: "verifier"},
		{Sequence: 14, Kind: "dispatch", Actor: "coder", Target: "reviewer-a", Text: "Latest assignment. " + hostile},
		{Sequence: 15, Kind: "handoff", Actor: "verifier", Target: "reviewer-a", Text: "Sent from the next desk page."},
	} {
		appendEvent(event)
	}
	firstTool := uint64(16)
	if r.language {
		appendEvent(recording.Activity{Sequence: 16, Kind: "prompt", Text: "Earlier request"})
		appendEvent(recording.Activity{Sequence: 17, Kind: "prompt"})
		appendEvent(recording.Activity{Sequence: 18, Kind: "prompt", Text: "Review the saved changes. " + hostile})
		firstTool = 19
	}
	if r.glance {
		appendEvent(recording.Activity{Sequence: 16, Kind: "handoff", Target: "orphan"})
		appendEvent(recording.Activity{Sequence: 17, Kind: "tool", Actor: "reviewer-a", Tool: "shell", ToolPhase: "before", Text: hostile})
		appendEvent(recording.Activity{Sequence: 18, Kind: "tool", Actor: "reviewer-b", Tool: "search", ToolPhase: "after"})
		appendEvent(recording.Activity{Sequence: 19, Kind: "dispatch", Target: "reviewer-a"})
		appendEvent(recording.Activity{Sequence: 20, Kind: "dispatch", Target: "coder"})
		laterMessage := "Private until the desk is observed"
		if r.game {
			laterMessage += ". <img src=x onerror=alert(9)> " + strings.Repeat("Check the recorded review checklist. ", 16) + "End of recorded message."
		}
		appendEvent(recording.Activity{Sequence: 21, Kind: "dispatch", Target: "hidden-role", Text: laterMessage})
		appendEvent(recording.Activity{Sequence: 22, Kind: "start", Actor: "hidden-role"})
		appendEvent(recording.Activity{Sequence: 23, Kind: "dispatch", Target: "hidden-status"})
		appendEvent(recording.Activity{Sequence: 24, Kind: "dispatch", Target: "hidden-both"})
		if !r.game && !r.metadata {
			appendEvent(recording.Activity{Sequence: 25, Kind: "tool", Actor: "coder", Tool: "web", ToolPhase: "failure"})
		}
		appendEvent(recording.Activity{Sequence: 30, Kind: "start", Actor: "hidden-status", Role: "lookup"})
		appendEvent(recording.Activity{Sequence: 31, Kind: "start", Actor: "hidden-role", Role: "github"})
		appendEvent(recording.Activity{Sequence: 32, Kind: "start", Actor: "hidden-both", Role: "coder_pro"})
		firstTool = 33
	}
	for i := firstTool; i <= 82 && i <= cursor; i++ {
		appendEvent(recording.Activity{Sequence: i, Kind: "tool", Actor: "lead-hidden-identifier", Tool: "file", ToolPhase: "after"})
	}
	appendEvent(recording.Activity{Sequence: 83, Kind: "handoff", Actor: "lead-hidden-identifier", Target: "reviewer-b", Text: "Review the updated rollout."})
	if r.metadata {
		view.Observed = make(map[string]recording.ModelObservation)
		if cursor >= 12 {
			view.Observed["coder"] = recording.ModelObservation{Model: "gpt-6.2-sol", Effort: "medium"}
		}
		if cursor >= 17 {
			view.Observed["reviewer-a"] = recording.ModelObservation{Model: "gpt-6.3-astra", Effort: "high"}
		}
		if cursor >= 18 {
			view.Observed["reviewer-b"] = recording.ModelObservation{Model: "gpt-6.3-astra"}
		}
		if cursor >= 86 {
			view.Plan = &recording.Plan{Revision: 7, Steps: []recording.PlanStep{
				{Title: "Verify workspace", Status: "completed"},
				{Title: "Inspect <draft> 猫", Status: "in_progress"},
				{Title: "Check small viewport", Status: "pending"},
				{Title: "Confirm tool response", Status: "blocked"},
				{Title: "Retire redundant control", Status: "skipped"},
			}}
		}
		appendEvent(recording.Activity{Sequence: 84, Kind: "dispatch", Target: "verifier"})
		appendEvent(recording.Activity{Sequence: 85, Kind: "dispatch"})
		appendEvent(recording.Activity{Sequence: 86, Kind: "tool", Actor: "reviewer-a", Tool: "file", ToolPhase: "after"})
		appendEvent(recording.Activity{Sequence: 87, Kind: "handoff", Target: "reviewer-b"})
	} else {
		appendEvent(recording.Activity{Sequence: 84, Kind: "complete", Actor: "reviewer-b"})
		appendEvent(recording.Activity{Sequence: 85, Kind: "complete", Actor: "lead-hidden-identifier"})
		if r.glance && !r.game {
			appendEvent(recording.Activity{Sequence: 88, Kind: "session_end"})
		}
	}
	for _, agent := range []struct {
		first, started, completed uint64
		id, role, parent          string
	}{
		{2, 3, 85, "lead-hidden-identifier", "architect", ""},
		{4, 5, 0, "reviewer-a", "reviewer", "lead-hidden-identifier"},
		{6, 7, 84, "reviewer-b", "reviewer", "lead-hidden-identifier"},
		{8, 8, 0, "orphan", "context_explorer", "missing-parent-id"},
		{12, 12, 0, "coder", "coder", ""},
		{13, 13, 0, "verifier", "verifier", ""},
	} {
		if cursor < agent.first {
			continue
		}
		row := replay.Agent{ID: agent.id, ParentID: agent.parent, StartObserved: cursor >= agent.started}
		if row.StartObserved {
			row.Status, row.Role = replay.Started, agent.role
		}
		if !r.metadata && agent.completed > 0 && cursor >= agent.completed {
			row.Status = replay.Completed
		}
		view.Snapshot.Agents = append(view.Snapshot.Agents, row)
	}
	if r.glance {
		for _, agent := range []struct {
			id, role                 string
			first, status, roleKnown uint64
		}{
			{"hidden-role", "github", 21, 22, 31},
			{"hidden-status", "lookup", 23, 30, 23},
			{"hidden-both", "coder_pro", 24, 32, 32},
		} {
			if cursor < agent.first {
				continue
			}
			row := replay.Agent{ID: agent.id}
			if cursor >= agent.roleKnown {
				row.Role = agent.role
			}
			if cursor >= agent.status {
				row.Status, row.StartObserved = replay.Started, true
			}
			view.Snapshot.Agents = append(view.Snapshot.Agents, row)
		}
	}
	if cursor >= 8 {
		view.Snapshot.Issues = append(view.Snapshot.Issues, replay.Issue{Kind: replay.UnknownParent, From: 8, Through: 8, AgentID: "orphan"})
	}
	return view, nil
}

var characterRoles = []string{
	"architect", "coder", "coder_pro", "context_explorer", "debugger", "diagram_writer", "docs_writer",
	"github", "jira", "jira_writer", "lookup", "reviewer", "risk_reviewer", "verifier", "reviewer", hostile,
}

func characterRoster(view recording.View) recording.View {
	if view.Through == 0 {
		return view
	}
	view.Activity = append(view.Activity, recording.Activity{
		Sequence: 1, At: time.Unix(1, 0).UTC(), Kind: "dispatch", Target: "character-0",
	})
	for index, role := range characterRoles {
		sequence := uint64(index + 2)
		id := "character-" + strconv.Itoa(index)
		if view.Through < sequence {
			if index == 0 {
				view.Snapshot.Agents = append(view.Snapshot.Agents, replay.Agent{ID: id})
			}
			break
		}
		view.Activity = append(view.Activity, recording.Activity{
			Sequence: sequence, At: time.Unix(int64(sequence), 0).UTC(), Kind: "start", Actor: id, Role: role,
		})
		view.Snapshot.Agents = append(view.Snapshot.Agents, replay.Agent{ID: id, Role: role, Status: replay.Started, StartObserved: true})
	}
	return view
}
