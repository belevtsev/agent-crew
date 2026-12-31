package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/viewer"
)

// Office provides the Codex settings and recording views for this connection.
type Office interface {
	recording.Reader
	recording.PageReader
	Status(context.Context) (office.Status, error)
	SetEnabled(context.Context, bool) (office.Status, error)
	RetryCleanup(context.Context) (office.Status, error)
	CheckCleanup(context.Context) office.CleanupCheck
}

const (
	codexClientName        = "codex-mcp-client"
	officeURI              = "ui://agent-crew/office.html"
	officeMIME             = "text/html;profile=mcp-app"
	settingsRead           = "settings_read"
	settingsUpdate         = "settings_update"
	officeRetryCleanup     = "office_retry_cleanup"
	maxOfficeResult        = 1024 * 1024
	unavailableText        = "Agent Crew visualization is unavailable."
	pausedText             = "Visualization is paused. Saved recordings are kept."
	unknownText            = "Visualization status is unknown. Saved recordings may remain."
	cleanupUnconfirmedText = "Visualization is off. Agent Crew could not confirm cleanup is complete."
)

func (c *connection) hasOffice() bool {
	return c.options.Office != nil && c.options.CodexPluginID != "" &&
		c.options.IssueClaudeReceipt == nil && c.clientName == codexClientName
}

func addOfficeCapabilities(capabilities map[string]any) {
	settings := map[string]any{"openai/settings": map[string]string{
		"readTool": settingsRead, "updateTool": settingsUpdate,
	}}
	capabilities["resources"] = map[string]any{}
	capabilities["extensions"] = settings
	capabilities["experimental"] = settings
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	schema := map[string]any{
		"type": "object", "properties": properties, "additionalProperties": false,
	}
	if len(required) != 0 {
		schema["required"] = required
	}
	return schema
}

func officeTools() []map[string]any {
	typeObject := map[string]string{"type": "object"}
	typeBoolean := map[string]string{"type": "boolean"}
	valuesSchema := objectSchema(map[string]any{"visualization": typeBoolean}, "visualization")
	read := officeToolDescriptor(settingsRead, "Agent Crew settings", "Read the visualization setting and office action.", objectSchema(nil), true)
	read["outputSchema"] = objectSchema(map[string]any{
		"schema": typeObject, "values": valuesSchema,
		"layout": map[string]any{"type": "array", "items": typeObject},
	}, "schema", "values")
	update := officeToolDescriptor(settingsUpdate, "Change visualization", "Switch workflow visualization on or off.", objectSchema(map[string]any{
		"set": valuesSchema,
	}, "set"), false)
	update["outputSchema"] = objectSchema(map[string]any{"values": valuesSchema}, "values")
	open := officeToolDescriptor("office", "Open pixel office", "Open the Agent Crew office.", objectSchema(nil), true)
	open["_meta"] = map[string]any{
		"ui":        map[string]any{"resourceUri": officeURI, "visibility": []string{"app"}},
		"openai/ui": map[string]any{"entrypoints": []map[string]string{{"type": "global"}, {"type": "thread"}}},
	}

	return []map[string]any{
		read, update, open,
		officeToolDescriptor(officeRetryCleanup, "Retry cleanup", "Finish cleanup for visualization that is already off.", objectSchema(nil), false),
		officeToolDescriptor("office_status", "Office status", "Read visualization and cleanup status.", objectSchema(nil), true),
		officeToolDescriptor("office_sessions", "Recorded sessions", "List a page of recorded sessions and optionally include the selected session.", objectSchema(map[string]any{
			"cursor":   map[string]any{"type": "string", "pattern": "^(0|-?[1-9][0-9]{0,18}):[0-9a-f]{64}$"},
			"selected": map[string]any{"type": "string", "pattern": "^[0-9a-f]{64}$"},
		}), true),
		officeToolDescriptor("office_view", "Recorded activity", "Read a recorded session at a replay position.", objectSchema(map[string]any{
			"session": map[string]any{"type": "string", "minLength": 1, "maxLength": maxCorrelation},
			"through": map[string]any{"type": "string", "pattern": "^[0-9]{1,20}$"},
		}, "session"), true),
		{
			"name": "status", "title": "Visualization status", "description": "Check whether visualization is enabled and whether cleanup is confirmed.",
			"inputSchema": objectSchema(nil), "annotations": map[string]bool{"readOnlyHint": true},
		},
	}
}

func officeToolDescriptor(name, title, description string, input map[string]any, readOnly bool) map[string]any {
	descriptor := map[string]any{
		"name": name, "title": title, "description": description,
		"inputSchema": input,
		"_meta":       map[string]any{"ui": map[string]any{"visibility": []string{"app"}}},
	}
	if readOnly {
		descriptor["annotations"] = map[string]bool{"readOnlyHint": true}
	}
	return descriptor
}

func handleOfficeResources(reply *response, method string, args map[string]json.RawMessage) *response {
	switch method {
	case "resources/list", "resources/templates/list":
		if !hasOnlyFields(args, "_meta") {
			return reply.fail(-32602, "Invalid resource list parameters")
		}
		if method == "resources/list" {
			reply.Result = map[string]any{"resources": []map[string]string{{
				"uri": officeURI, "name": "Agent Crew", "mimeType": officeMIME,
			}}}
		} else {
			reply.Result = map[string]any{"resourceTemplates": []any{}}
		}
	case "resources/read":
		if !hasOnlyFields(args, "uri", "_meta") || stringValue(args["uri"]) != officeURI {
			return reply.fail(-32602, "Unknown resource")
		}
		reply.Result = map[string]any{"contents": []map[string]any{{
			"uri": officeURI, "mimeType": officeMIME, "text": viewer.AppHTML(),
			"_meta": map[string]any{"ui": map[string]any{"csp": map[string]any{
				"connectDomains": []string{}, "resourceDomains": []string{},
			}}},
		}}}
	}
	return reply
}

func (c *connection) callOffice(reply *response, name string, input map[string]json.RawMessage, meta json.RawMessage) *response {
	switch name {
	case "status":
		if len(input) != 0 {
			return reply.fail(-32602, "This tool accepts no arguments")
		}
		status, _ := c.options.Office.Status(c.ctx)
		reply.Result = officeStatusText(status)
		return reply
	case settingsUpdate:
		if on, valid := visualizationUpdate(input); !officeCall(meta) || (on || !valid) && !directCodexCall(meta) {
			return reply.fail(-32602, "This tool requires the Codex app")
		}
	case settingsRead, officeRetryCleanup, "office", "office_status", "office_sessions", "office_view":
		if !officeCall(meta) {
			return reply.fail(-32602, "This tool requires the Codex app")
		}
	default:
		return reply.fail(-32602, "Unknown tool")
	}
	if name != settingsUpdate && name != "office_sessions" && name != "office_view" && len(input) != 0 {
		return reply.fail(-32602, "This tool accepts no arguments")
	}

	ctx := c.ctx
	backend := c.options.Office
	switch name {
	case "office":
		c.checkCleanup()
		reply.Result = resultWithData(nil)
	case settingsRead:
		status, _ := backend.Status(ctx)
		reply.Result = resultWithData(officeSettings(status))
	case settingsUpdate:
		on, valid := visualizationUpdate(input)
		if !valid {
			return reply.fail(-32602, "Expected a boolean visualization setting")
		}
		reply.Result = updateOfficeSettings(ctx, backend, on)
		c.cleanup.reset()
	case officeRetryCleanup:
		if input == nil {
			return reply.fail(-32602, "Expected an empty arguments object")
		}
		reply.Result = retryOfficeCleanup(ctx, backend)
	case "office_status":
		status, _ := backend.Status(ctx)
		data := officeStatusData(status)
		data["planTitlesAuthorized"] = status.PlanTitlesAuthorized && status.Recording == office.On
		data["cleanupCheck"] = office.CheckUnknown
		if status.Recording == office.On || status.Recording == office.Paused {
			data["cleanupCheck"] = c.cleanup.last()
		}
		reply.Result = resultWithData(data)
	case "office_sessions":
		cursor, selected, valid := officeSessionArguments(input)
		if !valid {
			return reply.fail(-32602, "Invalid session cursor or selected session")
		}
		return officeSessionPage(ctx, backend, reply, cursor, selected)
	case "office_view":
		session, through, valid := viewArguments(input)
		if !valid {
			return reply.fail(-32602, "Invalid session or replay position")
		}
		reply.Result = readOfficeData(ctx, backend, func() officeResult {
			return officeViewResult(ctx, backend, reply, session, through)
		})
	}
	return reply
}

// officeCall accepts metadata that a newer Codex adds to calls from its app,
// but refuses every field that comes with a call from the model.
func officeCall(raw json.RawMessage) bool {
	meta, ok := objectFields(raw)
	for _, name := range []string{"callId", "x-codex-turn-metadata", "sessionId", "windowId", "itemId", "plugin_id"} {
		if _, found := meta[name]; found {
			return false
		}
	}
	return ok && validCorrelation(stringValue(meta["threadId"]))
}

func directCodexCall(raw json.RawMessage) bool {
	meta, ok := objectFields(raw)
	// Codex supplies this metadata outside the tool arguments. Model dispatch
	// also attaches call, turn, session and plugin metadata.
	if !ok || !hasOnlyFields(meta, "threadId", "progressToken") || !validCorrelation(stringValue(meta["threadId"])) {
		return false
	}
	token := meta["progressToken"]
	if len(token) == 0 || validCorrelation(stringValue(token)) {
		return true
	}
	_, err := strconv.ParseInt(string(token), 10, 64)
	return err == nil
}

func visualizationUpdate(input map[string]json.RawMessage) (bool, bool) {
	fields, ok := objectFields(input["set"])
	if len(input) != 1 || !ok || len(fields) != 1 {
		return false, false
	}
	switch string(fields["visualization"]) {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func officeSessionArguments(input map[string]json.RawMessage) (string, string, bool) {
	if !hasOnlyFields(input, "cursor", "selected") {
		return "", "", false
	}
	cursor, selected := stringValue(input["cursor"]), stringValue(input["selected"])
	if (input["cursor"] != nil && cursor == "") || (input["selected"] != nil && selected == "") {
		return "", "", false
	}
	return cursor, selected, recording.ValidateSessionPage(cursor, selected) == nil
}

func viewArguments(input map[string]json.RawMessage) (string, *uint64, bool) {
	session := stringValue(input["session"])
	if !hasOnlyFields(input, "session", "through") || !validCorrelation(session) {
		return "", nil, false
	}
	raw, hasThrough := input["through"]
	if !hasThrough {
		return session, nil, true
	}
	through := stringValue(raw)
	if through == "" || len(through) > 20 {
		return "", nil, false
	}
	value, err := strconv.ParseUint(through, 10, 64)
	if err != nil {
		return "", nil, false
	}
	return session, &value, true
}

type officeResult struct {
	Content           []map[string]string `json:"content"`
	StructuredContent any                 `json:"structuredContent,omitempty"`
	IsError           bool                `json:"isError,omitempty"`
}

func resultWithData(data any) officeResult {
	return officeResult{Content: []map[string]string{}, StructuredContent: data}
}

func officeFailure(code, message string) officeResult {
	return officeResult{
		Content:           []map[string]string{{"type": "text", "text": message}},
		StructuredContent: map[string]any{"code": code},
		IsError:           true,
	}
}

func officeSettings(status office.Status) map[string]any {
	return map[string]any{
		"schema": objectSchema(map[string]any{
			"visualization": map[string]any{
				"type": "boolean", "title": "Visualization", "default": false,
				"description": "Record activity for enrolled sessions on this device. In sessions enrolled after enabling, plan updates can save short step titles. Titles may contain sensitive information. Switching off deletes these recordings.",
			},
		}, "visualization"),
		"values": settingsValues(status),
		"layout": []map[string]any{{"kind": "group", "title": "Agent Crew", "items": []map[string]string{
			{"kind": "property", "property": "visualization"},
			{"kind": "tool", "tool": "office"},
		}}},
	}
}

func settingsValues(status office.Status) map[string]bool {
	return map[string]bool{"visualization": status.Recording == office.On}
}

func updateOfficeSettings(ctx context.Context, backend Office, on bool) officeResult {
	// Enabling again can fail to verify the job while recording stays on.
	// Off is only reported once the recordings and the job are gone.
	status, err := backend.SetEnabled(ctx, on)
	if on && err == nil && status.Recording == office.On || !on && status.Recording == office.Off {
		return resultWithData(map[string]any{"values": settingsValues(status)})
	}
	result := officeFailure("unavailable", unavailableText)
	if !on && (status.Recording == office.Stopping || status.Recording == office.Unknown) {
		result = cleanupUnconfirmed(status)
	}
	data := result.StructuredContent.(map[string]any)
	data["values"], data["recording"], data["reason"] = settingsValues(status), status.Recording, status.Reason
	return result
}

func cleanupUnconfirmed(status office.Status) officeResult {
	text := cleanupUnconfirmedText
	if status.Recording == office.Unknown {
		text = unknownText
	}
	return officeFailure("cleanup_unconfirmed", text)
}

func retryOfficeCleanup(ctx context.Context, backend Office) officeResult {
	status, _ := backend.RetryCleanup(ctx)
	data := officeStatusData(status)
	if status.Recording != office.Stopping && status.Recording != office.Unknown {
		return resultWithData(data)
	}
	result := cleanupUnconfirmed(status)
	data["code"] = "cleanup_unconfirmed"
	result.StructuredContent = data
	return result
}

func officeStatusData(status office.Status) map[string]any {
	return map[string]any{
		"enabled": status.Enabled, "cleanupConfirmed": status.CleanupConfirmed,
		"recording": status.Recording, "reason": status.Reason,
	}
}

func officeStatusText(status office.Status) officeResult {
	text := unknownText
	switch status.Recording {
	case office.On:
		text = "Visualization is on."
	case office.Off:
		text = "Visualization is off. Cleanup is confirmed."
	case office.Stopping:
		text = "Visualization is off. Cleanup is unconfirmed."
	case office.Paused:
		text = pausedText
	}
	result := resultWithData(officeStatusData(status))
	result.Content = append(result.Content, map[string]string{"type": "text", "text": text})
	return result
}

func readOfficeData(ctx context.Context, backend Office, read func() officeResult) officeResult {
	if denied, blocked := officeReadDenied(ctx, backend); blocked {
		return denied
	}
	return read()
}

func officeReadDenied(ctx context.Context, backend Office) (officeResult, bool) {
	status, _ := backend.Status(ctx)
	switch status.Recording {
	case office.On:
		return officeResult{}, false
	case office.Off, office.Stopping:
		return officeFailure("disabled", "Visualization is off."), true
	case office.Paused:
		return officeFailure("paused", pausedText), true
	}
	return officeFailure("unavailable", unavailableText), true
}

func officeSessionPage(ctx context.Context, backend Office, reply *response, cursor, selected string) *response {
	if denied, blocked := officeReadDenied(ctx, backend); blocked {
		reply.Result = denied
		return reply
	}
	fits := func(candidate any) bool {
		return officeResultFits(reply, resultWithData(candidate))
	}
	data, err := viewer.AppSessionPage(ctx, backend, cursor, selected, fits)
	representable := err == nil && data != nil && fits(data)
	// Visualization can be switched off while a page is being prepared.
	if denied, blocked := officeReadDenied(ctx, backend); blocked {
		reply.Result = denied
		return reply
	}
	if errors.Is(err, recording.ErrInvalidCursor) {
		return reply.fail(-32602, "Invalid session cursor or selected session")
	}
	if !representable {
		reply.Result = officeFailure("sessions_unavailable", "Recorded sessions are unavailable.")
		return reply
	}
	reply.Result = resultWithData(data)
	return reply
}

func officeViewResult(ctx context.Context, backend Office, reply *response, session string, through *uint64) officeResult {
	data, err := viewer.AppViewBounded(ctx, backend, session, through, func(candidate any) bool {
		return officeResultFits(reply, resultWithData(candidate))
	})
	if err == nil {
		result := resultWithData(data)
		if officeResultFits(reply, result) {
			return result
		}
		err = viewer.ErrViewTooLarge
	}
	// A recording can become unavailable when another connection switches off
	// visualization. Read the current state before reporting a view-only error.
	return readOfficeData(ctx, backend, func() officeResult {
		if errors.Is(err, viewer.ErrViewTooLarge) {
			return officeFailure("view_too_large", "The recorded session is too large to display at this position.")
		}
		return officeFailure("view_unavailable", "Recorded activity is unavailable at this position.")
	})
}

func officeResultFits(reply *response, result officeResult) bool {
	wire := *reply
	wire.Result = result
	encoded, err := json.Marshal(wire)
	// ServeConfigured writes the same JSON encoding followed by one newline.
	return err == nil && len(encoded) < maxOfficeResult
}
