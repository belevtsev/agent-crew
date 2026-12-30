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
	Prompt     Kind = "prompt"
	TurnEnd    Kind = "turn_end"
	SessionEnd Kind = "session_end"
	ModelUsage Kind = "model_usage"
	PlanUpdate Kind = "plan_update"
)

type DetailKind string

const (
	CommandDetail DetailKind = "command"
	OutputDetail  DetailKind = "output"
	MessageDetail DetailKind = "message"
)

type Detail struct {
	Kind DetailKind
	Text string
}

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
	Message                  string
}

// Input is transient host data. Details carry only selected visible fields.
type Input struct {
	Client                                                          Client
	Kind                                                            Kind
	Session, Project, Actor, Parent, Target, Turn, Call, Role, Tool string
	TargetRole                                                      string
	Model, Effort                                                   string
	// A native event can report an unsupported model without retaining its name.
	ModelReported bool
	ToolPhase     string
	Receipt       string
	Details       []Detail
	Usage         *TokenUsage
	Assignment    *ForegroundAssignment
	Plan          *Plan
	// Text is unclassified. Observe does not record it.
	Text string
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
	Text      string    `json:"text,omitempty"`
}

type View struct {
	RecordedTokens string                      `json:"recorded_tokens,omitempty"`
	Session        Summary                     `json:"session"`
	Through        uint64                      `json:"through"`
	Snapshot       replay.Snapshot             `json:"snapshot"`
	Activity       []Activity                  `json:"activity"`
	Observed       map[string]ModelObservation `json:"-"`
	Plan           *Plan                       `json:"plan,omitempty"`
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
var ErrInvalidCursor = errors.New("invalid recording cursor")
