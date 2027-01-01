package recording

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// SessionCount returns the number of recorded sessions of an active
// generation, including expired rows that are not yet pruned.
func SessionCount(ctx context.Context, root, generation string) (int, error) {
	var count int
	err := inspect(ctx, root, generation, "SELECT count(*) FROM sessions", &count)
	return count, err
}

// ClockAhead returns how far the stored high-water time is ahead of the wall
// clock. New sessions are refused until the wall clock catches up.
func ClockAhead(ctx context.Context, root, generation string, wall time.Time) (time.Duration, error) {
	var latest int64
	err := inspect(ctx, root, generation, "SELECT latest FROM recording_clock WHERE id=1", &latest)
	if err != nil || latest == 0 {
		return 0, err
	}
	return max(0, time.Unix(0, latest).Sub(wall)), nil
}

// inspect reads one value without changing the database. The
// value stays unchanged when there is no database or it is still empty.
func inspect(ctx context.Context, root, generation, query string, value any) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	config := state.Config{Root: root, Generation: generation, RetentionDays: state.DefaultRetentionDays}
	return state.WithActive(ctx, config, func([32]byte) error {
		path, err := databaseFile(root, false)
		if errors.Is(err, errNoDatabase) {
			return nil
		}
		if err != nil {
			return err
		}
		db, err := sql.Open("sqlite", databaseURL(path, "ro"))
		if err != nil {
			return errors.New("cannot initialize local recording database")
		}
		defer db.Close()
		if created, err := databaseCreated(ctx, db); err != nil || !created {
			return err
		}
		if err := db.QueryRowContext(ctx, query).Scan(value); err != nil {
			return readError(ctx, err, "cannot inspect local recording database")
		}
		return nil
	})
}

// RecordingID returns the stored ID of a native Claude session, whether or not
// it is recorded. It is empty when the activation is no longer available.
func (s *Store) RecordingID(rawSession string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var id string
	_ = state.WithActive(ctx, s.config, func(key [32]byte) error {
		id = identity(key, "session", string(Claude), rawSession)
		return nil
	})
	return id
}
