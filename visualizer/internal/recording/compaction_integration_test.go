package recording_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// activate uses the calls of the Office switch.
func activate(t *testing.T, root string) state.Config {
	t.Helper()
	config, err := state.PrepareWithGeneration(t.Context(), root, strings.Repeat("a1", 16))
	if err == nil {
		err = state.Commit(t.Context(), config)
	}
	if err != nil {
		t.Fatal(err)
	}
	return config
}

func TestNativeCompactionPreservesRecordingWithoutAuthorizingEnrollment(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config := activate(t, root)
	store, err := recording.Open(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	hook := func(t *testing.T, session, event string, fields map[string]string) {
		t.Helper()
		for k, v := range map[string]string{"session_id": session, "hook_event_name": event, "cwd": "/fixture/project"} {
			fields[k] = v
		}
		payload, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		input, _, err := host.DecodePluginObservation(recording.Claude, strings.NewReader(string(payload)))
		if err != nil {
			t.Fatalf("decode %s: %v", event, err)
		}
		if err := store.Observe(ctx, input); err != nil {
			t.Fatalf("observe %s: %v", event, err)
		}
	}
	startup := func(t *testing.T, session, source string) {
		t.Helper()
		hook(t, session, "SessionStart", map[string]string{"source": source})
	}
	tool := func(t *testing.T, session, call string) {
		t.Helper()
		hook(t, session, "PostToolUse", map[string]string{"tool_name": "Bash", "tool_use_id": call})
	}

	const selected = "synthetic-claude-session"
	startup(t, selected, "startup")
	receipt, err := store.IssueClaudeEnrollment(ctx, selected, "begin")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Observe(ctx, recording.Input{
		Client: recording.Claude, Kind: recording.Enroll, Session: selected, Project: "/fixture/project", Call: "begin", Receipt: receipt,
	}); err != nil {
		t.Fatal(err)
	}
	tool(t, selected, "before-compaction")
	startup(t, selected, "compact")
	tool(t, selected, "after-compaction")
	hook(t, selected, "SessionEnd", map[string]string{})

	t.Run("keeps both sides of compaction", func(t *testing.T) {
		recordings, err := store.List(ctx)
		if err != nil || len(recordings) != 1 {
			t.Fatalf("recordings after native lifecycle: %+v, %v", recordings, err)
		}
		view, err := store.Read(ctx, recordings[0].ID, nil)
		if err != nil {
			t.Fatal(err)
		}
		var kinds []string
		for _, activity := range view.Activity {
			kinds = append(kinds, activity.Kind)
		}
		want := []string{"enroll", "tool", "tool", "session_end"}
		if !reflect.DeepEqual(kinds, want) || view.Through != uint64(len(want)) || !view.Session.Ended {
			t.Fatalf("activity across native compaction = %v through %d, ended %t, want %v", kinds, view.Through, view.Session.Ended, want)
		}
	})

	t.Run("compaction does not authorize another session", func(t *testing.T) {
		const unknown = "never-enrolled"
		startup(t, unknown, "compact")
		tool(t, unknown, "unrelated")
		if _, err := store.IssueClaudeEnrollment(ctx, unknown, "begin"); !errors.Is(err, recording.ErrNotEligible) {
			t.Fatalf("compaction authorized an unrelated session: %v", err)
		}
		startup(t, unknown, "startup")
		startup(t, unknown, "compact")
		if _, err := store.IssueClaudeEnrollment(ctx, unknown, "begin"); !errors.Is(err, recording.ErrNotEligible) {
			t.Fatalf("compaction left unconfirmed startup eligible: %v", err)
		}
	})
}

func TestNativeCompactionAloneDoesNotCreateAdmissionStorage(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "state")
	config := activate(t, root)
	store, err := recording.Open(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	input, _, err := host.DecodePluginObservation(recording.Claude, strings.NewReader(`{"hook_event_name":"SessionStart","source":"compact","session_id":"never-recorded"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("compaction alone created admission storage: %v", err)
	}
}
