package recording

import (
	"context"
	"errors"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// MaintainGeneration prunes the existing recording database of a matching
// installation even when setup has temporarily blocked normal recording.
func MaintainGeneration(ctx context.Context, root, generation string) error {
	return MaintainGenerationWithClock(ctx, root, generation, time.Now)
}

func MaintainGenerationWithClock(ctx context.Context, root, generation string, now func() time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return state.MaintainGeneration(ctx, root, generation, func(root string) error {
		db, err := openDatabase(ctx, root, false)
		if errors.Is(err, errNoDatabase) {
			return nil
		}
		if err != nil {
			return err
		}
		store := Store{config: state.Config{Root: root, RetentionDays: state.DefaultRetentionDays}}
		_, err = store.maintain(ctx, db, now())
		closeErr := db.Close()
		if err == nil && closeErr != nil {
			return errors.New("cannot close local recording database")
		}
		return err
	})
}
