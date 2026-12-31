package replay

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestReplayBeforeFirstSequence(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "launch", Kind: AgentStarted, AgentID: "root"},
	})
	assertSnapshot(t, log.At(0), Snapshot{})
}

func TestReplayBoundaryAndParallelIdentity(t *testing.T) {
	events := []Event{
		{Sequence: 1, ID: "main", Kind: AgentStarted, AgentID: "root", Role: "coordinator"},
		{Sequence: 2, ID: "launch-a", Kind: AgentStarted, AgentID: "a", Role: "coder", ParentID: "root"},
		{Sequence: 3, ID: "launch-b", Kind: AgentStarted, AgentID: "b", Role: "coder"},
		{Sequence: 4, ID: "stop", Kind: AgentStopped, AgentID: "a"},
		{Sequence: 5, ID: "finish", Kind: AgentCompleted, AgentID: "b"},
	}
	root := Agent{ID: "root", Role: "coordinator", Status: Started, StartObserved: true}
	a := Agent{ID: "a", Role: "coder", ParentID: "root", Status: Started, StartObserved: true}
	b := Agent{ID: "b", Role: "coder", Status: Started, StartObserved: true}
	parallel := Snapshot{Agents: []Agent{a, b, root}}
	a.Status = Stopped
	b.Status = Completed
	finished := Snapshot{Agents: []Agent{a, b, root}}

	log := newLog(t, events)
	first := log.At(3)
	assertSnapshot(t, first, parallel)
	assertSnapshot(t, log.At(5), finished)

	// Each snapshot owns its result, and later edits to the input cannot rewrite history.
	if len(first.Agents) > 0 {
		first.Agents[0] = Agent{}
	}
	slices.Reverse(events)
	reversed := newLog(t, events)
	events[0] = Event{}
	for _, check := range []struct {
		name string
		at   uint64
		want Snapshot
	}{
		{"parallel", 3, parallel},
		{"finished", 5, finished},
	} {
		t.Run(check.name, func(t *testing.T) {
			t.Parallel()
			assertSnapshot(t, log.At(check.at), check.want)
			assertSnapshot(t, reversed.At(check.at), check.want)
		})
	}
}

func TestReplayDeduplicatesAcrossSequences(t *testing.T) {
	start := Event{Sequence: 1, ID: "launch-a", Kind: AgentStarted, AgentID: "a", Role: "coder"}
	repeated := start
	repeated.Sequence = 4
	log := newLog(t, []Event{
		repeated,
		start,
		start,
		{Sequence: 2, ID: "launch-b", Kind: AgentStarted, AgentID: "b", Role: "coder"},
		{Sequence: 3, ID: "stop", Kind: AgentStopped, AgentID: "a"},
	})
	assertSnapshot(t, log.At(4), Snapshot{Agents: []Agent{
		{ID: "a", Role: "coder", Status: Stopped, StartObserved: true},
		{ID: "b", Role: "coder", Status: Started, StartObserved: true},
	}})
}

func TestReplayWithholdsConflictingEventIdentityWithinBoundary(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 2, ID: "shared-id", Kind: AgentCompleted, AgentID: "agent-b"},
		{Sequence: 1, ID: "shared-id", Kind: AgentStarted, AgentID: "agent-a"},
		{Sequence: 3, ID: "other", Kind: AgentStarted, AgentID: "agent-c"},
	})
	assertSnapshot(t, log.At(1), Snapshot{Agents: []Agent{{ID: "agent-a", Status: Started, StartObserved: true}}})
	assertSnapshot(t, log.At(3), Snapshot{
		Agents: []Agent{{ID: "agent-c", Status: Started, StartObserved: true}},
		Issues: []Issue{
			{Kind: ConflictingEventID, From: 1, Through: 1, EventID: "shared-id", AgentID: "agent-a"},
			{Kind: ConflictingEventID, From: 2, Through: 2, EventID: "shared-id", AgentID: "agent-b"},
		},
	})
}

func TestReplayDetectsIdentityConflictsAtAmbiguousPositions(t *testing.T) {
	started := Agent{ID: "a", Status: Started, StartObserved: true}
	completed := Agent{ID: "a", Status: Completed, StartObserved: true}
	for _, test := range []struct {
		name       string
		events     []Event
		conflictAt uint64
		before     Snapshot
		after      Snapshot
	}{
		{
			name: "contradiction in later collision",
			events: []Event{
				{Sequence: 1, ID: "start", Kind: AgentStarted, AgentID: "a"},
				{Sequence: 2, ID: "end", Kind: AgentCompleted, AgentID: "a"},
				{Sequence: 3, ID: "end", Kind: AgentStopped, AgentID: "a"},
				{Sequence: 3, ID: "other", Kind: AgentStarted, AgentID: "b"},
			},
			conflictAt: 3,
			before:     Snapshot{Agents: []Agent{completed}},
			after: Snapshot{
				Agents: []Agent{started},
				Issues: []Issue{
					{Kind: ConflictingEventID, From: 2, Through: 2, EventID: "end", AgentID: "a"},
					{Kind: ConflictingSequence, From: 3, Through: 3},
				},
			},
		},
		{
			name: "contradiction in earlier collision",
			events: []Event{
				{Sequence: 1, ID: "shared", Kind: AgentStarted, AgentID: "a"},
				{Sequence: 1, ID: "other", Kind: AgentStarted, AgentID: "b"},
				{Sequence: 2, ID: "shared", Kind: AgentCompleted, AgentID: "a"},
			},
			conflictAt: 2,
			before:     Snapshot{Issues: []Issue{{Kind: ConflictingSequence, From: 1, Through: 1}}},
			after: Snapshot{Issues: []Issue{
				{Kind: ConflictingSequence, From: 1, Through: 1},
				{Kind: ConflictingEventID, From: 2, Through: 2, EventID: "shared", AgentID: "a"},
			}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			log := newLog(t, test.events)
			assertSnapshot(t, log.At(test.conflictAt-1), test.before)
			assertSnapshot(t, log.At(test.conflictAt), test.after)

			slices.Reverse(test.events)
			reversed := newLog(t, test.events)
			assertSnapshot(t, reversed.At(test.conflictAt), test.after)
			assertSnapshot(t, reversed.At(test.conflictAt-1), test.before)
		})
	}
}

func TestReplayWithholdsConflictingSequenceAndAcceptsIndependentRepeat(t *testing.T) {
	events := []Event{
		{Sequence: 1, ID: "launch-a", Kind: AgentStarted, AgentID: "a"},
		{Sequence: 1, ID: "launch-b", Kind: AgentStarted, AgentID: "b"},
		{Sequence: 2, ID: "launch-a", Kind: AgentStarted, AgentID: "a"},
	}
	log := newLog(t, events)
	assertSnapshot(t, log.At(1), Snapshot{Issues: []Issue{{Kind: ConflictingSequence, From: 1, Through: 1}}})
	want := Snapshot{
		Agents: []Agent{{ID: "a", Status: Started, StartObserved: true}},
		Issues: []Issue{{Kind: ConflictingSequence, From: 1, Through: 1}},
	}
	assertSnapshot(t, log.At(2), want)
	slices.Reverse(events)
	assertSnapshot(t, newLog(t, events).At(2), want)
}

func TestReplayReportsMissingAndUnknownObservations(t *testing.T) {
	log := newLog(t, []Event{
		// A synthetic unrecognized kind cannot trigger a tool or affect the agent.
		{Sequence: 3, ID: "tool-hook", Kind: Kind(255), AgentID: "tool"},
		{Sequence: 4, Kind: AgentStarted, AgentID: "unidentified-event"},
		{Sequence: 5, ID: "unidentified-agent", Kind: AgentStarted},
		{Sequence: 6, ID: "stopped", Kind: AgentStopped, AgentID: "partial"},
	})
	want := Snapshot{
		Agents: []Agent{{ID: "partial", Status: Stopped}},
		Issues: []Issue{
			{Kind: MissingSequence, From: 1, Through: 2},
			{Kind: UnknownKind, From: 3, Through: 3, EventID: "tool-hook", AgentID: "tool"},
			{Kind: MissingEventID, From: 4, Through: 4, AgentID: "unidentified-event"},
			{Kind: MissingAgentID, From: 5, Through: 5, EventID: "unidentified-agent"},
			{Kind: MissingSequence, From: 7, Through: math.MaxUint64},
		},
	}
	snapshot := log.At(math.MaxUint64)
	assertSnapshot(t, snapshot, want)
	if len(snapshot.Issues) > 0 {
		snapshot.Issues[0] = Issue{}
	}
	assertSnapshot(t, log.At(math.MaxUint64), want)
}

func TestReplayReportsOnlyExplicitParentLinks(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "one", Kind: AgentStarted, AgentID: "child", ParentID: "parent"},
		{Sequence: 2, ID: "two", Kind: AgentStarted, AgentID: "unrelated"},
		{Sequence: 3, ID: "three", Kind: AgentStarted, AgentID: "parent"},
	})
	child := Agent{ID: "child", ParentID: "parent", Status: Started, StartObserved: true}
	unrelated := Agent{ID: "unrelated", Status: Started, StartObserved: true}
	assertSnapshot(t, log.At(2), Snapshot{
		Agents: []Agent{child, unrelated},
		Issues: []Issue{{Kind: UnknownParent, From: 1, Through: 1, EventID: "one", AgentID: "child"}},
	})
	assertSnapshot(t, log.At(3), Snapshot{Agents: []Agent{
		child,
		{ID: "parent", Status: Started, StartObserved: true},
		unrelated,
	}})
}

func TestReplayLinksAgentsWithoutInventingLifecycle(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "dispatch-early", Kind: AgentLinked, AgentID: "early", ParentID: "parent"},
		{Sequence: 2, ID: "parent-start", Kind: AgentStarted, AgentID: "parent"},
		{Sequence: 3, ID: "early-start", Kind: AgentStarted, AgentID: "early"},
		{Sequence: 4, ID: "late-start", Kind: AgentStarted, AgentID: "late"},
		{Sequence: 5, ID: "dispatch-late", Kind: AgentLinked, AgentID: "late", ParentID: "parent"},
		{Sequence: 6, ID: "late-complete", Kind: AgentCompleted, AgentID: "late"},
		{Sequence: 7, ID: "dispatch-confirmed", Kind: AgentLinked, AgentID: "late", ParentID: "parent"},
		{Sequence: 8, ID: "root-dispatch", Kind: AgentLinked, AgentID: "root-child"},
	})
	early := Agent{ID: "early", ParentID: "parent"}
	missingParent := Snapshot{
		Agents: []Agent{early},
		Issues: []Issue{{Kind: UnknownParent, From: 1, Through: 1, EventID: "dispatch-early", AgentID: "early"}},
	}
	parent := Agent{ID: "parent", Status: Started, StartObserved: true}
	assertSnapshot(t, log.At(1), missingParent)
	assertSnapshot(t, log.At(2), Snapshot{Agents: []Agent{early, parent}})

	early.Status = Started
	early.StartObserved = true
	late := Agent{ID: "late", Status: Started, StartObserved: true}
	assertSnapshot(t, log.At(4), Snapshot{Agents: []Agent{early, late, parent}})
	late.ParentID = "parent"
	assertSnapshot(t, log.At(5), Snapshot{Agents: []Agent{early, late, parent}})
	late.Status = Completed
	assertSnapshot(t, log.At(7), Snapshot{Agents: []Agent{early, late, parent}})
	assertSnapshot(t, log.At(8), Snapshot{Agents: []Agent{early, late, parent, {ID: "root-child"}}})

	assertSnapshot(t, log.At(1), missingParent)
}

func TestReplayReportsConflictingDispatchLink(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "parent-start", Kind: AgentStarted, AgentID: "original"},
		{Sequence: 2, ID: "other-start", Kind: AgentStarted, AgentID: "other"},
		{Sequence: 3, ID: "child-start", Kind: AgentStarted, AgentID: "child", ParentID: "original"},
		{Sequence: 4, ID: "dispatch", Kind: AgentLinked, AgentID: "child", ParentID: "other"},
	})
	assertSnapshot(t, log.At(4), Snapshot{
		Agents: []Agent{
			{ID: "child", Status: Started, StartObserved: true},
			{ID: "original", Status: Started, StartObserved: true},
			{ID: "other", Status: Started, StartObserved: true},
		},
		Issues: []Issue{{Kind: ConflictingParent, From: 4, Through: 4, EventID: "dispatch", AgentID: "child"}},
	})
}

func TestReplayReportsCyclicDispatchLinks(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "one", Kind: AgentLinked, AgentID: "a", ParentID: "b"},
		{Sequence: 2, ID: "two", Kind: AgentLinked, AgentID: "b", ParentID: "a"},
	})
	assertSnapshot(t, log.At(2), Snapshot{
		Agents: []Agent{{ID: "a"}, {ID: "b"}},
		Issues: []Issue{
			{Kind: CyclicParent, From: 1, Through: 1, EventID: "one", AgentID: "a"},
			{Kind: CyclicParent, From: 2, Through: 2, EventID: "two", AgentID: "b"},
		},
	})
}

func TestReplayTracksTurnStopsAndExplicitCompletion(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "start-first", Kind: AgentStarted, AgentID: "a"},
		{Sequence: 2, ID: "stop-first", Kind: AgentStopped, AgentID: "a"},
		{Sequence: 3, ID: "start-follow-up", Kind: AgentStarted, AgentID: "a"},
		{Sequence: 4, ID: "stop-follow-up", Kind: AgentStopped, AgentID: "a"},
		{Sequence: 5, ID: "complete", Kind: AgentCompleted, AgentID: "a"},
		{Sequence: 6, ID: "confirm-complete", Kind: AgentCompleted, AgentID: "a"},
		{Sequence: 7, ID: "stop-after-complete", Kind: AgentStopped, AgentID: "a"},
		{Sequence: 8, ID: "repeat-complete", Kind: AgentCompleted, AgentID: "a"},
		{Sequence: 9, ID: "resume-after-complete", Kind: AgentStarted, AgentID: "a"},
	})
	for index, status := range []Status{Started, Stopped, Started, Stopped, Completed, Completed, Completed, Completed, Started} {
		assertSnapshot(t, log.At(uint64(index+1)), Snapshot{
			Agents: []Agent{{ID: "a", Status: status, StartObserved: true}},
		})
	}
	assertSnapshot(t, log.At(2), Snapshot{
		Agents: []Agent{{ID: "a", Status: Stopped, StartObserved: true}},
	})
}

func TestReplayInterruptsOnlyKnownStartedAgents(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "unknown", Kind: AgentInterrupted, AgentID: "b"},
		{Sequence: 2, ID: "start", Kind: AgentStarted, AgentID: "a"},
		{Sequence: 3, ID: "interrupt", Kind: AgentInterrupted, AgentID: "a"},
		{Sequence: 4, ID: "active", Kind: AgentActive, AgentID: "a"},
		{Sequence: 5, ID: "stop", Kind: AgentStopped, AgentID: "a"},
		{Sequence: 6, ID: "late-interrupt", Kind: AgentInterrupted, AgentID: "a"},
		{Sequence: 7, ID: "next-turn", Kind: AgentActive, AgentID: "a"},
	})
	assertSnapshot(t, log.At(1), Snapshot{})
	for index, status := range []Status{Started, Interrupted, Started, Stopped, Stopped, Started} {
		assertSnapshot(t, log.At(uint64(index+2)), Snapshot{
			Agents: []Agent{{ID: "a", Status: status, StartObserved: true}},
		})
	}
	moved := newLog(t, []Event{{Sequence: 1, ID: "active", Kind: AgentActive, AgentID: "a", Role: "coder"}})
	assertSnapshot(t, moved.At(1), Snapshot{Agents: []Agent{{ID: "a", Role: "coder", Status: Started}}})
}

func TestReplayReportsContradictoryMetadataAndOutcome(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "root-a", Kind: AgentStarted, AgentID: "a"},
		{Sequence: 2, ID: "root-b", Kind: AgentStarted, AgentID: "b"},
		{Sequence: 3, ID: "start", Kind: AgentStarted, AgentID: "child", Role: "coder", ParentID: "a"},
		{Sequence: 4, ID: "stop", Kind: AgentStopped, AgentID: "child"},
		{Sequence: 5, ID: "done", Kind: AgentCompleted, AgentID: "child", Role: "reviewer", ParentID: "b"},
		{Sequence: 6, ID: "later", Kind: AgentStarted, AgentID: "child", Role: "coder", ParentID: "a"},
	})
	assertSnapshot(t, log.At(6), Snapshot{
		Agents: []Agent{
			{ID: "a", Status: Started, StartObserved: true},
			{ID: "b", Status: Started, StartObserved: true},
			{ID: "child", Status: Started, StartObserved: true},
		},
		Issues: []Issue{
			{Kind: ConflictingRole, From: 5, Through: 5, EventID: "done", AgentID: "child"},
			{Kind: ConflictingParent, From: 5, Through: 5, EventID: "done", AgentID: "child"},
		},
	})
}

func TestReplayReportsCyclicParentLinks(t *testing.T) {
	log := newLog(t, []Event{
		{Sequence: 1, ID: "one", Kind: AgentStarted, AgentID: "a", ParentID: "b"},
		{Sequence: 2, ID: "two", Kind: AgentStarted, AgentID: "b", ParentID: "a"},
		{Sequence: 3, ID: "three", Kind: AgentStarted, AgentID: "c", ParentID: "a"},
	})
	assertSnapshot(t, log.At(3), Snapshot{
		Agents: []Agent{
			{ID: "a", Status: Started, StartObserved: true},
			{ID: "b", Status: Started, StartObserved: true},
			{ID: "c", ParentID: "a", Status: Started, StartObserved: true},
		},
		Issues: []Issue{
			{Kind: CyclicParent, From: 1, Through: 1, EventID: "one", AgentID: "a"},
			{Kind: CyclicParent, From: 2, Through: 2, EventID: "two", AgentID: "b"},
		},
	})
}

func TestReplayRejectsUnpositionedEvent(t *testing.T) {
	if _, err := New([]Event{{ID: "unpositioned", Kind: AgentStarted, AgentID: "a"}}); err == nil {
		t.Fatal("New accepted an event at reserved sequence zero")
	}
}

func newLog(t *testing.T, events []Event) Log {
	t.Helper()
	log, err := New(events)
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func assertSnapshot(t *testing.T, got, want Snapshot) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("snapshot = %+v, want %+v", got, want)
	}
}
