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
	if len(args) != 0 && (args[0] == "pane" || args[0] == "cleanup") {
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
	if args[0] != "hook" && args[0] != "mcp" && args[0] != "pane" {
		return errors.New("unknown Agent Crew command")
	}
	clientName := flags.String("client", "", "")
	var action string
	if args[0] == "pane" {
		flags.StringVar(&action, "action", "status", "")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return errors.New("invalid Agent Crew command arguments")
	}
	client := recording.Client(*clientName)
	if client != recording.Codex && client != recording.Claude {
		return errors.New("expected --client codex or --client claude")
	}
	service, err := office.New(client)
	if args[0] == "hook" {
		// Hooks observe native workflows and must never control their success.
		if err == nil {
			_ = service.Hook(ctx, input)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if args[0] == "mcp" {
		return serveMCP(ctx, service, client, input, output)
	}
	if client != recording.Claude {
		return errors.New("the Office pane requires --client claude")
	}
	return pane(ctx, service, action, output)
}

func serveMCP(ctx context.Context, service *office.Service, client recording.Client, input io.Reader, output io.Writer) error {
	opts := mcp.Options{CheckActive: func() error {
		status, err := service.Status(ctx)
		if err == nil && !status.Enabled {
			return state.ErrInactive
		}
		return err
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

func pane(ctx context.Context, service *office.Service, action string, output io.Writer) error {
	var transitionErr error
	switch action {
	case "enable":
		_, transitionErr = service.SetEnabled(ctx, true)
	case "disable":
		_, transitionErr = service.SetEnabled(ctx, false)
	case "retry-cleanup":
		_, transitionErr = service.RetryCleanup(ctx)
	case "status":
	default:
		return errors.New("unknown Agent Crew Office pane action")
	}
	status, err := service.Status(context.WithoutCancel(ctx))
	if err != nil {
		return errors.Join(transitionErr, err)
	}
	result := struct {
		office.Status
		Frame *claudemod.Frame `json:"frame,omitempty"`
	}{Status: status}
	if status.Enabled {
		frame, frameErr := claudemod.BuildFrame(ctx, service)
		if frameErr != nil {
			transitionErr = errors.Join(transitionErr, frameErr)
		} else {
			result.Frame = &frame
		}
	}
	return errors.Join(transitionErr, json.NewEncoder(output).Encode(result))
}
