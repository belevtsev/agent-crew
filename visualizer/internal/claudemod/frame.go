package claudemod

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/viewer"
)

type Frame struct {
	// Notice says which recording is shown if it is not the current session.
	Notice string     `json:"notice,omitempty"`
	Text   string     `json:"text"`
	PNG    []byte     `json:"png"`
	Plan   *planFrame `json:"plan,omitempty"`
}

type planFrame struct {
	Revision uint64   `json:"revision"`
	Progress string   `json:"progress"`
	Current  string   `json:"current,omitempty"`
	Next     string   `json:"next,omitempty"`
	Steps    []string `json:"steps"`

	completed int
}

// BuildFrame renders the current Claude recording, or else the newest one, using
// labels and activity metadata. Session and actor identifiers stay internal.
// The token identifies what is shown. The frame is nil if it was already seen.
func BuildFrame(ctx context.Context, reader recording.Reader, current, seen string) (*Frame, string, error) {
	sessions, err := reader.List(ctx)
	if err != nil {
		return nil, "", err
	}
	var candidates []recording.Summary
	for _, session := range sessions {
		if session.Client != recording.Claude {
			continue
		}
		if session.ID == current {
			candidates = slices.Insert(candidates, 0, session)
		} else {
			candidates = append(candidates, session)
		}
	}
	for _, session := range append(candidates, recording.Summary{}) {
		token := viewToken(session, current)
		if token == seen {
			return nil, token, nil
		}
		var view recording.View
		if session.ID != "" {
			view, err = reader.Read(ctx, session.ID, nil)
			if errors.Is(err, recording.ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, "", err
			}
		}
		frame, err := renderOffice(view)
		if err != nil {
			return nil, "", err
		}
		if session.ID != "" && session.ID != current {
			frame.Notice = "Showing the recording started " + session.StartedAt.Local().Format("Jan 2, 15:04") + "."
		}
		return &frame, token, nil
	}
	return nil, "", recording.ErrNotFound
}

func viewToken(session recording.Summary, current string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s %d %t %t", session.ID, session.Through, session.Ended, session.ID == current))
	return hex.EncodeToString(sum[:8])
}

var roleLabels = map[string]string{
	"architect": "Architect", "coder": "Coder", "coder_pro": "Coder Pro", "context_explorer": "Context Explorer",
	"debugger": "Debugger", "diagram_writer": "Diagram Writer", "docs_writer": "Docs Writer",
	"github": "GitHub", "jira": "Jira", "jira_writer": "Jira Writer", "lookup": "Lookup",
	"reviewer": "Reviewer", "risk_reviewer": "Risk Reviewer", "verifier": "Verifier",
}

type officeWorker struct {
	replay.Agent
	ordinal int
}

func observedWorkers(view recording.View) []officeWorker {
	eligible := make(map[string]replay.Agent)
	for _, agent := range view.Snapshot.Agents {
		if roleLabels[agent.Role] != "" && statusLabel(agent.Status) != "" {
			eligible[agent.ID] = agent
		}
	}
	workers := make([]officeWorker, 0, len(eligible))
	remember := func(id string) {
		if agent, known := eligible[id]; known {
			workers = append(workers, officeWorker{Agent: agent, ordinal: len(workers) + 1})
			delete(eligible, id)
		}
	}
	// Match the browser office's encounter order, counting only eligible workers.
	for _, activity := range view.Activity {
		remember(activity.Actor)
		remember(activity.Target)
		remember(activity.Parent)
	}
	for _, agent := range view.Snapshot.Agents {
		remember(agent.ID)
	}
	return workers
}

type officeActivity struct {
	last   map[string]string
	own    map[string]recording.Activity
	recent map[string]int
	latest string
}

func summarizeOfficeActivity(activity []recording.Activity, workers []officeWorker) officeActivity {
	eligible := map[string]bool{"": true}
	for _, worker := range workers {
		eligible[worker.ID] = true
	}
	result := officeActivity{
		last: make(map[string]string), own: make(map[string]recording.Activity), recent: make(map[string]int),
	}
	for i, item := range activity {
		kind := recording.Kind(item.Kind)
		if kind == recording.SessionEnd || kind == recording.Resume {
			clear(result.own)
		} else if item.Actor != "" && eligible[item.Actor] && !item.Hidden() {
			result.own[item.Actor] = item
		}
		if !eligible[item.Actor] || !eligible[item.Target] {
			continue
		}
		label := actionLabel(kind, item)
		if label == "" {
			continue
		}
		result.latest = label
		result.last[item.Actor] = label
		result.recent[item.Actor], result.recent[item.Target] = i+1, i+1
		if item.Target == "" || item.Actor == item.Target {
			continue
		}
		switch kind {
		case recording.Handoff:
			result.last[item.Actor] = "Handoff sent"
			result.last[item.Target] = "Handoff received"
		case recording.Dispatch:
			result.last[item.Target] = "Assignment received"
		case recording.Interrupted:
			result.last[item.Actor] = "Interrupt sent"
			result.last[item.Target] = "Interrupt received"
		}
	}
	return result
}

type stationNote struct {
	label    string
	y, scale int
}

type workerCard struct {
	seat     station
	settings []string
	notes    []stationNote
}

func newWorkerCard(location [2]int, worker officeWorker, settings recording.AgentSettings) workerCard {
	card := workerCard{seat: newStation(location, roleLabels[worker.Role], statusLabel(worker.Status))}
	if settings.Model != "" {
		card.settings = append(card.settings, pixelModelName(settings.Model))
	}
	if settings.Effort != "" {
		label := "Effort "
		if settings.EffortPreset {
			label = "Preset "
		}
		card.settings = append(card.settings, label+settings.Effort)
	}

	// Keep the original five seats and their sight lines. Full labels remain
	// available in the text view if they cannot fit on the illustrated desk.
	const tagWidth, tagPadding = 188, 14
	y := card.seat.tag.Max.Y
	for _, label := range card.settings {
		width := len(label) * 4
		scale := 2
		if width*scale+tagPadding > tagWidth {
			scale = 1
		}
		if width*scale+tagPadding > tagWidth || y+5*scale+4 >= roomHeight {
			continue
		}
		half := max(card.seat.tag.Dx(), width*scale+tagPadding) / 2
		card.seat.tag.Min.X = card.seat.point.X - half
		card.seat.tag.Max.X = card.seat.point.X + half
		card.notes = append(card.notes, stationNote{label: label, y: y, scale: scale})
		y += 5*scale + 4
		card.seat.tag.Max.Y = y
	}
	return card
}

func pixelModelName(model string) string {
	name, ok := strings.CutPrefix(model, "claude-")
	parts := strings.SplitN(name, "-", 4)
	if !ok || len(parts) < 3 || parts[0] == "" {
		return model
	}
	label := strings.ToUpper(parts[0][:1]) + parts[0][1:] + " " + parts[1] + "." + parts[2]
	if len(parts) == 4 {
		label += "-" + parts[3]
	}
	return label
}

func renderOffice(view recording.View) (Frame, error) {
	room, err := officeRoom()
	if err != nil {
		return Frame{}, err
	}
	workers := observedWorkers(view)
	locations := viewer.OfficeSeatLocations()
	activity := summarizeOfficeActivity(view.Activity, workers)
	shown := workers
	if len(workers) > len(locations) {
		slices.SortStableFunc(workers, func(a, b officeWorker) int {
			aStarted, bStarted := a.Status == replay.Started, b.Status == replay.Started
			if aStarted && !bStarted {
				return -1
			}
			if bStarted && !aStarted {
				return 1
			}
			return cmp.Compare(activity.recent[b.ID], activity.recent[a.ID])
		})
		shown = workers[:len(locations)]
	}
	const coordinatorTitle = "Coordinator"
	const coordinatorStatus = "Identity not recorded"
	coordinator := newStation(viewer.OfficeCoordinatorLocation(), coordinatorTitle, coordinatorStatus)

	text := "No recorded Claude workflows yet."
	var plan *planFrame
	if view.Session.Client == recording.Claude {
		lines := []string{"Session desk · Coordinator identity not recorded"}
		if view.Session.Ended {
			lines = append(lines, "Recorded session ended")
		}
		if err := paintStation(room, coordinator, viewer.OfficeCoordinator(), coordinatorTitle, coordinatorStatus, shade(0xf7c879)); err != nil {
			return Frame{}, err
		}
		coordinatorAreas := coordinator.occupiedAreas()
		occupied := append(make([]image.Rectangle, 0, 2+3*len(shown)), coordinatorAreas[:]...)
		cards := make([]workerCard, len(shown))
		for i, worker := range shown {
			cards[i] = newWorkerCard(locations[i], worker, view.AgentSettings(worker.Agent))
			areas := cards[i].seat.occupiedAreas()
			occupied = append(occupied, areas[:]...)
		}
		for i, worker := range shown {
			card := cards[i]
			title, status := roleLabels[worker.Role], statusLabel(worker.Status)
			sprite, ok := viewer.OfficeCharacter(worker.Role, worker.ordinal)
			if !ok {
				return Frame{}, errors.New("cannot load an Agent Crew office character")
			}
			ink := shade(0xa3e9f3)
			switch worker.Status {
			case replay.Completed:
				ink = shade(0x9ee6c7)
			case replay.Stopped, replay.Interrupted, replay.EndNotObserved:
				ink = shade(0xcdd7ed)
			}
			if err := paintStation(room, card.seat, sprite, title, status, ink); err != nil {
				return Frame{}, err
			}
			if icon, phase := viewer.OfficeActivityBadge(worker.Agent, activity.own[worker.ID], view.Session.Ended); icon != "" {
				badge, err := paintActivityBadge(room, card.seat, icon, phase, occupied)
				if err != nil {
					return Frame{}, err
				}
				if !badge.Empty() {
					occupied = append(occupied, badge)
				}
			}
			for _, note := range card.notes {
				lettering(room, card.seat.point.X, note.y, note.scale, note.label, shade(0xd3def1))
			}
			line := title + ": " + status
			if last := activity.last[worker.ID]; last != "" {
				line += " · " + last
			}
			lines = append(lines, line)
			if len(card.settings) > 0 {
				lines = append(lines, "  "+strings.Join(card.settings, " · "))
			}
		}
		if remaining := len(workers) - len(shown); remaining == 1 {
			lines = append(lines, "1 more observed agent")
		} else if remaining > 1 {
			lines = append(lines, fmt.Sprintf("%d more observed agents", remaining))
		}
		if activity.latest != "" {
			lines = append(lines, "Last activity: "+activity.latest)
			boardLettering(room, 60, 2, "Last activity", shade(0xa3e9f3))
			scale := 1
			if len(activity.latest) <= 19 {
				scale = 2
			}
			boardLettering(room, 79, scale, activity.latest, shade(0xf0f1fa))
		}
		plan = summarizePlan(view.Plan)
		if plan != nil {
			paintPlanBoard(room, fmt.Sprintf("%d/%d", plan.completed, len(plan.Steps)))
		}
		text = strings.Join(lines, "\n")
	}
	var data bytes.Buffer
	if err := png.Encode(&data, room); err != nil {
		return Frame{}, err
	}
	return Frame{Text: text, PNG: data.Bytes(), Plan: plan}, nil
}

func summarizePlan(plan *recording.Plan) *planFrame {
	if plan == nil || !plan.Valid() {
		return nil
	}
	result := &planFrame{Revision: plan.Revision, Steps: make([]string, 0, len(plan.Steps))}
	current := -1
	for i, step := range plan.Steps {
		label := ""
		switch step.Status {
		case "completed":
			label = "Completed"
			result.completed++
		case "in_progress":
			label = "In progress"
			if current == -1 {
				current, result.Current = i, "Current: "+step.Title
			}
		case "pending":
			label = "Pending"
		case "blocked":
			label = "Blocked"
		case "skipped":
			label = "Skipped"
		default:
			return nil
		}
		result.Steps = append(result.Steps, fmt.Sprintf("%d. %s · %s", i+1, label, step.Title))
	}
	for _, step := range plan.Steps[current+1:] {
		if step.Status == "pending" {
			result.Next = "Next: " + step.Title
			break
		}
	}
	result.Progress = fmt.Sprintf("Coordinator plan · %d/%d completed", result.completed, len(result.Steps))
	return result
}

func statusLabel(status replay.Status) string {
	switch status {
	case replay.Started:
		return "Started"
	case replay.Stopped:
		return "Stopped"
	case replay.Completed:
		return "Completed"
	case replay.Interrupted:
		return "Interrupted"
	case replay.EndNotObserved:
		return "End not observed"
	default:
		return ""
	}
}

func actionLabel(kind recording.Kind, activity recording.Activity) string {
	switch kind {
	case recording.Enroll:
		return "Recording enrolled"
	case recording.Start:
		return "Agent started"
	case recording.Stop:
		return "Agent stopped"
	case recording.Complete:
		return "Agent completed"
	case recording.Dispatch:
		return "Assignment dispatched"
	case recording.Handoff:
		return "Handoff recorded"
	case recording.Interrupted:
		return "Agent interrupted"
	case recording.TurnEnd:
		return "Turn ended"
	case recording.SessionEnd:
		return "Session ended"
	case recording.Tool:
		label := "Tool"
		switch activity.Tool {
		case "agent", "shell", "file", "search", "skill", "web":
			label = strings.ToUpper(activity.Tool[:1]) + activity.Tool[1:] + " tool"
		case "mcp":
			label = "MCP tool"
		}
		switch activity.ToolPhase {
		case "before":
			return label + " started"
		case "after":
			return label + " finished"
		case "failure":
			return label + " failed"
		default:
			return label + " activity"
		}
	default:
		return ""
	}
}
