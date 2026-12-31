// Package mcp implements the visualizer's local stdio MCP server.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/belevtsev/agent-crew/visualizer/internal/contract"
	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

const (
	serverName     = "agent_crew"
	marker         = contract.BeginReceipt
	newestVersion  = "2025-11-25"
	maxFrame       = 64 * 1024
	maxCorrelation = 512
)

type response struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type CodexCall struct{ Session, Turn, Call string }

type ClaudeCall struct{ Session, Call string }

type Options struct {
	Office                 Office
	CodexPluginID          string
	ClaudeSession          string
	IssueClaudeReceipt     func(ClaudeCall) (string, error)
	CheckActive            func() error
	IssueCodexReceipt      func(CodexCall) (string, error)
	IssueClaudePlanReceipt func(ClaudeCall, recording.Plan) (string, error)
	IssueCodexPlanReceipt  func(CodexCall, recording.Plan) (string, error)
}

type connection struct {
	ctx        context.Context
	negotiated bool
	ready      bool
	clientName string
	options    Options
	cleanup    cleanupCheck
}

// Serve handles one MCP connection until EOF. It never logs client input.
// The enrollment response leaves recording decisions to the native host hook.
func Serve(input io.Reader, output io.Writer) error {
	return ServeConfigured(input, output, Options{})
}

// ServeConfigured serves the native enrollment tools and optional Codex Office.
func ServeConfigured(input io.Reader, output io.Writer, options Options) error {
	reader := bufio.NewReaderSize(input, maxFrame+1)
	encoder := json.NewEncoder(output)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	connection := connection{ctx: ctx, options: options}
	for {
		frame, err := reader.ReadSlice('\n')
		switch {
		case err == io.EOF && len(frame) == 0:
			return nil
		case err == io.EOF:
			return errors.New("unterminated MCP frame")
		case err == bufio.ErrBufferFull || len(frame) > maxFrame:
			return errors.New("MCP frame exceeds size limit")
		case err != nil:
			return errors.New("could not read MCP frame")
		}
		if reply := connection.handle(frame); reply != nil {
			if err := encoder.Encode(reply); err != nil {
				return errors.New("could not write MCP response")
			}
		}
	}
}

func (c *connection) handle(frame []byte) *response {
	reply := &response{Version: "2.0"}
	if !json.Valid(frame) {
		return reply.fail(-32700, "Parse error")
	}
	fields, ok := objectFields(frame)
	version, method := stringValue(fields["jsonrpc"]), stringValue(fields["method"])
	id, request := fields["id"]
	if !ok || version != "2.0" || method == "" || (request && !validID(id)) {
		return reply.fail(-32600, "Invalid request")
	}
	if method == "tools/call" && !hasOnlyFields(fields, "jsonrpc", "id", "method", "params") {
		return reply.fail(-32600, "Invalid request")
	}
	params := fields["params"]
	if !request {
		if method == "notifications/initialized" && c.negotiated {
			_, valid := objectFields(params)
			c.ready = len(params) == 0 || valid || c.ready
		}
		// Calls complete synchronously, so cancellation has no pending work to stop.
		return nil
	}
	reply.ID = id
	var args map[string]json.RawMessage
	if len(params) != 0 {
		args, ok = objectFields(params)
		if !ok {
			return reply.fail(-32602, "Invalid parameters")
		}
	}
	switch method {
	case "initialize":
		if c.negotiated {
			return reply.fail(-32600, "Already initialized")
		}
		protocol := stringValue(args["protocolVersion"])
		client, clientOK := objectFields(args["clientInfo"])
		_, capsOK := objectFields(args["capabilities"])
		clientName := stringValue(client["name"])
		if protocol == "" || !clientOK || !capsOK || clientName == "" || stringValue(client["version"]) == "" {
			return reply.fail(-32602, "Invalid initialization parameters")
		}
		switch protocol {
		case "2024-11-05", "2025-03-26", "2025-06-18", newestVersion:
		default:
			protocol = newestVersion
		}
		c.negotiated = true
		c.clientName = clientName
		capabilities := map[string]any{"tools": map[string]bool{"listChanged": false}}
		if c.hasOffice() {
			addOfficeCapabilities(capabilities)
		}
		reply.Result = map[string]any{
			"protocolVersion": protocol,
			"serverInfo":      map[string]string{"name": serverName, "version": "1"},
			"capabilities":    capabilities,
		}
	case "ping":
		reply.Result = map[string]any{}
	default:
		if !c.ready {
			return reply.fail(-32002, "Server not initialized")
		}
		if c.hasOffice() {
			switch method {
			case "resources/list", "resources/templates/list", "resources/read":
				return handleOfficeResources(reply, method, args)
			}
		}
		return c.handleTools(reply, method, args)
	}
	return reply
}

func (c *connection) handleTools(reply *response, method string, args map[string]json.RawMessage) *response {
	switch method {
	case "tools/list":
		if len(args["cursor"]) != 0 {
			return reply.fail(-32602, "Invalid cursor")
		}
		tools := []map[string]any{{
			"name":        "begin",
			"description": "Request workflow visualizer enrollment for the current new session. The host decides whether recording starts.",
			"inputSchema": objectSchema(nil),
			// Codex asks for approval unless a tool declares these.
			"annotations": map[string]bool{"readOnlyHint": false, "destructiveHint": false, "openWorldHint": false, "idempotentHint": true},
		}}
		if c.hasPlan() {
			tools = append(tools, planTool())
		}
		if c.hasOffice() {
			tools = append(tools, officeTools()...)
		}
		reply.Result = map[string]any{"tools": tools}
	case "tools/call":
		if !hasOnlyFields(args, "name", "arguments", "_meta") {
			return reply.fail(-32602, "Invalid tool parameters")
		}
		name := stringValue(args["name"])
		if name == planToolName {
			if !c.hasPlan() {
				return reply.fail(-32602, "Unknown tool")
			}
			return c.callPlan(reply, args["arguments"], args["_meta"])
		}
		var input map[string]json.RawMessage
		if len(args["arguments"]) != 0 {
			var ok bool
			input, ok = objectFields(args["arguments"])
			if !ok {
				return reply.fail(-32602, "Invalid tool arguments")
			}
		}
		if name != "begin" {
			if !c.hasOffice() {
				return reply.fail(-32602, "Unknown tool")
			}
			return c.callOffice(reply, name, input, args["_meta"])
		}
		if len(input) != 0 {
			return reply.fail(-32602, "This tool accepts no arguments")
		}
		reply.Result = textToolResult(c.begin(args["_meta"]), false)
	default:
		return reply.fail(-32601, "Method not found")
	}
	return reply
}

func textToolResult(text string, isError bool) map[string]any {
	return map[string]any{
		"content": []any{map[string]string{"type": "text", "text": text}},
		"isError": isError,
	}
}

func (r *response) fail(code int, message string) *response {
	r.Error = &rpcError{Code: code, Message: message}
	return r
}

func stringValue(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return value
}

func validID(id json.RawMessage) bool {
	if len(id) == 0 {
		return false
	}
	if id[0] == '"' {
		return true
	}
	if id[0] == '-' {
		id = id[1:]
	}
	for _, digit := range id {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return len(id) > 0
}

func objectFields(raw []byte) (map[string]json.RawMessage, bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, false
	}
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		token, err := decoder.Token()
		name, isString := token.(string)
		if err != nil || !isString || fields[name] != nil {
			return nil, false
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, false
		}
		fields[name] = value
	}
	end, err := decoder.Token()
	return fields, err == nil && end == json.Delim('}')
}

func hasOnlyFields(fields map[string]json.RawMessage, allowed ...string) bool {
	for name := range fields {
		if !slices.Contains(allowed, name) {
			return false
		}
	}
	return true
}

// begin answers in words that tell the model whether to publish a plan. A
// session that is not recorded is no reason to stop the workflow.
func (c *connection) begin(metadata json.RawMessage) string {
	if c.status().Recording != office.On {
		return contract.BeginNotRunning
	}
	receipt, err := c.enroll(metadata)
	var refused recording.RevisionError
	switch {
	case err == nil && validReceipt(receipt):
		return marker + ":" + receipt
	case errors.Is(err, state.ErrInactive):
		return contract.BeginNotRunning
	case errors.Is(err, recording.ErrAlreadyRecorded) && errors.As(err, &refused):
		return contract.BeginAlreadyRecorded(refused.Last)
	}
	return contract.BeginNotEligible
}

// status returns the switch state for tool calls from the model.
func (c *connection) status() office.Status {
	if c.options.CheckActive != nil && c.options.CheckActive() != nil {
		return office.Status{Recording: office.Unknown}
	}
	if c.options.Office == nil {
		return office.Status{Recording: office.On, PlanTitlesAuthorized: true}
	}
	status, _ := c.options.Office.Status(c.ctx)
	return status
}

func (c *connection) enroll(metadata json.RawMessage) (string, error) {
	meta, ok := objectFields(metadata)
	if !ok {
		return "", errors.New("missing native call correlation")
	}
	switch {
	case c.options.IssueCodexReceipt != nil:
		return c.enrollCodex(meta)
	case c.options.IssueClaudeReceipt != nil:
		return c.enrollClaude(meta)
	}
	return "", errors.New("native enrollment is unavailable")
}

func (c *connection) enrollCodex(meta map[string]json.RawMessage) (string, error) {
	binding, _, err := c.bindCodexCall(meta)
	if err != nil {
		return "", err
	}
	if c.options.Office != nil && !c.hasOffice() {
		return "", errors.New("invalid Codex client")
	}
	return c.options.IssueCodexReceipt(binding)
}

func (c *connection) bindCodexCall(meta map[string]json.RawMessage) (CodexCall, map[string]json.RawMessage, error) {
	turn, ok := objectFields(meta["x-codex-turn-metadata"])
	binding := CodexCall{
		Session: stringValue(meta["sessionId"]),
		Turn:    stringValue(turn["turn_id"]),
		Call:    stringValue(meta["callId"]),
	}
	if !ok || c.options.CodexPluginID == "" || stringValue(meta["plugin_id"]) != c.options.CodexPluginID ||
		binding.Session != stringValue(meta["threadId"]) || !validCorrelation(binding.Session) || !validCorrelation(binding.Turn) || !validCorrelation(binding.Call) {
		return CodexCall{}, nil, errors.New("invalid Codex plugin call correlation")
	}
	return binding, turn, nil
}

func (c *connection) enrollClaude(meta map[string]json.RawMessage) (string, error) {
	binding, err := c.bindClaudeCall(meta)
	if err != nil {
		return "", err
	}
	return c.options.IssueClaudeReceipt(binding)
}

func (c *connection) bindClaudeCall(meta map[string]json.RawMessage) (ClaudeCall, error) {
	binding := ClaudeCall{Session: c.options.ClaudeSession, Call: stringValue(meta["claudecode/toolUseId"])}
	if !validCorrelation(binding.Session) || !validCorrelation(binding.Call) {
		return ClaudeCall{}, errors.New("invalid Claude plugin call correlation")
	}
	return binding, nil
}

func validReceipt(receipt string) bool {
	if len(receipt) != 43 {
		return false
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(receipt)
	return err == nil && len(data) == 32
}

func validCorrelation(value string) bool {
	return value != "" && len(value) <= maxCorrelation && strings.IndexFunc(value, func(r rune) bool {
		return r <= ' ' || r >= 0x7f
	}) == -1
}
