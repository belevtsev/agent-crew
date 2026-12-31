package recording

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestAgentSettingsRequiresAnExactObservedModelForPreset(t *testing.T) {
	coder := replay.Agent{ID: "actor", Role: "coder"}
	for _, tc := range []struct {
		name     string
		client   Client
		agent    replay.Agent
		observed ModelObservation
		want     AgentSettings
	}{
		{"no evidence", Codex, coder, ModelObservation{}, AgentSettings{}},
		{"codex preset", Codex, coder, ModelObservation{Model: "gpt-6.2-sol"}, AgentSettings{Model: "gpt-6.2-sol", Effort: "xhigh", EffortPreset: true}},
		{"claude preset", Claude, coder, ModelObservation{Model: "claude-opus-5-6"}, AgentSettings{Model: "claude-opus-5-6", Effort: "medium", EffortPreset: true}},
		{"native effort wins", Claude, coder, ModelObservation{Model: "claude-opus-5-6", Effort: "high"}, AgentSettings{Model: "claude-opus-5-6", Effort: "high"}},
		{"different model", Codex, coder, ModelObservation{Model: "gpt-6.3-astra"}, AgentSettings{Model: "gpt-6.3-astra"}},
		{"unknown role", Codex, replay.Agent{ID: "actor", Role: "native_default"}, ModelObservation{Model: "gpt-6.2-sol"}, AgentSettings{Model: "gpt-6.2-sol"}},
		{"effort alone", Codex, coder, ModelObservation{Effort: "high"}, AgentSettings{Effort: "high"}},
		{"different role spelling", Claude, replay.Agent{ID: "actor", Role: "agent-crew:coder"}, ModelObservation{Model: "claude-opus-5-6"}, AgentSettings{Model: "claude-opus-5-6"}},
		{"polluted observation", Codex, coder, ModelObservation{Model: "gpt-6.2-sol private", Effort: "high:private"}, AgentSettings{}},
		{"wrong client model", Codex, coder, ModelObservation{Model: "claude-opus-5-6"}, AgentSettings{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := View{Session: Summary{Client: tc.client}, Observed: map[string]ModelObservation{"actor": tc.observed, "other": {Model: "gpt-6.3-astra", Effort: "low"}}}
			if got := view.AgentSettings(tc.agent); got != tc.want {
				t.Errorf("agent settings = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestAgentSettingsStoresSequenceAndDiscardsStaleEffort(t *testing.T) {
	s, cfg := setup(t, false)
	id := enroll(t, s, privateSession)
	actor := Input{Client: Codex, Session: privateSession, Actor: "raw-actor-settings-canary", Role: "coder", Turn: "first", Model: "gpt-6.2-sol", Effort: "medium"}
	observe(t, s, actor, Start)
	retransmit := actor
	retransmit.Model, retransmit.Effort = "gpt-6.3-astra", "low"
	observe(t, s, retransmit, Start)
	actor.Call, actor.Tool, actor.ToolPhase, actor.Model, actor.Effort = "second-call", "Bash", "after", "gpt-6.3-astra", ""
	observe(t, s, actor, Tool)
	actor.Call, actor.Model, actor.Effort = "third-call", "gpt-6.3-astra", "high"
	observe(t, s, actor, Tool)
	actor.Call, actor.Model, actor.Effort = "fourth-call", "PRIVATE_MODEL_CANARY /home/fixture", "PRIVATE_EFFORT_CANARY"
	observe(t, s, actor, Tool)

	before := uint64(1)
	if view := read(t, s, id, &before); len(view.Observed) != 0 {
		t.Errorf("settings leaked before native observation: %+v", view.Observed)
	}
	for _, tc := range []struct {
		seq           uint64
		model, effort string
	}{{2, "gpt-6.2-sol", "medium"}, {3, "gpt-6.3-astra", ""}, {4, "gpt-6.3-astra", "high"}, {5, "", ""}} {
		view := read(t, s, id, &tc.seq)
		if len(view.Snapshot.Agents) != 1 {
			t.Fatalf("expected a single agent, got %+v", view.Snapshot)
		}
		agent := view.Snapshot.Agents[0]
		if got := view.Observed[agent.ID]; got != (ModelObservation{Model: tc.model, Effort: tc.effort}) {
			t.Errorf("cursor %d: observed %+v, want %q %q", tc.seq, got, tc.model, tc.effort)
		}
		if got := view.AgentSettings(agent); got != (AgentSettings{Model: tc.model, Effort: tc.effort}) {
			t.Errorf("cursor %d: settings %+v, want %q %q", tc.seq, got, tc.model, tc.effort)
		}
		raw, err := json.Marshal(view)
		if err != nil || (tc.model != "" && strings.Contains(string(raw), tc.model)) || strings.Contains(string(raw), `"Observed":`) {
			t.Errorf("private native settings were serialized directly: %v", err)
		}
	}
	extra := Input{Client: Codex, Session: privateSession, Actor: "raw-actor-settings-canary", Model: "PRIVATE_MODEL_CANARY", Effort: "PRIVATE_EFFORT_CANARY", Kind: Tool}
	if err := s.Observe(context.Background(), extra); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s, id, nil).Through; got != 5 {
		t.Errorf("unsupported metadata or duplicate advanced cursor: %d", got)
	}
	assertFilesExclude(t, cfg.Root, "raw-actor-settings-canary", "PRIVATE_MODEL_CANARY", "PRIVATE_EFFORT_CANARY")
}

func TestForegroundSettingsBelongToCallerAndExpireWithRecording(t *testing.T) {
	s, cfg := setup(t, false)
	in := Input{Client: Claude, Session: "claude-fixture", Project: privateProject}
	observe(t, s, in, Startup)
	in.Call = "claude-enroll"
	receipt, err := s.IssueClaudeEnrollment(context.Background(), in.Session, in.Call)
	if err != nil {
		t.Fatal(err)
	}
	in.Receipt = receipt
	observe(t, s, in, Enroll)
	id := list(t, s)[0].ID

	in = Input{Client: Claude, Session: "claude-fixture", Actor: "caller", Role: "coder"}
	observe(t, s, in, Start)
	foreground := Input{Client: Claude, Session: in.Session, Actor: "child", Parent: in.Actor, Call: "claude-agent",
		Tool: "Agent", ToolPhase: "after", Assignment: &ForegroundAssignment{CallerRole: "coder"},
		Model: "claude-opus-5-6", Effort: "high"}
	observe(t, s, foreground, Complete)
	view := read(t, s, id, nil)
	if len(view.Snapshot.Agents) != 2 || len(view.Observed) != 1 || len(view.Activity) != 4 {
		t.Fatalf("foreground call misattributed or omitted settings: %+v %+v", view.Snapshot, view.Observed)
	}
	if got := view.Observed[view.Activity[2].Actor]; got != (ModelObservation{Model: "claude-opus-5-6", Effort: "high"}) {
		t.Errorf("foreground dispatch did not identify its actual caller: %+v", got)
	}
	if got := view.Observed[view.Activity[3].Actor]; got != (ModelObservation{}) {
		t.Errorf("foreground child got caller settings: %+v", got)
	}

	count := func(want int) {
		t.Helper()
		err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
			var got int
			if err := db.QueryRowContext(ctx, "SELECT count(*) FROM agent_settings").Scan(&got); err != nil {
				return err
			}
			if got != want {
				t.Errorf("saved settings rows %d, want %d", got, want)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	count(1)
	s.now = func() time.Time { return syntheticTime.Add(30 * 24 * time.Hour) }
	if got := list(t, s); len(got) != 0 {
		t.Errorf("expired recordings: %+v", got)
	}
	count(0)
	if err := state.Disable(context.Background(), cfg.Root); err != nil {
		t.Fatal(err)
	}
}

func TestUnsupportedReportedModelClearsOldModelAndPreset(t *testing.T) {
	s, cfg := setup(t, false)
	id := enroll(t, s, privateSession)
	in := Input{Client: Codex, Session: privateSession, Actor: "agent-one", Role: "coder", Turn: "one", Model: "gpt-6.2-sol"}
	observe(t, s, in, Start)
	input := in
	input.Call, input.Tool, input.ToolPhase, input.Model, input.Effort = "change", "Bash", "after", "UNSUPPORTED_MODEL_CHANGE_CANARY", "low"
	observe(t, s, input, Tool)
	input.Actor, input.Call, input.Model, input.Effort = "unrelated", "unrelated", "UNSUPPORTED_MODEL_ALONE_CANARY", ""
	observe(t, s, input, Tool)
	early := uint64(2)
	previous := read(t, s, id, &early)
	if got := previous.AgentSettings(previous.Snapshot.Agents[0]); got != (AgentSettings{Model: "gpt-6.2-sol", Effort: "xhigh", EffortPreset: true}) {
		t.Errorf("prior cursor lost its matching preset: %+v", got)
	}
	// The unrelated actor's tool call also shows that it is running.
	view := read(t, s, id, nil)
	if got := view.AgentSettings(previous.Snapshot.Agents[0]); len(view.Snapshot.Agents) != 2 || got != (AgentSettings{Effort: "low"}) {
		t.Errorf("unsupported model change attached new effort to an old model: %+v", got)
	}
	if len(view.Observed) != 1 {
		t.Errorf("unsupported model on unrelated actor created settings: %+v", view.Observed)
	}
	if err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		var rows int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM agent_settings").Scan(&rows); err != nil {
			return err
		}
		if rows != 2 {
			t.Errorf("unsupported metadata created an unrelated settings row: %d", rows)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	assertFilesExclude(t, cfg.Root, "UNSUPPORTED_MODEL_CHANGE_CANARY", "UNSUPPORTED_MODEL_ALONE_CANARY")
}

func TestAgentSettingsRollbackKeepsActivityAndMetadataInSync(t *testing.T) {
	s, cfg := setup(t, false)
	id := enroll(t, s, privateSession)
	ctx := context.Background()
	in := Input{Client: Codex, Session: privateSession, Actor: "actor", Role: "coder", Turn: "turn", Model: "gpt-6.2-sol", Effort: "medium"}
	observe(t, s, in, Start)

	configure := func(statement string) {
		t.Helper()
		if err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
			_, err := db.ExecContext(ctx, statement)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	configure(`CREATE TRIGGER stop_settings BEFORE INSERT ON agent_settings
BEGIN SELECT RAISE(ABORT, 'private fixture settings failure'); END`)
	in.Kind, in.Call, in.Tool, in.ToolPhase, in.Model, in.Effort = Tool, "new-call", "Bash", "after", "gpt-6.3-astra", "high"
	if err := s.Observe(ctx, in); err == nil || strings.Contains(err.Error(), "private fixture settings failure") {
		t.Fatalf("settings insertion did not fail safely: %v", err)
	}
	prior := read(t, s, id, nil)
	if got := prior.AgentSettings(prior.Snapshot.Agents[0]); prior.Through != 2 || got != (AgentSettings{Model: "gpt-6.2-sol", Effort: "medium"}) {
		t.Errorf("failed settings insertion partially committed: %d %+v", prior.Through, got)
	}
	configure("DROP TRIGGER stop_settings")
	if err := s.Observe(ctx, in); err != nil {
		t.Fatal(err)
	}
	current := read(t, s, id, nil)
	if got := current.AgentSettings(current.Snapshot.Agents[0]); current.Through != 3 || got != (AgentSettings{Model: "gpt-6.3-astra", Effort: "high"}) {
		t.Errorf("retry did not append one coherent observation: %d %+v", current.Through, got)
	}
	if err := state.Disable(ctx, cfg.Root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.Root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("revoke left a recording database with model settings: %v", err)
	}
}
