package recording

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	identityLength   = sha256.Size * 2
	maxIdentityInput = 4096
	maxRawDetail     = 16 * 1024
	maxStoredDetail  = 1024
)

// The activity schema stores one role per row. An assigned dispatch stores
// its child's verified fallback role in that field. Projection restores the
// usual dispatch kind and attaches the role only to the linked child.
const assignedDispatch Kind = "assigned_dispatch"

func identity(key [32]byte, scope string, parts ...string) string {
	h := hmac.New(sha256.New, key[:])
	h.Write([]byte(scope))
	for _, part := range parts {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(part)))
		h.Write(size[:])
		h.Write([]byte(part))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func validInput(in Input) bool {
	if (in.Client != Codex && in.Client != Claude) || in.Session == "" {
		return false
	}
	for _, value := range []string{in.Session, in.Project, in.Actor, in.Parent, in.Target, in.Turn, in.Call, in.AgentPath} {
		if len(value) > maxIdentityInput {
			return false
		}
	}
	if in.Kind != ModelUsage && in.Usage != nil {
		return false
	}
	if in.Assignment != nil && (in.Client != Claude || in.Kind != Complete ||
		in.ToolPhase != "after" || (in.Tool != "Agent" && in.Tool != "Task") ||
		in.Call == "" || in.Parent == in.Actor || len(in.Assignment.CallerParent) > maxIdentityInput) {
		return false
	}
	switch in.Kind {
	case ModelUsage:
		return in.Client == Codex && in.Usage != nil && in.Usage.Attempt > 0 && in.Usage.Total >= 0 &&
			in.Usage.Thread != "" && len(in.Usage.Thread) <= maxIdentityInput &&
			in.Usage.Request != "" && len(in.Usage.Request) <= maxIdentityInput
	case Startup, Resume, Compact, Dispatch, Handoff, Tool, Prompt, TurnEnd, SessionEnd:
		return true
	case Enroll:
		return filepath.IsAbs(in.Project) && filepath.Clean(in.Project) == in.Project && !strings.ContainsRune(in.Project, 0)
	case Start, Stop, Complete:
		return in.Actor != ""
	case Interrupted:
		return in.Call != ""
	case Active:
		return in.Client == Codex && in.Actor != "" && in.Turn != ""
	case ToolBinding:
		return in.Client == Claude && in.Call != ""
	default:
		return false
	}
}

func (in Input) foregroundDispatch() Input {
	return Input{
		Client: in.Client, Session: in.Session, Kind: Dispatch,
		Actor: in.Parent, Parent: in.Assignment.CallerParent, Target: in.Actor,
		Role: in.Assignment.CallerRole, Tool: in.Tool, ToolPhase: in.ToolPhase, Call: in.Call, Turn: in.Turn,
		Details: []Detail{{Kind: MessageDetail, Text: in.Assignment.Message}},
	}
}

func normalize(key [32]byte, session string, in Input, detailed bool) (string, Activity) {
	if in.Kind == ModelUsage {
		source := identity(key, "event/"+string(ModelUsage), session, in.Usage.Thread, in.Usage.Request,
			strconv.FormatUint(uint64(in.Usage.Attempt), 10))
		return source, Activity{Kind: string(ModelUsage)}
	}
	a := Activity{
		Kind:   string(in.Kind),
		Actor:  agentIdentity(key, session, in.Actor),
		Parent: agentIdentity(key, session, in.Parent),
		Target: agentIdentity(key, session, in.Target),
		Role:   allowedRole(in.Role),
	}
	switch in.Kind {
	case Tool, Dispatch, Handoff, Interrupted, Complete:
		a.Tool = toolCategory(in.Tool)
		a.ToolPhase = toolPhase(in.ToolPhase)
	}
	if role := CodexFallbackRole(in.TargetRole); role != "" && in.Kind == Dispatch && in.Client == Codex &&
		in.Target != "" && in.Call != "" && in.Tool == "spawn_agent" && a.ToolPhase == "after" {
		a.Kind, a.Role = string(assignedDispatch), role
	}
	if detailed {
		a.Text = selectedDetail(in, a.ToolPhase)
	}
	var parts []string
	switch in.Kind {
	case Start, Stop:
		parts = []string{in.Actor, in.Turn}
	case Complete:
		parts = []string{in.Actor}
	case SessionEnd:
		parts = nil
	case Tool:
		if in.Call == "" {
			return "", Activity{}
		}
		parts = []string{a.ToolPhase, in.Turn, in.Call}
	case Dispatch, Handoff, Interrupted:
		if in.Call != "" {
			parts = []string{in.Turn, in.Call}
		} else if in.Target != "" {
			parts = []string{in.Actor, in.Target, in.Turn}
		} else {
			return "", Activity{}
		}
	case Prompt, TurnEnd:
		if in.Kind == Prompt && a.Text == "" {
			return "", Activity{}
		}
		if in.Turn == "" && in.Call == "" {
			return "", Activity{}
		}
		parts = []string{in.Actor, in.Turn, in.Call}
	}
	return identity(key, "event/"+string(in.Kind), parts...), a
}

func agentIdentity(key [32]byte, session, agent string) string {
	if agent == "" {
		return ""
	}
	return identity(key, "actor", session, agent)
}

func allowedRole(raw string) string {
	if raw == "jira_writer" {
		return raw
	}
	return CodexFallbackRole(raw)
}

// CodexFallbackRole recognizes the exact packaged roles that a default agent
// can report in an Agent Crew assignment header.
func CodexFallbackRole(raw string) string {
	switch raw {
	case "architect", "coder", "coder_pro", "context_explorer", "debugger", "diagram_writer", "docs_writer", "github", "jira",
		"lookup", "reviewer", "risk_reviewer", "verifier":
		return raw
	default:
		return ""
	}
}

func toolCategory(raw string) string {
	switch raw {
	case "agent", "Agent", "Task", "spawn_agent", "send_input", "multi_agent_v1send_input", "wait_agent", "close_agent",
		"collaborationspawn_agent", "collaborationsend_message", "collaborationfollowup_task", "collaborationinterrupt_agent",
		"collaborationwait_agent", "collaborationlist_agents":
		return "agent"
	case "shell", "Bash", "exec_command":
		return "shell"
	case "file", "Read", "Write", "Edit", "MultiEdit", "NotebookEdit", "apply_patch":
		return "file"
	case "search", "Glob", "Grep":
		return "search"
	case "skill", "Skill":
		return "skill"
	case "web", "WebFetch", "WebSearch", "web_search":
		return "web"
	case "mcp", "other":
		return raw
	default:
		if strings.HasPrefix(raw, "mcp__") {
			return "mcp"
		}
		return ""
	}
}

func toolPhase(raw string) string {
	switch raw {
	case "before", "after", "failure":
		return raw
	default:
		return ""
	}
}

func selectedDetail(in Input, phase string) string {
	var allowed DetailKind
	switch in.Kind {
	case Tool:
		switch phase {
		case "before":
			allowed = CommandDetail
		case "after":
			allowed = OutputDetail
		}
	case Prompt, Dispatch, Handoff, Stop, Complete, TurnEnd:
		allowed = MessageDetail
	}
	if allowed == "" || len(in.Details) > 8 {
		return ""
	}
	for _, detail := range in.Details {
		if detail.Kind == allowed {
			return maskDetail(detail.Text)
		}
	}
	return ""
}

var hiddenReasoning = regexp.MustCompile(`(?i)<\s*/?\s*(?:analysis|think|thinking|reasoning|scratchpad)\b|"(?:analysis_content|reasoning|reasoning_content|thinking|scratchpad|chain_of_thought)"\s*:`)

var detailMasks = []*regexp.Regexp{
	regexp.MustCompile(`(?is)-----BEGIN [^\r\n]*PRIVATE KEY-----.*`),
	regexp.MustCompile(`(?i)agent-crew:enrollment-accepted:v1:[A-Za-z0-9_-]+`),
	// Receipts are 43 base64url characters. Also cover bare copies after use,
	// when the raw token and its keyed lookup have already been discarded.
	regexp.MustCompile(`[A-Za-z0-9_-]{43,}`),
	regexp.MustCompile(`(?im)\b(?:proxy-)?authorization\s*[:=]\s*[^\r\n]+`),
	regexp.MustCompile(`(?i)\b(?:bearer|basic)\s+[A-Za-z0-9_+=./-]+`),
	regexp.MustCompile(`(?i)(?:[[:alnum:]_-]*(?:password|passwd|passphrase|secret|token|api[_-]?key|access[_-]?key)[[:alnum:]_-]*)["']?(?:\s*[:=]\s*|\s+)(?:"[^"\r\n]*"|'[^'\r\n]*'|[^\s,;]+)`),
	regexp.MustCompile(`\b(?:sk-[A-Za-z0-9_-]{16,}|gh[pousr]_[A-Za-z0-9_]{16,}|github_pat_[A-Za-z0-9_]{16,}|AKIA[A-Z0-9]{16}|xox[baprs]-[A-Za-z0-9-]{12,})\b`),
	regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`),
	regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s<>"']+`),
	regexp.MustCompile(`"[^"\r\n]*[/\\][^"\r\n]*"|'[^'\r\n]*[/\\][^'\r\n]*'`),
	regexp.MustCompile(`(?:[[:alnum:]_.~+-]+[/\\]){1,}[[:alnum:]_%.~+=-]+`),
	regexp.MustCompile(`(?i)(?:[A-Z]:[\\/]|\\\\|[.~]{0,2}/)[^\s<>"',;]+`),
}

func maskDetail(text string) string {
	if len(text) > maxRawDetail || !utf8.ValidString(text) || hiddenReasoning.MatchString(text) {
		return ""
	}
	// Control characters can change terminal rendering or split sanitizer matches.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.ContainsFunc(text, func(r rune) bool {
		return !unicode.IsGraphic(r) && r != '\n' && r != '\t'
	}) {
		return ""
	}
	for _, pattern := range detailMasks {
		text = pattern.ReplaceAllString(text, "[redacted]")
	}
	text = strings.TrimSpace(text)
	if len(text) > maxStoredDetail {
		end := maxStoredDetail
		for !utf8.RuneStart(text[end]) {
			end--
		}
		return text[:end]
	}
	return text
}
