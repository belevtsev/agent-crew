package viewer

import (
	"reflect"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

// liveHost serves the recordings "a" and "b" up to the event in through. Tests
// fail its list reads and call the listeners that the office adds.
const liveHost = `
	let through = 10, failList = false, failOlder = false;
	for (const node of document.querySelectorAll("[id]")) {
		node.on = {};
		node.addEventListener = (name, listener) => { node.on[name] = listener; };
	}
	const planRoot = document.getElementById("coordinator-plan");
	planRoot.shown = [];
	planRoot.replaceChildren = (...nodes) => { planRoot.shown = nodes; };
	let setStatus;
	function createTransport({ setOfficeStatus }) {
		setStatus = (recording) => setOfficeStatus({ recording });
		return {
			start: () => setStatus("on"), available: () => true,
			sessions: async (signal, cursor) => {
				if (cursor ? failOlder : failList) throw Object.assign(new Error("list"), { code: "sessions_unavailable" });
				return { sessions: [data["a" + through].session, data["b" + through].session], nextCursor: cursor ? "" : "older" };
			},
			view: async ({ session, through: at }) => ({ ...data[session + (at ?? through)], session: data[session + through].session }),
		};
	}
`

// liveViews has one view of each recording at every event. Session dispatches
// are at events 2 and 4, and a plan is known from event 1.
func liveViews() map[string]viewData {
	views := map[string]viewData{}
	for _, id := range []string{"a", "b"} {
		for through := range 13 {
			view := recording.View{
				Session: recording.Summary{ID: id, Client: recording.Codex, Through: uint64(through)}, Through: uint64(through),
				Snapshot: replay.Snapshot{Agents: []replay.Agent{{ID: "worker", Role: "coder", Status: replay.Started, StartObserved: true}}},
			}
			if through > 0 {
				view.Plan = &recording.Plan{Revision: 1, Steps: []recording.PlanStep{{Title: "Build", Status: "in_progress"}}}
			}
			for event := 1; event <= through; event++ {
				item := recording.Activity{Sequence: uint64(event), Kind: string(recording.PlanUpdate)}
				if event == 2 || event == 4 {
					item = recording.Activity{Sequence: uint64(event), Kind: string(recording.Dispatch), Target: "worker"}
				}
				view.Activity = append(view.Activity, item)
			}
			views[id+sequence(view.Through)] = viewFrom(view)
		}
	}
	return views
}

func requireOffice[T any](t *testing.T, test string, want []T) {
	t.Helper()
	var got []T
	runOffice(t, liveHost, liveViews(), test, &got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("office = %v, want %v", got, want)
	}
}

func TestFailedListReadDoesNotStopTheOffice(t *testing.T) {
	const report = `
		const states = [];
		const report = () => states.push(elements.mode.textContent + " " + (state.view?.through ?? "nothing") +
			(elements["retry-sessions"].hidden ? "" : ", Retry"));
		await refresh();
		report();
	`
	t.Run("live", func(t *testing.T) {
		requireOffice(t, report+`
			failList = true;
			await refresh();
			report();
			failList = false;
			through = 12;
			await refresh();
			report();
			return states;
		`, []string{"Following latest 10", "Following latest 10, Retry", "Following latest 12"})
	})
	t.Run("older page", func(t *testing.T) {
		requireOffice(t, report+`
			failOlder = true;
			elements["older-sessions"].on.click();
			await settle();
			report();
			through = 12;
			await refresh();
			report();
			failList = true;
			await refresh();
			failList = failOlder = false;
			await refresh();
			report();
			elements["retry-sessions"].on.click();
			await settle();
			report();
			states.push(state.sessionPageCursors.join());
			return states;
		`, []string{"Following latest 10", "Following latest 10, Retry", "Following latest 12, Retry",
			"Following latest 12, Retry", "Following latest 12", ",older"})
	})
	t.Run("replay and another recording", func(t *testing.T) {
		requireOffice(t, report+`
			failList = true;
			replayAt(3n);
			await settle();
			report();
			step(-1n);
			await settle();
			report();
			selectSession("b");
			await settle();
			report();
			states.push(state.view.session.id);
			return states;
		`, []string{"Following latest 10", "Replay 3, Retry", "Replay 2, Retry", "Following latest 10, Retry", "b"})
	})
}

func TestSlowFailedListReadLeavesTheViewReadItsOwnLimit(t *testing.T) {
	requireOffice(t, `
		const states = [];
		const limits = () => [...timers.values()].filter(({ delay }) => delay === 6500);
		const list = transport.sessions;
		let listLimit, signal;
		transport.sessions = (...args) => { listLimit = limits().at(-1); return list(...args); };
		transport.view = (args, given) => new Promise((resolve, reject) => {
			signal = given;
			signal.addEventListener("abort", () => reject(new Error("cancelled")));
		});
		const report = async (name, cancel) => {
			state.view = null;
			refresh();
			await settle();
			states.push(name + ": " + limits().length + (limits()[0] === listLimit ? " shared" : " own"));
			cancel();
			states.push(signal.aborted ? "cancelled" : "still reading");
			await settle();
		};
		await report("list read", () => limits()[0].run());
		failList = true;
		await report("failed list read", () => limits()[0].run());
		await report("replay move", () => replayAt(3n));
		await report("session change", () => selectSession("b"));
		await report("switch-off", () => setStatus("off"));
		states.push("left: " + limits().length);
		return states;
	`, []string{"list read: 1 shared", "cancelled", "failed list read: 1 own", "cancelled", "replay move: 1 own", "cancelled",
		"session change: 1 own", "cancelled", "switch-off: 1 own", "cancelled", "left: 0"})
}

func TestPollKeepsTheSliderThatIsBeingDragged(t *testing.T) {
	requireOffice(t, `
		const states = [];
		const slider = elements.timeline;
		const report = () => states.push(slider.value + "/" + slider.max + " at " + state.cursor);
		const drag = (value) => { slider.value = value; slider.on.input(); };
		await refresh();
		drag("3");
		through = 12;
		await refresh();
		report();
		failList = true;
		await refresh();
		report();
		failList = false;
		listeners.pointerup();
		slider.on.change();
		await settle();
		report();
		drag("5");
		await refresh();
		slider.on.change();
		await settle();
		report();
		// No change event follows a drag that ends where it began.
		drag("6");
		listeners.pointerup();
		await refresh();
		report();
		drag("6");
		setStatus("off");
		report();
		return states;
	`, []string{"3/10 at null", "3/10 at null", "3/12 at 3", "5/12 at 5", "5/12 at 5", "0/0 at null"})
}

func TestExpandedPlanStaysAcrossReplaySteps(t *testing.T) {
	requireOffice(t, `
		const states = [];
		await refresh();
		let panel = planRoot.shown[0];
		const report = () => states.push((planRoot.shown[0] === panel ? "same" : planRoot.shown.length ? "new" : "none") +
			(planRoot.hidden ? " hidden" : ""));
		step(-1n);
		report();
		await settle();
		report();
		step(-1n);
		await settle();
		report();
		replayAt(null);
		await settle();
		report();
		selectSession("b");
		report();
		await settle();
		report();
		setStatus("off");
		report();
		return states;
	`, []string{"same hidden", "same", "same", "same", "none hidden", "new", "none hidden"})
}

func TestExpandedPlanReturnsAfterAPositionWithoutAPlan(t *testing.T) {
	requireOffice(t, `
		const states = [];
		await refresh();
		const panel = planRoot.shown[0];
		const report = () => states.push(planRoot.shown[0] === panel ? "same" : planRoot.shown.length ? "other" : "none");
		replayAt(0n);
		await settle();
		report();
		replayAt(1n);
		await settle();
		report();
		replayAt(0n);
		await settle();
		setStatus("off");
		report();
		setStatus("on");
		await settle();
		report();
		return states;
	`, []string{"other", "same", "none", "other"})
}

func TestClosedTransferHistoryStaysClosed(t *testing.T) {
	requireOffice(t, `
		const states = [];
		const history = elements["transfer-history"];
		const report = () => states.push(state.observation + (history.open ? " open" : " closed"));
		await refresh();
		openObservation("2", "desk");
		report();
		history.open = false;
		through = 12;
		await refresh();
		report();
		stepTransfer(1);
		report();
		history.open = false;
		followTransferEndpoint("recipient");
		report();
		history.open = false;
		returnToTransfer();
		report();
		return states;
	`, []string{"2 open", "2 closed", "4 open", "4 open", "4 open"})
}

func TestTransferHistoryStaysOpenWhileItsTransferIsSelected(t *testing.T) {
	requireOffice(t, `
		const states = [];
		const history = elements["transfer-history"];
		const report = () => states.push(state.agent + " " + state.observation + (history.open ? " open" : " closed"));
		for (const view of [data.a1, data.a2]) view.agents = [];
		for (const position of [2n, 1n]) {
			replayAt(null);
			await settle();
			selectAgent("worker");
			state.observation = null;
			openObservation("2", "desk");
			report();
			replayAt(position);
			await settle();
			report();
		}
		return states;
	`, []string{"worker 2 open", "null 2 open", "worker 2 open", "null null closed"})
}

func TestTruncatedViewDoesNotDenyARecordedParent(t *testing.T) {
	requireOffice(t, `
		const view = data.a10;
		const cut = { ...view, activity: view.activity.slice(5) };
		return [view, { ...cut, activityTruncated: true }, cut].map((view) => {
			state.view = view;
			state.session = view.session;
			state.model = snapshotModel(view);
			const agent = state.model.agents.get("worker");
			const node = Object.assign(createAgent("worker"), { relation: {} });
			updateAgent(node, { agent, depth: 0, guides: [], children: 0, last: true });
			renderContext(agent);
			return elements["agent-parent"].textContent + (node.relation.hidden ? ", hidden" : "");
		});
	`, []string{"Session dispatch, hidden", "Parent not in this view, hidden", "Parent not recorded"})
}
