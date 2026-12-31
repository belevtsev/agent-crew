package host

import (
	"strings"

	"github.com/belevtsev/agent-crew/visualizer/internal/contract"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	PlanTool             = "mcp__agent_crew__plan"
	PluginClaudePlanTool = "mcp__plugin_agent-crew_agent_crew__plan"
	PlanReceipt          = contract.PlanReceipt
)

func nativePlan(envelope object, event string, in recording.Input, claudeServer string) (recording.Input, *EnrollmentCandidate, error) {
	if event == "PreToolUse" && in.Tool == PluginClaudePlanTool && claudeServer == pluginClaudeBeginServer {
		return toolBinding(envelope, in, claudeServer)
	}
	if event != "PostToolUse" || !rootContext(in.Client, envelope) || !succeeded(envelope) {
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
		if in.Tool != PluginClaudePlanTool || claudeServer != pluginClaudeBeginServer || !pluginServer(envelope, claudeServer) {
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
