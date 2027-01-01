package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

const (
	deleteQuestion  = "Delete all saved Claude Code recordings on this Mac account? This cannot be undone."
	enableLabel     = "Enable recording"
	resumeLabel     = "Resume recording"
	disableLabel    = "Turn off and delete recordings"
	deleteLabel     = "Delete recordings"
	retryLabel      = "Retry recording cleanup"
	cleanupFailed   = "The hourly cleanup job is not running, so recordings may stay longer than 30 days. Allow it in System Settings > General > Login Items, or turn recording off."
	registerSource  = "../../internal/claudemod/register.js"
	paneDriver      = "../../internal/claudemod/testdata/pane.mjs"
	paneJobFileName = "fake-job"
)

func requireNode(t *testing.T) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("AGENT_CREW_REQUIRE_NODE") == "1" {
			t.Fatal("Node.js is required")
		}
		t.Skip("Node.js is not installed")
	}
	return node
}

// paneFixture is a plugin folder with a crew program whose hourly job is a
// file and whose account home is HOME.
type paneFixture struct {
	node, plugin, crew string
}

func newPaneFixture(t *testing.T) paneFixture {
	t.Helper()
	node := requireNode(t)
	built := buildCrew(t,
		sourceEdit{lifecycleSource, "{ return lookupHome() }", "{ return os.UserHomeDir() }"},
		sourceEdit{lifecycleSource, "{ return schedule.New(cfg) }", `{ return paneTestJob(cfg), nil }

type paneTestJob schedule.Config

func (j paneTestJob) file() string { return filepath.Join(j.Root, "` + paneJobFileName + `") }
func (j paneTestJob) Install(context.Context) error {
	if info, err := os.Stat(filepath.Join(j.HomeDir, "Library", "LaunchAgents")); err == nil && info.Mode().Perm()&0o022 != 0 {
		return schedule.ErrUnsafeFolder
	}
	return os.WriteFile(j.file(), nil, 0o600)
}
func (j paneTestJob) Verify(context.Context) error { _, err := os.Stat(j.file()); return err }
func (j paneTestJob) Remove(context.Context) error {
	if _, err := os.Stat(filepath.Join(j.Root, "keep-job")); err == nil {
		return errors.New("the fixture manager keeps the job")
	}
	_ = os.Remove(j.file())
	return nil
}
func (paneTestJob) Unregister(context.Context) error { return errors.New("only the hourly job unregisters itself") }
func (paneTestJob) Bootout(context.Context) error    { return errors.New("only the hourly job ends itself") }
`})
	plugin := t.TempDir()
	if err := os.Mkdir(filepath.Join(plugin, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	crew := filepath.Join(plugin, "bin", "crew")
	if err := os.Rename(built, crew); err != nil {
		t.Fatal(err)
	}
	return paneFixture{node, plugin, crew}
}

type paneCall struct {
	Action    string
	Args      []string
	TimeoutMS int `json:"timeoutMs"`
	Stdout    string
	ExitCode  int
}

type drawnPane struct {
	Lines       []string
	Layout      []string
	Focus       string
	IsFocusLost bool
	Buttons     []struct {
		Key, Label string
		AutoFocus  bool
	}
	Calls []paneCall
	Error string
}

func (p drawnPane) text() string { return strings.Join(p.Lines, "\n") }

func (p drawnPane) labels() []string {
	labels := []string{}
	for _, button := range p.Buttons {
		labels = append(labels, button.Label)
	}
	return labels
}

// takesFocus names the controls that ask for the focus.
func (p drawnPane) takesFocus() []string {
	var labels []string
	for _, button := range p.Buttons {
		if button.AutoFocus {
			labels = append(labels, button.Label)
		}
	}
	return labels
}

func (p drawnPane) actions() []string {
	var actions []string
	for _, call := range p.Calls {
		actions = append(actions, call.Action)
	}
	return actions
}

type paneSession struct {
	t       *testing.T
	input   io.Writer
	replies *json.Decoder
}

func (f paneFixture) open(t *testing.T, home string, rows, columns int) (*paneSession, drawnPane) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, f.node, paneDriver, registerSource, f.plugin)
	command.Env = append(os.Environ(), "HOME="+home, "CLAUDE_PLUGIN_DATA="+claudeData(home))
	command.Stderr = os.Stderr
	input, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { input.Close(); _ = command.Wait() })
	session := &paneSession{t, input, json.NewDecoder(bufio.NewReader(output))}
	return session, session.do("open", map[string]any{"rows": rows, "columns": columns})
}

func (s *paneSession) do(command string, options map[string]any) drawnPane {
	s.t.Helper()
	message := map[string]any{"do": command}
	for name, value := range options {
		message[name] = value
	}
	if err := json.NewEncoder(s.input).Encode(message); err != nil {
		s.t.Fatal(err)
	}
	var drawn drawnPane
	if err := s.replies.Decode(&drawn); err != nil || drawn.Error != "" {
		s.t.Fatalf("%s %v: %v %s", command, options, err, drawn.Error)
	}
	return drawn
}

func (s *paneSession) press(label string) drawnPane {
	s.t.Helper()
	return s.do("press", map[string]any{"label": label})
}

// answer replaces the replies of some actions. A nil reply is a failed call.
func (s *paneSession) answer(replies map[string]any) {
	s.t.Helper()
	s.do("answer", map[string]any{"replies": replies})
}

func paneAnswer(exitCode int, status map[string]any) map[string]any {
	raw, _ := json.Marshal(status)
	return map[string]any{"stdout": string(raw), "exitCode": exitCode}
}

var paneStates = map[string]func(t *testing.T, root string){
	"on": func(*testing.T, string) {},
	"paused": func(t *testing.T, root string) {
		if err := os.Remove(filepath.Join(root, "install.binding")); err != nil {
			t.Fatal(err)
		}
	},
	"unknown": func(t *testing.T, root string) { writeOfficeFixture(t, root, "cleanup.generation", "damaged") },
	"stopping": func(t *testing.T, root string) {
		journal, err := os.ReadFile(filepath.Join(root, "cleanup.generation"))
		if err != nil {
			t.Fatal(err)
		}
		writeOfficeFixture(t, root, "cleanup.generation", strings.Replace(string(journal), "active\n", "stopping\n", 1))
		writeOfficeFixture(t, root, "keep-job", "")
	},
}

func seedPane(t *testing.T, recordingState string) (home, root string) {
	t.Helper()
	home = t.TempDir()
	root = seedActiveOffice(t, home)
	writeOfficeFixture(t, root, paneJobFileName, "")
	paneStates[recordingState](t, root)
	return home, root
}

func recordingsExist(root string) bool {
	_, err := os.Stat(filepath.Join(root, state.DatabaseName))
	return err == nil
}

func TestPaneDeleteNeedsConfirmation(t *testing.T) {
	fixture := newPaneFixture(t)
	for _, rows := range []int{12, 16, 20, 24, 40} {
		for _, test := range []struct{ state, action string }{
			{"on", disableLabel}, {"paused", deleteLabel}, {"unknown", deleteLabel}, {"stopping", retryLabel},
		} {
			t.Run(fmt.Sprintf("%s/%d rows", test.state, rows), func(t *testing.T) {
				home, root := seedPane(t, test.state)
				pane, drawn := fixture.open(t, home, rows, 58)
				if test.state != "stopping" { // The user already confirmed that deletion.
					if focused := drawn.takesFocus(); focused != nil {
						t.Errorf("%q takes the focus by itself", focused)
					}
					for range 6 {
						drawn = pane.do("enter", nil)
						if slices.Contains(drawn.actions(), "disable") || !recordingsExist(root) {
							t.Fatal("repeated Enter deleted the recordings")
						}
					}
					home, root = seedPane(t, test.state)
					pane, drawn = fixture.open(t, home, rows, 58)
				}
				if !slices.Contains(drawn.labels(), test.action) {
					t.Fatalf("controls = %q, want %q", drawn.labels(), test.action)
				}
				if test.state == "stopping" {
					if !slices.Equal(drawn.labels(), []string{retryLabel}) || !slices.Equal(drawn.takesFocus(), []string{retryLabel}) {
						t.Errorf("a confirmed deletion offers %q and focuses %q", drawn.labels(), drawn.takesFocus())
					}
					if pressed := pane.press(retryLabel); !slices.Contains(pressed.actions(), "retry-cleanup") {
						t.Errorf("one press must retry the confirmed deletion, ran %q", pressed.actions())
					}
					return
				}
				drawn = pane.press(test.action)
				confirm := deleteLabel
				if test.state == "on" {
					confirm = disableLabel
				}
				if drawn.text() != deleteQuestion || !slices.Equal(drawn.labels(), []string{"Cancel", confirm}) ||
					drawn.Focus != drawn.Buttons[0].Key || drawn.IsFocusLost {
					t.Fatalf("confirmation = %q %+v, focus %q", drawn.Lines, drawn.Buttons, drawn.Focus)
				}
				if drawn = pane.do("tick", nil); drawn.text() != deleteQuestion {
					t.Errorf("a status read closed the question: %q", drawn.Lines)
				}
				if drawn = pane.press("Cancel"); drawn.text() == deleteQuestion || drawn.Focus != "delete" || drawn.IsFocusLost || !recordingsExist(root) {
					t.Errorf("Cancel left %q", drawn.Lines)
				}
				pane.press(test.action)
				drawn = pane.press(confirm)
				if recordingsExist(root) || !strings.Contains(drawn.text(), "Recordings deleted.") ||
					!slices.Equal(drawn.labels(), []string{enableLabel}) || drawn.IsFocusLost {
					t.Errorf("after the confirmed deletion: %q %+v", drawn.Lines, drawn.Buttons)
				}
			})
		}
	}
}

// Claude Code leaves three lines of 58 columns in a terminal of 16 rows, and
// six lines of 78 columns in one of 24 rows.
func TestPaneFitsAShortTerminal(t *testing.T) {
	fixture := newPaneFixture(t)
	for _, size := range []struct{ rows, columns, body int }{{16, 58, 3}, {24, 78, 6}} {
		requireFit := func(name string, drawn drawnPane, wanted ...string) {
			t.Helper()
			var visible []string
			for _, item := range drawn.Layout {
				line := ""
				for _, word := range strings.Fields(item) {
					if line != "" && len(line)+1+len(word) > size.columns {
						visible, line = append(visible, line), ""
					}
					line = strings.TrimSpace(line + " " + word)
				}
				visible = append(visible, line)
			}
			shown := strings.Join(visible[:min(size.body, len(visible))], " ")
			for _, want := range wanted {
				if !strings.Contains(shown, want) {
					t.Errorf("%s in %d rows hides %q: %q", name, size.rows, want, visible)
				}
			}
		}
		for recordingState, wanted := range map[string][]string{
			"on":      {"Claude recording is on.", disableLabel},
			"paused":  {office.ReasonNotConfirmed.Text(), resumeLabel, deleteLabel},
			"unknown": {office.ReasonRecordDamaged.Text(), deleteLabel},
		} {
			home, _ := seedPane(t, recordingState)
			pane, drawn := fixture.open(t, home, size.rows, size.columns)
			requireFit(recordingState, drawn, wanted...)
			label := deleteLabel
			if recordingState == "on" {
				label = disableLabel
				pane.answer(map[string]any{"status": paneAnswer(0, map[string]any{"recording": "on", "reason": "clock"})})
				requireFit("clock", pane.do("tick", nil), wanted...)
			}
			requireFit(recordingState+" question", pane.press(label), deleteQuestion, "Cancel", label)
		}
	}
}

func TestPaneShowsPlanSteps(t *testing.T) {
	fixture := newPaneFixture(t)
	home, _ := seedPane(t, "on")
	reply := func(token string, steps ...string) map[string]any {
		frame := map[string]any{"text": "Session desk", "png": "", "plan": map[string]any{
			"revision": 1, "progress": "Coordinator plan · 1/2 completed", "current": "Current: Second", "steps": steps,
		}}
		return map[string]any{"status": paneAnswer(0, map[string]any{"recording": "on", "reason": "", "view_token": token, "frame": frame})}
	}
	first, second, third := "1. Completed · First", "2. In progress · Second", "3. Pending · Third"
	for _, rows := range []int{16, 40} {
		pane, _ := fixture.open(t, home, rows, 58)
		pane.answer(reply("plan", first, second))
		drawn := pane.do("tick", nil)
		if !strings.Contains(drawn.text(), "Coordinator plan · 1/2 completed") || len(drawn.Buttons) != 2 || drawn.Buttons[1].Key != "show-plan" {
			t.Fatalf("%d rows: plan = %q %q", rows, drawn.Lines, drawn.labels())
		}
		pane.press(drawn.Buttons[1].Label)
		if drawn = pane.press("Next plan step"); !strings.Contains(drawn.text(), "2. In progress · Second") {
			t.Errorf("%d rows: second step = %q", rows, drawn.Lines)
		}
		if drawn = pane.press("Hide plan steps"); !slices.Contains(drawn.labels(), disableLabel) || strings.Contains(drawn.text(), "2. In progress") {
			t.Errorf("%d rows: hidden steps = %q %q", rows, drawn.Lines, drawn.labels())
		}

		requireFocus := func(name string, drawn drawnPane, key string) {
			t.Helper()
			if drawn.IsFocusLost || drawn.Focus != key {
				t.Errorf("%d rows, %s: focus = %q, lost %t, want %q", rows, name, drawn.Focus, drawn.IsFocusLost, key)
			}
		}
		// The label of this button depends on the number of rows.
		show := func() drawnPane {
			t.Helper()
			drawn := pane.do("tick", nil)
			return pane.press(drawn.Buttons[len(drawn.Buttons)-1].Label)
		}
		pane.answer(reply("three", first, second, third))
		requireFocus("show", show(), "next-plan-step")
		requireFocus("next", pane.press("Next plan step"), "next-plan-step")
		if rows == 16 {
			requireFocus("last", pane.press("Next plan step"), "next-plan-step")
			requireFocus("first again", pane.press("First plan step"), "next-plan-step")
		} else {
			requireFocus("last", pane.press("Next plan step"), "previous-plan-step")
			requireFocus("previous", pane.press("Previous plan step"), "previous-plan-step")
			requireFocus("first again", pane.press("Previous plan step"), "next-plan-step")
		}
		requireFocus("hide", pane.press("Hide plan steps"), "show-plan")

		show()
		pane.answer(reply("changed", first))
		requireFocus("changed plan", pane.do("tick", nil), "show-plan")
		requireFocus("show the only step", show(), "hide-plan")
		if rows == 40 {
			pane.press(disableLabel)
			pane.answer(reply("changed again", first, second))
			requireFocus("changed plan behind the question", pane.do("tick", nil), "cancel")
		}
	}
}

func TestPaneClosesTheQuestionWhenRecordingEnds(t *testing.T) {
	fixture := newPaneFixture(t)
	home, _ := seedPane(t, "on")
	pane, _ := fixture.open(t, home, 40, 58)
	pane.press(disableLabel)
	if out, stderr, err := runCrew(t, fixture.crew, home, "disable", "--client", "claude", "--delete-recordings"); err != nil {
		t.Fatal(out, stderr, err)
	}
	drawn := pane.do("tick", nil)
	if slices.Contains(drawn.labels(), "Cancel") || !slices.Equal(drawn.labels(), []string{enableLabel}) {
		t.Errorf("after another window deleted the recordings: %q %q", drawn.Lines, drawn.labels())
	}
}

func TestPanePausedOffersResumeAndDelete(t *testing.T) {
	fixture := newPaneFixture(t)
	home, root := seedPane(t, "paused")
	pane, drawn := fixture.open(t, home, 40, 58)
	if !strings.Contains(drawn.text(), office.ReasonNotConfirmed.Text()) || !slices.Equal(drawn.labels(), []string{resumeLabel, deleteLabel}) {
		t.Fatalf("paused = %q %q", drawn.Lines, drawn.labels())
	}

	// A refused resume explains itself and keeps the controls of the pause.
	agents := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(agents, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(agents, 0o770); err != nil {
		t.Fatal(err)
	}
	drawn = pane.press(resumeLabel)
	if !strings.Contains(drawn.text(), office.ReasonLaunchAgentsUnsafe.Text()) || strings.Contains(drawn.text(), office.ReasonNotConfirmed.Text()) ||
		!slices.Equal(drawn.labels(), []string{resumeLabel, deleteLabel}) || !recordingsExist(root) {
		t.Errorf("refused resume = %q %q", drawn.Lines, drawn.labels())
	}
	if again := pane.do("tick", nil); again.text() != drawn.text() {
		t.Errorf("the next status read hid the refusal: %q", again.Lines)
	}
	if err := os.Chmod(agents, 0o700); err != nil {
		t.Fatal(err)
	}
	drawn = pane.press(resumeLabel)
	if !slices.Equal(drawn.labels(), []string{disableLabel}) || strings.Contains(drawn.text(), office.ReasonLaunchAgentsUnsafe.Text()) || !recordingsExist(root) {
		t.Errorf("resumed = %q %q", drawn.Lines, drawn.labels())
	}
}

func TestPaneExplainsEveryReason(t *testing.T) {
	fixture := newPaneFixture(t)
	home, _ := seedPane(t, "on")
	for _, test := range []struct {
		recording office.Recording
		reason    office.Reason
		labels    []string
	}{
		{office.Paused, office.ReasonNotConfirmed, []string{resumeLabel, deleteLabel}},
		{office.Paused, office.ReasonInstallChanged, []string{resumeLabel, deleteLabel}},
		{office.Paused, office.ReasonOtherProfile, []string{resumeLabel, deleteLabel}},
		{office.Paused, office.ReasonPluginRemoved, []string{deleteLabel}},
		{office.Paused, office.ReasonInstallUnverified, []string{deleteLabel}},
		{office.On, office.ReasonClock, []string{disableLabel}},
		{office.Off, office.ReasonHomeMismatch, []string{enableLabel}},
		{office.Off, office.ReasonLaunchAgentsUnsafe, []string{enableLabel}},
		{office.Stopping, office.ReasonJobUnverified, []string{retryLabel}},
		{office.Unknown, office.ReasonStateDirUnsafe, []string{deleteLabel}},
		{office.Unknown, office.ReasonRecordDamaged, []string{deleteLabel}},
		{office.Unknown, office.ReasonBusy, []string{deleteLabel}},
		{office.Unknown, office.ReasonUnknown, []string{deleteLabel}},
		{"from a later version", office.ReasonUnknown, []string{deleteLabel}},
	} {
		for _, rows := range []int{12, 40} {
			pane, _ := fixture.open(t, home, rows, 58)
			pane.answer(map[string]any{"status": paneAnswer(0, map[string]any{"recording": test.recording, "reason": test.reason})})
			drawn := pane.do("tick", nil)
			if !strings.Contains(drawn.text(), test.reason.Text()) || !slices.Equal(drawn.labels(), test.labels) {
				t.Errorf("%s/%s at %d rows = %q %q", test.recording, test.reason, rows, drawn.Lines, drawn.labels())
			}
		}
	}
	pane, _ := fixture.open(t, home, 40, 58)
	pane.answer(map[string]any{"status": nil})
	if drawn := pane.do("tick", nil); !strings.Contains(drawn.text(), office.ReasonUnknown.Text()) || !slices.Equal(drawn.labels(), []string{deleteLabel}) {
		t.Errorf("failed status read = %q %q", drawn.Lines, drawn.labels())
	}
}

func TestPaneShowsTheReasonOfARefusedChange(t *testing.T) {
	fixture := newPaneFixture(t)
	home, root := seedPane(t, "on")
	pane, _ := fixture.open(t, home, 40, 58)
	pane.press(disableLabel)
	writeOfficeFixture(t, root, "keep-job", "")
	drawn := pane.press(disableLabel)
	if !strings.Contains(drawn.text(), office.ReasonJobUnverified.Text()) || !slices.Equal(drawn.labels(), []string{retryLabel}) {
		t.Fatalf("unfinished deletion = %q %q", drawn.Lines, drawn.labels())
	}
	if err := os.Remove(filepath.Join(root, "keep-job")); err != nil {
		t.Fatal(err)
	}
	if drawn = pane.press(retryLabel); !strings.Contains(drawn.text(), "Recordings deleted.") || !slices.Equal(drawn.labels(), []string{enableLabel}) {
		t.Errorf("finished deletion = %q %q", drawn.Lines, drawn.labels())
	}
	if drawn = pane.press(enableLabel); !slices.Equal(drawn.labels(), []string{disableLabel}) || drawn.takesFocus() != nil {
		t.Errorf("enabled = %q %q", drawn.Lines, drawn.labels())
	}
}

func TestPaneChecksTheCleanupJobOnce(t *testing.T) {
	fixture := newPaneFixture(t)
	home, root := seedPane(t, "on")
	if err := os.Remove(filepath.Join(root, paneJobFileName)); err != nil {
		t.Fatal(err)
	}
	pane, drawn := fixture.open(t, home, 40, 58)
	check := slices.IndexFunc(drawn.Calls, func(call paneCall) bool { return call.Action == "check" })
	if check < 0 || drawn.Calls[check].TimeoutMS != 40000 || drawn.Calls[check].ExitCode != 0 {
		t.Fatalf("calls on open = %+v", drawn.Calls)
	}
	if !strings.Contains(drawn.text(), cleanupFailed) {
		t.Errorf("a stopped cleanup job is not reported: %q", drawn.Lines)
	}
	pane.answer(map[string]any{"check": paneAnswer(0, map[string]any{"recording": "on", "reason": "", "cleanup_check": "unknown"})})
	if drawn = pane.do("tick", nil); !strings.Contains(drawn.text(), cleanupFailed) || slices.Contains(drawn.actions(), "check") {
		t.Errorf("after the next status read: %q, ran %q", drawn.Lines, drawn.actions())
	}
}

func TestPaneUnchangedReplyIsSmall(t *testing.T) {
	fixture := newPaneFixture(t)
	home, root := seedPane(t, "on")
	pane, drawn := fixture.open(t, home, 40, 58)
	if !slices.Contains(drawn.Lines, "[image]") {
		t.Fatalf("no office on open: %q", drawn.Lines)
	}
	again := pane.do("tick", nil)
	if len(again.Calls) != 1 || len(again.Calls[0].Stdout) >= 1<<10 || !strings.Contains(again.Calls[0].Stdout, `"unchanged":true`) ||
		strings.Contains(again.Calls[0].Stdout, `"frame"`) {
		t.Fatalf("reply for an unchanged office has %d bytes", len(again.Calls[0].Stdout))
	}
	if again.text() != drawn.text() {
		t.Errorf("an unchanged reply redrew %q as %q", drawn.Lines, again.Lines)
	}

	// Losing sight of the switch keeps the office for its return.
	pane.answer(map[string]any{"status": nil})
	if lost := pane.do("tick", nil); slices.Contains(lost.Lines, "[image]") {
		t.Errorf("an unreadable status still shows activity: %q", lost.Lines)
	}
	pane.answer(map[string]any{})
	if back := pane.do("tick", nil); back.text() != drawn.text() || !strings.Contains(back.Calls[0].Stdout, `"unchanged":true`) {
		t.Errorf("the office did not come back: %q", back.Lines)
	}

	observePane(t, root, "fixture", recording.SessionEnd)
	if changed := pane.do("tick", nil); !strings.Contains(changed.Calls[0].Stdout, `"frame"`) {
		t.Errorf("new activity reached no frame: %.200s", changed.Calls[0].Stdout)
	}
}

func observePane(t *testing.T, root, session string, kinds ...recording.Kind) {
	t.Helper()
	cfg, err := state.Load(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(2 * time.Second)
	store, err := recording.OpenWithClock(t.Context(), cfg, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, kind := range kinds {
		input := recording.Input{Client: recording.Claude, Session: session, Kind: kind}
		if kind == recording.Enroll {
			input.Call, input.Project = "call-"+session, "/synthetic/project"
			if input.Receipt, err = store.IssueClaudeEnrollment(t.Context(), session, input.Call); err != nil {
				t.Fatal(err)
			}
		}
		if err := store.Observe(t.Context(), input); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPanePrefersCurrentSession(t *testing.T) {
	fixture := newPaneFixture(t)
	home, root := seedPane(t, "on")
	observePane(t, root, "newer", recording.Startup, recording.Enroll, recording.SessionEnd)
	status := func(args ...string) (map[string]any, string) {
		t.Helper()
		out, stderr, err := runCrew(t, fixture.crew, home, append([]string{"pane", "--client", "claude"}, args...)...)
		var got struct {
			Frame map[string]any `json:"frame"`
			Token string         `json:"view_token"`
		}
		if err != nil || json.Unmarshal([]byte(out), &got) != nil || got.Frame == nil || got.Token == "" {
			t.Fatalf("pane %q = %.300s %s %v", args, out, stderr, err)
		}
		if strings.Contains(out, "newer") || strings.Contains(out, `"fixture"`) {
			t.Errorf("the reply holds a session identifier")
		}
		return got.Frame, got.Token
	}
	current, token := status("--session", "fixture")
	if strings.Contains(current["text"].(string), "Recorded session ended") || current["notice"] != nil {
		t.Errorf("the current session's frame = %v, notice %v", current["text"], current["notice"])
	}
	for _, args := range [][]string{nil, {"--session", "never recorded"}, {"--session", "never recorded", "--seen", token}} {
		other, _ := status(args...)
		notice, _ := other["notice"].(string)
		if !strings.Contains(other["text"].(string), "Recorded session ended") || !strings.HasPrefix(notice, "Showing the recording started ") {
			t.Errorf("%q shows %v, notice %q", args, other["text"], notice)
		}
	}
	for _, rows := range []int{12, 40} {
		_, drawn := fixture.open(t, home, rows, 58)
		if strings.Contains(drawn.text(), "Showing the recording started") {
			t.Errorf("the current session is announced as another one: %q", drawn.Lines)
		}
	}
	if err := run(t.Context(), []string{"mcp", "--client", "claude", "--session", "x"}, strings.NewReader(""), io.Discard); err == nil {
		t.Error("only the pane may take a session")
	}
}

func TestPaneSaysWhichRecordingItShows(t *testing.T) {
	fixture := newPaneFixture(t)
	home, root := seedPane(t, "on")
	// Another process deletes the session of this pane, then records a new one.
	if _, _, err := runCrew(t, fixture.crew, home, "pane", "--client", "claude", "--action", "disable"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runCrew(t, fixture.crew, home, "pane", "--client", "claude", "--action", "enable"); err != nil {
		t.Fatal(err)
	}
	observePane(t, root, "another", recording.Startup, recording.Enroll)
	for _, rows := range []int{12, 16, 20, 40} {
		if _, drawn := fixture.open(t, home, rows, 58); !strings.Contains(drawn.text(), "Showing the recording started ") {
			t.Errorf("%d rows: %q does not say which recording it shows", rows, drawn.Lines)
		}
	}
}

func TestPaneStatusNeverFails(t *testing.T) {
	fixture := newPaneFixture(t)
	for recordingState := range paneStates {
		home, _ := seedPane(t, recordingState)
		for _, action := range []string{"status", "check"} {
			out, stderr, err := runCrew(t, fixture.crew, home, "pane", "--client", "claude", "--action", action, "--session", "s", "--seen", "t")
			var got struct{ Recording string }
			if err != nil || json.Unmarshal([]byte(out), &got) != nil || got.Recording != recordingState {
				t.Errorf("%s of %s = %.200q, %q, %v", action, recordingState, out, stderr, err)
			}
		}
	}
}

func TestPaneSentencesMatchTheProgram(t *testing.T) {
	for _, path := range []string{registerSource, "../../internal/viewer/web/app.js"} {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, reason := range []office.Reason{
			office.ReasonNotConfirmed, office.ReasonInstallChanged, office.ReasonOtherProfile, office.ReasonPluginRemoved,
			office.ReasonInstallUnverified, office.ReasonClock, office.ReasonHomeMismatch, office.ReasonLaunchAgentsUnsafe,
			office.ReasonStateDirUnsafe, office.ReasonRecordDamaged, office.ReasonJobUnverified, office.ReasonBusy, office.ReasonUnknown,
		} {
			if want := fmt.Sprintf("%s: %q", reason, reason.Text()); reason.Text() == "" || !strings.Contains(string(source), want) {
				t.Errorf("%s does not contain %s", path, want)
			}
		}
		if !strings.Contains(string(source), cleanupFailed) {
			t.Errorf("%s does not explain a stopped cleanup job", path)
		}
	}
}
