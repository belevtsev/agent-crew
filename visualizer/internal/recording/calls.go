package recording

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// A Claude MCP server keeps the session ID it started with, while /clear and
// --continue give its calls another one. The hook that runs before each call
// knows the current session. The table keeps keyed identities only.
const officeCallsTable = `
CREATE TABLE IF NOT EXISTS office_calls (
    call_id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL,
    expires_at INTEGER NOT NULL
) WITHOUT ROWID`

func bindToolCall(ctx context.Context, tx *sql.Tx, key [32]byte, session string, input Input, wall, now time.Time) error {
	if wall.Before(now) {
		return nil
	}
	if err := execute(ctx, tx, officeCallsTable); err != nil {
		return err
	}
	return execute(ctx, tx, `INSERT INTO office_calls SELECT ?, ?, ? WHERE (SELECT count(*) FROM office_calls) < ?
ON CONFLICT(call_id) DO UPDATE SET session_id=excluded.session_id, expires_at=excluded.expires_at`,
		identity(key, "office-call", input.Call), session, now.Add(receiptTTL).UnixNano(), receiptLimit)
}

// boundSession prefers the session its hook reported for this call over the
// session named by the server.
func boundSession(ctx context.Context, tx *sql.Tx, key [32]byte, client Client, named, call string, now time.Time) (string, error) {
	named = identity(key, "session", string(client), named)
	if client != Claude {
		return named, nil
	}
	present, err := hasTable(ctx, tx, "office_calls")
	if err != nil || !present {
		return named, err
	}
	var session string
	err = tx.QueryRowContext(ctx, "SELECT session_id FROM office_calls WHERE call_id=? AND expires_at>?",
		identity(key, "office-call", call), now.UnixNano()).Scan(&session)
	if errors.Is(err, sql.ErrNoRows) {
		return named, nil
	}
	if err != nil {
		return "", databaseError(ctx, "cannot read the session of an office call")
	}
	return session, nil
}
