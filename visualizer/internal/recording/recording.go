// Package recording admits, records, and replays active local workflows.
package recording

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

type Client string

const (
	Codex  Client = "codex"
	Claude Client = "claude"
)

type Kind string

const (
	Startup    Kind = "startup"
	Resume     Kind = "resume"
	Compact    Kind = "compact"
	Enroll     Kind = "enroll"
	Start      Kind = "start"
	Stop       Kind = "stop"
	Complete   Kind = "complete"
	Dispatch   Kind = "dispatch"
	Handoff    Kind = "handoff"
	Tool       Kind = "tool"
	TurnEnd    Kind = "turn_end"
	SessionEnd Kind = "session_end"
	ModelUsage Kind = "model_usage"
	PlanUpdate Kind = "plan_update"
	// Interrupted records its caller as the actor and the worker as the target.
	Interrupted Kind = "interrupted"
	// Active is a hidden row: the worker ran a turn whose start was not observed.
	Active Kind = "active"
	// ToolBinding links a Claude tool call to its session and is never activity.
	ToolBinding Kind = "tool_binding"
)

// TokenUsage is a transient provider report for one model request attempt.
type TokenUsage struct {
	Thread, Request string
	Attempt         uint32
	Total           int64
}

// ForegroundAssignment records the Claude invocation observed with a result.
// The completion's Parent is the caller and its Actor is the recipient.
type ForegroundAssignment struct {
	CallerParent, CallerRole string
}

// Input is transient host data. It has no field for prompts, messages, commands
// or output.
type Input struct {
	Client                                                          Client
	Kind                                                            Kind
	Session, Project, Actor, Parent, Target, Turn, Call, Role, Tool string
	TargetRole                                                      string
	Model, Effort                                                   string
	// AgentPath is a Codex task path: the started agent's own path, a dispatched
	// child's path, or the target of a handoff or interruption. A relative path
	// starts at the actor. Only its keyed hash is stored.
	AgentPath string
	// Fallback marks a role taken from a packaged fallback task name.
	Fallback bool
	// Untyped marks an agent event that names no agent type.
	Untyped bool
	// A native event can report an unsupported model without retaining its name.
	ModelReported bool
	ToolPhase     string
	Receipt       string
	Usage         *TokenUsage
	Assignment    *ForegroundAssignment
	Plan          *Plan
}

type Summary struct {
	ID           string    `json:"id"`
	Project      string    `json:"project"`
	Client       Client    `json:"client"`
	StartedAt    time.Time `json:"started_at"`
	LastActivity time.Time `json:"last_activity"`
	Through      uint64    `json:"through"`
	Ended        bool      `json:"ended"`
}

type Activity struct {
	Sequence  uint64    `json:"sequence"`
	At        time.Time `json:"at"`
	Kind      string    `json:"kind"`
	Actor     string    `json:"actor,omitempty"`
	Parent    string    `json:"parent,omitempty"`
	Target    string    `json:"target,omitempty"`
	Role      string    `json:"role,omitempty"`
	Tool      string    `json:"tool,omitempty"`
	ToolPhase string    `json:"tool_phase,omitempty"`
}

// Hidden reports rows that support the state of a recording but are not
// workflow activity of their own.
func (a Activity) Hidden() bool {
	return a.Kind == string(ModelUsage) || a.Kind == string(Active)
}

type View struct {
	RecordedTokens string                      `json:"recorded_tokens,omitempty"`
	Session        Summary                     `json:"session"`
	Through        uint64                      `json:"through"`
	Snapshot       replay.Snapshot             `json:"snapshot"`
	Activity       []Activity                  `json:"activity"`
	Observed       map[string]ModelObservation `json:"-"`
	// Fallback holds workers that ran a packaged role as a default agent.
	Fallback map[string]bool `json:"-"`
	Plan     *Plan           `json:"plan,omitempty"`
}

type Reader interface {
	List(context.Context) ([]Summary, error)
	Read(context.Context, string, *uint64) (View, error)
}

// SessionPage includes at most 128 sessions and an optional selected session
// from the same read, even when that session lies outside the page.
type SessionPage struct {
	Sessions []Summary
	Selected *Summary
	HasMore  bool
}

type PageReader interface {
	ListPage(ctx context.Context, cursor, selected string) (SessionPage, error)
}

// SessionCursor continues a listing immediately after summary's sort position.
func SessionCursor(summary Summary) string {
	return strconv.FormatInt(summary.LastActivity.UnixNano(), 10) + ":" + summary.ID
}

// ValidateSessionPage accepts the empty first-page cursor and an optional
// selected session ID, as well as canonical keyset cursors.
func ValidateSessionPage(cursor, selected string) error {
	_, _, err := sessionPagePosition(cursor, selected)
	return err
}

func sessionPagePosition(cursor, selected string) (int64, string, error) {
	if selected != "" && !validSessionID(selected) {
		return 0, "", ErrInvalidCursor
	}
	if cursor == "" {
		return 0, "", nil
	}
	stamp, id, ok := strings.Cut(cursor, ":")
	at, err := strconv.ParseInt(stamp, 10, 64)
	if !ok || err != nil || strconv.FormatInt(at, 10) != stamp || !validSessionID(id) {
		return 0, "", ErrInvalidCursor
	}
	return at, id, nil
}

func validSessionID(id string) bool {
	return len(id) == identityLength && strings.IndexFunc(id, notHex) < 0
}

type Writer interface {
	Observe(context.Context, Input) error
}

var ErrNotFound = errors.New("recording not found")
var ErrNotEligible = errors.New("session is not eligible for recording")
var ErrAlreadyRecorded = errors.New("session is already recorded")
var ErrPlanRevision = errors.New("plan revision is not higher than the last accepted one")
var ErrInvalidCursor = errors.New("invalid recording cursor")

// ErrUnsupportedDatabase reports a recording database that this program did not
// create. Its files stay unchanged.
var ErrUnsupportedDatabase = errors.New("unsupported recording database version")

// ErrDamagedDatabase reports a file that SQLite says is corrupt or not a
// database. A locked, busy or unreachable file never counts as damaged.
var ErrDamagedDatabase = errors.New("recording database is damaged")

// RevisionError reports the last accepted plan revision with a refusal. The
// revision is zero when no plan has been accepted.
type RevisionError struct {
	Reason error
	Last   uint64
}

func (e RevisionError) Error() string { return e.Reason.Error() }
func (e RevisionError) Unwrap() error { return e.Reason }
