package recording

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/state"
	"golang.org/x/sys/unix"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const schema = `
CREATE TABLE admissions (
    id TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL,
    eligible INTEGER NOT NULL
) WITHOUT ROWID;
CREATE TABLE receipts (
    token TEXT PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES admissions(id) ON DELETE CASCADE,
    turn_id TEXT NOT NULL,
    call_id TEXT NOT NULL,
    expires_at INTEGER NOT NULL
) WITHOUT ROWID;
CREATE INDEX receipts_by_session ON receipts(session_id);
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    project TEXT NOT NULL,
    client TEXT NOT NULL,
    started_at INTEGER NOT NULL,
    last_activity INTEGER NOT NULL,
    through INTEGER NOT NULL,
    ended INTEGER NOT NULL
) WITHOUT ROWID;
CREATE INDEX sessions_by_activity ON sessions(last_activity, id);
CREATE TABLE activity (
    session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    sequence INTEGER NOT NULL,
    source TEXT NOT NULL,
    at INTEGER NOT NULL,
    kind TEXT NOT NULL,
    actor TEXT NOT NULL,
    parent TEXT NOT NULL,
    target TEXT NOT NULL,
    role TEXT NOT NULL,
    tool TEXT NOT NULL,
    tool_phase TEXT NOT NULL,
    PRIMARY KEY (session_id, sequence),
    UNIQUE (session_id, source)
) WITHOUT ROWID;
CREATE TABLE recording_clock (
    id INTEGER PRIMARY KEY CHECK(id=1),
    latest INTEGER NOT NULL
);
INSERT INTO recording_clock VALUES (1, 0);
CREATE TABLE office_plans (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    revision INTEGER NOT NULL,
    body TEXT NOT NULL,
    PRIMARY KEY (session_id, sequence),
    UNIQUE (session_id, revision),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID;
CREATE TABLE office_plan_receipts (
    token TEXT PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    turn_id TEXT NOT NULL,
    call_id TEXT NOT NULL,
    digest TEXT NOT NULL,
    expires_at INTEGER NOT NULL,
    UNIQUE (session_id, turn_id, call_id)
) WITHOUT ROWID;
-- Current Codex models report a spawned child's task path instead of its
-- thread ID. This table joins both sides by a keyed hash of that path.
CREATE TABLE office_agent_links (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    side TEXT NOT NULL CHECK (side IN ('dispatch', 'start')),
    alias TEXT NOT NULL,
    fallback INTEGER NOT NULL,
    PRIMARY KEY (session_id, sequence),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID;
-- A Claude MCP server keeps the session ID it started with, while /clear and
-- --continue give its calls another one. The hook that runs before each call
-- knows the current session. This table keeps keyed identities only.
CREATE TABLE office_calls (
    call_id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL,
    expires_at INTEGER NOT NULL
) WITHOUT ROWID;
-- Activity supplies the replay position. The pseudonymous actor is kept here
-- because model usage activity has no actor.
CREATE TABLE agent_settings (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    actor TEXT NOT NULL,
    model TEXT NOT NULL,
    effort TEXT NOT NULL,
    model_reported INTEGER NOT NULL,
    PRIMARY KEY (session_id, sequence),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID;
CREATE TABLE model_usage (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    tokens INTEGER NOT NULL CHECK (tokens >= 0),
    PRIMARY KEY (session_id, sequence),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID;
PRAGMA user_version = 3;
`

var errStoreClosed = errors.New("recording store is closed")
var errNoDatabase = errors.New("recording database does not exist")

// Store binds a viewer or hook to one activation generation. Each operation
// opens and closes its own database handle under the cross-process state lock.
type Store struct {
	config      state.Config
	activatedAt time.Time
	closed      atomic.Bool
	now         func() time.Time
}

func Open(ctx context.Context, config state.Config) (*Store, error) {
	return OpenWithClock(ctx, config, time.Now)
}

func OpenWithClock(ctx context.Context, config state.Config, now func() time.Time) (*Store, error) {
	activatedAt, err := state.ActivatedAt(ctx, config)
	if err != nil {
		return nil, err
	}
	return &Store{config: config, activatedAt: activatedAt, now: now}, nil
}

func (s *Store) Close() error {
	s.closed.Store(true)
	return nil
}

func (s *Store) operation(ctx context.Context, create bool, op func(context.Context, *sql.DB, [32]byte) error) error {
	if s.closed.Load() {
		return errStoreClosed
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return state.WithActive(ctx, s.config, func(key [32]byte) error {
		db, err := openDatabase(ctx, s.config.Root, create)
		if err != nil {
			return err
		}
		opErr := op(ctx, db, key)
		if err := db.Close(); err != nil && opErr == nil {
			return errors.New("cannot close local recording database")
		}
		return opErr
	})
}

// databaseFile checks the recording database and returns its path.
func databaseFile(root string, create bool) (string, error) {
	path := filepath.Join(root, state.DatabaseName)
	flags := unix.O_RDWR | unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_NONBLOCK
	if create {
		flags |= unix.O_CREAT
	}
	fd, err := unix.Open(path, flags, 0o600)
	if errors.Is(err, os.ErrNotExist) && !create {
		return "", errNoDatabase
	}
	if err != nil {
		return "", errors.New("cannot open local recording database")
	}
	file := os.NewFile(uintptr(fd), path)
	info, statErr := file.Stat()
	closeErr := file.Close()
	if statErr != nil || closeErr != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		return "", errors.New("recording database must be a private regular file")
	}
	return path, nil
}

func databaseURL(path, mode string) string {
	dsn := url.URL{Scheme: "file", Path: path}
	dsn.RawQuery = "mode=" + mode + "&_pragma=foreign_keys(ON)&_pragma=secure_delete(ON)&_pragma=temp_store(MEMORY)"
	return dsn.String()
}

func openDatabase(ctx context.Context, root string, create bool) (*sql.DB, error) {
	path, err := databaseFile(root, create)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", databaseURL(path, "rw"))
	if err != nil {
		return nil, errors.New("cannot initialize local recording database")
	}
	db.SetMaxOpenConns(1)
	if err := initialize(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initialize(ctx context.Context, db *sql.DB) error {
	created, err := databaseCreated(ctx, db)
	if err != nil || created {
		return err
	}
	return transact(ctx, db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, schema); err != nil {
			return databaseError(ctx, "cannot initialize recording database schema")
		}
		return nil
	})
}

// databaseCreated reports whether the database holds the current schema. Only
// an empty database counts as new. Any other content is refused, so it is
// never taken for a store without recordings.
func databaseCreated(ctx context.Context, db *sql.DB) (bool, error) {
	var version int
	var empty bool
	if err := db.QueryRowContext(ctx, "SELECT user_version, NOT EXISTS (SELECT 1 FROM sqlite_schema) FROM pragma_user_version").Scan(&version, &empty); err != nil {
		return false, readError(ctx, err, "cannot read recording database version")
	}
	if version == 3 {
		return true, nil
	}
	if version == 0 && empty {
		return false, nil
	}
	return false, ErrUnsupportedDatabase
}

func transact(ctx context.Context, db *sql.DB, operation func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return databaseError(ctx, "cannot begin recording transaction")
	}
	defer tx.Rollback()
	if err := operation(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return databaseError(ctx, "cannot commit recording transaction")
	}
	return nil
}

func databaseError(ctx context.Context, message string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New(message)
}

// readError is databaseError for a read that can also prove damage.
func readError(ctx context.Context, err error, message string) error {
	var failure *sqlite.Error
	if ctx.Err() == nil && errors.As(err, &failure) {
		switch failure.Code() & 0xff { // The low byte is the primary result code.
		case sqlite3.SQLITE_NOTADB, sqlite3.SQLITE_CORRUPT:
			return fmt.Errorf("%s: %w", message, ErrDamagedDatabase)
		}
	}
	return databaseError(ctx, message)
}

func (s *Store) cutoff(now time.Time) int64 {
	return now.Add(-time.Duration(s.config.RetentionDays) * 24 * time.Hour).UnixNano()
}

func (s *Store) Observe(ctx context.Context, input Input) error {
	if input.Kind == PlanUpdate || input.Plan != nil {
		return s.confirmPlan(ctx, input)
	}
	if !validInput(input) {
		if input.Kind == Enroll {
			return ErrNotEligible
		}
		return nil
	}
	useAdmission := input.Kind == Startup || input.Kind == Resume
	issued := time.Time{}
	if useAdmission && input.Client == Codex {
		issued = codexIssuance(input.Session)
	}
	// Existing recordings can still be closed by a resume whose identifier
	// cannot authorize a fresh admission. Such an event never creates a store.
	create := useAdmission && (input.Client == Claude || !issued.IsZero())
	err := s.operation(ctx, create, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		wall := s.now()
		now, err := s.maintain(ctx, db, wall)
		if err != nil {
			return err
		}
		session := identity(key, "session", string(input.Client), input.Session)
		return transact(ctx, db, func(tx *sql.Tx) error {
			return s.observe(ctx, tx, key, session, input, wall, now, issued)
		})
	})
	if errors.Is(err, errNoDatabase) {
		if input.Kind == Enroll {
			return ErrNotEligible
		}
		return nil
	}
	return err
}

func (s *Store) observe(ctx context.Context, tx *sql.Tx, key [32]byte, session string, input Input, wall, now, issued time.Time) error {
	summary, err := getSummary(ctx, tx, session)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	switch input.Kind {
	case ToolBinding:
		return bindToolCall(ctx, tx, key, session, input, wall, now)
	case Compact:
		if summary.ID == "" {
			return execute(ctx, tx, "UPDATE admissions SET eligible=0 WHERE id=?", session)
		}
		return nil
	case Startup, Resume:
		if summary.ID != "" {
			if input.Kind == Resume && !summary.Ended {
				_, err := appendActivity(ctx, tx, session, string(Resume), Activity{
					Sequence: summary.Through + 1, At: now, Kind: string(Resume),
				}, nil)
				return err
			}
			return nil
		}
		return s.observeAdmission(ctx, tx, session, input, wall, now, issued)
	}

	var project string
	if input.Project != "" {
		project = identity(key, "project", input.Project)
	}
	if input.Kind == Enroll {
		if err := consumeReceipt(ctx, tx, key, session, input, now); err != nil {
			return err
		}
		return enrollSession(ctx, tx, summary, session, project, input.Client, now)
	}
	if errors.Is(err, ErrNotFound) {
		if input.Kind == SessionEnd {
			return execute(ctx, tx, "UPDATE admissions SET eligible=0 WHERE id=?", session)
		}
		return nil
	}
	if summary.Ended || (project != "" && project != summary.Project) {
		return nil
	}

	source, activity := normalize(key, session, input)
	if source == "" {
		return nil
	}
	var alias string
	if input.AgentPath != "" {
		if alias, err = agentAlias(ctx, tx, key, session, activity.Actor, input.AgentPath); err != nil {
			return err
		}
	}
	switch input.Kind {
	case Start, Stop:
		source, err = lifecycleSource(ctx, tx, key, session, source, activity.Actor, input)
		if err != nil || source == "" {
			return err
		}
	case Handoff, Interrupted:
		if alias != "" {
			if activity.Target, err = latestStart(ctx, tx, session, alias); err != nil {
				return err
			}
		}
		if input.Kind == Interrupted {
			applies, err := stopsWorker(ctx, tx, key, session, activity.Target, input)
			if err != nil || !applies {
				return err
			}
		}
	}
	activity.Sequence = summary.Through + 1
	activity.At = now
	if activity.At.Before(summary.LastActivity) {
		activity.At = summary.LastActivity
	}
	active, err := activeSource(ctx, tx, key, session, input)
	if err != nil {
		return err
	}
	if active != "" {
		row := Activity{
			Sequence: activity.Sequence, At: activity.At, Kind: string(Active),
			Actor: agentIdentity(key, session, input.Actor), Role: allowedRole(input.Role),
		}
		if _, err := appendActivity(ctx, tx, session, active, row, nil); err != nil {
			return err
		}
		activity.Sequence++
	}
	if input.Kind == Active {
		return nil
	}
	observed := NormalizeModelObservation(input.Client, input.Model, input.Effort)
	modelReported := input.ModelReported || input.Model != ""
	if input.Assignment != nil {
		// A foreground result first supplies the caller-to-child assignment and
		// also proves completion. Give both that observation's timestamp and
		// commit them together. A repeated invocation cannot retarget the pair.
		dispatchSource, dispatch := normalize(key, session, input.foregroundDispatch())
		dispatch.Sequence, dispatch.At = activity.Sequence, activity.At
		inserted, err := appendActivity(ctx, tx, session, dispatchSource, dispatch, nil)
		if err != nil || !inserted {
			return err
		}
		if err := appendAgentSettings(ctx, tx, session, dispatch, observed, modelReported); err != nil {
			return err
		}
		// The tool ran in the foreground caller, not in the child
		// whose completion is represented by the next activity.
		observed = ModelObservation{}
		modelReported = false
		activity.Sequence++
	}
	inserted, err := appendActivity(ctx, tx, session, source, activity, input.Usage)
	if err != nil || !inserted {
		return err
	}
	if alias != "" && (input.Kind == Start || input.Kind == Dispatch) {
		side := "start"
		if input.Kind == Dispatch {
			side = "dispatch"
		}
		if err := appendAgentLink(ctx, tx, session, activity.Sequence, side, alias, input.Fallback); err != nil {
			return err
		}
	}
	switch input.Kind {
	case Start, Stop, Complete, Tool, Dispatch, Handoff, Interrupted:
		return appendAgentSettings(ctx, tx, session, activity, observed, modelReported)
	case ModelUsage:
		if input.Actor != "" && input.Actor != input.Session && input.Actor == input.Usage.Thread {
			activity.Actor = agentIdentity(key, session, input.Actor)
			return appendAgentSettings(ctx, tx, session, activity, ModelObservation{Model: observed.Model}, modelReported)
		}
	}
	return nil
}

func enrollSession(ctx context.Context, tx *sql.Tx, summary Summary, session, project string, client Client, now time.Time) error {
	if summary.ID != "" {
		if summary.Project == project && !summary.Ended {
			return nil
		}
		return ErrNotEligible
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM admissions WHERE id=? AND eligible=1 AND expires_at>?", session, now.UnixNano())
	if err != nil {
		return databaseError(ctx, "cannot confirm recording admission")
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return databaseError(ctx, "cannot count confirmed recording admissions")
	}
	if updated == 0 {
		return ErrNotEligible
	}
	if err := execute(ctx, tx, `INSERT INTO sessions VALUES (?, ?, ?, ?, ?, 0, 0)`, session, project, client, now.UnixNano(), now.UnixNano()); err != nil {
		return err
	}
	_, err = appendActivity(ctx, tx, session, "enroll", Activity{Sequence: 1, At: now, Kind: string(Enroll)}, nil)
	return err
}

func appendActivity(ctx context.Context, tx *sql.Tx, session, source string, a Activity, usage *TokenUsage) (bool, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO activity
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(session_id, source) DO NOTHING`, session, a.Sequence, source, a.At.UnixNano(), a.Kind, a.Actor, a.Parent, a.Target, a.Role, a.Tool, a.ToolPhase)
	if err != nil {
		return false, databaseError(ctx, "cannot append recording activity")
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, databaseError(ctx, "cannot count appended recording activity")
	}
	if inserted == 0 {
		return false, nil
	}
	if usage != nil {
		if err := appendModelUsage(ctx, tx, session, a.Sequence, usage.Total); err != nil {
			return false, err
		}
	}
	if a.Kind == string(Resume) {
		// Resume ends capture. Its timestamp is visible in the sequence, but
		// it is outside the recorded workflow and does not extend retention.
		return true, execute(ctx, tx, `UPDATE sessions SET through=?, ended=1 WHERE id=?`, a.Sequence, session)
	}
	return true, execute(ctx, tx, `UPDATE sessions SET through=?, last_activity=?, ended=? WHERE id=?`, a.Sequence, a.At.UnixNano(), a.Kind == string(SessionEnd), session)
}

func execute(ctx context.Context, tx *sql.Tx, statement string, values ...any) error {
	if _, err := tx.ExecContext(ctx, statement, values...); err != nil {
		return databaseError(ctx, "cannot update local recording database")
	}
	return nil
}

const summaryColumns = "id, project, client, started_at, last_activity, through, ended"

type scanner interface{ Scan(...any) error }

func scanSummary(ctx context.Context, row scanner) (Summary, error) {
	var s Summary
	var started, last int64
	err := row.Scan(&s.ID, &s.Project, &s.Client, &started, &last, &s.Through, &s.Ended)
	if errors.Is(err, sql.ErrNoRows) {
		return Summary{}, ErrNotFound
	}
	if err != nil {
		return Summary{}, databaseError(ctx, "cannot read recording session")
	}
	s.StartedAt, s.LastActivity = time.Unix(0, started).UTC(), time.Unix(0, last).UTC()
	return s, nil
}

func getSummary(ctx context.Context, tx *sql.Tx, id string) (Summary, error) {
	return scanSummary(ctx, tx.QueryRowContext(ctx, "SELECT "+summaryColumns+" FROM sessions WHERE id=?", id))
}

func (s *Store) List(ctx context.Context) ([]Summary, error) {
	summaries := []Summary{}
	err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		if err := s.maintainForRead(ctx, db); err != nil {
			return err
		}
		rows, err := db.QueryContext(ctx, "SELECT "+summaryColumns+" FROM sessions ORDER BY last_activity DESC, id")
		if err != nil {
			return databaseError(ctx, "cannot list recording sessions")
		}
		defer rows.Close()
		for rows.Next() {
			summary, err := scanSummary(ctx, rows)
			if err != nil {
				return err
			}
			summaries = append(summaries, summary)
		}
		if rows.Err() != nil {
			return databaseError(ctx, "cannot finish listing recording sessions")
		}
		return nil
	})
	if errors.Is(err, errNoDatabase) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return summaries, nil
}

func (s *Store) ListPage(ctx context.Context, cursor, selected string) (SessionPage, error) {
	const limit = 128
	at, after, err := sessionPagePosition(cursor, selected)
	if err != nil {
		return SessionPage{}, err
	}
	page := SessionPage{Sessions: make([]Summary, 0, limit)}
	err = s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		if err := s.maintainForRead(ctx, db); err != nil {
			return err
		}
		return transact(ctx, db, func(tx *sql.Tx) error {
			if selected != "" {
				summary, err := getSummary(ctx, tx, selected)
				if err == nil {
					page.Selected = &summary
				} else if !errors.Is(err, ErrNotFound) {
					return err
				}
			}
			query := "SELECT " + summaryColumns + " FROM sessions"
			var args []any
			if after != "" {
				query += " WHERE last_activity < ? OR (last_activity = ? AND id > ?)"
				args = append(args, at, at, after)
			}
			query += " ORDER BY last_activity DESC, id ASC LIMIT ?"
			args = append(args, limit+1)
			rows, err := tx.QueryContext(ctx, query, args...)
			if err != nil {
				return databaseError(ctx, "cannot list a page of recording sessions")
			}
			defer rows.Close()
			for rows.Next() {
				if len(page.Sessions) == limit {
					page.HasMore = true
					break
				}
				summary, err := scanSummary(ctx, rows)
				if err != nil {
					return err
				}
				page.Sessions = append(page.Sessions, summary)
			}
			if rows.Err() != nil {
				return databaseError(ctx, "cannot finish listing a page of recording sessions")
			}
			return nil
		})
	})
	if err != nil && !errors.Is(err, errNoDatabase) {
		return SessionPage{}, err
	}
	return page, nil
}

func (s *Store) Read(ctx context.Context, id string, through *uint64) (View, error) {
	var view View
	err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		if err := s.maintainForRead(ctx, db); err != nil {
			return err
		}
		return transact(ctx, db, func(tx *sql.Tx) error {
			if !validSessionID(id) {
				return ErrNotFound
			}
			summary, err := getSummary(ctx, tx, id)
			if err != nil {
				return err
			}
			cursor := summary.Through
			if through != nil {
				cursor = *through
			}
			if cursor > summary.Through {
				return ErrInvalidCursor
			}
			activity, events, fallback, err := readActivity(ctx, tx, id, cursor)
			if err != nil {
				return err
			}
			view, err = projectView(summary, cursor, activity, events)
			if err != nil {
				return err
			}
			view.Fallback = fallback
			view.Observed, err = readAgentSettings(ctx, tx, summary, cursor)
			if err != nil {
				return err
			}
			view.Plan, err = readPlan(ctx, tx, id, cursor)
			if err != nil {
				return err
			}
			if summary.Client == Codex {
				view.RecordedTokens, err = readModelUsage(ctx, tx, id, cursor)
			}
			return err
		})
	})
	if errors.Is(err, errNoDatabase) {
		err = ErrNotFound
	}
	if err != nil {
		return View{}, err
	}
	return view, nil
}

func notHex(ch rune) bool {
	return (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f')
}

func (s *Store) Prune(ctx context.Context) error {
	err := s.operation(ctx, false, func(ctx context.Context, db *sql.DB, _ [32]byte) error {
		_, err := s.maintain(ctx, db, s.now())
		return err
	})
	if errors.Is(err, errNoDatabase) {
		return nil
	}
	return err
}
