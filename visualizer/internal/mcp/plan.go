package mcp

import (
	"encoding/json"
	"errors"

	"github.com/belevtsev/agent-crew/visualizer/internal/contract"
	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

const (
	planToolName     = "plan"
	planMarker       = contract.PlanReceipt + ":"
	claudeClientName = "claude-code"
)

func planTool() map[string]any {
	step := objectSchema(map[string]any{
		"title": map[string]any{"type": "string", "minLength": 1, "maxLength": 80},
		"status": map[string]any{
			"type": "string", "enum": []string{"pending", "in_progress", "completed", "blocked", "skipped"},
		},
	}, "title", "status")
	return map[string]any{
		"name": planToolName,
		"description": "Publish the coordinator's ordered plan for an enrolled Agent Crew session. " +
			"Use short step titles without sensitive details and increase the revision after each update.",
		"inputSchema": objectSchema(map[string]any{
			"revision": map[string]any{"type": "integer", "minimum": 1, "maximum": int64(9007199254740991)},
			"steps":    map[string]any{"type": "array", "minItems": 1, "maxItems": 12, "items": step},
		}, "revision", "steps"),
		"annotations": map[string]bool{"readOnlyHint": false, "destructiveHint": false, "openWorldHint": false},
	}
}

func (c *connection) hasPlan() bool {
	if c.hasOffice() {
		return c.options.IssueCodexReceipt != nil && c.options.IssueCodexPlanReceipt != nil
	}
	return c.clientName == claudeClientName && c.options.Office == nil && c.options.IssueCodexReceipt == nil &&
		c.options.IssueClaudeReceipt != nil && c.options.IssueClaudePlanReceipt != nil && validCorrelation(c.options.ClaudeSession)
}

func (c *connection) callPlan(reply *response, input, metadata json.RawMessage) *response {
	plan, err := recording.ParsePlan(input)
	if err != nil {
		return reply.fail(-32602, "Invalid plan arguments")
	}
	receipt, err := c.issuePlan(metadata, plan)
	text, retry := contract.PlanNotRecorded, false
	var refused recording.RevisionError
	switch {
	case err == nil && validReceipt(receipt):
		text = planMarker + receipt
	case errors.Is(err, state.ErrInactive):
		text = contract.PlanNotRunning
	case errors.Is(err, office.ErrPlanTitles):
		text = contract.PlanTitlesNotAllowed
	case errors.Is(err, recording.ErrPlanRevision) && errors.As(err, &refused):
		text, retry = contract.PlanRevisionTooLow(refused.Last), true
	}
	reply.Result = textToolResult(text, retry)
	return reply
}

func (c *connection) issuePlan(metadata json.RawMessage, plan recording.Plan) (string, error) {
	status := c.status()
	if status.Recording != office.On {
		return "", state.ErrInactive
	}
	meta, ok := objectFields(metadata)
	if !ok {
		return "", errors.New("missing native plan call correlation")
	}
	if c.hasOffice() {
		binding, turn, err := c.bindCodexCall(meta)
		if err != nil || turn["parent_thread_id"] != nil ||
			stringValue(turn["thread_id"]) != binding.Session || stringValue(turn["session_id"]) != binding.Session {
			return "", errors.New("invalid Codex coordinator plan call")
		}
		if !status.PlanTitlesAuthorized {
			return "", office.ErrPlanTitles
		}
		return c.options.IssueCodexPlanReceipt(binding, plan)
	}

	if !hasOnlyFields(meta, "claudecode/toolUseId", "progressToken") {
		return "", errors.New("invalid Claude plan call metadata")
	}
	binding, err := c.bindClaudeCall(meta)
	if err != nil {
		return "", err
	}
	// Claude supplies the same MCP metadata for root and child calls. Its
	// native hook must confirm the coordinator identity before publication.
	return c.options.IssueClaudePlanReceipt(binding, plan)
}
