package recording

import (
	"context"
	"database/sql"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

func readActivity(ctx context.Context, tx *sql.Tx, id string, cursor uint64) ([]Activity, []replay.Event, map[string]bool, error) {
	recipients, fallback, err := readAgentLinks(ctx, tx, id, cursor)
	if err != nil {
		return nil, nil, nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT sequence, at, kind, actor, parent, target, role, tool, tool_phase, text, source
FROM activity WHERE session_id=? AND sequence<=? ORDER BY sequence`, id, cursor)
	if err != nil {
		return nil, nil, nil, databaseError(ctx, "cannot load recording activity")
	}
	defer rows.Close()
	activity := []Activity{}
	var events []replay.Event
	for rows.Next() {
		var a Activity
		var at int64
		var source string
		if err := rows.Scan(&a.Sequence, &at, &a.Kind, &a.Actor, &a.Parent, &a.Target, &a.Role, &a.Tool, &a.ToolPhase, &a.Text, &source); err != nil {
			return nil, nil, nil, databaseError(ctx, "cannot read recording activity")
		}
		a.At = time.Unix(0, at).UTC()
		var targetRole string
		if Kind(a.Kind) == assignedDispatch {
			targetRole = CodexFallbackRole(a.Role)
			a.Kind, a.Role = string(Dispatch), ""
			if targetRole != "" {
				fallback[a.Target] = true
			}
		}
		if recipient := recipients[a.Sequence]; recipient != "" {
			a.Target = recipient
		}
		activity = append(activity, a)
		event := replay.Event{
			Sequence: a.Sequence, ID: source, Kind: replayKind(Kind(a.Kind)), AgentID: a.Actor, ParentID: a.Parent, Role: a.Role,
		}
		if Kind(a.Kind) == Dispatch && a.Target != "" {
			event.Kind, event.AgentID, event.ParentID, event.Role = replay.AgentLinked, a.Target, a.Actor, targetRole
		}
		if Kind(a.Kind) == Interrupted {
			// The caller is not evidence of the worker's parent or role.
			event.AgentID, event.ParentID, event.Role = a.Target, "", ""
		}
		if event.Kind != 0 {
			events = append(events, event)
		}
	}
	if rows.Err() != nil {
		return nil, nil, nil, databaseError(ctx, "cannot finish reading recording activity")
	}
	return activity, events, fallback, nil
}

func replayKind(kind Kind) replay.Kind {
	switch kind {
	case Start:
		return replay.AgentStarted
	case Stop:
		return replay.AgentStopped
	case Complete:
		return replay.AgentCompleted
	case Interrupted:
		return replay.AgentInterrupted
	case Active:
		return replay.AgentActive
	default:
		return 0
	}
}

func projectView(summary Summary, cursor uint64, activity []Activity, events []replay.Event) (View, error) {
	// Replay interprets absent sequence positions as gaps. Its positions cover
	// lifecycle observations only. Translate issue locations back to activity.
	positions := make([]uint64, len(events)+1)
	for i := range events {
		positions[i+1] = events[i].Sequence
		events[i].Sequence = uint64(i + 1)
	}
	log, err := replay.New(events)
	if err != nil {
		return View{}, err
	}
	snapshot := log.At(uint64(len(events)))
	for i := range snapshot.Issues {
		snapshot.Issues[i].From = positions[snapshot.Issues[i].From]
		snapshot.Issues[i].Through = positions[snapshot.Issues[i].Through]
	}
	// Earlier databases could close a recording without a sequenced resume.
	// Retain that read behavior for their final cursor.
	legacyClosedAtCursor := cursor == summary.Through && summary.Ended
	summary.Through = cursor
	summary.LastActivity = time.Time{}
	summary.Ended = false
	if len(activity) > 0 {
		last := activity[len(activity)-1]
		summary.Ended = legacyClosedAtCursor || last.Kind == string(SessionEnd) || last.Kind == string(Resume)
		if last.Kind == string(Resume) && len(activity) > 1 {
			last = activity[len(activity)-2]
		}
		summary.LastActivity = last.At
	}
	if summary.Ended {
		for i := range snapshot.Agents {
			if snapshot.Agents[i].Status == replay.Started {
				snapshot.Agents[i].Status = replay.EndNotObserved
			}
		}
	}
	return View{Session: summary, Through: cursor, Snapshot: snapshot, Activity: activity}, nil
}
