package recording

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

func databaseBytes(t *testing.T, config state.Config) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(config.Root, state.DatabaseName))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func storedClock(t *testing.T, s *Store) time.Time {
	t.Helper()
	var latest int64
	err := s.operation(context.Background(), false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		return db.QueryRowContext(ctx, "SELECT latest FROM recording_clock").Scan(&latest)
	})
	if err != nil {
		t.Fatal(err)
	}
	return time.Unix(0, latest).UTC()
}

func TestReadsDoNotWriteUnchangedClock(t *testing.T) {
	s, config := setup(t)
	id := enroll(t, s, privateSession)
	reads := func(at time.Time) {
		t.Helper()
		s.now = func() time.Time { return at }
		list(t, s)
		read(t, s, id, nil)
		if _, err := s.ListPage(context.Background(), "", id); err != nil {
			t.Fatal(err)
		}
	}
	before := databaseBytes(t, config)
	reads(syntheticTime.Add(time.Minute - time.Nanosecond))
	if !bytes.Equal(before, databaseBytes(t, config)) {
		t.Error("reads within a minute wrote to the database")
	}
	reads(syntheticTime.Add(time.Minute))
	if got := storedClock(t, s); !got.Equal(syntheticTime.Add(time.Minute)) {
		t.Errorf("clock after a minute = %v", got)
	}

	// Admission records its time at once.
	at := syntheticTime.Add(time.Minute + time.Second)
	s.now = func() time.Time { return at }
	observe(t, s, Input{Client: Claude, Session: "claude"}, Startup)
	if got := storedClock(t, s); !got.Equal(at) {
		t.Errorf("clock after admission = %v, want %v", got, at)
	}

	// A read that removes rows also records its time. A clock that moves back
	// afterwards cannot make the removed rows current again.
	at = syntheticTime.Add(30*24*time.Hour - time.Second)
	reads(at)
	s.now = func() time.Time { return at.Add(time.Second) }
	if got := list(t, s); len(got) != 0 {
		t.Fatalf("expired recordings = %d", len(got))
	}
	if got := storedClock(t, s); !got.Equal(at.Add(time.Second)) {
		t.Errorf("clock after expiry = %v, want %v", got, at.Add(time.Second))
	}
}

func TestSessionCountAndClockAheadOnlyInspect(t *testing.T) {
	ctx := context.Background()
	s, config := setup(t)
	if count, err := SessionCount(ctx, config.Root, config.Generation); err != nil || count != 0 {
		t.Errorf("sessions without a database = %d, %v", count, err)
	}
	if ahead, err := ClockAhead(ctx, config.Root, config.Generation, syntheticTime); err != nil || ahead != 0 {
		t.Errorf("clock without a database = %v, %v", ahead, err)
	}
	if _, err := os.Stat(filepath.Join(config.Root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("inspection created a database: %v", err)
	}
	enroll(t, s, privateSession)
	before := databaseBytes(t, config)
	if count, err := SessionCount(ctx, config.Root, config.Generation); err != nil || count != 1 {
		t.Errorf("sessions = %d, %v, want 1", count, err)
	}
	for wall, want := range map[time.Time]time.Duration{
		syntheticTime.Add(-10 * time.Minute): 10 * time.Minute, syntheticTime: 0, syntheticTime.Add(time.Hour): 0,
	} {
		if ahead, err := ClockAhead(ctx, config.Root, config.Generation, wall); err != nil || ahead != want {
			t.Errorf("stored clock is ahead of %v by %v, %v, want %v", wall, ahead, err, want)
		}
	}
	if !bytes.Equal(before, databaseBytes(t, config)) {
		t.Error("inspection wrote to the database")
	}
	const other = "00000000000000000000000000000000"
	if _, err := SessionCount(ctx, config.Root, other); err == nil {
		t.Error("another generation returned a session count")
	}
	if _, err := ClockAhead(ctx, config.Root, other, syntheticTime); err == nil {
		t.Error("another generation returned a clock")
	}
	if err := os.WriteFile(filepath.Join(config.Root, state.DatabaseName), []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := SessionCount(ctx, config.Root, config.Generation); !errors.Is(err, ErrDamagedDatabase) {
		t.Errorf("session count of a damaged database = %v", err)
	}
	if _, err := ClockAhead(ctx, config.Root, config.Generation, syntheticTime); !errors.Is(err, ErrDamagedDatabase) {
		t.Errorf("clock of a damaged database = %v", err)
	}
}

func TestClockAheadNamesADamagedClockPage(t *testing.T) {
	ctx := context.Background()
	s, config := setup(t)
	enroll(t, s, privateSession)
	path := filepath.Join(config.Root, state.DatabaseName)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var page, size int
	if err := db.QueryRow("SELECT rootpage, page_size FROM sqlite_schema, pragma_page_size WHERE name='recording_clock'").Scan(&page, &size); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	data := databaseBytes(t, config)
	copy(data[(page-1)*size:page*size], bytes.Repeat([]byte{0xff}, size))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ClockAhead(ctx, config.Root, config.Generation, syntheticTime); !errors.Is(err, ErrDamagedDatabase) {
		t.Errorf("clock on a damaged page = %v", err)
	}
}

func TestRecordingIDFindsTheClaudeSessionWithoutWriting(t *testing.T) {
	s, config := setup(t)
	input := Input{Client: Claude, Session: "claude", Project: privateProject, Call: "call"}
	observe(t, s, input, Startup)
	var err error
	if input.Receipt, err = s.IssueClaudeEnrollment(context.Background(), input.Session, input.Call); err != nil {
		t.Fatal(err)
	}
	observe(t, s, input, Enroll)
	id := list(t, s)[0].ID
	before := databaseBytes(t, config)
	if got := s.RecordingID("claude"); got != id {
		t.Errorf("recording ID = %q, want %q", got, id)
	}
	if got := s.RecordingID("other"); got == id || len(got) != identityLength {
		t.Errorf("ID of another session = %q", got)
	}
	if !bytes.Equal(before, databaseBytes(t, config)) {
		t.Error("computing an ID wrote to the database")
	}
	deactivate(t, config)
	if got := s.RecordingID("claude"); got != "" {
		t.Errorf("ID after recording was turned off = %q", got)
	}
}
