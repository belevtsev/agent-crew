package host

import (
	"strings"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	PlanTool             = "mcp__agent_crew__plan"
	PluginClaudePlanTool = "mcp__plugin_agent-crew_agent_crew__plan"
	PlanReceipt          = "agent-crew:plan-accepted:v1"
)

func nativePlan(envelope object, event string, in recording.Input, claudeServer string) (recording.Input, *EnrollmentCandidate, error) {
	if event != "PostToolUse" || !rootContext(envelope) ||
		(envelope["error"] != nil && !literal(envelope["error"], "null")) {
		return recording.Input{}, nil, ErrIgnored
	}
	plan, err := recording.ParsePlan(envelope["tool_input"])
	if err != nil {
		return recording.Input{}, nil, ErrIgnored
	}
	result := envelope["tool_response"]
	if in.Client == recording.Codex {
		response := readObject(result)
		if in.Tool != PlanTool || in.Turn == "" || response == nil ||
			(response["isError"] != nil && !literal(response["isError"], "false")) {
			return recording.Input{}, nil, ErrIgnored
		}
		result = response["content"]
	} else {
		provenance := readObject(envelope["mcp_server"])
		if in.Tool != PluginClaudePlanTool || claudeServer != pluginClaudeBeginServer ||
			provenance.string("name") != pluginClaudeBeginServer || provenance.string("source") != "plugin" {
			return recording.Input{}, nil, ErrIgnored
		}
	}
	token, ok := strings.CutPrefix(singleText(result), PlanReceipt+":")
	if !ok || !validReceiptToken(token) {
		return recording.Input{}, nil, ErrIgnored
	}
	return recording.Input{
		Client: in.Client, Kind: recording.PlanUpdate, Session: in.Session,
		Turn: in.Turn, Call: in.Call, Receipt: token, Plan: &plan,
	}, nil, nil
}
