package recording

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrInvalidPlan = errors.New("invalid office plan")

const (
	maxPlanBytes    = 16 * 1024
	maxPlanRevision = 9007199254740991
	maxPlanSteps    = 12
	maxPlanTitle    = 80
)

type PlanStep struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

type Plan struct {
	Revision uint64     `json:"revision"`
	Steps    []PlanStep `json:"steps"`
}

// ParsePlan decodes the same strict shape for both issuance and native
// confirmation. It never includes submitted text in an error.
func ParsePlan(raw []byte) (Plan, error) {
	if len(raw) > maxPlanBytes || !utf8.Valid(raw) {
		return Plan{}, ErrInvalidPlan
	}
	fields, ok := planObject(raw)
	if !ok || len(fields) != 2 {
		return Plan{}, ErrInvalidPlan
	}
	var plan Plan
	var steps []json.RawMessage
	if json.Unmarshal(fields["revision"], &plan.Revision) != nil ||
		json.Unmarshal(fields["steps"], &steps) != nil || len(steps) < 1 || len(steps) > maxPlanSteps {
		return Plan{}, ErrInvalidPlan
	}
	plan.Steps = make([]PlanStep, 0, len(steps))
	for _, raw := range steps {
		fields, ok := planObject(raw)
		var step PlanStep
		if !ok || len(fields) != 2 || json.Unmarshal(fields["title"], &step.Title) != nil ||
			!validTitleEscapes(fields["title"]) || json.Unmarshal(fields["status"], &step.Status) != nil {
			return Plan{}, ErrInvalidPlan
		}
		plan.Steps = append(plan.Steps, step)
	}
	if !plan.Valid() {
		return Plan{}, ErrInvalidPlan
	}
	return plan, nil
}

func planObject(raw []byte) (map[string]json.RawMessage, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	start, err := dec.Token()
	if err != nil || start != json.Delim('{') {
		return nil, false
	}
	fields := make(map[string]json.RawMessage, 2)
	for dec.More() {
		token, err := dec.Token()
		name, ok := token.(string)
		if err != nil || !ok || len(fields) == 2 || fields[name] != nil {
			return nil, false
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, false
		}
		fields[name] = value
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') {
		return nil, false
	}
	_, err = dec.Token()
	return fields, errors.Is(err, io.EOF)
}

// The JSON decoder repairs lone surrogate escapes. A title must use valid
// Unicode instead of silently replacing invalid input.
func validTitleEscapes(raw []byte) bool {
	for i := 1; i < len(raw)-1; i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		// json.Unmarshal has checked the string and its escapes.
		point, _ := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		i += 4
		switch {
		case point >= 0xDC00 && point <= 0xDFFF:
			return false
		case point >= 0xD800 && point <= 0xDBFF:
			if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if err != nil || low < 0xDC00 || low > 0xDFFF {
				return false
			}
			i += 6
		}
	}
	return true
}

// Valid checks the bounded title/status contract on an already decoded plan.
func (plan Plan) Valid() bool {
	if plan.Revision == 0 || plan.Revision > maxPlanRevision || len(plan.Steps) < 1 || len(plan.Steps) > maxPlanSteps {
		return false
	}
	for _, step := range plan.Steps {
		if !utf8.ValidString(step.Title) || utf8.RuneCountInString(step.Title) > maxPlanTitle || strings.TrimSpace(step.Title) == "" {
			return false
		}
		for _, r := range step.Title {
			if !unicode.IsPrint(r) {
				return false
			}
		}
		switch step.Status {
		case "pending", "in_progress", "completed", "blocked", "skipped":
		default:
			return false
		}
	}
	return true
}

const officePlanTable = `
CREATE TABLE IF NOT EXISTS office_plans (
    session_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    revision INTEGER NOT NULL,
    body TEXT NOT NULL,
    PRIMARY KEY (session_id, sequence),
    UNIQUE (session_id, revision),
    FOREIGN KEY (session_id, sequence) REFERENCES activity(session_id, sequence) ON DELETE CASCADE
) WITHOUT ROWID`

const officePlanReceiptsTable = `
CREATE TABLE IF NOT EXISTS office_plan_receipts (
    token TEXT PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    turn_id TEXT NOT NULL,
    call_id TEXT NOT NULL,
    digest TEXT NOT NULL,
    expires_at INTEGER NOT NULL,
    UNIQUE (session_id, turn_id, call_id)
) WITHOUT ROWID`

func hasPlanTable(ctx context.Context, tx *sql.Tx, name string) (bool, error) {
	var present bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name=?)`, name).Scan(&present); err != nil {
		return false, databaseError(ctx, "cannot inspect office plan storage")
	}
	return present, nil
}

func maintainPlanReceipts(ctx context.Context, tx *sql.Tx, latest int64, rollback bool) error {
	present, err := hasPlanTable(ctx, tx, "office_plan_receipts")
	if err != nil || !present {
		return err
	}
	if rollback {
		return execute(ctx, tx, "DELETE FROM office_plan_receipts")
	}
	return execute(ctx, tx, "DELETE FROM office_plan_receipts WHERE expires_at<=?", latest)
}

func canonicalPlanTurn(client Client, session, turn, call string) (string, bool) {
	if session == "" || call == "" || len(session) > maxIdentityInput || len(call) > maxIdentityInput || len(turn) > maxIdentityInput {
		return "", false
	}
	switch client {
	case Codex:
		return turn, turn != ""
	case Claude:
		// The Claude MCP invocation does not provide an independent turn ID.
		return "", true
	default:
		return "", false
	}
}

func latestPlanRevision(ctx context.Context, tx *sql.Tx, session string) (uint64, error) {
	present, err := hasPlanTable(ctx, tx, "office_plans")
	if err != nil || !present {
		return 0, err
	}
	var revision uint64
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(revision),0) FROM office_plans WHERE session_id=?", session).Scan(&revision); err != nil {
		return 0, databaseError(ctx, "cannot read the latest office plan revision")
	}
	return revision, nil
}

// IssuePlanReceipt creates a short-lived proof for an enrolled root tool
// invocation. The pending record contains a keyed digest, never the titles.
func (s *Store) IssuePlanReceipt(ctx context.Context, client Client, session, turn, call string, plan Plan) (string, error) {
	turn, valid := canonicalPlanTurn(client, session, turn, call)
	if !valid || !plan.Valid() {
		return "", ErrNotEligible
	}
	body, err := json.Marshal(plan)
	if err != nil {
		return "", ErrInvalidPlan
	}
	var token string
	err = s.operation(ctx, false, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		wall := s.now()
		now, err := s.maintain(ctx, db, wall)
		if err != nil {
			return err
		}
		if wall.Before(now) {
			return ErrNotEligible
		}
		id := identity(key, "session", string(client), session)
		return transact(ctx, db, func(tx *sql.Tx) error {
			summary, err := getSummary(ctx, tx, id)
			if errors.Is(err, ErrNotFound) || err == nil && summary.Ended {
				return ErrNotEligible
			}
			if err != nil {
				return err
			}
			revision, err := latestPlanRevision(ctx, tx, id)
			if err != nil {
				return err
			}
			if plan.Revision <= revision {
				return ErrNotEligible
			}
			var usedCall bool
			source := identity(key, "office-plan-activity", turn, call)
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM activity WHERE session_id=? AND source=?)", id, source).Scan(&usedCall); err != nil {
				return databaseError(ctx, "cannot verify office plan call eligibility")
			}
			if usedCall {
				return ErrNotEligible
			}
			if err := execute(ctx, tx, officePlanReceiptsTable); err != nil {
				return err
			}
			var total, perSession int
			if err := tx.QueryRowContext(ctx, `SELECT count(*), count(CASE WHEN session_id=? THEN 1 END) FROM office_plan_receipts`, id).Scan(&total, &perSession); err != nil {
				return databaseError(ctx, "cannot count pending office plan receipts")
			}
			if total >= receiptLimit || perSession >= receiptSessionLimit {
				return ErrNotEligible
			}
			var raw [32]byte
			if _, err := rand.Read(raw[:]); err != nil {
				return errors.New("cannot create office plan receipt")
			}
			token = base64.RawURLEncoding.EncodeToString(raw[:])
			result, err := tx.ExecContext(ctx, `INSERT INTO office_plan_receipts VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(session_id,turn_id,call_id) DO NOTHING`,
				identity(key, "office-plan-token", token), id, identity(key, "office-plan-turn", turn),
				identity(key, "office-plan-call", call), identity(key, "office-plan-body", string(body)), now.Add(receiptTTL).UnixNano())
			if err != nil {
				return databaseError(ctx, "cannot issue office plan receipt")
			}
			return requirePlanMatch(ctx, result)
		})
	})
	if errors.Is(err, errNoDatabase) {
		err = ErrNotEligible
	}
	if err != nil {
		return "", err
	}
	return token, nil
}

func requirePlanMatch(ctx context.Context, result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return databaseError(ctx, "cannot confirm office plan receipt")
	}
	if count != 1 {
		return ErrNotEligible
	}
	return nil
}

func (s *Store) confirmPlan(ctx context.Context, input Input) error {
	turn, valid := canonicalPlanTurn(input.Client, input.Session, input.Turn, input.Call)
	if !valid || input.Kind != PlanUpdate || input.Plan == nil || !input.Plan.Valid() ||
		input.Actor != "" || input.Parent != "" || input.Target != "" || input.Role != "" || input.Assignment != nil ||
		len(input.Receipt) != base64.RawURLEncoding.EncodedLen(32) {
		return ErrNotEligible
	}
	if token, err := base64.RawURLEncoding.Strict().DecodeString(input.Receipt); err != nil || len(token) != 32 {
		return ErrNotEligible
	}
	body, err := json.Marshal(input.Plan)
	if err != nil {
		return ErrInvalidPlan
	}
	err = s.operation(ctx, false, func(ctx context.Context, db *sql.DB, key [32]byte) error {
		wall := s.now()
		now, err := s.maintain(ctx, db, wall)
		if err != nil {
			return err
		}
		if wall.Before(now) {
			return ErrNotEligible
		}
		id := identity(key, "session", string(input.Client), input.Session)
		return transact(ctx, db, func(tx *sql.Tx) error {
			summary, err := getSummary(ctx, tx, id)
			if errors.Is(err, ErrNotFound) || err == nil && summary.Ended {
				return ErrNotEligible
			}
			if err != nil {
				return err
			}
			present, err := hasPlanTable(ctx, tx, "office_plan_receipts")
			if err != nil {
				return err
			}
			if !present {
				return ErrNotEligible
			}
			revision, err := latestPlanRevision(ctx, tx, id)
			if err != nil {
				return err
			}
			if input.Plan.Revision <= revision {
				return ErrNotEligible
			}
			result, err := tx.ExecContext(ctx, `DELETE FROM office_plan_receipts
WHERE token=? AND session_id=? AND turn_id=? AND call_id=? AND digest=? AND expires_at>?`,
				identity(key, "office-plan-token", input.Receipt), id, identity(key, "office-plan-turn", turn),
				identity(key, "office-plan-call", input.Call), identity(key, "office-plan-body", string(body)), now.UnixNano())
			if err != nil {
				return databaseError(ctx, "cannot consume office plan receipt")
			}
			if err := requirePlanMatch(ctx, result); err != nil {
				return err
			}
			seq := summary.Through + 1
			source := identity(key, "office-plan-activity", turn, input.Call)
			inserted, err := appendActivity(ctx, tx, id, source, Activity{Sequence: seq, At: now, Kind: string(PlanUpdate)}, nil)
			if err != nil {
				return err
			}
			if !inserted {
				return ErrNotEligible
			}
			if err := execute(ctx, tx, officePlanTable); err != nil {
				return err
			}
			return execute(ctx, tx, "INSERT INTO office_plans VALUES (?, ?, ?, ?)", id, seq, input.Plan.Revision, string(body))
		})
	})
	if errors.Is(err, errNoDatabase) {
		return ErrNotEligible
	}
	return err
}

func readPlan(ctx context.Context, tx *sql.Tx, session string, cursor uint64) (*Plan, error) {
	present, err := hasPlanTable(ctx, tx, "office_plans")
	if err != nil || !present {
		return nil, err
	}
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT body FROM office_plans
WHERE session_id=? AND sequence<=? ORDER BY sequence DESC LIMIT 1`, session, cursor).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, databaseError(ctx, "cannot read recorded office plan")
	}
	plan, err := ParsePlan(raw)
	if err != nil {
		return nil, err
	}
	return &plan, nil
}
