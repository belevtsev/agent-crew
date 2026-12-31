package host

import (
	"regexp"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

var claudeAgentID = regexp.MustCompile(`^[0-9a-f]{6,64}$`)

func claudeTool(envelope object, in *recording.Input) {
	switch in.Tool {
	case "Agent", "Task":
		result := readObject(envelope["tool_response"])
		target := result.string("agentId")
		if !claudeAgentID.MatchString(target) || target == in.Actor {
			return
		}
		switch result.string("status") {
		case "async_launched":
			in.Kind, in.Target = recording.Dispatch, target
		case "completed":
			in.Assignment = &recording.ForegroundAssignment{CallerParent: in.Parent, CallerRole: in.Role}
			in.Kind, in.Parent, in.Actor, in.Role = recording.Complete, in.Actor, target, ""
		}
	case "TaskStop":
		result := readObject(envelope["tool_response"])
		target := result.string("task_id")
		if result.string("task_type") == "local_agent" && claudeAgentID.MatchString(target) && target != in.Actor {
			in.Kind, in.Target = recording.Interrupted, target
		}
	case "Bash":
		result := readObject(envelope["tool_response"])
		if literal(result["interrupted"], "true") {
			in.ToolPhase = "failure"
		}
	}
}
