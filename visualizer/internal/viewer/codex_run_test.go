package viewer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

// decodedCodexRun records the hook events that a real Codex run sent, with
// packaged task names. One worker is interrupted while it runs a tool.
func decodedCodexRun(t *testing.T) (*recording.Store, string) {
	t.Helper()
	raw, err := os.ReadFile("../host/testdata/codex/02-v2-interrupt-parallel.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	sessions := filepath.Join(t.TempDir(), "sessions")
	folder := filepath.Join(sessions, "2026", "12", "31")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	// Codex session IDs carry their creation time, which admission checks.
	started := time.Now().Add(time.Minute)
	stamp := fmt.Sprintf("%012x", started.UnixMilli())
	prefix := stamp[:8] + "-" + stamp[8:] + "-7000-8000-0000000000"
	edits := []string{"01a00000-0000", stamp[:8] + "-" + stamp[8:], "/Users/example/disposable/home/.codex/sessions", sessions}
	for name, id := range map[string]string{"forked": "0b", "mid_tool": "12", "mid_model": "21", "par_a": "2a", "par_b": "2c", "par_c": "30"} {
		task := "agent_crew_coder__" + name
		edits = append(edits, `"`+name+`"`, `"`+task+`"`, "/root/"+name, "/root/"+task)
		meta, err := json.Marshal(map[string]any{"type": "session_meta", "payload": map[string]string{
			"id": prefix + id, "parent_thread_id": prefix + "01", "agent_path": "/root/" + task,
		}})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "rollout-2026-01-01T00-00-00-"+prefix+id+".jsonl"), append(meta, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Split(strings.TrimSpace(strings.NewReplacer(edits...).Replace(string(raw))), "\n")

	ctx := context.Background()
	config := activate(t, filepath.Join(t.TempDir(), "state"))
	store, err := recording.OpenWithClock(ctx, config, func() time.Time { return started.Add(time.Second) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	observe := func(input recording.Input) {
		t.Helper()
		if err := store.Observe(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	for i, line := range lines {
		input, _, err := host.DecodePluginObservation(recording.Codex, strings.NewReader(line))
		if errors.Is(err, host.ErrIgnored) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		observe(input)
		if i > 0 {
			continue
		}
		enroll := recording.Input{Client: recording.Codex, Session: prefix + "01", Turn: "begin-turn", Call: "begin", Project: "/synthetic/project", Kind: recording.Enroll}
		if enroll.Receipt, err = store.IssueEnrollment(ctx, enroll.Session, enroll.Turn, enroll.Call); err != nil {
			t.Fatal(err)
		}
		observe(enroll)
	}
	recorded, err := store.List(ctx)
	if err != nil || len(recorded) != 1 {
		t.Fatalf("recordings = %d, %v", len(recorded), err)
	}
	return store, recorded[0].ID
}

// runOffice loads the shipped office scripts in Node and decodes what the test
// script returns.
func runOffice(t *testing.T, transport string, data any, test string, report any) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("AGENT_CREW_REQUIRE_NODE") == "1" {
			t.Fatal("Node.js is required")
		}
		t.Skip("Node.js is not installed")
	}
	input, err := json.Marshal(map[string]any{
		"html":    string(officeAsset("index.html")),
		"scripts": []string{officeDesignScript(), transport, string(officeAsset("plan.js")), string(officeAsset("app.js"))},
		"data":    data, "test": test,
	})
	if err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(t.Context(), node, "testdata/office.mjs")
	command.Stdin = bytes.NewReader(input)
	var stderr strings.Builder
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("office scripts: %v\n%s", err, stderr.String())
	}
	if err := json.Unmarshal(output, report); err != nil {
		t.Fatalf("office report %q: %v", output, err)
	}
}

type officeReport struct {
	Finished string
	Agents   []struct{ Status, Action string }
	Activity []string
	// The latest action of each agent in the team list and the agent details.
	Team, Details []string
}

func reportViews(t *testing.T, views ...viewData) []officeReport {
	t.Helper()
	var reports []officeReport
	runOffice(t, string(officeAsset("native.js")), views, `return data.map((view) => {
		state.view = view;
		state.session = view.session;
		state.model = snapshotModel(view);
		renderOffice();
		const team = [], details = [];
		for (const agent of state.model.officeRoster) {
			const node = Object.assign(createAgent(agent.id), { last: {} });
			updateAgent(node, { agent, depth: 0, guides: [], children: 0, last: true });
			team.push(node.last.textContent.split(" · ")[0]);
			renderContext(agent);
			details.push(elements["agent-latest"].textContent);
		}
		return {
			team, details,
			finished: elements["game-finished"]?.textContent ?? "",
			agents: state.model.officeRoster.map((agent) => ({ status: agentStatus(agent), action: observedAction(agent) })),
			activity: state.model.activity.map(recordedEventDescription),
		};
	})`, &reports)
	if len(reports) != len(views) {
		t.Fatalf("office reported %d of %d views", len(reports), len(views))
	}
	return reports
}

func TestFinishedCountMatchesDecodedCodexRun(t *testing.T) {
	store, id := decodedCodexRun(t)
	view, err := store.Read(t.Context(), id, nil)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[replay.Status]int{}
	for _, agent := range view.Snapshot.Agents {
		counts[agent.Status]++
	}
	report := reportViews(t, viewFrom(view))[0]
	if counts[replay.Interrupted] == 0 || counts[replay.Stopped] == 0 {
		t.Fatalf("the run needs interrupted and stopped workers: %v", counts)
	}
	if want := fmt.Sprint(counts[replay.Stopped] + counts[replay.Completed]); report.Finished != want {
		t.Errorf("finished = %q, want %s of %v", report.Finished, want, counts)
	}
}

func TestEveryStatusReachesAppJS(t *testing.T) {
	statuses := []struct {
		status          replay.Status
		label, finished string
	}{
		{replay.Started, "Started", "0"}, {replay.Stopped, "Stopped", "1"}, {replay.Completed, "Completed", "1"},
		{replay.Interrupted, "Interrupted", "0"}, {replay.EndNotObserved, "End not observed", "0"},
	}
	var views []viewData
	for _, tc := range statuses {
		views = append(views, viewFrom(recording.View{
			Session: recording.Summary{ID: "session", Client: recording.Codex, Through: 5}, Through: 5,
			Snapshot: replay.Snapshot{Agents: []replay.Agent{{ID: "worker", Role: "coder", Status: tc.status, StartObserved: true}}},
			Activity: []recording.Activity{
				{Sequence: 1, Kind: string(recording.Start), Actor: "worker"},
				{Sequence: 2, Kind: string(recording.PlanUpdate)},
				{Sequence: 3, Kind: string(recording.Active), Actor: "worker"},
				{Sequence: 4, Kind: string(recording.Interrupted), Target: "worker"},
				{Sequence: 5, Kind: string(recording.Tool), Actor: "worker", Tool: "shell", ToolPhase: "before"},
			},
		}))
	}
	// Work that the timeline leaves out reopened these workers.
	for _, end := range []recording.Kind{recording.Stop, recording.Complete} {
		views = append(views, viewFrom(recording.View{
			Session: recording.Summary{ID: "session", Client: recording.Codex, Through: 3}, Through: 3,
			Snapshot: replay.Snapshot{Agents: []replay.Agent{{ID: "worker", Role: "coder", Status: replay.Started, StartObserved: true}}},
			Activity: []recording.Activity{
				{Sequence: 1, Kind: string(recording.Start), Actor: "worker"},
				{Sequence: 2, Kind: string(end), Actor: "worker"},
				{Sequence: 3, Kind: string(recording.Active), Actor: "worker"},
			},
		}))
	}
	// The first worker interrupts the second one.
	views = append(views, viewFrom(recording.View{
		Session: recording.Summary{ID: "session", Client: recording.Codex, Through: 3}, Through: 3,
		Snapshot: replay.Snapshot{Agents: []replay.Agent{
			{ID: "caller", Role: "debugger", Status: replay.Started, StartObserved: true},
			{ID: "worker", Role: "coder", Status: replay.Interrupted, StartObserved: true},
		}},
		Activity: []recording.Activity{
			{Sequence: 1, Kind: string(recording.Start), Actor: "caller"},
			{Sequence: 2, Kind: string(recording.Start), Actor: "worker"},
			{Sequence: 3, Kind: string(recording.Interrupted), Actor: "caller", Target: "worker"},
		},
	}))
	reports := reportViews(t, views...)
	last := len(reports) - 1
	if caller := reports[last]; len(caller.Agents) != 2 || caller.Agents[0].Action != "Sent an interrupt" || caller.Agents[1].Action != "Interrupted" ||
		strings.Join(caller.Team, "|") != "Sent an interrupt|Agent started" || strings.Join(caller.Details, "|") != "Sent an interrupt|Agent started" ||
		strings.Join(caller.Activity, "|") != "Debugger · Agent started|Coder · Agent started|Coder · Agent interrupted" {
		t.Errorf("interrupting worker = %+v", caller)
	}
	for _, report := range reports[len(statuses):last] {
		if len(report.Agents) != 1 || report.Agents[0].Status != "Started" || report.Agents[0].Action != "Started" {
			t.Errorf("reopened worker = %+v, want Started on the desk", report.Agents)
		}
	}
	for i, report := range reports[:len(statuses)] {
		tc := statuses[i]
		if len(report.Agents) != 1 || report.Agents[0].Status != tc.label || report.Finished != tc.finished {
			t.Errorf("status %q = %+v, finished %q", tc.label, report.Agents, report.Finished)
			continue
		}
		// Nothing says that a worker without a recorded end still runs its tool.
		if ended := tc.status == replay.Interrupted || tc.status == replay.EndNotObserved; ended && report.Agents[0].Action != tc.label {
			t.Errorf("desk of a worker with status %q shows %q", tc.label, report.Agents[0].Action)
		}
		if got, want := strings.Join(report.Activity, "|"), "Coder · Agent started|Plan updated|Coder · Agent interrupted|Coder · Shell call"; got != want {
			t.Errorf("timeline = %q, want %q", got, want)
		}
	}
}

func TestReplayStepsPassHiddenRows(t *testing.T) {
	kinds := []recording.Kind{recording.Startup, recording.ModelUsage, recording.Active, recording.TurnEnd, recording.ModelUsage, recording.TurnEnd, recording.Active}
	views := map[string]viewData{}
	for through := range len(kinds) + 1 {
		view := recording.View{Session: recording.Summary{ID: "session", Client: recording.Codex, Through: 7}, Through: uint64(through)}
		for i, kind := range kinds[:through] {
			view.Activity = append(view.Activity, recording.Activity{Sequence: uint64(i + 1), Kind: string(kind)})
		}
		views[sequence(view.Through)] = viewFrom(view)
	}
	var positions []string
	runOffice(t, `function createTransport({ setOfficeStatus }) {
		return {
			start: () => setOfficeStatus({ recording: "on" }), available: () => true,
			sessions: async () => ({ sessions: [data["7"].session], nextCursor: "" }),
			view: async ({ through }) => data[through ?? "7"],
		};
	}`, views, `
		await refresh();
		const positions = [];
		for (const delta of [-1n, -1n, -1n, -1n, 1n, 1n, 1n, 1n]) {
			step(delta);
			await settle();
			positions.push(state.cursor + (state.view?.through === state.cursor ? "" : " not shown"));
		}
		return positions;
	`, &positions)
	if got, want := strings.Join(positions, " "), "6 4 1 0 1 4 6 7"; got != want {
		t.Errorf("replay steps = %s, want %s", got, want)
	}
}

// The step direction of one recording must not move another off its latest row.
func TestSelectingAnotherRecordingFollowsItsLatestRow(t *testing.T) {
	recorded := func(id string, kinds ...recording.Kind) viewData {
		through := uint64(len(kinds))
		view := recording.View{Session: recording.Summary{ID: id, Client: recording.Codex, Through: through}, Through: through}
		for i, kind := range kinds {
			view.Activity = append(view.Activity, recording.Activity{Sequence: uint64(i + 1), Kind: string(kind)})
		}
		return viewFrom(view)
	}
	for _, hidden := range []recording.Kind{recording.ModelUsage, recording.Active} {
		views := map[string]viewData{
			"a": recorded("a", recording.Startup, recording.PlanUpdate, recording.TurnEnd), "a2": recorded("a", recording.Startup, recording.PlanUpdate),
			"b": recorded("b", recording.Startup, recording.PlanUpdate, hidden), "b2": recorded("b", recording.Startup, recording.PlanUpdate),
		}
		var states []string
		runOffice(t, `function createTransport({ setOfficeStatus }) {
			return {
				start: () => setOfficeStatus({ recording: "on" }), available: () => true,
				sessions: async () => ({ sessions: [data.a.session, data.b.session], nextCursor: "" }),
				view: async ({ session, through }) => data[session + (through ?? "")],
			};
		}`, views, `
			const states = [];
			const report = () => states.push(state.session.id + " " + state.cursor + " " + elements.mode.textContent);
			await refresh();
			step(-1n);
			await settle();
			report();
			selectSession("b");
			await settle();
			report();
			await refresh();
			report();
			return states;
		`, &states)
		if got, want := strings.Join(states, "|"), "a 2 Replay|b null Following latest|b null Following latest"; got != want {
			t.Errorf("last row %s: positions = %s, want %s", hidden, got, want)
		}
	}
}

// The host stays silent. One missing reply can be a slow one.
func TestSilentHostDisconnectsAfterTheSecondMissingReply(t *testing.T) {
	var states []string
	runOffice(t, string(officeAsset("native.js")), nil, `
		const reply = async (result) => {
			listeners.message({ source: parent, origin: "null", data: { jsonrpc: "2.0", id: sent.at(-1).id, result } });
			await settle();
		};
		const fire = async (delay) => {
			for (const [id, timer] of [...timers]) if (timer.delay === delay) { timers.delete(id); timer.run(); }
			await settle();
		};
		const heading = () => elements["connection-heading"].textContent;
		const states = [];
		await reply({ protocolVersion: "2026-01-26", hostInfo: {}, hostCapabilities: {} });
		await reply({ structuredContent: { recording: "off", enabled: false, cleanupConfirmed: true } });
		states.push(heading());
		for (let i = 0; i < 2; i++) {
			await fire(2200);
			await fire(8000);
			states.push(heading());
		}
		return states;
	`, &states)
	if got, want := strings.Join(states, "|"), "Visualization is off|Visualization is off|Office disconnected"; got != want {
		t.Errorf("headings = %s, want %s", got, want)
	}
}
