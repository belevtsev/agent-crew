package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

const (
	notRunning     = "Recording is not running. Continue the workflow without publishing a plan."
	notEligible    = "This session is not being recorded. Recording covers sessions started after it was turned on, within their first ten minutes. Continue the workflow without publishing a plan."
	planNotRunning = "Recording is not running. The plan was not saved. Continue the workflow."
	planNoSession  = "This session is not being recorded. The plan was not saved. Continue the workflow."
	planNoTitles   = "Plan titles are not saved for this recording. Continue the workflow."
)

func requireReply(t *testing.T, name string, reply map[string]any, text string, isError bool) {
	t.Helper()
	content, _ := officeField(reply, "result", "content").([]any)
	if len(content) != 1 || officeField(content[0], "text") != text || officeField(reply, "result", "isError") != isError || reply["error"] != nil {
		t.Errorf("%s = %v, want %q, isError %t", name, reply, text, isError)
	}
}

// bothClients returns options whose issuers answer with the given results.
func bothClients(active, issue error, token string) map[string]struct {
	options    Options
	init, meta string
} {
	fixture := &officeFixture{status: office.Status{Enabled: true, PlanTitlesAuthorized: true}}
	if active != nil {
		fixture.status, fixture.statusErr = office.Status{}, active
	}
	codex := fixture.options()
	codex.IssueCodexReceipt = func(CodexCall) (string, error) { return token, issue }
	codex.IssueCodexPlanReceipt = func(CodexCall, recording.Plan) (string, error) { return token, issue }
	claude := Options{
		ClaudeSession: "root", CheckActive: func() error { return active },
		IssueClaudeReceipt:     func(ClaudeCall) (string, error) { return token, issue },
		IssueClaudePlanReceipt: func(ClaudeCall, recording.Plan) (string, error) { return token, issue },
	}
	return map[string]struct {
		options    Options
		init, meta string
	}{
		"codex":  {codex, codexInitialize, planCodexRoot},
		"claude": {claude, planClaudeInit, planClaudeMeta},
	}
}

func TestBeginAndPlanExplainEveryRefusal(t *testing.T) {
	private := errors.New("private path")
	for _, test := range []struct {
		name          string
		active, issue error
		begin, plan   string
		planError     bool
	}{
		{"not on", private, nil, notRunning, planNotRunning, false},
		{"turned off meanwhile", nil, state.ErrInactive, notRunning, planNotRunning, false},
		{"already recorded", nil, recording.RevisionError{Reason: recording.ErrAlreadyRecorded, Last: 3},
			"This session is already recorded. Last accepted plan revision: 3. Publish the next plan with a higher revision.", planNoSession, false},
		{"low revision", nil, recording.RevisionError{Reason: recording.ErrPlanRevision, Last: 7}, notEligible,
			"The plan was not saved. Last accepted plan revision: 7. Send the complete plan again with a higher revision.", true},
		{"not eligible", nil, recording.ErrNotEligible, notEligible, planNoSession, false},
		{"no plan titles", nil, office.ErrPlanTitles, notEligible, planNoTitles, false},
		{"other failure", nil, private, notEligible, planNoSession, false},
		{"invalid receipt", nil, nil, notEligible, planNoSession, false},
	} {
		for name, client := range bothClients(test.active, test.issue, "private") {
			replies := officeWire(t, client.options, client.init,
				officeTool("begin", "{}", client.meta), officeTool("plan", planInput, client.meta), officeTool("plan", "{}", client.meta))
			requireReply(t, test.name+" begin "+name, replies[1], test.begin, false)
			requireReply(t, test.name+" plan "+name, replies[2], test.plan, test.planError)
			if officeField(replies[3], "error", "code") != float64(-32602) {
				t.Errorf("%s: invalid plan for %s = %v", test.name, name, replies[3])
			}
		}
	}
	fixture := &officeFixture{status: office.Status{Enabled: true}}
	options := fixture.options()
	options.IssueCodexPlanReceipt = func(CodexCall, recording.Plan) (string, error) { return planToken, nil }
	requireReply(t, "plan without consent for titles",
		officeWire(t, options, codexInitialize, officeTool("plan", planInput, planCodexRoot))[1], planNoTitles, false)
}

func TestBeginAndPlanDeclareTheirEffects(t *testing.T) {
	for name, client := range bothClients(nil, nil, planToken) {
		tools, _ := officeField(officeWire(t, client.options, client.init, officeRequest("tools/list", ""))[1], "result", "tools").([]any)
		for index, want := range []string{
			"map[destructiveHint:false idempotentHint:true openWorldHint:false readOnlyHint:false]",
			"map[destructiveHint:false openWorldHint:false readOnlyHint:false]",
		} {
			if got := fmt.Sprint(officeField(tools[index], "annotations")); got != want {
				t.Errorf("%s tool %v annotations = %s, want %s", name, officeField(tools[index], "name"), got, want)
			}
		}
	}
}

// The hook must recognize exactly what this server sends.
func TestServerReceiptsPassTheHookDecoder(t *testing.T) {
	for name, client := range bothClients(nil, nil, planToken) {
		replies := officeWire(t, client.options, client.init,
			officeTool("begin", "{}", client.meta), officeTool("plan", planInput, client.meta))
		for index, tool := range []string{"begin", "plan"} {
			result := officeField(replies[index+1], "result")
			event := map[string]any{
				"hook_event_name": "PostToolUse", "session_id": "root", "cwd": "/synthetic/project",
				"tool_use_id": "call", "turn_id": "turn", "prompt_id": "prompt", "tool_input": map[string]any{},
				"tool_name": "mcp__agent_crew__" + tool, "tool_response": result,
			}
			if tool == "plan" {
				event["tool_input"] = json.RawMessage(planInput)
			}
			if name == "claude" {
				event["tool_name"] = "mcp__plugin_agent-crew_agent_crew__" + tool
				event["tool_response"] = officeField(result, "content")
				event["mcp_server"] = map[string]string{"name": "plugin:agent-crew:agent_crew", "source": "plugin"}
			}
			raw, err := json.Marshal(event)
			if err != nil {
				t.Fatal(err)
			}
			input, candidate, err := host.DecodePluginObservation(recording.Client(name), strings.NewReader(string(raw)))
			receipt := input.Receipt
			if candidate != nil {
				receipt = candidate.Receipt
			}
			if err != nil || receipt != planToken || (candidate != nil) != (tool == "begin") {
				t.Errorf("%s %s receipt was not recognized: %+v, %+v, %v", name, tool, input, candidate, err)
			}
		}
	}
}

func TestShippedRolesAndModelsAreRecognized(t *testing.T) {
	assignment := regexp.MustCompile(`(?m)^(\w+) = \["([^"]+)", "([^"]+)"\]$`)
	for client, folder := range map[recording.Client]string{recording.Codex: "codex", recording.Claude: "claude-code"} {
		config, err := os.ReadFile(filepath.Join("..", "..", "..", "platforms", folder, "config.toml"))
		if err != nil {
			t.Fatal(err)
		}
		roles := 0
		for _, match := range assignment.FindAllStringSubmatch(string(config), -1) {
			role, model, effort := match[1], match[2], match[3]
			if got := recording.NormalizeModelObservation(client, model, effort); got != (recording.ModelObservation{Model: model, Effort: effort}) {
				t.Errorf("%s %s settings are not recognized: %+v", client, role, got)
			}
			if role == "main" {
				continue
			}
			roles++
			if role != "jira_writer" && recording.CodexFallbackRole(role) != role {
				t.Errorf("%s role %s is not recognized", client, role)
			}
		}
		if roles != 14 {
			t.Errorf("%s config lists %d roles, want 14", client, roles)
		}
	}
}

func TestOfficeAcceptsNewHostMetadataExceptForEnabling(t *testing.T) {
	const (
		extra   = `{"threadId":"thread","progressToken":{"new":1},"openai/new":{"any":"value"}}`
		disable = `{"set":{"visualization":false}}`
		enable  = `{"set":{"visualization":true}}`
	)
	tools := []string{"settings_read", "office", "office_status", "office_retry_cleanup", "office_sessions"}
	fixture := &officeFixture{status: office.Status{Enabled: true}}
	for _, tool := range tools {
		if reply := officeWire(t, fixture.options(), codexInitialize, officeTool(tool, "{}", extra))[1]; officeError(reply) {
			t.Errorf("%s refused unknown metadata: %v", tool, reply)
		}
	}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("office_view", `{"session":"one"}`, extra),
		officeTool("settings_update", enable, extra), officeTool("settings_update", disable, extra))
	if officeError(replies[1]) || !officeError(replies[2]) || officeError(replies[3]) || fmt.Sprint(fixture.updates) != "[false]" {
		t.Errorf("unknown metadata: view %v, enable %v, disable %v, updates %v", replies[1], replies[2], replies[3], fixture.updates)
	}
	for _, marker := range []string{"callId", "x-codex-turn-metadata", "sessionId", "windowId", "itemId", "plugin_id"} {
		for _, value := range []string{`"any"`, "null", "{}"} {
			meta := fmt.Sprintf(`{"threadId":"thread",%q:%s}`, marker, value)
			fixture := &officeFixture{status: office.Status{Enabled: true}}
			requests := []string{officeTool("settings_update", disable, meta), officeTool("settings_update", enable, meta), officeTool("office_view", `{"session":"one"}`, meta)}
			for _, tool := range tools {
				requests = append(requests, officeTool(tool, "{}", meta))
			}
			for index, reply := range officeWire(t, fixture.options(), codexInitialize, requests...)[1:] {
				if officeField(reply, "error", "code") != float64(-32602) {
					t.Errorf("model call %d with %s=%s was accepted: %v", index, marker, value, reply)
				}
			}
			if len(fixture.updates)+fixture.retries+fixture.lists+fixture.reads != 0 {
				t.Errorf("a model call with %s reached the recordings", marker)
			}
		}
	}
	for _, meta := range []string{`{}`, `{"threadId":""}`, `{"threadId":3}`, `{"openai/new":1}`} {
		if reply := officeWire(t, fixture.options(), codexInitialize, officeTool("settings_update", disable, meta))[1]; !officeError(reply) {
			t.Errorf("disable without a thread was accepted: %s", meta)
		}
	}
}

func TestOfficeShowsEveryRecordingState(t *testing.T) {
	for _, test := range []struct {
		status           office.Status
		text, denied     string
		retried, turnOff string
	}{
		{office.Status{Recording: office.On, Enabled: true, CleanupConfirmed: true, Reason: office.ReasonClock}, "Visualization is on.", "", "", "unavailable"},
		{office.Status{Recording: office.Off, CleanupConfirmed: true}, "Visualization is off. Cleanup is confirmed.", "disabled", "", ""},
		{office.Status{Recording: office.Stopping, Reason: office.ReasonJobUnverified}, "Visualization is off. Cleanup is unconfirmed.", "disabled", "cleanup_unconfirmed", "cleanup_unconfirmed"},
		{office.Status{Recording: office.Paused, Reason: office.ReasonInstallChanged}, "Visualization is paused. Saved recordings are kept.", "paused", "", "unavailable"},
		{office.Status{Recording: office.Unknown, Reason: office.ReasonRecordDamaged}, "Visualization status is unknown. Saved recordings may remain.", "unavailable", "cleanup_unconfirmed", "cleanup_unconfirmed"},
	} {
		t.Run(string(test.status.Recording), func(t *testing.T) {
			private := errors.New("private path")
			fixture := &officeFixture{status: test.status, setEnabled: func(bool) (office.Status, error) { return test.status, private }}
			if test.status.Recording == office.Unknown {
				fixture.statusErr = private
			}
			on := test.status.Recording == office.On
			replies := officeWire(t, fixture.options(), codexInitialize,
				officeTool("status", "{}", fixtureModel), officeTool("office_status", "{}", fixtureUI),
				officeTool("settings_read", "{}", fixtureUI), officeTool("office_sessions", "{}", fixtureUI),
				officeTool("office_retry_cleanup", "{}", fixtureUI),
				officeTool("settings_update", `{"set":{"visualization":false}}`, fixtureUI),
				officeTool("settings_update", `{"set":{"visualization":true}}`, fixtureUI))
			if strings.Contains(fmt.Sprint(replies), "private path") {
				t.Error("a reply shows a raw error")
			}
			content, _ := officeField(replies[1], "result", "content").([]any)
			if len(content) != 1 || officeField(content[0], "text") != test.text {
				t.Errorf("model status = %v", replies[1])
			}
			status := officeField(replies[2], "result", "structuredContent")
			for field, want := range map[string]any{
				"recording": string(test.status.Recording), "reason": string(test.status.Reason), "enabled": on,
				"cleanupConfirmed": test.status.CleanupConfirmed, "planTitlesAuthorized": false, "cleanupCheck": "unknown",
			} {
				if officeField(status, field) != want {
					t.Errorf("office status %s = %v, want %v", field, officeField(status, field), want)
				}
			}
			if officeError(replies[1]) || officeError(replies[2]) || officeError(replies[3]) ||
				officeField(replies[3], "result", "structuredContent", "values", "visualization") != on {
				t.Errorf("reading the status failed: %v", replies[1:4])
			}
			code := func(reply map[string]any) string {
				code, _ := officeField(reply, "result", "structuredContent", "code").(string)
				return code
			}
			if code(replies[4]) != test.denied || code(replies[5]) != test.retried || code(replies[6]) != test.turnOff || code(replies[7]) != "unavailable" {
				t.Errorf("codes = %q, %q, %q, %q", code(replies[4]), code(replies[5]), code(replies[6]), code(replies[7]))
			}
			failed := officeField(replies[7], "result", "structuredContent")
			if officeField(failed, "recording") != string(test.status.Recording) || officeField(failed, "reason") != string(test.status.Reason) ||
				officeField(failed, "values", "visualization") != on {
				t.Errorf("failed change = %v", failed)
			}
			if test.denied == "paused" {
				denied, _ := officeField(replies[4], "result", "content").([]any)
				if len(denied) != 1 || officeField(denied[0], "text") != test.text {
					t.Errorf("paused refusal = %v", replies[4])
				}
			}
		})
	}
}

func TestOfficeChecksCleanupOnceInTheBackground(t *testing.T) {
	entered, release := make(chan struct{}, 8), make(chan office.CleanupCheck)
	fixture := &officeFixture{status: office.Status{Recording: office.On, Enabled: true, CleanupConfirmed: true}}
	fixture.check = func(context.Context) office.CleanupCheck {
		entered <- struct{}{}
		return <-release
	}
	options := fixture.options()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := &connection{ctx: ctx, negotiated: true, ready: true, clientName: codexClientName, options: options}
	call := func(name, args string) map[string]any {
		t.Helper()
		raw, err := json.Marshal(c.handle([]byte(officeTool(name, args, fixtureUI))))
		if err != nil {
			t.Fatal(err)
		}
		var reply map[string]any
		if err := json.Unmarshal(raw, &reply); err != nil {
			t.Fatal(err)
		}
		return reply
	}
	check := func() any {
		return officeField(call("office_status", "{}"), "result", "structuredContent", "cleanupCheck")
	}
	eventually := func(want string) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); check() != want; time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("cleanup check = %v, want %s", check(), want)
			}
		}
	}
	if check() != "unknown" || len(entered) != 0 {
		t.Error("reading the status started a check")
	}
	call("office", "{}")
	call("office", "{}")
	<-entered
	if check() != "unknown" || len(entered) != 0 {
		t.Error("a running check blocked the status or ran twice")
	}
	release <- office.CheckFailed
	eventually("failed")

	call("office", "{}")
	<-entered
	release <- office.CheckUnknown // The next result shows that this one was stored.
	for deadline := time.Now().Add(5 * time.Second); len(entered) == 0 && time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		call("office", "{}")
	}
	if check() != "failed" {
		t.Error("an unanswered check hid the last failure")
	}

	// A check that started before the switch changed says nothing about it.
	call("settings_update", `{"set":{"visualization":true}}`)
	<-entered
	release <- office.CheckFailed
	for deadline := time.Now().Add(5 * time.Second); len(entered) == 0 && time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		call("office", "{}")
	}
	if check() != "unknown" {
		t.Errorf("a check of the earlier switch was kept: %v", check())
	}
	release <- office.CheckOK
	eventually("ok")
}
