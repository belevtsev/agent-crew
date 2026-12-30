package recording

import (
	"context"
	"database/sql"
	"math/big"
)

// The table is added only when the first report is recorded. Its parent
// supplies replay ordering and cascades session expiry to the token count.
const modelUsageTable = `
CREATE TABLE IF NOT EXISTS model_usage (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    tokens INTEGER NOT NULL CHECK (tokens >= 0),
    PRIMARY KEY (session_id, sequence),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID`

func appendModelUsage(ctx context.Context, tx *sql.Tx, session string, sequence uint64, tokens int64) error {
	if err := execute(ctx, tx, modelUsageTable); err != nil {
		return err
	}
	return execute(ctx, tx, "INSERT INTO model_usage (session_id, sequence, tokens) VALUES (?, ?, ?)", session, sequence, tokens)
}

func readModelUsage(ctx context.Context, tx *sql.Tx, session string, cursor uint64) (string, error) {
	var present bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='model_usage')`).Scan(&present); err != nil {
		return "", databaseError(ctx, "cannot check model usage storage")
	}
	if !present {
		return "", nil
	}
	rows, err := tx.QueryContext(ctx, "SELECT tokens FROM model_usage WHERE session_id=? AND sequence<=?", session, cursor)
	if err != nil {
		return "", databaseError(ctx, "cannot load recorded model usage")
	}
	defer rows.Close()

	var total, count big.Int
	var hasReport bool
	for rows.Next() {
		var tokens int64
		if err := rows.Scan(&tokens); err != nil || tokens < 0 {
			return "", databaseError(ctx, "cannot read recorded model usage")
		}
		total.Add(&total, count.SetInt64(tokens))
		hasReport = true
	}
	if rows.Err() != nil {
		return "", databaseError(ctx, "cannot finish reading recorded model usage")
	}
	if !hasReport {
		return "", nil
	}
	return total.String(), nil
}
