package recording

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// Current Codex models report a spawned child's task path instead of its
// thread ID. The table joins both sides by a keyed hash of that path. The
// parent row supplies replay ordering and cascades session expiry.
const agentLinksTable = `
CREATE TABLE IF NOT EXISTS office_agent_links (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    side TEXT NOT NULL CHECK (side IN ('dispatch', 'start')),
    alias TEXT NOT NULL,
    fallback INTEGER NOT NULL,
    PRIMARY KEY (session_id, sequence),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID`

func appendAgentLink(ctx context.Context, tx *sql.Tx, session string, sequence uint64, side, alias string, fallback bool) error {
	if err := execute(ctx, tx, agentLinksTable); err != nil {
		return err
	}
	return execute(ctx, tx, "INSERT INTO office_agent_links VALUES (?, ?, ?, ?, ?)", session, sequence, side, alias, fallback)
}

// agentAlias hashes a task path one segment at a time, so a relative path can
// continue from the stored alias of its caller. It is empty when the path or
// the caller's own path is unknown.
func agentAlias(ctx context.Context, tx *sql.Tx, key [32]byte, session, caller, path string) (string, error) {
	alias := identity(key, "agent-path", session)
	if canonical, ok := strings.CutPrefix(path, "/root/"); ok {
		path = canonical
	} else if strings.HasPrefix(path, "/") {
		return "", nil
	} else if caller != "" {
		var err error
		alias, err = linkValue(ctx, tx, `SELECT l.alias FROM office_agent_links l JOIN activity a USING (session_id, sequence)
WHERE l.session_id=? AND l.side='start' AND a.actor=? ORDER BY l.sequence DESC LIMIT 1`, session, caller)
		if err != nil || alias == "" {
			return "", err
		}
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" {
			return "", nil
		}
		alias = identity(key, "agent-path", alias, segment)
	}
	return alias, nil
}

// latestStart returns the worker that most recently started with the alias.
func latestStart(ctx context.Context, tx *sql.Tx, session, alias string) (string, error) {
	return linkValue(ctx, tx, `SELECT a.actor FROM office_agent_links l JOIN activity a USING (session_id, sequence)
WHERE l.session_id=? AND l.side='start' AND l.alias=? ORDER BY l.sequence DESC LIMIT 1`, session, alias)
}

func linkValue(ctx context.Context, tx *sql.Tx, query string, args ...any) (string, error) {
	present, err := hasTable(ctx, tx, "office_agent_links")
	if err != nil || !present {
		return "", err
	}
	var value string
	err = tx.QueryRowContext(ctx, query, args...).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", databaseError(ctx, "cannot resolve a recorded agent path")
	}
	return value, nil
}

// readAgentLinks returns the recipient of each linked dispatch at the cursor
// and the workers whose role came from a fallback task name. A path can be
// reused, so its dispatches and starts are paired in order. Unequal counts mean
// that a hook is missing or still pending, and then none of them is linked.
func readAgentLinks(ctx context.Context, tx *sql.Tx, session string, cursor uint64) (map[uint64]string, map[string]bool, error) {
	recipients, fallback := make(map[uint64]string), make(map[string]bool)
	present, err := hasTable(ctx, tx, "office_agent_links")
	if err != nil || !present {
		return recipients, fallback, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT l.sequence, l.side, l.alias, l.fallback, a.actor
FROM office_agent_links l JOIN activity a USING (session_id, sequence)
WHERE l.session_id=? AND l.sequence<=? ORDER BY l.sequence`, session, cursor)
	if err != nil {
		return nil, nil, databaseError(ctx, "cannot load recorded agent links")
	}
	defer rows.Close()
	dispatches, starts := make(map[string][]uint64), make(map[string][]string)
	for rows.Next() {
		var sequence uint64
		var side, alias, actor string
		var named bool
		if err := rows.Scan(&sequence, &side, &alias, &named, &actor); err != nil {
			return nil, nil, databaseError(ctx, "cannot read recorded agent links")
		}
		if side == "dispatch" {
			dispatches[alias] = append(dispatches[alias], sequence)
			continue
		}
		starts[alias] = append(starts[alias], actor)
		if named {
			fallback[actor] = true
		}
	}
	if rows.Err() != nil {
		return nil, nil, databaseError(ctx, "cannot finish reading recorded agent links")
	}
	for alias, sequences := range dispatches {
		if len(sequences) != len(starts[alias]) {
			continue
		}
		for i, sequence := range sequences {
			recipients[sequence] = starts[alias][i]
		}
	}
	return recipients, fallback, nil
}
