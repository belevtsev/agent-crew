package host

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

func TestDecodeCodexModelUsage(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		usage      any
		override   map[string]any
		want       *recording.TokenUsage
	}{
		{"sampling", "sampling", map[string]any{"total_tokens": 42, "cached_input_tokens": 40}, nil, &recording.TokenUsage{Thread: "thread-7", Request: "request-17", Attempt: 2, Total: 42}},
		{"incomplete report", "foreground_compaction", map[string]any{"total_tokens": 7}, map[string]any{"status": "failed"}, &recording.TokenUsage{Thread: "thread-7", Request: "request-17", Attempt: 2, Total: 7}},
		{"explicit zero", "background_compaction", map[string]any{"total_tokens": 0}, nil, &recording.TokenUsage{Thread: "thread-7", Request: "request-17", Attempt: 2, Total: 0}},
		{"null usage", "sampling", nil, nil, nil},
		{"null count", "sampling", map[string]any{"total_tokens": nil}, nil, nil},
		{"subtotals only", "sampling", map[string]any{"input_tokens": 10, "output_tokens": 5}, nil, nil},
		{"duplicate count", "sampling", json.RawMessage(`{"total_tokens":1,"total_tokens":2}`), nil, nil},
		{"decimal count", "sampling", json.RawMessage(`{"total_tokens":5.5}`), nil, nil},
		{"string count", "sampling", map[string]any{"total_tokens": "5"}, nil, nil},
		{"negative count", "sampling", map[string]any{"total_tokens": -2}, nil, nil},
		{"out of range count", "sampling", json.RawMessage(`{"total_tokens":9223372036854775808}`), nil, nil},
		{"older hook missing correlation", "sampling", map[string]any{"total_tokens": 9}, map[string]any{"request_id": nil}, nil},
		{"missing thread", "sampling", map[string]any{"total_tokens": 9}, map[string]any{"thread_id": nil}, nil},
		{"zero attempt", "sampling", map[string]any{"total_tokens": 9}, map[string]any{"attempt_number": 0}, nil},
		{"negative attempt", "sampling", map[string]any{"total_tokens": 9}, map[string]any{"attempt_number": -1}, nil},
		{"out of range attempt", "sampling", map[string]any{"total_tokens": 9}, map[string]any{"attempt_number": uint64(1) << 32}, nil},
		{"unknown kind", "future", map[string]any{"total_tokens": 9}, nil, nil},
		{"unknown status", "sampling", map[string]any{"total_tokens": 9}, map[string]any{"status": "unknown"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]any{
				"thread_id": "thread-7", "request_id": "request-17", "attempt_number": 2,
				"kind": tc.kind, "status": "completed", "token_usage": tc.usage,
				"transcript_path": "/private/SYNTHETIC_TRANSCRIPT_CANARY", "cwd": "/private/SYNTHETIC_CWD_CANARY",
				"error": "SYNTHETIC_ERROR_CANARY", "response_id": "SYNTHETIC_RESPONSE_CANARY",
				"model": "SYNTHETIC_MODEL_CANARY", "last_assistant_message": "SYNTHETIC_REPLY_CANARY",
				"agent_id": worker, "agent_type": "coder", "turn_id": "SYNTHETIC_TURN_CANARY",
			}
			for key, value := range tc.override {
				fields[key] = value
			}
			payload := fixture(t, "PostModelRequest", fields)
			checkIgnored(t, recording.Claude, payload)
			if tc.want == nil {
				checkIgnored(t, recording.Codex, payload)
				return
			}
			input := recording.Input{Kind: recording.ModelUsage, Usage: tc.want}
			checkInput(t, recording.Codex, payload, input)
			input.Client, input.Session = recording.Codex, session
			detailed, err := DecodeDetailed(recording.Codex, strings.NewReader(payload))
			if err != nil || !reflect.DeepEqual(detailed, input) {
				t.Fatalf("detailed usage projection = %+v, want only numeric usage and its correlation fields; error %v", detailed, err)
			}
		})
	}
}
