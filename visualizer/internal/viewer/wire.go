package viewer

import (
	"strconv"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

// Decimal strings keep replay positions exact in the browser.
type sessionData struct {
	ID           string     `json:"id"`
	Project      string     `json:"project"`
	Client       string     `json:"client"`
	StartedAt    time.Time  `json:"startedAt"`
	LastActivity *time.Time `json:"lastActivity"`
	Through      string     `json:"through"`
	Ended        bool       `json:"ended"`
}

type agentData struct {
	ID            string `json:"id"`
	Role          string `json:"role"`
	Parent        string `json:"parent"`
	Status        string `json:"status"`
	StartObserved bool   `json:"startObserved"`
	Model         string `json:"model,omitempty"`
	Effort        string `json:"effort,omitempty"`
	EffortPreset  bool   `json:"effortPreset,omitempty"`
	ActionIcon    string `json:"actionIcon,omitempty"`
	ActionPhase   string `json:"actionPhase,omitempty"`
	Ordinal       int    `json:"ordinal,omitempty"`
}

type issueData struct {
	Kind    string `json:"kind"`
	From    string `json:"from"`
	Through string `json:"through"`
	Agent   string `json:"agent,omitempty"`
}

type activityData struct {
	Sequence  string    `json:"sequence"`
	At        time.Time `json:"at"`
	Kind      string    `json:"kind"`
	Actor     string    `json:"actor,omitempty"`
	Parent    string    `json:"parent,omitempty"`
	Target    string    `json:"target,omitempty"`
	Role      string    `json:"role,omitempty"`
	Tool      string    `json:"tool,omitempty"`
	ToolPhase string    `json:"toolPhase,omitempty"`
	Text      string    `json:"text,omitempty"`
}

type viewData struct {
	ActivityTruncated bool            `json:"activityTruncated,omitempty"`
	RecordedTokens    string          `json:"recordedTokens,omitempty"`
	Session           sessionData     `json:"session"`
	Through           string          `json:"through"`
	Agents            []agentData     `json:"agents"`
	Issues            []issueData     `json:"issues"`
	Activity          []activityData  `json:"activity"`
	Plan              *recording.Plan `json:"plan,omitempty"`
}

func sessionFrom(summary recording.Summary) sessionData {
	var lastActivity *time.Time
	if !summary.LastActivity.IsZero() {
		lastActivity = &summary.LastActivity
	}
	return sessionData{
		ID: summary.ID, Project: summary.Project, Client: string(summary.Client), StartedAt: summary.StartedAt,
		LastActivity: lastActivity, Through: sequence(summary.Through), Ended: summary.Ended,
	}
}

func viewFrom(view recording.View) viewData {
	result := viewData{
		Session: sessionFrom(view.Session), Through: sequence(view.Through), RecordedTokens: view.RecordedTokens, Plan: view.Plan,
		Agents: make([]agentData, 0, len(view.Snapshot.Agents)), Issues: make([]issueData, 0, len(view.Snapshot.Issues)),
		Activity: make([]activityData, 0, len(view.Activity)),
	}
	for _, issue := range view.Snapshot.Issues {
		result.Issues = append(result.Issues, issueData{
			Kind: issueLabel(issue.Kind), From: sequence(issue.From), Through: sequence(issue.Through), Agent: issue.AgentID,
		})
	}
	latest := make(map[string]recording.Activity)
	var lastKind string
	for _, item := range view.Activity {
		if item.Hidden() {
			continue
		}
		if item.Sequence <= view.Through {
			if item.Kind == string(recording.SessionEnd) || item.Kind == string(recording.Resume) {
				clear(latest)
			}
			lastKind = item.Kind
			if item.Actor != "" {
				latest[item.Actor] = item
			}
		}
		result.Activity = append(result.Activity, activityData{
			Sequence: sequence(item.Sequence), At: item.At, Kind: item.Kind, Actor: item.Actor, Parent: item.Parent,
			Target: item.Target, Role: item.Role, Tool: item.Tool, ToolPhase: item.ToolPhase, Text: item.Text,
		})
	}
	ended := (view.Session.Ended && view.Through >= view.Session.Through) || lastKind == string(recording.SessionEnd)
	for _, agent := range view.Snapshot.Agents {
		settings := view.AgentSettings(agent)
		icon, phase := OfficeActivityBadge(agent, latest[agent.ID], ended)
		result.Agents = append(result.Agents, agentData{
			ID: agent.ID, Role: agent.Role, Parent: agent.ParentID, Status: agentStatus(agent.Status), StartObserved: agent.StartObserved,
			Model: settings.Model, Effort: settings.Effort, EffortPreset: settings.EffortPreset, ActionIcon: icon, ActionPhase: phase,
		})
	}
	return result
}

// OfficeActivityBadge turns the worker's latest owned event at the cursor into a
// known icon and phase. Empty strings leave the worker without an activity badge.
func OfficeActivityBadge(agent replay.Agent, latest recording.Activity, sessionEnded bool) (icon, phase string) {
	if sessionEnded || agent.Status != replay.Started || agent.ID == "" || latest.Actor != agent.ID {
		return "", ""
	}
	if _, knownRole := loadOfficeDesign().Roles[agent.Role]; !knownRole {
		return "", ""
	}
	switch recording.Kind(latest.Kind) {
	case recording.Start:
		if agent.StartObserved {
			return "working", "working"
		}
	case recording.Dispatch, recording.Handoff:
		return "transfer", "sent"
	case recording.Tool:
		switch latest.Tool {
		case "search", "file", "shell", "web":
			switch latest.ToolPhase {
			case "before":
				return latest.Tool, "working"
			case "after":
				return latest.Tool, "result"
			case "failure":
				return latest.Tool, "failure"
			}
		}
	}
	return "", ""
}

// truncate leaves a suffix of the activity in the view.
func (view *viewData) truncate(activity []activityData) {
	if !view.ActivityTruncated {
		view.ActivityTruncated = true
		view.preserveAgentOrdinals()
	}
	view.Activity = activity
}

// Keep characters and duplicate role labels in encounter order when earlier
// events are outside the returned suffix.
func (view *viewData) preserveAgentOrdinals() {
	ordinals := make(map[string]int)
	remember := func(id string) {
		if id != "" && ordinals[id] == 0 {
			ordinals[id] = len(ordinals) + 1
		}
	}
	for _, item := range view.Activity {
		remember(item.Actor)
		remember(item.Target)
		remember(item.Parent)
	}
	for i := range view.Agents {
		agent := &view.Agents[i]
		remember(agent.ID)
		agent.Ordinal = ordinals[agent.ID]
	}
}

func sequence(value uint64) string { return strconv.FormatUint(value, 10) }

func agentStatus(status replay.Status) string {
	switch status {
	case replay.Started:
		return "started"
	case replay.Stopped:
		return "stopped"
	case replay.Completed:
		return "completed"
	case replay.Conflicting:
		return "conflicting"
	case replay.Interrupted:
		return "interrupted"
	case replay.EndNotObserved:
		return "end_not_observed"
	default:
		return "unknown"
	}
}

func issueLabel(kind replay.IssueKind) string {
	switch kind {
	case replay.MissingSequence:
		return "Missing observations"
	case replay.ConflictingSequence:
		return "Conflicting observations"
	case replay.ConflictingEventID:
		return "Conflicting event identity"
	case replay.MissingEventID:
		return "Missing event identity"
	case replay.MissingAgentID:
		return "Missing agent identity"
	case replay.UnknownKind:
		return "Unknown observation kind"
	case replay.UnknownParent:
		return "Parent not observed"
	case replay.ConflictingRole:
		return "Conflicting agent roles"
	case replay.ConflictingParent:
		return "Conflicting agent parents"
	case replay.ConflictingStatus:
		return "Conflicting agent status"
	case replay.CyclicParent:
		return "Cyclic parent links"
	default:
		return "Unclassified observation"
	}
}
