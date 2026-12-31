package recording

import (
	"context"
	"database/sql"
	"math/big"
)

func appendModelUsage(ctx context.Context, tx *sql.Tx, session string, sequence uint64, tokens int64) error {
	return execute(ctx, tx, "INSERT INTO model_usage (session_id, sequence, tokens) VALUES (?, ?, ?)", session, sequence, tokens)
}

func readModelUsage(ctx context.Context, tx *sql.Tx, session string, cursor uint64) (string, error) {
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
