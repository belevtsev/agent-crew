// Command crew provides the native Agent Crew plugin's local executable.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/claudemod"
	"github.com/belevtsev/agent-crew/visualizer/internal/mcp"
	"github.com/belevtsev/agent-crew/visualizer/internal/nativeproc"
	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

var version = "development"

func main() {
	args := os.Args[1:]
	if nativeproc.IsSupervisor(args) {
		os.Exit(nativeproc.RunSupervisor(args[1:]))
	}
	ctx := context.Background()
	if len(args) != 0 && (args[0] == "pane" || args[0] == "cleanup" || args[0] == "disable") {
		var stop context.CancelFunc
		ctx, stop = signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
	}
	if err := run(ctx, args, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, input io.Reader, output io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected an Agent Crew command")
	}
	if len(args) == 1 && (args[0] == "--version" || args[0] == "version") {
		_, err := fmt.Fprintln(output, version)
		return err
	}

	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if args[0] == "cleanup" {
		root := flags.String("root", "", "")
		generation := flags.String("generation", "", "")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
			return errors.New("invalid Agent Crew cleanup arguments")
		}
		return office.Cleanup(ctx, *root, *generation)
	}
	if args[0] != "hook" && args[0] != "mcp" && args[0] != "pane" && args[0] != "disable" {
		return errors.New("unknown Agent Crew command")
	}
	clientName := flags.String("client", "", "")
	var action, session, seen string
	if args[0] == "pane" {
		flags.StringVar(&action, "action", "status", "")
		flags.StringVar(&session, "session", "", "")
		flags.StringVar(&seen, "seen", "", "")
	}
	var confirmed bool
	if args[0] == "disable" {
		flags.BoolVar(&confirmed, "delete-recordings", false, "")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return errors.New("invalid Agent Crew command arguments")
	}
	client := recording.Client(*clientName)
	if client != recording.Codex && client != recording.Claude {
		return errors.New("expected --client codex or --client claude")
	}
	if args[0] == "hook" {
		// Hooks observe native workflows and must never control their success.
		_ = hook(ctx, client, input)
		return nil
	}
	service, err := office.New(client, version)
	if err != nil {
		return err
	}
	if args[0] == "mcp" {
		return serveMCP(ctx, service, client, input, output)
	}
	if args[0] == "disable" {
		return disable(ctx, service, client, confirmed, output)
	}
	if client != recording.Claude {
		return errors.New("the Office pane requires --client claude")
	}
	return pane(ctx, service, action, session, seen, output)
}

func hook(ctx context.Context, client recording.Client, input io.Reader) error {
	defer drain(input)
	defer func() { _ = recover() }()
	service, err := office.New(client, version)
	if err != nil {
		return err
	}
	return service.Hook(ctx, input)
}

// drain reads what the hook left, so the client's write does not fail.
func drain(input io.Reader) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = io.CopyN(io.Discard, input, 16<<20)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

func serveMCP(ctx context.Context, service *office.Service, client recording.Client, input io.Reader, output io.Writer) error {
	opts := mcp.Options{CheckActive: func() error {
		status, err := service.Status(ctx)
		if status.Recording != office.On {
			return errors.Join(state.ErrInactive, err)
		}
		return nil
	}}
	if client == recording.Codex {
		opts.Office = service
		opts.CodexPluginID = "agent-crew@agent-crew"
		opts.IssueCodexReceipt = func(call mcp.CodexCall) (string, error) {
			return service.IssueCodexReceipt(ctx, call.Session, call.Turn, call.Call)
		}
		opts.IssueCodexPlanReceipt = func(call mcp.CodexCall, plan recording.Plan) (string, error) {
			return service.IssueCodexPlanReceipt(ctx, call.Session, call.Turn, call.Call, plan)
		}
	} else {
		opts.ClaudeSession = os.Getenv("CLAUDE_CODE_SESSION_ID")
		opts.IssueClaudeReceipt = func(call mcp.ClaudeCall) (string, error) {
			return service.IssueClaudeReceipt(ctx, call.Session, call.Call)
		}
		opts.IssueClaudePlanReceipt = func(call mcp.ClaudeCall, plan recording.Plan) (string, error) {
			return service.IssueClaudePlanReceipt(ctx, call.Session, call.Call, plan)
		}
	}
	return mcp.ServeConfigured(input, output, opts)
}

// disable works without the plugin, so its files can also be removed later.
func disable(ctx context.Context, service *office.Service, client recording.Client, confirmed bool, output io.Writer) error {
	name := "Codex"
	if client == recording.Claude {
		name = "Claude Code"
	}
	if !confirmed {
		return fmt.Errorf("Turning off deletes all saved %s recordings. Run again with --delete-recordings to confirm.", name)
	}
	status, err := service.SetEnabled(ctx, false)
	if status.Recording == office.Off {
		_, err = fmt.Fprintf(output, "Recording is off. All saved %s recordings are deleted.\n", name)
		return err
	}
	reason := status.Reason
	if status.Recording == office.On || reason == "" {
		reason = office.ReasonFor(err)
	}
	return errors.New(reason.Text())
}

// pane always writes the switch state. An error reports a refused change. The
// frame is left out if the caller has already seen it.
func pane(ctx context.Context, service *office.Service, action, session, seen string, output io.Writer) error {
	var result struct {
		office.Status
		CleanupCheck office.CleanupCheck `json:"cleanup_check,omitempty"`
		ViewToken    string              `json:"view_token,omitempty"`
		Unchanged    bool                `json:"unchanged,omitempty"`
		Frame        *claudemod.Frame    `json:"frame,omitempty"`
	}
	var refused error
	switch action {
	case "enable":
		result.Status, refused = service.SetEnabled(ctx, true)
	case "disable":
		result.Status, refused = service.SetEnabled(ctx, false)
	case "retry-cleanup":
		result.Status, refused = service.RetryCleanup(ctx)
	case "check":
		result.CleanupCheck = service.CheckCleanup(ctx)
		result.Status, _ = service.Status(context.WithoutCancel(ctx))
	case "status":
		result.Status, _ = service.Status(context.WithoutCancel(ctx))
	default:
		return errors.New("unknown Agent Crew Office pane action")
	}
	if result.Recording == office.On && action != "check" {
		var current string
		if session != "" {
			current = service.RecordingID(ctx, session)
		}
		if frame, token, err := claudemod.BuildFrame(ctx, service, current, seen); err == nil {
			result.Frame, result.ViewToken, result.Unchanged = frame, token, frame == nil
		}
	}
	return errors.Join(refused, json.NewEncoder(output).Encode(result))
}
