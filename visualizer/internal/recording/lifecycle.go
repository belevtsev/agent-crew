package recording

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
)

// lifecycleRows selects the rows that describe a worker's own state.
const lifecycleRows = `session_id=? AND (actor=? AND kind IN ('start','stop','complete','active') OR target=? AND kind='interrupted')`

// lifecycleSource returns the source key for a start or stop, or an empty key
// for one that must be dropped. A repeated hook has the key of the worker's
// last state. A resumed worker can repeat an older key, which gets an ordinal.
func lifecycleSource(ctx context.Context, tx *sql.Tx, key [32]byte, session, source, worker string, input Input) (string, error) {
	if input.Kind == Stop && input.Untyped {
		// Claude reports stops for internal agents that are not workers.
		known, err := exists(ctx, tx, "session_id=? AND (actor=? OR target=?)", session, worker, worker)
		if err != nil || !known {
			return "", err
		}
	}
	var last string
	err := tx.QueryRowContext(ctx, "SELECT source FROM activity WHERE "+lifecycleRows+" ORDER BY sequence DESC LIMIT 1", session, worker, worker).Scan(&last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", databaseError(ctx, "cannot read the last worker state")
	}
	candidate := source
	for ordinal := 1; ; ordinal++ {
		used, err := exists(ctx, tx, "session_id=? AND source=?", session, candidate)
		if err != nil || !used {
			return candidate, err
		}
		if candidate == last {
			return "", nil
		}
		candidate = identity(key, "event/repeat", source, strconv.Itoa(ordinal))
	}
}

// activeSource returns the key of the hidden row that marks a worker as
// running, or an empty key when the event is no evidence of an unseen run.
func activeSource(ctx context.Context, tx *sql.Tx, key [32]byte, session string, input Input) (string, error) {
	switch input.Kind {
	case Active, ModelUsage, Tool, Dispatch, Handoff, Interrupted:
	default:
		return "", nil
	}
	if input.Actor == "" {
		return "", nil
	}
	if input.Client == Claude {
		// Claude reports every resume as a start. Only a worker that /clear
		// moved here from another session has no state of its own.
		worker := agentIdentity(key, session, input.Actor)
		known, err := exists(ctx, tx, lifecycleRows, session, worker, worker)
		if err != nil || known {
			return "", err
		}
		return identity(key, "event/"+string(Active), input.Actor), nil
	}
	// Codex starts a follow-up turn without a start event.
	if input.Turn == "" {
		return "", nil
	}
	source := func(kind Kind) string { return identity(key, "event/"+string(kind), input.Actor, input.Turn) }
	known, err := exists(ctx, tx, "session_id=? AND source IN (?, ?, ?)", session, source(Start), source(Stop), source(Active))
	if err != nil || known {
		return "", err
	}
	return source(Active), nil
}

// stopsWorker reports whether an interruption applies to a known worker. A run
// that began after the caller's request may answer it before the result does.
func stopsWorker(ctx context.Context, tx *sql.Tx, key [32]byte, session, worker string, input Input) (bool, error) {
	if worker == "" {
		return false, nil
	}
	var run, request uint64
	err := tx.QueryRowContext(ctx, `SELECT
COALESCE((SELECT MAX(sequence) FROM activity WHERE session_id=? AND actor=? AND kind IN ('start','active')), 0),
COALESCE((SELECT sequence FROM activity WHERE session_id=? AND source=?), 0)`,
		session, worker, session, identity(key, "event/"+string(Tool), "before", input.Turn, input.Call)).Scan(&run, &request)
	if err != nil {
		return false, databaseError(ctx, "cannot compare an interruption with the worker's last run")
	}
	return run > 0 && (request == 0 || run < request), nil
}

func exists(ctx context.Context, tx *sql.Tx, condition string, args ...any) (bool, error) {
	var found bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM activity WHERE "+condition+")", args...).Scan(&found); err != nil {
		return false, databaseError(ctx, "cannot inspect recorded activity")
	}
	return found, nil
}
