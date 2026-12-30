package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	planToolName     = "plan"
	planMarker       = "agent-crew:plan-accepted:v1:"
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
	if err != nil || !validReceipt(receipt) {
		reply.Result = textToolResult("Plan update unavailable for this session.", true)
		return reply
	}
	reply.Result = textToolResult(planMarker+receipt, false)
	return reply
}

func (c *connection) issuePlan(metadata json.RawMessage, plan recording.Plan) (string, error) {
	meta, ok := objectFields(metadata)
	if !ok {
		return "", errors.New("missing native plan call correlation")
	}
	if c.options.CheckActive != nil {
		if err := c.options.CheckActive(); err != nil {
			return "", err
		}
	}
	if c.hasOffice() {
		binding, turn, err := c.bindCodexCall(meta)
		if err != nil || turn["parent_thread_id"] != nil ||
			stringValue(turn["thread_id"]) != binding.Session || stringValue(turn["session_id"]) != binding.Session {
			return "", errors.New("invalid Codex coordinator plan call")
		}
		status, err := c.options.Office.Status(context.Background())
		if err != nil || !status.Enabled || !status.PlanTitlesAuthorized {
			return "", errors.New("Codex plan recording is unavailable")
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
