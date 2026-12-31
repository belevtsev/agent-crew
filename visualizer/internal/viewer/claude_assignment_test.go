package viewer

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestViewerRecordsForegroundClaudeAssignmentAndCompletion(t *testing.T) {
	const (
		session = "fixture-session"
		caller  = "a85a45a1d2d3ab01f"
		child   = "a71d28542588ac6bf"
	)
	for _, tc := range []struct {
		name, caller, tool string
	}{
		{"session", "", "Agent"},
		{"named", caller, "Task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			root := t.TempDir()
			config := activate(t, filepath.Join(root, "visualizer"))
			store, err := recording.Open(ctx, config)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			observe := func(in recording.Input) {
				t.Helper()
				if err := store.Observe(ctx, in); err != nil {
					t.Fatal(err)
				}
			}
			decode := func(event string, actor string, fields map[string]any) recording.Input {
				t.Helper()
				fields["session_id"] = session
				fields["hook_event_name"] = event
				if actor != "" {
					fields["agent_id"] = actor
					fields["agent_type"] = "agent-crew:lookup"
				}
				raw, err := json.Marshal(fields)
				if err != nil {
					t.Fatal(err)
				}
				input, receipt, err := host.DecodeObservation(recording.Claude, strings.NewReader(string(raw)))
				if err != nil || receipt != nil {
					t.Fatalf("could not decode %s: %v", event, err)
				}
				return input
			}
			hook := func(event string, actor string, fields map[string]any) {
				t.Helper()
				observe(decode(event, actor, fields))
			}
			hook("SessionStart", "", map[string]any{"source": "startup"})
			receipt, err := store.IssueClaudeEnrollment(ctx, session, "enroll-call")
			if err != nil {
				t.Fatal(err)
			}
			observe(recording.Input{
				Client: recording.Claude, Kind: recording.Enroll, Session: session,
				Call: "enroll-call", Receipt: receipt, Project: root,
			})
			if tc.caller != "" {
				hook("SubagentStart", tc.caller, map[string]any{})
			}
			hook("SubagentStart", child, map[string]any{})

			fields := func() map[string]any {
				return map[string]any{
					"tool_name": tc.tool, "tool_use_id": "toolu_foreground", "prompt_id": "foreground-prompt",
					"tool_input": map[string]any{"prompt": "Inspect viewport. /tmp/PRIVATE_ASSIGNMENT_PATH", "subagent_type": "lookup"},
				}
			}
			hook("PreToolUse", tc.caller, fields())
			missing := fields()
			missing["tool_use_id"] = "toolu_missing_child"
			missing["tool_response"] = map[string]any{"status": "completed"}
			hook("PostToolUse", tc.caller, missing)

			sessions, err := store.List(ctx)
			if err != nil || len(sessions) != 1 {
				t.Fatalf("expected a single enrolled session, got %d: %v", len(sessions), err)
			}
			before := sessions[0].Through
			client := testServer(t, store)
			read := func(through string) (viewData, string) {
				t.Helper()
				query := url.Values{"session": {sessions[0].ID}}
				if through != "" {
					query.Set("through", through)
				}
				body, _ := client.get(t, "GET", "/api/view?"+query.Encode(), "", "", client.token, 200)
				var view viewData
				if err := json.Unmarshal(body, &view); err != nil {
					t.Fatal(err)
				}
				return view, string(body)
			}

			initial, _ := read("")
			for _, a := range initial.Activity {
				if a.Kind == string(recording.Dispatch) || a.Kind == string(recording.Complete) || a.Text != "" {
					t.Fatalf("unidentified recipient produced an assignment or result: %+v", a)
				}
			}

			completed := fields()
			completed["tool_response"] = map[string]any{
				"status": "completed", "agentId": child,
				"content": []map[string]string{{"type": "text", "text": "Viewport passed. api_key=PRIVATE_RESULT_VALUE"}},
			}
			if tc.caller != "" {
				db, err := sql.Open("sqlite", filepath.Join(config.Root, state.DatabaseName))
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				if _, err := db.ExecContext(ctx, `CREATE TRIGGER fail_complete BEFORE INSERT ON activity
WHEN NEW.kind = 'complete' BEGIN SELECT RAISE(ABORT, 'fixture failure'); END`); err != nil {
					t.Fatal(err)
				}
				in := decode("PostToolUse", tc.caller, completed)
				if err := store.Observe(ctx, in); err == nil {
					t.Fatal("result with a failing completion committed")
				}
				afterFailure, _ := read("")
				if afterFailure.Through != initial.Through || len(afterFailure.Activity) != len(initial.Activity) {
					t.Fatal("failure to record completion left a partial assignment")
				}
				if _, err := db.ExecContext(ctx, "DROP TRIGGER fail_complete"); err != nil {
					t.Fatal(err)
				}
			}
			hook("PostToolUse", tc.caller, completed)
			// Retries must not add observations.
			hook("PostToolUse", tc.caller, completed)

			view, raw := read("")
			if got, want := len(view.Activity)-len(initial.Activity), 2; got != want {
				t.Fatalf("foreground result recorded %d new observations, want %d (assignment and completion)", got, want)
			}
			assignment, completion := view.Activity[len(view.Activity)-2], view.Activity[len(view.Activity)-1]
			wantCaller := ""
			if tc.caller != "" {
				wantCaller = initial.Activity[1].Actor
			}
			wantChild := initial.Activity[len(initial.Activity)-3].Actor
			if assignment.Kind != string(recording.Dispatch) || completion.Kind != string(recording.Complete) ||
				assignment.Actor != wantCaller || completion.Parent != wantCaller ||
				assignment.Target != wantChild || completion.Actor != wantChild || wantChild == "" {
				t.Fatalf("incorrect assignment and completion relationship: %+v, %+v", assignment, completion)
			}
			if view.Through != strconv.FormatUint(before+2, 10) || assignment.Sequence != strconv.FormatUint(before+1, 10) ||
				completion.Sequence != view.Through || !assignment.At.Equal(completion.At) {
				t.Fatalf("observations did not retain a single delivery's order and timestamp: %+v, %+v", assignment, completion)
			}
			if assignment.Text != "" || completion.Text != "" {
				t.Fatalf("assignment text = %q, completion text = %q", assignment.Text, completion.Text)
			}
			for _, hidden := range []string{"Inspect viewport", "Viewport passed", "PRIVATE_ASSIGNMENT_PATH", "PRIVATE_RESULT_VALUE", child, caller, "toolu_foreground"} {
				if strings.Contains(raw, hidden) {
					t.Fatalf("private hook data reached the viewer: %q", hidden)
				}
			}
			assertChild := func(snapshot viewData, status, parent string) {
				t.Helper()
				for _, a := range snapshot.Agents {
					if a.ID == wantChild {
						if a.Status != status || a.Parent != parent || a.Role != "lookup" {
							t.Fatalf("child lifecycle or relationship = %+v, want %s, parent %q, role lookup", a, status, parent)
						}
						return
					}
				}
				t.Fatal("child missing from the snapshot")
			}
			assertChild(initial, "started", "")
			atAssignment, _ := read(assignment.Sequence)
			assertChild(atAssignment, "started", wantCaller)
			assertChild(view, "completed", wantCaller)
			if got := atAssignment.Activity[len(atAssignment.Activity)-1].Kind; got != string(recording.Dispatch) {
				t.Fatalf("replay at assignment includes future completion: %q", got)
			}
			conflicting := fields()
			conflicting["tool_response"] = map[string]any{"status": "completed", "agentId": "f01d28542588ac6bf"}
			hook("PostToolUse", tc.caller, conflicting)
			if after, _ := read(""); after.Through != view.Through {
				t.Fatal("same invocation with a conflicting target created additional activity")
			}
		})
	}
}
