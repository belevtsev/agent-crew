package host

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

var codexAgentID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

const codexHandoff = "multi_agent_v1send_input"

func codexUsage(envelope object) (recording.TokenUsage, bool) {
	switch envelope.string("kind") {
	case "sampling", "foreground_compaction", "background_compaction":
	default:
		return recording.TokenUsage{}, false
	}
	switch envelope.string("status") {
	case "completed", "failed", "cancelled":
	default:
		return recording.TokenUsage{}, false
	}
	var attempt uint32
	count := readObject(envelope["token_usage"])
	var total *int64
	thread, request := envelope.token("thread_id"), envelope.token("request_id")
	if thread == "" || request == "" ||
		json.Unmarshal(envelope["attempt_number"], &attempt) != nil || attempt == 0 ||
		json.Unmarshal(count["total_tokens"], &total) != nil || total == nil || *total < 0 {
		return recording.TokenUsage{}, false
	}
	return recording.TokenUsage{Thread: thread, Request: request, Attempt: attempt, Total: *total}, true
}

func codexTool(envelope object, in *recording.Input) {
	switch in.Tool {
	case "spawn_agent":
		result := codexCoordinationResult(envelope["tool_response"])
		if target := result.string("agent_id"); codexAgentID.MatchString(target) && target != in.Actor {
			in.Kind, in.Target = recording.Dispatch, target
			args := readObject(envelope["tool_input"])
			if args.string("agent_type") == "default" && succeeded(envelope) &&
				(result["isError"] == nil || literal(result["isError"], "false")) {
				first, _, _ := strings.Cut(args.string("message"), "\n")
				if role, ok := strings.CutPrefix(first, "Agent Crew role: "); ok {
					in.TargetRole = recording.CodexFallbackRole(role)
				}
			}
		}
	case "collaborationspawn_agent":
		path := codexCoordinationResult(envelope["tool_response"]).string("task_name")
		if succeeded(envelope) && strings.HasPrefix(path, codexRootPath) {
			in.Kind, in.AgentPath = recording.Dispatch, path
			in.Fallback = defaultAgent(readObject(envelope["tool_input"])) && fallbackTaskRole(path[strings.LastIndexByte(path, '/')+1:]) != ""
		}
	case "collaborationsend_message", "collaborationfollowup_task":
		var result *string
		target := readObject(envelope["tool_input"]).string("target")
		if succeeded(envelope) && json.Unmarshal(envelope["tool_response"], &result) == nil && result != nil && target != "" {
			in.Kind, in.AgentPath = recording.Handoff, target
		}
	case "collaborationinterrupt_agent":
		target := readObject(envelope["tool_input"]).string("target")
		if succeeded(envelope) && codexCoordinationResult(envelope["tool_response"]).string("previous_status") == "running" && target != "" {
			in.Kind, in.AgentPath = recording.Interrupted, target
		}
	case codexHandoff:
		result := codexCoordinationResult(envelope["tool_response"])
		if !codexAgentID.MatchString(result.string("submission_id")) {
			return
		}
		args := readObject(envelope["tool_input"])
		if target := args.string("target"); codexAgentID.MatchString(target) && target != in.Actor {
			in.Kind, in.Target = recording.Handoff, target
		}
	default:
		if strings.HasPrefix(in.Tool, "mcp__") {
			result := readObject(envelope["tool_response"])
			if literal(result["isError"], "true") {
				in.ToolPhase = "failure"
			}
		}
	}
}

func succeeded(envelope object) bool {
	return envelope["error"] == nil || literal(envelope["error"], "null")
}

func codexCoordinationResult(result json.RawMessage) object {
	if value := readObject(result); value != nil {
		return value
	}
	// The native function output can be a JSON object emitted as a string.
	var text string
	if json.Unmarshal(result, &text) == nil && text != "" {
		return readObject([]byte(text))
	}
	return nil
}
