package host

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// claudeServerSession is the session ID the captured Claude MCP servers keep
// for their whole life, even after the client moves to another session.
const claudeServerSession = "00000000-0000-4000-8000-000000000001"

// capture replays sanitized payloads from real client runs through the hook
// decoder and the recording store.
type capture struct {
	t           *testing.T
	client      recording.Client
	store       *recording.Store
	events      []map[string]any
	transcripts map[string][2]string
	starts      []string
}

func openCapture(t *testing.T, client recording.Client, name string, edits ...string) *capture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", string(client), name+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	// Codex session IDs carry their creation time, which admission checks.
	started := time.Now().Add(time.Minute)
	stamp := fmt.Sprintf("%012x", started.UnixMilli())
	text := strings.NewReplacer(append([]string{"01a00000-0000", stamp[:8] + "-" + stamp[8:]}, edits...)...).Replace(string(raw))
	c := &capture{t: t, client: client}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		c.events = append(c.events, event)
	}
	config := activate(t, filepath.Join(t.TempDir(), "state"))
	c.store, err = recording.OpenWithClock(context.Background(), config, func() time.Time { return started.Add(time.Second) })
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// activate uses the calls of the Office switch.
func activate(t *testing.T, root string) state.Config {
	t.Helper()
	config, err := state.PrepareWithGeneration(t.Context(), root, false, strings.Repeat("a1", 16))
	if err == nil {
		err = state.Commit(t.Context(), config)
	}
	if err != nil {
		t.Fatal(err)
	}
	return config
}

// openRecorded feeds the session start and enrolls that session.
func openRecorded(t *testing.T, client recording.Client, name string, edits ...string) *capture {
	t.Helper()
	c := openCapture(t, client, name, edits...)
	c.feed(0)
	c.begin(c.events[0]["session_id"].(string))
	return c
}

// begin sends the hooks of one begin call around the server's receipt.
func (c *capture) begin(session string) {
	c.t.Helper()
	if err := c.tryBegin(session); err != nil {
		c.t.Fatalf("begin was refused: %v", err)
	}
}

func (c *capture) tryBegin(session string) error {
	c.t.Helper()
	event := map[string]any{
		"session_id": session, "cwd": "/synthetic/project", "hook_event_name": "PreToolUse",
		"tool_use_id": "begin-" + session, "tool_input": map[string]any{},
	}
	if c.client == recording.Codex {
		event["tool_name"], event["turn_id"] = BeginTool, "begin-turn"
	} else {
		event["tool_name"] = PluginClaudeBeginTool
		event["mcp_server"] = map[string]any{"name": pluginClaudeBeginServer, "source": "plugin"}
	}
	c.send(event)
	event["hook_event_name"], event["tool_response"] = "PostToolUse", []any{}
	return c.confirmBegin(event)
}

func (c *capture) confirmBegin(event map[string]any) error {
	c.t.Helper()
	session, call := event["session_id"].(string), event["tool_use_id"].(string)
	var receipt string
	var err error
	if c.client == recording.Codex {
		receipt, err = c.store.IssueEnrollment(context.Background(), session, event["turn_id"].(string), call)
	} else {
		receipt, err = c.store.IssueClaudeEnrollment(context.Background(), claudeServerSession, call)
	}
	if err != nil {
		return err
	}
	content := []any{map[string]any{"type": "text", "text": BeginReceipt + ":" + receipt}}
	event["tool_response"] = content
	if c.client == recording.Codex {
		event["tool_response"] = map[string]any{"content": content}
	}
	c.send(event)
	return nil
}

func (c *capture) feed(indexes ...int) {
	c.t.Helper()
	for _, i := range indexes {
		event := c.events[i]
		if event["tool_name"] == PluginClaudeBeginTool && event["hook_event_name"] == "PostToolUse" {
			if err := c.confirmBegin(event); err != nil {
				c.t.Fatalf("begin at event %d was refused: %v", i, err)
			}
			continue
		}
		c.send(event)
	}
}

func (c *capture) feedRange(first, last int) {
	c.t.Helper()
	for i := first; i <= last; i++ {
		c.feed(i)
	}
}

func (c *capture) send(event map[string]any) {
	c.t.Helper()
	if id, _ := event["agent_id"].(string); event["hook_event_name"] == "SubagentStart" && !slices.Contains(c.starts, id) {
		c.starts = append(c.starts, id)
	}
	raw, err := json.Marshal(event)
	if err != nil {
		c.t.Fatal(err)
	}
	in, candidate, err := decodeObservation(c.client, strings.NewReader(string(raw)), PluginClaudeBeginTool, pluginClaudeBeginServer, c.transcript)
	if errors.Is(err, ErrIgnored) {
		return
	}
	if err != nil {
		c.t.Fatal(err)
	}
	if candidate != nil {
		in = recording.Input{
			Client: c.client, Kind: recording.Enroll, Session: candidate.Session, Project: candidate.Project,
			Turn: candidate.Turn, Call: candidate.Call, Receipt: candidate.Receipt,
		}
	}
	if err := c.store.Observe(context.Background(), in); err != nil {
		c.t.Fatal(err)
	}
}

// transcript answers with the session_meta line of a captured child.
func (c *capture) transcript(path string) ([]byte, error) {
	for suffix, child := range c.transcripts {
		if !strings.HasSuffix(path, suffix+".jsonl") {
			continue
		}
		id := path[len(path)-len(".jsonl")-36 : len(path)-len(".jsonl")]
		return json.Marshal(map[string]any{"type": "session_meta", "payload": map[string]any{
			"id": id, "parent_thread_id": id[:36-len(child[0])] + child[0], "agent_path": child[1],
			"base_instructions": "PRIVATE_INSTRUCTIONS",
		}})
	}
	return nil, os.ErrNotExist
}

func (c *capture) views() []recording.View {
	c.t.Helper()
	sessions, err := c.store.List(context.Background())
	if err != nil {
		c.t.Fatal(err)
	}
	var views []recording.View
	for _, session := range sessions {
		view, err := c.store.Read(context.Background(), session.ID, nil)
		if err != nil {
			c.t.Fatal(err)
		}
		views = append(views, view)
	}
	return views
}

func (c *capture) view() recording.View {
	c.t.Helper()
	views := c.views()
	if len(views) != 1 {
		c.t.Fatalf("recordings = %d, want 1", len(views))
	}
	return views[0]
}

// worker finds an agent by the suffix of its native ID, using start order.
func (c *capture) worker(suffix string) replay.Agent {
	c.t.Helper()
	view := c.view()
	var started []string
	for _, item := range view.Activity {
		if item.Kind == string(recording.Start) && !slices.Contains(started, item.Actor) {
			started = append(started, item.Actor)
		}
	}
	if len(started) != len(c.starts) {
		c.t.Fatalf("recorded %d started workers, want %d", len(started), len(c.starts))
	}
	for i, id := range c.starts {
		if !strings.HasSuffix(id, suffix) {
			continue
		}
		for _, agent := range view.Snapshot.Agents {
			if agent.ID == started[i] {
				return agent
			}
		}
	}
	c.t.Fatalf("worker %s was not recorded", suffix)
	return replay.Agent{}
}

func (c *capture) requireStatus(point, suffix string, want replay.Status) {
	c.t.Helper()
	if got := c.worker(suffix).Status; got != want {
		c.t.Errorf("%s: worker %s has status %d, want %d", point, suffix, got, want)
	}
}

// rows lists the recipients of one kind of activity. An empty recipient means
// that the worker could not be identified.
func (c *capture) rows(kind recording.Kind) []string {
	c.t.Helper()
	names := map[string]string{"": ""}
	for _, id := range c.starts {
		names[c.worker(id).ID] = id[len(id)-2:]
	}
	recipients := []string{}
	for _, item := range c.view().Activity {
		if item.Kind == string(kind) {
			recipients = append(recipients, names[item.Target])
		}
	}
	return recipients
}

var defaultChildren = map[string][2]string{
	"0b": {"01", "/root/coder_fix"}, "10": {"01", "/root/coder_noagenttype"}, "16": {"01", "/root/reviewer_override"},
	"26": {"01", "/root/hang"}, "39": {"01", "/root/nested"}, "3d": {"39", "/root/nested/inner"},
}

func TestCodexV2CapturedEventsLinkRolesAndHandoffs(t *testing.T) {
	t.Run("default children", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.transcripts = defaultChildren
		c.feedRange(1, len(c.events)-1)
		// Calls 023 and 024 failed, so they report no dispatch.
		if got, want := c.rows(recording.Dispatch), []string{"0b", "10", "16", "26", "39", "3d"}; !slices.Equal(got, want) {
			t.Errorf("dispatched workers = %q, want %q", got, want)
		}
		// The last message goes from a child to the session.
		if got, want := c.rows(recording.Handoff), []string{"10", "10", "26", "26", "26", ""}; !slices.Equal(got, want) {
			t.Errorf("handoff recipients = %q, want %q", got, want)
		}
		if inner, nested := c.worker("3d"), c.worker("39"); inner.ParentID != nested.ID || nested.ParentID != "" {
			t.Errorf("grandchild parent = %q, want %q below a session child", inner.ParentID, nested.ID)
		}
		if issues := c.view().Snapshot.Issues; len(issues) != 0 {
			t.Errorf("captured run reported issues: %+v", issues)
		}
	})
	t.Run("parallel children", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "02-v2-interrupt-parallel")
		c.transcripts = map[string][2]string{
			"0b": {"01", "/root/forked"}, "12": {"01", "/root/mid_tool"}, "21": {"01", "/root/mid_model"},
			"2a": {"01", "/root/par_a"}, "2c": {"01", "/root/par_b"}, "30": {"01", "/root/par_c"},
		}
		c.feedRange(1, len(c.events)-1)
		if got, want := c.rows(recording.Dispatch), []string{"0b", "12", "21", "2a", "2c", "30"}; !slices.Equal(got, want) {
			t.Errorf("dispatched workers = %q, want %q", got, want)
		}
		if got, want := c.rows(recording.Handoff), []string{"12"}; !slices.Equal(got, want) {
			t.Errorf("canonical follow-up recipient = %q, want %q", got, want)
		}
	})
	t.Run("native roles", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "03-v2-native-roles-evicted-followup")
		c.transcripts = map[string][2]string{
			"05": {"01", "/root/native_coder"}, "0c": {"01", "/root/native_override"}, "13": {"01", "/root/default_child"},
			"1a": {"01", "/root/native_fork_all"}, "21": {"01", "/root/fill_0"}, "23": {"01", "/root/fill_1"}, "27": {"01", "/root/fill_2"},
		}
		c.feedRange(1, len(c.events)-1)
		for suffix, role := range map[string]string{"05": "coder", "0c": "coder", "13": "", "1a": "reviewer", "21": ""} {
			if got := c.worker(suffix).Role; got != role {
				t.Errorf("worker %s role = %q, want %q", suffix, got, role)
			}
		}
		if got, want := c.rows(recording.Handoff), []string{"05"}; !slices.Equal(got, want) {
			t.Errorf("follow-up to an unloaded child = %q, want %q", got, want)
		}
	})
	t.Run("fallback role", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children",
			"coder_fix", "agent_crew_coder_pro__fix_1", "reviewer_override", "agent_crew_jira_writer__post")
		c.transcripts = map[string][2]string{
			"0b": {"01", "/root/agent_crew_coder_pro__fix_1"}, "10": defaultChildren["10"], "16": {"01", "/root/agent_crew_jira_writer__post"},
		}
		c.feedRange(1, 42)
		if got := c.worker("0b").Role; got != "coder_pro" {
			t.Errorf("fallback role = %q, want coder_pro", got)
		}
		if got := c.worker("16").Role; got != "" {
			t.Errorf("jira_writer fallback role = %q, want none", got)
		}
	})
	t.Run("missing spawn hook", func(t *testing.T) {
		// Two children reuse one path and the second spawn is never reported.
		c := openRecorded(t, recording.Codex, "01-v2-default-children", "reviewer_override", "coder_fix")
		c.transcripts = map[string][2]string{
			"0b": defaultChildren["0b"], "10": defaultChildren["10"], "16": defaultChildren["0b"],
		}
		c.feedRange(1, 27)
		c.feedRange(29, 42)
		if got, want := c.rows(recording.Dispatch), []string{"", "10"}; !slices.Equal(got, want) {
			t.Errorf("dispatched workers = %q, want %q", got, want)
		}
	})
	t.Run("unreadable transcript", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.feedRange(1, 42)
		if got, want := c.rows(recording.Dispatch), []string{"", "", ""}; !slices.Equal(got, want) {
			t.Errorf("dispatched workers = %q, want %q", got, want)
		}
		c.requireStatus("without a transcript", "0b", replay.Stopped)
	})
}

func TestWorkerResumeReopensCompletedAndStoppedWorkers(t *testing.T) {
	t.Run("Claude same prompt", func(t *testing.T) {
		c := openRecorded(t, recording.Claude, "resume-subagent-same-prompt")
		c.feedRange(1, 9)
		c.requireStatus("foreground result", "1", replay.Completed)
		c.feed(10, 11, 12)
		c.requireStatus("second start", "1", replay.Started)
		through := c.view().Through
		c.feed(12)
		if got := c.view().Through; got != through {
			t.Errorf("redelivered start moved the recording from %d to %d", through, got)
		}
		c.feed(13, 14, 15, 16)
		c.requireStatus("second stop", "1", replay.Stopped)
	})
	t.Run("Claude new prompt", func(t *testing.T) {
		c := openCapture(t, recording.Claude, "resume-subagent-new-prompt-after-foreground")
		c.feedRange(0, 9)
		c.requireStatus("foreground result", "1", replay.Completed)
		c.feedRange(10, 13)
		c.requireStatus("second start", "1", replay.Started)
		c.feedRange(14, 18)
		c.requireStatus("second stop", "1", replay.Stopped)
	})
	t.Run("Codex follow-up without tools", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.transcripts = defaultChildren
		c.feedRange(1, 55)
		c.requireStatus("after the first turn", "10", replay.Stopped)
		c.feed(56)
		c.requireStatus("second turn", "10", replay.Started)
		c.feed(57, 58)
		c.requireStatus("second stop", "10", replay.Stopped)
	})
	t.Run("Codex request without token counts", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.feedRange(1, 55)
		c.events[56]["token_usage"], c.events[56]["status"] = nil, "cancelled"
		c.feed(56)
		c.requireStatus("cancelled request", "10", replay.Stopped)
		c.events[56]["status"] = "completed"
		c.feed(56)
		c.requireStatus("second turn", "10", replay.Started)
	})
}

func TestInterruptedWorkerStates(t *testing.T) {
	t.Run("Codex interrupt", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "02-v2-interrupt-parallel")
		c.transcripts = map[string][2]string{"0b": {"01", "/root/forked"}, "12": {"01", "/root/mid_tool"}, "21": {"01", "/root/mid_model"}}
		c.feedRange(1, 47)
		c.requireStatus("interrupted during a tool", "12", replay.Interrupted)
		c.feed(48)
		c.requireStatus("later follow-up", "12", replay.Started)
		c.feedRange(49, 61)
		c.feed(63, 62)
		c.requireStatus("interrupted during a request", "21", replay.Interrupted)
	})
	t.Run("queued follow-up starts first", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.transcripts = defaultChildren
		c.feedRange(1, 77)
		// The interrupted child already runs its queued turn when the
		// caller's result arrives.
		c.feed(79, 78)
		c.requireStatus("racing interrupt", "26", replay.Started)
		c.feed(82)
		c.feedRange(83, 94)
		c.requireStatus("interrupt of a finished worker", "26", replay.Stopped)
	})
	t.Run("queued follow-up starts later", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.transcripts = defaultChildren
		c.feedRange(1, 78)
		c.requireStatus("interrupt", "26", replay.Interrupted)
		c.feed(79)
		c.requireStatus("queued turn", "26", replay.Started)
	})
	t.Run("unknown Codex target", func(t *testing.T) {
		c := openRecorded(t, recording.Codex, "01-v2-default-children")
		c.feedRange(1, 78)
		if got := c.rows(recording.Interrupted); len(got) != 0 {
			t.Errorf("interrupt of an unknown worker was recorded: %q", got)
		}
	})
	t.Run("Claude TaskStop", func(t *testing.T) {
		c := openRecorded(t, recording.Claude, "taskstop-running-subagent")
		c.feedRange(1, 6)
		c.feedRange(8, 10)
		c.requireStatus("TaskStop", "1", replay.Interrupted)
		c.feed(7)
		c.requireStatus("late worker event", "1", replay.Interrupted)
		c.feedRange(11, 13)
		c.requireStatus("session end", "1", replay.Interrupted)
	})
	t.Run("Claude TaskStop without a start", func(t *testing.T) {
		c := openRecorded(t, recording.Claude, "taskstop-running-subagent")
		c.feed(9, 10)
		if got := c.rows(recording.Interrupted); len(got) != 0 {
			t.Errorf("interrupt of an unknown worker was recorded: %q", got)
		}
	})
	t.Run("Claude resume after TaskStop", func(t *testing.T) {
		c := openRecorded(t, recording.Claude, "taskstop-running-subagent")
		c.feedRange(1, 10)
		c.feed(4)
		c.requireStatus("same-prompt start", "1", replay.Started)
	})
}

func TestClaudeLateWorkerEventDoesNotReopen(t *testing.T) {
	c := openCapture(t, recording.Claude, "clear-with-running-subagent")
	c.feedRange(0, 13)
	first := c.view()
	if len(first.Snapshot.Agents) != 1 || first.Snapshot.Agents[0].Status != replay.EndNotObserved {
		t.Fatalf("worker left running by /clear = %+v, want its end not observed", first.Snapshot.Agents)
	}
	c.feedRange(14, 16)
	moved := func() replay.Agent {
		t.Helper()
		for _, view := range c.views() {
			if view.Session.ID == first.Session.ID {
				if view.Through != first.Through {
					t.Fatalf("ended session moved from %d to %d", first.Through, view.Through)
				}
			} else if len(view.Snapshot.Agents) == 1 {
				return view.Snapshot.Agents[0]
			}
		}
		t.Fatal("moved worker was not recorded in the new session")
		return replay.Agent{}
	}
	if got := moved(); got.Status != replay.Started || got.StartObserved || got.Role != "coder" {
		t.Errorf("moved worker = %+v, want a started coder without an observed start", got)
	}
	c.feed(18)
	if got := moved().Status; got != replay.Stopped {
		t.Errorf("moved worker after its stop has status %d", got)
	}
	c.feed(17)
	if got := moved().Status; got != replay.Stopped {
		t.Errorf("late worker event changed the stopped worker to status %d", got)
	}

	compacted := openCapture(t, recording.Claude, "compact")
	compacted.feedRange(0, 6)
	if agents := compacted.view().Snapshot.Agents; len(agents) != 0 {
		t.Errorf("compaction added workers: %+v", agents)
	}
}

func TestClaudeClearAgentFlagAndContinueEnroll(t *testing.T) {
	t.Run("clear", func(t *testing.T) {
		c := openCapture(t, recording.Claude, "clear")
		c.feedRange(0, len(c.events)-1)
		if got := len(c.views()); got != 2 {
			t.Errorf("recordings = %d, want one for each session", got)
		}
	})
	t.Run("agent flag", func(t *testing.T) {
		c := openCapture(t, recording.Claude, "agent-flag")
		c.feedRange(0, len(c.events)-1)
		view := c.view()
		if !view.Session.Ended || len(view.Snapshot.Agents) != 1 || view.Snapshot.Agents[0].Status != replay.Completed {
			t.Errorf("main session run as an agent = %+v", view)
		}
		for _, item := range view.Activity {
			if item.Actor == "" && item.Role != "" {
				t.Errorf("main session kept the role %q", item.Role)
			}
		}
	})
	t.Run("continue", func(t *testing.T) {
		c := openCapture(t, recording.Claude, "session-continue")
		c.feed(0, 1)
		// A continued session is not new. Its call must still resolve to it
		// and not to the ID that its server started with.
		c.send(map[string]any{"session_id": claudeServerSession, "hook_event_name": "SessionStart", "source": "startup"})
		if err := c.tryBegin(c.events[0]["session_id"].(string)); !errors.Is(err, recording.ErrNotEligible) {
			t.Errorf("begin in a continued session = %v, want %v", err, recording.ErrNotEligible)
		}
		c.send(map[string]any{"session_id": "cleared", "hook_event_name": "SessionStart", "source": "clear"})
		c.begin("cleared")
		if views := c.views(); len(views) != 1 {
			t.Errorf("recordings after /clear = %d, want 1", len(views))
		}
	})
}
