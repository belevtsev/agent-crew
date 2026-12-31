package recording

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"
)

const enrollmentWindow = 10 * time.Minute

// Codex generates root thread IDs as UUIDv7 and supplies that thread ID as the
// native SessionStart session_id. Accept only canonical, timestamped IDs.
func codexIssuance(session string) time.Time {
	if len(session) != 36 || session[8] != '-' || session[13] != '-' || session[18] != '-' || session[23] != '-' ||
		session[14] != '7' || !strings.ContainsRune("89ab", rune(session[19])) {
		return time.Time{}
	}
	hex := strings.ReplaceAll(session, "-", "")
	if len(hex) != 32 || strings.IndexFunc(hex, notHex) >= 0 {
		return time.Time{}
	}
	millis, err := strconv.ParseUint(hex[:12], 16, 48)
	if err != nil || millis == 0 {
		return time.Time{}
	}
	return time.UnixMilli(int64(millis)).UTC()
}

func (s *Store) observeAdmission(ctx context.Context, tx *sql.Tx, session string, input Input, wall, now, issued time.Time) error {
	if input.Kind == Resume {
		// Invalidate pending eligibility, including under a clock rollback.
		// Repeated observations keep the original expiry.
		if err := execute(ctx, tx, "UPDATE admissions SET eligible=0 WHERE id=?", session); err != nil {
			return err
		}
	}
	if s.activatedAt.IsZero() || !wall.After(s.activatedAt) || wall.Before(now) {
		return nil
	}
	until := now.Add(enrollmentWindow)
	if input.Client == Codex {
		if !issued.After(s.activatedAt) || issued.After(wall) {
			return nil
		}
		until = issued.Add(enrollmentWindow)
		if !until.After(now) {
			return nil
		}
	}
	return execute(ctx, tx, `INSERT INTO admissions VALUES (?, ?, ?) ON CONFLICT(id) DO NOTHING`, session, until.UnixNano(), input.Kind == Startup)
}

// A read may leave the stored clock this far behind. Writing it on every read
// would keep the disk busy while a view is open.
const readClockLag = time.Minute

// maintain persists a high-water time alongside deletions. Even after an
// expired session or admission has been erased, a wall-clock rollback can no
// longer make it current. The only durable watermark has no session identity.
func (s *Store) maintain(ctx context.Context, db *sql.DB, wall time.Time) (time.Time, error) {
	return s.maintainWithin(ctx, db, wall, 0)
}

func (s *Store) maintainForRead(ctx context.Context, db *sql.DB) error {
	_, err := s.maintainWithin(ctx, db, s.now(), readClockLag)
	return err
}

func (s *Store) maintainWithin(ctx context.Context, db *sql.DB, wall time.Time, lag time.Duration) (time.Time, error) {
	var now time.Time
	err := transact(ctx, db, func(tx *sql.Tx) error {
		var stored int64
		if err := tx.QueryRowContext(ctx, "SELECT latest FROM recording_clock WHERE id=1").Scan(&stored); err != nil {
			return databaseError(ctx, "cannot read recording clock")
		}
		observed := wall.UnixNano()
		latest := max(stored, observed)
		now = time.Unix(0, latest).UTC()
		shortLived := []string{"receipts"}
		for _, name := range []string{"office_plan_receipts", "office_calls"} {
			present, err := hasTable(ctx, tx, name)
			if err != nil {
				return err
			}
			if present {
				shortLived = append(shortLived, name)
			}
		}
		if observed < stored {
			// The remaining lifetime of pending proofs is uncertain. Deny
			// their admissions through the original deadline so a duplicate
			// startup cannot restore eligibility when the clock catches up.
			if err := execute(ctx, tx, "UPDATE admissions SET eligible=0 WHERE eligible=1"); err != nil {
				return err
			}
			for _, name := range shortLived {
				if err := execute(ctx, tx, "DELETE FROM "+name); err != nil {
					return err
				}
			}
		}
		expired, err := deleteRows(ctx, tx, "DELETE FROM sessions WHERE last_activity<=?", s.cutoff(now))
		if err != nil {
			return err
		}
		for _, name := range append(shortLived, "admissions") {
			count, err := deleteRows(ctx, tx, "DELETE FROM "+name+" WHERE expires_at<=?", latest)
			if err != nil {
				return err
			}
			expired += count
		}
		if stored < latest && (expired > 0 || latest-stored >= int64(lag)) {
			return execute(ctx, tx, "UPDATE recording_clock SET latest=? WHERE id=1", latest)
		}
		return nil
	})
	return now, err
}

func deleteRows(ctx context.Context, tx *sql.Tx, statement string, values ...any) (int64, error) {
	result, err := tx.ExecContext(ctx, statement, values...)
	if err != nil {
		return 0, databaseError(ctx, "cannot update local recording database")
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, databaseError(ctx, "cannot count expired recording rows")
	}
	return count, nil
}

// Preserve old recordings while removing legacy admissions and receipts whose
// original startup freshness cannot be proven after this schema change.
func upgradeV1(ctx context.Context, db *sql.DB) error {
	const rename = `
ALTER TABLE activity RENAME TO activity_v1;
ALTER TABLE receipts RENAME TO receipts_v1;
ALTER TABLE sessions RENAME TO sessions_v1;
ALTER TABLE admissions RENAME TO admissions_v1;
DROP INDEX receipts_by_session;
DROP INDEX sessions_by_activity;
`
	const copyAndDelete = `
INSERT INTO sessions SELECT * FROM sessions_v1;
INSERT INTO activity SELECT * FROM activity_v1;
UPDATE recording_clock SET latest=COALESCE((SELECT MAX(last_activity) FROM sessions),0) WHERE id=1;
DROP TABLE activity_v1;
DROP TABLE receipts_v1;
DROP TABLE sessions_v1;
DROP TABLE admissions_v1;
`
	return transact(ctx, db, func(tx *sql.Tx) error {
		return execute(ctx, tx, rename+schema+copyAndDelete)
	})
}
