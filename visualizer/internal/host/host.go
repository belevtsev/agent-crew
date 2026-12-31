// Package host projects native client hook envelopes into recording inputs.
package host

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/belevtsev/agent-crew/visualizer/internal/contract"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	MaxEnvelopeBytes        = 1 << 20
	MaxDetailBytes          = 4096
	BeginTool               = "mcp__agent_crew__begin"
	ClaudeBeginTool         = "mcp__plugin_agent-crew-visualizer_agent_crew__begin"
	PluginClaudeBeginTool   = "mcp__plugin_agent-crew_agent_crew__begin"
	BeginReceipt            = contract.BeginReceipt
	claudeBeginServer       = "plugin:agent-crew-visualizer:agent_crew"
	pluginClaudeBeginServer = "plugin:agent-crew:agent_crew"
)

var (
	ErrIgnored              = errors.New("hook event ignored")
	ErrTooLarge             = errors.New("hook envelope exceeds size limit")
	ErrMalformed            = errors.New("invalid hook envelope")
	ErrUnverifiedEnrollment = errors.New("hook enrollment provenance unavailable")
)

// EnrollmentCandidate is an unverified begin result. Its Receipt is for atomic
// admission only and must never become workflow detail.
type EnrollmentCandidate struct {
	Session string
	Project string
	Turn    string
	Call    string
	Receipt string
}

// Decode reads one hook envelope and projects workflow metadata only.
func Decode(client recording.Client, stream io.Reader) (recording.Input, error) {
	return decode(client, stream, false)
}

// DecodeDetailed also projects supported visible text fields. Only use it with
// explicit detailed capture. The store applies consent and redaction to Details.
func DecodeDetailed(client recording.Client, stream io.Reader) (recording.Input, error) {
	return decode(client, stream, true)
}

func decode(client recording.Client, stream io.Reader, detailed bool) (recording.Input, error) {
	in, candidate, err := DecodeObservation(client, stream, detailed)
	if candidate != nil {
		return recording.Input{}, ErrUnverifiedEnrollment
	}
	return in, err
}

// DecodeObservation exposes an unverified enrollment candidate separately from
// recording input. When a candidate is present, the returned input is empty.
func DecodeObservation(client recording.Client, stream io.Reader, detailed bool) (recording.Input, *EnrollmentCandidate, error) {
	return decodeObservation(client, stream, detailed, ClaudeBeginTool, claudeBeginServer, readTranscriptHead)
}

// DecodePluginObservation accepts the native Agent Crew plugin registration
// and projects only workflow metadata.
func DecodePluginObservation(client recording.Client, stream io.Reader) (recording.Input, *EnrollmentCandidate, error) {
	return decodeObservation(client, stream, false, PluginClaudeBeginTool, pluginClaudeBeginServer, readTranscriptHead)
}

func decodeObservation(client recording.Client, stream io.Reader, detailed bool, claudeToolName, claudeServer string, transcript headReader) (recording.Input, *EnrollmentCandidate, error) {
	if client != recording.Codex && client != recording.Claude {
		return recording.Input{}, nil, ErrIgnored
	}
	data, err := io.ReadAll(io.LimitReader(stream, MaxEnvelopeBytes+1))
	if len(data) > MaxEnvelopeBytes {
		return recording.Input{}, nil, ErrTooLarge
	}
	if err != nil || !utf8.Valid(data) {
		return recording.Input{}, nil, ErrMalformed
	}
	envelope := readObject(data)
	if envelope == nil {
		return recording.Input{}, nil, ErrMalformed
	}
	in := recording.Input{
		Client: client, Session: envelope.token("session_id"),
		Actor: envelope.token("agent_id"), Parent: envelope.token("parent_agent_id"),
		Role: agentRole(client, envelope.token("agent_type")), Turn: envelope.token("turn_id"),
	}
	if client == recording.Claude {
		in.Turn = envelope.token("prompt_id")
	}
	if in.Session == "" {
		return recording.Input{}, nil, ErrIgnored
	}
	if client == recording.Claude && noActorID(envelope) {
		// "claude --agent" gives the main session an agent type.
		in.Role = ""
	}

	event := envelope.string("hook_event_name")
	switch event {
	case "PostModelRequest":
		if client != recording.Codex {
			return recording.Input{}, nil, ErrIgnored
		}
		// The sample carries an explicit child ID. Thread IDs alone can
		// also describe root work, so they cannot establish attribution.
		child := envelope.string("kind") == "sampling" && codexAgentID.MatchString(in.Actor) && in.Actor == envelope.token("thread_id") &&
			in.Actor != in.Session && envelope.token("agent_type") != ""
		// A cancelled request may report the end of a turn, not its work.
		status := envelope.string("status")
		running := child && status != "" && status != "cancelled"
		usage, ok := codexUsage(envelope)
		if !ok {
			if running && in.Turn != "" {
				return recording.Input{Client: client, Session: in.Session, Kind: recording.Active, Actor: in.Actor, Turn: in.Turn}, nil, nil
			}
			return recording.Input{}, nil, ErrIgnored
		}
		report := recording.Input{Client: client, Session: in.Session, Kind: recording.ModelUsage, Usage: &usage}
		if child {
			report.Actor = in.Actor
			captureModelSettings(envelope, &report)
		}
		if running {
			report.Turn = in.Turn
		}
		return report, nil, nil
	case "SessionStart":
		if !rootContext(client, envelope) {
			return recording.Input{}, nil, ErrIgnored
		}
		switch envelope.string("source") {
		case "startup":
			in.Kind = recording.Startup
		case "compact":
			in.Kind = recording.Compact
		default:
			in.Kind = recording.Resume
			if client == recording.Claude && envelope.string("source") == "clear" {
				in.Kind = recording.Startup
			}
		}
	case "SubagentStart", "SubagentStop":
		if in.Actor == "" {
			return recording.Input{}, nil, ErrIgnored
		}
		in.Kind = recording.Start
		if event == "SubagentStop" {
			in.Kind = recording.Stop
			in.Untyped = client == recording.Claude && envelope.string("agent_type") == ""
		} else if client == recording.Codex {
			linkCodexStart(envelope, &in, transcript)
		}
		if client == recording.Codex || event == "SubagentStop" {
			captureModelSettings(envelope, &in)
		}
	case "Stop":
		if !rootContext(client, envelope) {
			return recording.Input{}, nil, ErrIgnored
		}
		in.Kind = recording.TurnEnd
	case "SessionEnd":
		if !rootContext(client, envelope) {
			return recording.Input{}, nil, ErrIgnored
		}
		in.Kind = recording.SessionEnd
	case "UserPromptSubmit":
		if !detailed || envelope.string("prompt") == "" {
			return recording.Input{}, nil, ErrIgnored
		}
		in.Kind = recording.Prompt
	case "PreToolUse", "PostToolUse", "PostToolUseFailure":
		in.Call = envelope.token("tool_use_id")
		in.Tool = envelope.token("tool_name")
		if in.Call == "" || in.Tool == "" || (in.Actor == "" && !noActorID(envelope)) {
			return recording.Input{}, nil, ErrIgnored
		}
		if in.Tool == BeginTool || in.Tool == claudeToolName {
			return enrollment(envelope, event, in, claudeToolName, claudeServer)
		}
		if in.Tool == PlanTool || in.Tool == PluginClaudePlanTool {
			return nativePlan(envelope, event, in, claudeServer)
		}
		// An Agent tool's result can identify a distinct child. Its
		// top-level settings still belong to the original actor.
		if in.Actor != "" {
			captureModelSettings(envelope, &in)
		}
		toolObservation(envelope, event, &in)
	default:
		return recording.Input{}, nil, ErrIgnored
	}
	if detailed {
		addDetails(&in, envelope)
	}
	return in, nil, nil
}

func captureModelSettings(envelope object, in *recording.Input) {
	var effort string
	if in.Client == recording.Claude {
		effort = readObject(envelope["effort"]).string("level")
	}
	model := envelope.token("model")
	observed := recording.NormalizeModelObservation(in.Client, model, effort)
	in.Model, in.Effort = observed.Model, observed.Effort
	in.ModelReported = model != ""
}

func agentRole(client recording.Client, role string) string {
	if client == recording.Claude {
		alias, qualified := strings.CutPrefix(role, "agent-crew:")
		if qualified || strings.ContainsRune(alias, '-') {
			if strings.ContainsRune(alias, '_') {
				return ""
			}
			role = strings.ReplaceAll(alias, "-", "_")
		}
	}
	switch role {
	case "architect", "coder", "coder_pro", "debugger", "reviewer", "risk_reviewer", "lookup",
		"context_explorer", "verifier", "jira", "jira_writer", "github", "docs_writer", "diagram_writer":
		return role
	default:
		return ""
	}
}

func rootContext(client recording.Client, envelope object) bool {
	for _, field := range []string{"agent_id", "agent_type", "parent_agent_id", "parent_tool_use_id"} {
		if field == "agent_type" && client == recording.Claude {
			continue
		}
		if raw := envelope[field]; raw != nil && !literal(raw, "null") {
			return false
		}
	}
	return true
}

func noActorID(envelope object) bool {
	id := envelope["agent_id"]
	return id == nil || literal(id, "null") || literal(id, `""`)
}

func toolObservation(envelope object, event string, in *recording.Input) {
	in.Kind = recording.Tool
	switch event {
	case "PreToolUse":
		in.ToolPhase = "before"
		return
	case "PostToolUseFailure":
		in.ToolPhase = "failure"
		return
	}
	in.ToolPhase = "after"
	if in.Client == recording.Codex {
		codexTool(envelope, in)
	} else {
		claudeTool(envelope, in)
	}
}

// toolBinding reports which session the main agent's call belongs to. The
// server that answers the call can hold an older session ID.
func toolBinding(envelope object, in recording.Input, claudeServer string) (recording.Input, *EnrollmentCandidate, error) {
	if !rootContext(in.Client, envelope) || !pluginServer(envelope, claudeServer) {
		return recording.Input{}, nil, ErrIgnored
	}
	return recording.Input{Client: in.Client, Kind: recording.ToolBinding, Session: in.Session, Call: in.Call}, nil, nil
}

func pluginServer(envelope object, name string) bool {
	provenance := readObject(envelope["mcp_server"])
	return provenance.string("name") == name && provenance.string("source") == "plugin"
}

func enrollment(envelope object, event string, in recording.Input, claudeToolName, claudeServer string) (recording.Input, *EnrollmentCandidate, error) {
	if event == "PreToolUse" && in.Client == recording.Claude && in.Tool == claudeToolName {
		return toolBinding(envelope, in, claudeServer)
	}
	args := readObject(envelope["tool_input"])
	if event != "PostToolUse" || !rootContext(in.Client, envelope) || args == nil || len(args) != 0 || envelope["error"] != nil {
		return recording.Input{}, nil, ErrIgnored
	}
	in.Project = envelope.string("cwd")
	if len(in.Project) > 4096 || !filepath.IsAbs(in.Project) || strings.ContainsRune(in.Project, 0) {
		return recording.Input{}, nil, ErrIgnored
	}
	result := envelope["tool_response"]
	if in.Client == recording.Codex {
		response := readObject(result)
		if in.Tool != BeginTool || in.Turn == "" || response == nil ||
			(response["isError"] != nil && !literal(response["isError"], "false")) {
			return recording.Input{}, nil, ErrIgnored
		}
		result = response["content"]
	} else {
		if in.Tool != claudeToolName || !pluginServer(envelope, claudeServer) {
			return recording.Input{}, nil, ErrIgnored
		}
	}
	receipt, ok := strings.CutPrefix(singleText(result), BeginReceipt+":")
	if !ok || !validReceiptToken(receipt) {
		return recording.Input{}, nil, ErrIgnored
	}
	candidate := &EnrollmentCandidate{Session: in.Session, Project: in.Project, Turn: in.Turn, Call: in.Call, Receipt: receipt}
	return recording.Input{}, candidate, nil
}

func validReceiptToken(receipt string) bool {
	if len(receipt) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(receipt)
	return err == nil && len(data) == 32
}

func singleText(result json.RawMessage) string {
	var blocks []json.RawMessage
	if json.Unmarshal(result, &blocks) != nil || len(blocks) != 1 {
		return ""
	}
	block := readObject(blocks[0])
	if block.string("type") != "text" {
		return ""
	}
	return block.string("text")
}

type object map[string]json.RawMessage

// Hook data carries identifiers that can affect admission. Exact field names
// and unique keys keep scope and outcome checks unambiguous.
func readObject(data []byte) object {
	decoder := json.NewDecoder(bytes.NewReader(data))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil
	}
	o := make(object)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil
		}
		name, ok := key.(string)
		if !ok || o[name] != nil {
			return nil
		}
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			return nil
		}
		o[name] = value
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return nil
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil
	}
	return o
}

func (o object) string(key string) string {
	var value string
	if json.Unmarshal(o[key], &value) != nil {
		return ""
	}
	return value
}

func (o object) token(key string) string {
	value := o.string(key)
	if value == "" || len(value) > 128 || !asciiLetterOrDigit(value[0]) {
		return ""
	}
	for i := 1; i < len(value); i++ {
		if char := value[i]; !asciiLetterOrDigit(char) && char != '-' && char != '_' && char != '.' && char != ':' {
			return ""
		}
	}
	return value
}

func asciiLetterOrDigit(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9'
}

func literal(raw json.RawMessage, value string) bool {
	return string(bytes.TrimSpace(raw)) == value
}
