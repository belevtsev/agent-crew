// Package replay reduces synthetic, sequenced observations to historical snapshots.
package replay

import (
	"cmp"
	"errors"
	"slices"
	"sort"
)

type Kind uint8

const (
	AgentStarted Kind = iota + 1
	AgentStopped
	AgentCompleted
	AgentLinked // Records the observed child and any explicit parent.
	AgentInterrupted
	AgentActive // Work was observed without its own start.
)

// Event describes one observation. The caller supplies each sequence position
// and each ID only once. The recording database enforces both.
type Event struct {
	Sequence uint64
	ID       string
	Kind     Kind
	AgentID  string
	Role     string
	ParentID string
}

type Status uint8

const (
	Started   Status = iota + 1
	Stopped          // A turn stopped. The agent may resume or complete.
	Completed        // An explicit completion was observed. The agent may resume.
	Conflicting
	Interrupted    // The caller stopped the agent before it finished.
	EndNotObserved // The session ended while the agent was still started.
)

// Agent describes the available lifecycle evidence for an observed agent.
// Empty role and parent fields indicate unavailable metadata. Issues
// distinguish absence from conflicts.
type Agent struct {
	ID            string
	Role          string
	ParentID      string
	Status        Status
	StartObserved bool
}

// IssueKind orders the issues at one position, so its values must not move. The
// first three are no longer reported.
type IssueKind uint8

const (
	MissingSequence IssueKind = iota + 1
	ConflictingSequence
	ConflictingEventID
	MissingEventID
	MissingAgentID
	UnknownKind
	UnknownParent
	ConflictingRole
	ConflictingParent
	ConflictingStatus
	CyclicParent
)

// Issue identifies uncertainty at one sequence position. From and Through are equal.
type Issue struct {
	Kind    IssueKind
	From    uint64
	Through uint64
	EventID string
	AgentID string
}

type Snapshot struct {
	Agents []Agent
	Issues []Issue
}

// Log owns an immutable copy of the input observations. Its zero value is empty.
type Log struct {
	events []Event
}

// New builds a log from events in any order. Sequence zero is the point before
// any observations and cannot hold an event.
func New(events []Event) (Log, error) {
	for _, event := range events {
		if event.Sequence == 0 {
			return Log{}, errors.New("replay: sequence zero is reserved")
		}
	}

	owned := slices.Clone(events)
	slices.SortFunc(owned, func(a, b Event) int {
		return cmp.Compare(a.Sequence, b.Sequence)
	})
	return Log{events: owned}, nil
}

// At returns an independent snapshot through the inclusive sequence boundary.
// It uses only input at or before that boundary and can be called concurrently.
func (log Log) At(through uint64) Snapshot {
	end := sort.Search(len(log.events), func(i int) bool {
		return log.events[i].Sequence > through
	})
	r := reduction{agents: make(map[string]*agentState)}
	for _, event := range log.events[:end] {
		if event.ID == "" {
			r.report(MissingEventID, event)
			continue
		}
		r.apply(event)
	}
	return r.snapshot()
}

type agentState struct {
	Agent
	parentObservation Event
	roleConflicting   bool
	parentConflicting bool
}

type reduction struct {
	agents map[string]*agentState
	issues []Issue
}

func (r *reduction) report(kind IssueKind, event Event) {
	r.issues = append(r.issues, Issue{
		Kind: kind, From: event.Sequence, Through: event.Sequence, EventID: event.ID, AgentID: event.AgentID,
	})
}

func (r *reduction) apply(event Event) {
	if event.AgentID == "" {
		r.report(MissingAgentID, event)
		return
	}

	var status Status
	switch event.Kind {
	case AgentStarted:
		status = Started
	case AgentStopped:
		status = Stopped
	case AgentCompleted:
		status = Completed
	case AgentInterrupted:
		// Only an agent that is still running can be interrupted.
		if agent := r.agents[event.AgentID]; agent != nil && agent.Status == Started {
			agent.Status = Interrupted
		}
		return
	case AgentActive:
		status = Started
	case AgentLinked:
		// A link can establish identity and parent metadata before any lifecycle observation.
	default:
		r.report(UnknownKind, event)
		return
	}

	agent := r.agents[event.AgentID]
	if agent == nil {
		agent = &agentState{Agent: Agent{ID: event.AgentID}}
		r.agents[event.AgentID] = agent
	}
	if event.Role != "" && !agent.roleConflicting {
		switch {
		case agent.Role == "":
			agent.Role = event.Role
		case event.Role != agent.Role:
			agent.Role = ""
			agent.roleConflicting = true
			r.report(ConflictingRole, event)
		}
	}
	if event.ParentID != "" && !agent.parentConflicting {
		switch {
		case agent.ParentID == "":
			agent.ParentID = event.ParentID
			agent.parentObservation = event
		case event.ParentID != agent.ParentID:
			agent.ParentID = ""
			agent.parentConflicting = true
			r.report(ConflictingParent, event)
		}
	}
	if status == 0 {
		return
	}
	if event.Kind == AgentStarted {
		agent.StartObserved = true
	}
	// Completion includes the stop of the same run, in either order.
	if status == Stopped && agent.Status == Completed {
		return
	}
	agent.Status = status
}

func (r *reduction) snapshot() Snapshot {
	r.checkParents()
	snapshot := Snapshot{Issues: r.issues}
	for _, agent := range r.agents {
		snapshot.Agents = append(snapshot.Agents, agent.Agent)
	}
	slices.SortFunc(snapshot.Agents, func(a, b Agent) int {
		return cmp.Compare(a.ID, b.ID)
	})
	slices.SortFunc(snapshot.Issues, func(a, b Issue) int {
		if bySequence := cmp.Compare(a.From, b.From); bySequence != 0 {
			return bySequence
		}
		return cmp.Compare(a.Kind, b.Kind)
	})
	return snapshot
}

func (r *reduction) checkParents() {
	const (
		visiting = 1
		visited  = 2
	)
	marks := make(map[*agentState]uint8)
	var path []*agentState
	for _, agent := range r.agents {
		current := agent
		for current != nil && marks[current] == 0 {
			marks[current] = visiting
			path = append(path, current)
			parent := r.agents[current.ParentID]
			if current.ParentID != "" && parent == nil {
				r.report(UnknownParent, current.parentObservation)
			}
			current = parent
		}

		// An agent visited on this walk begins a cycle. Withhold its edges
		// and keep links into those agents from outside the cycle.
		if current != nil && marks[current] == visiting {
			member := current
			for {
				r.report(CyclicParent, member.parentObservation)
				next := r.agents[member.ParentID]
				member.ParentID = ""
				if next == current {
					break
				}
				member = next
			}
		}
		for _, seen := range path {
			marks[seen] = visited
		}
		path = path[:0]
	}
}
