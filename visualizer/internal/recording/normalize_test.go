package recording

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCapturedCollaborationToolsAreAgentTools(t *testing.T) {
	paths, err := filepath.Glob("../host/testdata/codex/*.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	captured := map[string]bool{}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range regexp.MustCompile(`"tool_name":"(collaboration\w+)"`).FindAllSubmatch(raw, -1) {
			captured[string(match[1])] = true
		}
	}
	for _, name := range strings.Fields("spawn_agent send_message followup_task interrupt_agent wait_agent list_agents") {
		if !captured["collaboration"+name] {
			t.Errorf("no captured payload uses %s", name)
		}
	}
	for tool := range captured {
		_, activity := normalize([32]byte{}, "session", Input{Client: Codex, Session: "session", Kind: Tool, Tool: tool, ToolPhase: "before", Call: "call"}, false)
		if activity.Tool != "agent" {
			t.Errorf("%s is recorded as %q, want agent", tool, activity.Tool)
		}
	}
}
