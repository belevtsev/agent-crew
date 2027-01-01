package main

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestProgramHasNoDetailedCapture(t *testing.T) {
	crew := buildCrew(t)
	symbols, err := exec.Command("go", "tool", "nm", crew).Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range []string{"internal/host.decodeObservation", "internal/recording.(*Store).Observe"} {
		if !strings.Contains(string(symbols), control) {
			t.Fatalf("the symbol table does not list %s, so it cannot prove that other code is absent", control)
		}
	}
	captures := regexp.MustCompile(`internal/(host|recording)\.\S*([dD]etail|hiddenReasoning)\S*`)
	if found := captures.FindAllString(string(symbols), -1); len(found) != 0 {
		t.Errorf("the program contains code that captures prompts or output: %q", found)
	}
}
