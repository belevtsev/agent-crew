package host

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const maxDetailFields = 8

func addDetails(in *recording.Input, envelope object) {
	switch in.Kind {
	case recording.Prompt:
		addDetail(in, recording.MessageDetail, envelope.string("prompt"))
	case recording.Stop, recording.TurnEnd:
		addDetail(in, recording.MessageDetail, envelope.string("last_assistant_message"))
	case recording.Dispatch, recording.Handoff:
		args := readObject(envelope["tool_input"])
		if in.Client == recording.Claude {
			addDetail(in, recording.MessageDetail, args.string("prompt"))
		} else {
			addDetail(in, recording.MessageDetail, args.string("message"))
			addTextBlocks(in, recording.MessageDetail, args["items"])
		}
	case recording.Complete:
		if in.Assignment != nil {
			args := readObject(envelope["tool_input"])
			in.Assignment.Message = boundDetail(args.string("prompt"), MaxDetailBytes)
		}
		result := readObject(envelope["tool_response"])
		addTextBlocks(in, recording.MessageDetail, result["content"])
	case recording.Tool:
		switch in.ToolPhase {
		case "before":
			if in.Tool == "Bash" {
				args := readObject(envelope["tool_input"])
				addDetail(in, recording.CommandDetail, args.string("command"))
			}
		case "after":
			addToolOutput(in, envelope)
		}
	}
}

func addToolOutput(in *recording.Input, envelope object) {
	switch {
	case in.Tool == "Bash" && in.Client == recording.Codex:
		addDetail(in, recording.OutputDetail, envelope.string("tool_response"))
	case in.Tool == "Bash" && in.Client == recording.Claude:
		output := readObject(envelope["tool_response"])
		if image := output["isImage"]; image == nil || literal(image, "false") || literal(image, "null") {
			addDetail(in, recording.OutputDetail, output.string("stdout"))
		}
	case strings.HasPrefix(in.Tool, "mcp__"):
		result := envelope["tool_response"]
		if in.Client == recording.Codex {
			result = readObject(result)["content"]
		}
		addTextBlocks(in, recording.OutputDetail, result)
	}
}

func addTextBlocks(in *recording.Input, kind recording.DetailKind, result json.RawMessage) {
	var blocks []json.RawMessage
	if json.Unmarshal(result, &blocks) != nil {
		return
	}
	for _, raw := range blocks {
		if len(in.Details) >= maxDetailFields || detailBudget(in) == 0 {
			return
		}
		block := readObject(raw)
		if block.string("type") == "text" {
			addDetail(in, kind, block.string("text"))
		}
	}
}

func addDetail(in *recording.Input, kind recording.DetailKind, text string) {
	text = boundDetail(text, detailBudget(in))
	if text != "" {
		in.Details = append(in.Details, recording.Detail{Kind: kind, Text: text})
	}
}

func boundDetail(text string, limit int) string {
	if len(text) > limit {
		for limit > 0 && !utf8.RuneStart(text[limit]) {
			limit--
		}
		text = text[:limit]
	}
	return text
}

func detailBudget(in *recording.Input) int {
	remaining := MaxDetailBytes
	for _, detail := range in.Details {
		remaining -= len(detail.Text)
	}
	return remaining
}
