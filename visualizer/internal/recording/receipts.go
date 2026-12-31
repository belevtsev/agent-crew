package recording

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

const (
	receiptTTL          = 5 * time.Minute
	receiptLimit        = 256
	receiptSessionLimit = 8
)

// IssueEnrollment creates a short-lived proof that the native Codex MCP
// handled this tool call. It never admits a session on its own.
func (s *Store) IssueEnrollment(ctx context.Context, session, turn, call string) (string, error) {
	if turn == "" || len(turn) > maxIdentityInput {
		return "", ErrNotEligible
	}
	return s.issueEnrollment(ctx, Codex, session, turn, call)
}

// IssueClaudeEnrollment creates proof for the local Claude MCP invocation. The
// native MCP metadata supplies a tool call but no independently verified turn.
func (s *Store) IssueClaudeEnrollment(ctx context.Context, session, call string) (string, error) {
	return s.issueEnrollment(ctx, Claude, session, "", call)
}

func (s *Store) issueEnrollment(ctx context.Context, client Client, session, turn, call string) (string, error) {
	for _, value := range []string{session, call} {
		if value == "" || len(value) > maxIdentityInput {
			return "", ErrNotEligible
		}
	}
	var token string
	err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		now, err := s.maintain(ctx, db, s.now())
		if err != nil {
			return err
		}
		return transact(ctx, db, func(tx *sql.Tx) error {
			id, err := boundSession(ctx, tx, key, client, session, call, now)
			if err != nil {
				return err
			}
			summary, err := getSummary(ctx, tx, id)
			if err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
			if err == nil && !summary.Ended {
				last, err := latestPlanRevision(ctx, tx, id)
				if err != nil {
					return err
				}
				return RevisionError{Reason: ErrAlreadyRecorded, Last: last}
			}
			var pendingUntil int64
			err = tx.QueryRowContext(ctx, "SELECT expires_at FROM admissions WHERE id=? AND eligible=1", id).Scan(&pendingUntil)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotEligible
			}
			if err != nil {
				return databaseError(ctx, "cannot verify eligibility for enrollment receipt")
			}
			if pendingUntil <= 0 || pendingUntil <= now.UnixNano() {
				return ErrNotEligible
			}
			var total, perSession int
			if err := tx.QueryRowContext(ctx, `SELECT count(*), count(CASE WHEN session_id=? THEN 1 END) FROM receipts`, id).Scan(&total, &perSession); err != nil {
				return databaseError(ctx, "cannot count pending enrollment receipts")
			}
			if total >= receiptLimit || perSession >= receiptSessionLimit {
				return ErrNotEligible
			}
			var raw [32]byte
			if _, err := rand.Read(raw[:]); err != nil {
				return errors.New("cannot generate enrollment receipt")
			}
			token = base64.RawURLEncoding.EncodeToString(raw[:])
			expires := min(now.Add(receiptTTL).UnixNano(), pendingUntil)
			return execute(ctx, tx, "INSERT INTO receipts VALUES (?, ?, ?, ?, ?)",
				identity(key, "receipt", token), id, identity(key, "receipt-turn", turn), identity(key, "receipt-call", call), expires)
		})
	})
	if errors.Is(err, errNoDatabase) {
		return "", ErrNotEligible
	}
	if err != nil {
		return "", err
	}
	return token, nil
}

func consumeReceipt(ctx context.Context, tx *sql.Tx, key [32]byte, session string, input Input, now time.Time) error {
	if len(input.Receipt) != base64.RawURLEncoding.EncodedLen(32) || input.Call == "" ||
		(input.Client == Codex && input.Turn == "") {
		return ErrNotEligible
	}
	turn := input.Turn
	if input.Client == Claude {
		turn = ""
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM receipts
WHERE token=? AND session_id=? AND turn_id=? AND call_id=? AND expires_at>?`,
		identity(key, "receipt", input.Receipt), session, identity(key, "receipt-turn", turn), identity(key, "receipt-call", input.Call), now.UnixNano())
	if err != nil {
		return databaseError(ctx, "cannot validate enrollment receipt")
	}
	count, err := result.RowsAffected()
	if err != nil {
		return databaseError(ctx, "cannot count confirmed enrollment receipts")
	}
	if count == 0 {
		return ErrNotEligible
	}
	// Admission consumes the other pending receipts through the foreign key.
	// A rejected or interrupted transaction rolls back this deletion as well.
	return nil
}
