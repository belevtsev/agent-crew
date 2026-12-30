package recording

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func TestModelUsageReplayAndRetention(t *testing.T) {
	ctx := context.Background()
	s, config := setup(t, true)
	const thread = "THREAD_CANARY_87161"
	const request = "REQUEST_CANARY_52863"
	usage := Input{Client: Codex, Session: privateSession, Usage: &TokenUsage{Thread: thread, Request: request, Attempt: 1, Total: 17}}
	observe(t, s, usage, ModelUsage)
	if _, err := os.Stat(filepath.Join(config.Root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unenrolled model usage created a database: %v", err)
	}
	id := enroll(t, s, privateSession)
	if got := read(t, s, id, nil); got.RecordedTokens != "" || got.Through != 1 {
		t.Fatalf("legacy-shaped recording at enrollment = %+v", got)
	}
	s.now = func() time.Time { return syntheticTime.Add(time.Hour) }
	unreported := usage
	unreported.Usage = nil
	observe(t, s, unreported, ModelUsage)
	usage.Usage.Total = 0
	const deliveries = 6
	errs := make(chan error, deliveries)
	for range deliveries {
		go func() { errs <- observeErr(s, usage, ModelUsage) }()
	}
	for range deliveries {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	usage.Usage = &TokenUsage{Thread: thread, Request: request, Attempt: 2, Total: math.MaxInt64}
	observe(t, s, usage, ModelUsage)
	usage.Usage = &TokenUsage{Thread: thread + "-child", Request: request, Attempt: 2, Total: math.MaxInt64}
	observe(t, s, usage, ModelUsage)
	usage.Usage.Total = 19
	s.now = func() time.Time { return syntheticTime.Add(2 * time.Hour) }
	observe(t, s, usage, ModelUsage)
	unrelated := usage
	unrelated.Session = fixtureCodexSession(syntheticTime, 2)
	observe(t, s, unrelated, ModelUsage)
	unrelated.Client, unrelated.Session = Claude, privateSession
	observe(t, s, unrelated, ModelUsage)
	const both = "18446744073709551614"
	for _, tc := range []struct {
		cursor uint64
		want   string
	}{{0, ""}, {1, ""}, {2, "0"}, {3, "9223372036854775807"}, {4, both}} {
		if got := read(t, s, id, &tc.cursor); got.RecordedTokens != tc.want || got.Through != tc.cursor || len(got.Snapshot.Agents) != 0 {
			t.Fatalf("cursor %d = %+v, want recorded total %q and no agents", tc.cursor, got, tc.want)
		}
	}
	last := syntheticTime.Add(time.Hour)
	if live := read(t, s, id, nil); live.RecordedTokens != both || live.Through != 4 || !live.Session.LastActivity.Equal(last) {
		t.Fatalf("retry or unrelated usage changed live total/cursor/time: %+v", live)
	}
	observe(t, s, Input{Client: Codex, Session: privateSession}, Resume)
	usage.Usage.Attempt++
	observe(t, s, usage, ModelUsage)
	if live := read(t, s, id, nil); !live.Session.Ended || live.RecordedTokens != both || live.Through != 5 {
		t.Fatalf("usage after a resume affected the recording: %+v", live)
	}
	assertFilesExclude(t, config.Root, thread, request, privateSession)
	s.now = func() time.Time { return last.Add(30 * 24 * time.Hour) }
	if err := s.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	var rows int
	err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		return db.QueryRowContext(ctx, "SELECT COUNT(*) FROM model_usage").Scan(&rows)
	})
	if err != nil || rows != 0 {
		t.Fatalf("expired usage rows = %d, error = %v", rows, err)
	}
	if err := state.Disable(ctx, config.Root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(config.Root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("disabled store retains the usage database: %v", err)
	}
}
