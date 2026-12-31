package host

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestTranscriptHeadIsBoundedAndPrivate(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	line := strings.Repeat("x", maxTranscriptHead-1) + "\n"
	good := file("good.jsonl", line+"second line\n")
	if got, err := readTranscriptHead(good); err != nil || string(got) != line {
		t.Errorf("largest first line = %d bytes, %v", len(got), err)
	}
	link, pipe := filepath.Join(dir, "link.jsonl"), filepath.Join(dir, "pipe.jsonl")
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	working, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(working, good)
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"oversized line": file("large.jsonl", "x"+line), "unfinished line": file("partial.jsonl", "{}"), "empty": file("empty.jsonl", ""),
		"symbolic link": link, "named pipe": pipe, "folder": dir, "missing": filepath.Join(dir, "missing"), "relative path": relative,
	} {
		if got, err := readTranscriptHead(path); err == nil {
			t.Errorf("%s returned %d bytes", name, len(got))
		}
	}
}

func TestCodexTaskNamesCarryOnlyFallbackRoles(t *testing.T) {
	for name, want := range map[string]string{
		"agent_crew_coder__fix": "coder", "agent_crew_risk_reviewer__a__b": "risk_reviewer",
		"agent_crew_coder__" + strings.Repeat("a", 40): "coder", "agent_crew_coder__" + strings.Repeat("a", 41): "",
		"agent_crew_jira_writer__post": "", "agent_crew_unknown__fix": "", "agent_crew_coder": "", "agent_crew_coder__": "",
		"agent_crew_coder__Fix": "", "coder__fix": "", "agent_crew_Coder__fix": "",
	} {
		if got := fallbackTaskRole(name); got != want {
			t.Errorf("role of %q = %q, want %q", name, got, want)
		}
	}
}

func TestCodexStartUsesOnlyItsOwnTranscript(t *testing.T) {
	const child = "12345678-1234-4234-8234-123456789abc"
	const parent = "22345678-1234-4234-8234-123456789abc"
	start := func(agentType, line string) (string, string, string) {
		t.Helper()
		raw := `{"session_id":"root","hook_event_name":"SubagentStart","turn_id":"turn","transcript_path":"/t","agent_id":"` + child + `"` + agentType + `}`
		in, _, err := decodeObservation("codex", strings.NewReader(raw), false, "", "", func(string) ([]byte, error) { return []byte(line), nil })
		if err != nil {
			t.Fatal(err)
		}
		return in.Parent, in.AgentPath, in.Role
	}
	meta := func(id, parent, path string) string {
		return `{"type":"session_meta","payload":{"id":"` + id + `","parent_thread_id":"` + parent + `","agent_path":` + path + `}}` + "\n"
	}
	const fallback = `"/root/agent_crew_coder__fix"`
	for _, tc := range []struct{ name, agentType, line, parent, path, role string }{
		{"fallback", `,"agent_type":"default"`, meta(child, parent, fallback), parent, "/root/agent_crew_coder__fix", "coder"},
		{"absent type", "", meta(child, parent, fallback), parent, "/root/agent_crew_coder__fix", "coder"},
		{"native role", `,"agent_type":"reviewer"`, meta(child, parent, fallback), parent, "/root/agent_crew_coder__fix", "reviewer"},
		{"other named type", `,"agent_type":"custom"`, meta(child, parent, fallback), parent, "/root/agent_crew_coder__fix", ""},
		{"session child", "", meta(child, "root", `"/root/x"`), "", "/root/x", ""},
		{"older child without a path", "", meta(child, parent, "null"), parent, "", ""},
		{"other child", "", meta(parent, parent, fallback), "", "", ""},
		{"own parent", "", meta(child, child, `"/root/x"`), "", "/root/x", ""},
		{"other record", "", `{"type":"message","payload":{"id":"` + child + `"}}`, "", "", ""},
		{"damaged", "", "{", "", "", ""},
	} {
		gotParent, path, role := start(tc.agentType, tc.line)
		if gotParent != tc.parent || path != tc.path || role != tc.role {
			t.Errorf("%s = parent %q, path %q, role %q", tc.name, gotParent, path, role)
		}
	}
}
