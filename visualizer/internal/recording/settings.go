package recording

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"

	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

// ModelObservation contains only settings actually reported for this actor.
type ModelObservation struct {
	Model, Effort string
}

type AgentSettings struct {
	Model, Effort string
	EffortPreset  bool
}

//go:embed presets.json
var presetsJSON []byte

var rolePresets = loadRolePresets()

func loadRolePresets() map[Client]map[string][2]string {
	var presets map[Client]map[string][2]string
	if err := json.Unmarshal(presetsJSON, &presets); err != nil {
		panic("invalid embedded Agent Crew role presets")
	}
	return presets
}

// AgentSettings uses the actor's observed settings at this playback cursor.
// A matching role preset can supply effort only when effort was not reported.
// A fallback worker runs a default agent, which has no role preset.
func (v View) AgentSettings(agent replay.Agent) AgentSettings {
	observed := v.Observed[agent.ID]
	observed = NormalizeModelObservation(v.Session.Client, observed.Model, observed.Effort)
	settings := AgentSettings{Model: observed.Model, Effort: observed.Effort}
	if settings.Model == "" || settings.Effort != "" || v.Fallback[agent.ID] {
		return settings
	}
	preset := rolePresets[v.Session.Client][agent.Role]
	if preset[0] == settings.Model {
		settings.Effort = recognizedEffort(v.Session.Client, preset[1])
		settings.EffortPreset = settings.Effort != ""
	}
	return settings
}

// NormalizeModelObservation keeps only exact known model and effort values.
// Native hook decoders and the storage boundary apply the same allowlist.
func NormalizeModelObservation(client Client, model, effort string) ModelObservation {
	return ModelObservation{Model: recognizedModel(client, model), Effort: recognizedEffort(client, effort)}
}

func recognizedModel(client Client, model string) string {
	switch client {
	case Codex:
		switch model {
		case "gpt-6.3-astra", "gpt-6.2-sol", "gpt-6.1-terra", "gpt-6-luna",
			"gpt-5.5", "gpt-5.4", "gpt-5.4-mini", "gpt-5.3-codex", "gpt-5.2-codex":
			return model
		}
	case Claude:
		switch model {
		case "claude-opus-5-6", "claude-sonnet-5-6", "claude-haiku-5-5",
			"claude-opus-4-8", "claude-opus-4-7", "claude-opus-4-6",
			"claude-sonnet-4-6", "claude-haiku-4-5", "claude-haiku-4-5-20251001":
			return model
		}
	}
	return ""
}

func recognizedEffort(client Client, effort string) string {
	switch client {
	case Codex:
		switch effort {
		case "none", "minimal", "low", "medium", "high", "xhigh", "max":
			return effort
		}
	case Claude:
		switch effort {
		case "low", "medium", "high", "xhigh", "max":
			return effort
		}
	}
	return ""
}

// Activity supplies the replay position. Keep the pseudonymous actor here so
// model usage rows retain their established actorless activity representation.
const agentSettingsTable = `
CREATE TABLE IF NOT EXISTS agent_settings (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    actor TEXT NOT NULL,
    model TEXT NOT NULL,
    effort TEXT NOT NULL,
    model_reported INTEGER NOT NULL,
    PRIMARY KEY (session_id, sequence),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID`

func appendAgentSettings(ctx context.Context, tx *sql.Tx, session string, activity Activity, observed ModelObservation, modelReported bool) error {
	if activity.Actor == "" || observed == (ModelObservation{}) && !modelReported {
		return nil
	}
	if observed == (ModelObservation{}) {
		// An unsupported reported model may invalidate prior settings, but
		// it does not make an observation on an otherwise unknown actor.
		present, err := hasAgentSettings(ctx, tx)
		if err != nil || !present {
			return err
		}
		var previous bool
		err = tx.QueryRowContext(ctx, `SELECT model <> '' OR effort <> '' FROM agent_settings
WHERE session_id=? AND actor=? ORDER BY sequence DESC LIMIT 1`, session, activity.Actor).Scan(&previous)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return databaseError(ctx, "cannot check earlier agent settings")
		}
		if !previous {
			return nil
		}
	}
	if err := execute(ctx, tx, agentSettingsTable); err != nil {
		return err
	}
	return execute(ctx, tx, "INSERT INTO agent_settings (session_id, sequence, actor, model, effort, model_reported) VALUES (?, ?, ?, ?, ?, ?)",
		session, activity.Sequence, activity.Actor, observed.Model, observed.Effort, modelReported)
}

func hasAgentSettings(ctx context.Context, tx *sql.Tx) (bool, error) {
	var present bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='agent_settings')`).Scan(&present); err != nil {
		return false, databaseError(ctx, "cannot check agent settings storage")
	}
	return present, nil
}

func readAgentSettings(ctx context.Context, tx *sql.Tx, session Summary, cursor uint64) (map[string]ModelObservation, error) {
	present, err := hasAgentSettings(ctx, tx)
	if err != nil || !present {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
SELECT actor, model, effort, model_reported FROM agent_settings
WHERE session_id=? AND sequence<=? ORDER BY sequence`, session.ID, cursor)
	if err != nil {
		return nil, databaseError(ctx, "cannot load recorded agent settings")
	}
	defer rows.Close()

	var observations map[string]ModelObservation
	for rows.Next() {
		var actor, model, effort string
		var modelReported bool
		if err := rows.Scan(&actor, &model, &effort, &modelReported); err != nil {
			return nil, databaseError(ctx, "cannot read recorded agent settings")
		}
		update := NormalizeModelObservation(session.Client, model, effort)
		if actor == "" || update == (ModelObservation{}) && !modelReported {
			continue
		}
		current := observations[actor]
		if modelReported && (update.Model == "" || update.Model != current.Model) {
			// Evidence for the previous model cannot establish the effort
			// of the newly reported model.
			current = ModelObservation{Model: update.Model}
		}
		if update.Effort != "" {
			current.Effort = update.Effort
		}
		if current == (ModelObservation{}) {
			delete(observations, actor)
			continue
		}
		if observations == nil {
			observations = make(map[string]ModelObservation)
		}
		observations[actor] = current
	}
	if rows.Err() != nil {
		return nil, databaseError(ctx, "cannot finish reading recorded agent settings")
	}
	return observations, nil
}
