package claudemod

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestEveryShippedScriptParses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("AGENT_CREW_REQUIRE_NODE") == "1" {
			t.Fatal("Node.js is required")
		}
		t.Skip("Node.js is not installed")
	}
	scripts, err := filepath.Glob("../viewer/web/*.js")
	if err != nil || len(scripts) != 3 {
		t.Fatalf("office scripts = %q, %v", scripts, err)
	}
	for _, path := range append(scripts, "register.js") {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		extension := ".cjs"
		if path == "register.js" {
			extension = ".mjs"
		}
		script := filepath.Join(t.TempDir(), strings.TrimSuffix(filepath.Base(path), ".js")+extension)
		if err := os.WriteFile(script, source, 0o600); err != nil {
			t.Fatal(err)
		}
		if output, err := exec.Command(node, "--check", script).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", path, err, output)
		}
	}
}

// Claude Code refuses to load a module that declares these names again.
func TestRegisterKeepsTheHostNames(t *testing.T) {
	source, err := os.ReadFile("register.js")
	if err != nil {
		t.Fatal(err)
	}
	if found := regexp.MustCompile(`(?m)^.*\b(?:const|let|var|function)\s+(?:on|next|\$)(?:\W.*)?$`).FindString(string(source)); found != "" {
		t.Errorf("a declaration hides a name of the host: %s", strings.TrimSpace(found))
	}
}
