package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	planTitle        = "fixture private step"
	planInput        = `{"revision":1,"steps":[{"title":"` + planTitle + `","status":"in_progress"}]}`
	planToken        = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	planSuccess      = "agent-crew:plan-accepted:v1:" + planToken
	planCodexRoot    = `{"sessionId":"thread","threadId":"thread","callId":"call","plugin_id":"agent-crew-visualizer@local","x-codex-turn-metadata":{"thread_id":"thread","session_id":"thread","turn_id":"turn"}}`
	planClaudeInit   = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"claude-code","version":"1"}}}`
	planClaudeMeta   = `{"claudecode/toolUseId":"call","progressToken":7}`
	planSettingsRead = "settings_read"
)

func assertPlanMarker(t *testing.T, reply map[string]any) {
	t.Helper()
	result := officeField(reply, "result")
	content, _ := officeField(result, "content").([]any)
	if officeError(reply) || officeField(result, "isError") != false || officeField(result, "structuredContent") != nil ||
		len(content) != 1 || officeField(content[0], "type") != "text" || officeField(content[0], "text") != planSuccess {
		t.Errorf("plan receipt must be a single opaque success marker, got %#v", reply)
	}
}

func TestWirePlanBindsIntegratedNativeCallsAndPublishesSchema(t *testing.T) {
	want := recording.Plan{Revision: 1, Steps: []recording.PlanStep{{Title: planTitle, Status: "in_progress"}}}
	var codexCalls []CodexCall
	var claudeCalls []ClaudeCall
	fixture := officeFixture{status: office.Status{Enabled: true, PlanTitlesAuthorized: true}}
	codex := fixture.options()
	codex.IssueCodexPlanReceipt = func(call CodexCall, plan recording.Plan) (string, error) {
		codexCalls = append(codexCalls, call)
		if !reflect.DeepEqual(plan, want) {
			t.Errorf("Codex issuer received the wrong plan: %#v", plan)
		}
		return planToken, nil
	}
	claude := Options{
		ClaudeSession: "claude-session",
		CheckActive:   func() error { return nil },
		IssueClaudeReceipt: func(ClaudeCall) (string, error) {
			return planToken, nil
		},
		IssueClaudePlanReceipt: func(call ClaudeCall, plan recording.Plan) (string, error) {
			claudeCalls = append(claudeCalls, call)
			if !reflect.DeepEqual(plan, want) {
				t.Errorf("Claude issuer received the wrong plan: %#v", plan)
			}
			return planToken, nil
		},
	}
	for _, test := range []struct {
		name string
		opts Options
		init string
		meta string
	}{
		{"codex", codex, codexInitialize, planCodexRoot},
		{"claude", claude, planClaudeInit, planClaudeMeta},
	} {
		t.Run(test.name, func(t *testing.T) {
			replies := officeWire(t, test.opts, test.init,
				officeRequest("tools/list", ""),
				officeTool("plan", planInput, test.meta))
			tools, _ := officeField(replies[1], "result", "tools").([]any)
			if len(tools) < 2 || officeField(tools[0], "name") != "begin" || officeField(tools[1], "name") != "plan" {
				t.Errorf("plan must be listed after begin, got tool count %d", len(tools))
			} else {
				descriptor := tools[1]
				input := officeField(descriptor, "inputSchema")
				fields := officeField(input, "properties")
				step := officeField(fields, "steps", "items")
				if officeField(input, "additionalProperties") != false || officeField(fields, "revision", "maximum") != float64(9007199254740991) ||
					officeField(fields, "steps", "minItems") != float64(1) || officeField(fields, "steps", "maxItems") != float64(12) ||
					officeField(step, "additionalProperties") != false || officeField(step, "properties", "title", "maxLength") != float64(80) ||
					officeField(descriptor, "_meta", "ui", "visibility") != nil || officeField(descriptor, "annotations", "readOnlyHint") == true {
					t.Errorf("wrong schema or visibility for the plan mutation: %#v", descriptor)
				}
			}
			assertPlanMarker(t, replies[2])
		})
	}
	if !reflect.DeepEqual(codexCalls, []CodexCall{{Session: "thread", Turn: "turn", Call: "call"}}) ||
		!reflect.DeepEqual(claudeCalls, []ClaudeCall{{Session: "claude-session", Call: "call"}}) || len(fixture.receipts) != 0 {
		t.Errorf("unexpected native issuer calls. Codex=%#v, Claude=%#v, begin=%#v", codexCalls, claudeCalls, fixture.receipts)
	}
}

func TestWirePlanRejectsUnknownOffAndUntrustedCodexCalls(t *testing.T) {
	issued := 0
	fixture := officeFixture{status: office.Status{Enabled: true, PlanTitlesAuthorized: true}}
	opts := fixture.options()
	opts.IssueCodexPlanReceipt = func(CodexCall, recording.Plan) (string, error) {
		issued++
		return planToken, nil
	}
	replies := officeWire(t, opts, codexInitialize,
		officeTool("plan", planInput, fixtureUI),
		officeTool("plan", planInput, strings.Replace(planCodexRoot, fixturePlugin, "another@local", 1)),
		officeTool("plan", planInput, strings.Replace(planCodexRoot, `"turn_id":"turn"`, `"turn_id":"turn","parent_thread_id":"parent"`, 1)),
		officeTool("plan", planInput, strings.Replace(planCodexRoot, `"thread_id":"thread"`, `"thread_id":"another"`, 1)),
		officeTool("plan", planInput, strings.Replace(planCodexRoot, `"session_id":"thread"`, `"session_id":"another"`, 1)),
		officeTool("plan", planInput, strings.Replace(planCodexRoot, `"threadId":"thread"`, `"threadId":"another"`, 1)),
		officeTool("plan", planInput, strings.Replace(planCodexRoot, `"callId":"call"`, `"callId":"call","callId":"another"`, 1)),
	)
	for index, reply := range replies[1:] {
		if !noReceipt(reply) || strings.Contains(fmt.Sprint(reply), planTitle) {
			t.Errorf("untrusted request %d issued a receipt or leaked input: %#v", index, reply)
		}
	}
	for _, test := range []struct {
		name, init string
		options    Options
		enabled    bool
		authorized bool
		toolCount  int
	}{
		{"unknown client", initialize, opts, true, true, 1},
		{"legacy options", codexInitialize, Options{CodexPluginID: fixturePlugin}, true, true, 1},
		{"disabled", codexInitialize, opts, false, false, -1},
		{"legacy activation", codexInitialize, opts, true, false, -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture.status.Enabled = test.enabled
			fixture.status.PlanTitlesAuthorized = test.authorized
			replies := officeWire(t, test.options, test.init,
				officeRequest("tools/list", ""), officeTool("plan", planInput, planCodexRoot))
			tools, _ := officeField(replies[1], "result", "tools").([]any)
			if test.toolCount >= 0 && len(tools) != test.toolCount {
				t.Errorf("plan must be absent, got %d tools", len(tools))
			}
			refused := noReceipt
			if test.toolCount >= 0 { // The tool does not exist for this client.
				refused = officeError
			}
			if !refused(replies[2]) || strings.Contains(fmt.Sprint(replies[2]), planTitle) {
				t.Errorf("unexpected receipt or leaked plan: %#v", replies[2])
			}
		})
	}
	if issued != 0 {
		t.Errorf("untrusted or inactive requests reached the plan issuer %d times", issued)
	}
}

func TestWirePlanRejectsInvalidInputAndPreservesBounds(t *testing.T) {
	issued := 0
	fixture := officeFixture{status: office.Status{Enabled: true, PlanTitlesAuthorized: true}}
	opts := fixture.options()
	opts.IssueCodexPlanReceipt = func(_ CodexCall, plan recording.Plan) (string, error) {
		issued++
		if plan.Revision != 9007199254740991 || len(plan.Steps) != 12 ||
			plan.Steps[0].Title != strings.Repeat("🌱", 80) {
			t.Error("bounded request did not deliver the full plan to the receipt issuer")
		}
		return planToken, nil
	}
	step := `{"title":"fixture","status":"pending"}`
	escapedTitle := strings.Repeat(`\ud83c\udf31`, 80)
	fullStep := `{"title":"` + escapedTitle + `","status":"completed"}`
	largest := `{"revision":9007199254740991,"steps":[` + strings.Repeat(fullStep+",", 11) + fullStep + `]}`
	var requests []string
	for _, input := range []string{
		"{}", "null", "[]",
		`{"revision":1,"steps":[]}`,
		`{"revision":1,"steps":[` + strings.Repeat(step+",", 12) + step + `]}`,
		`{"revision":9007199254740992,"steps":[` + step + `]}`,
		`{"revision":0,"steps":[` + step + `]}`,
		`{"revision":1.0,"steps":[` + step + `]}`,
		`{"revision":1,"revision":2,"steps":[` + step + `]}`,
		`{"revision":1,"steps":[` + step + `],"extra":"private"}`,
		`{"revision":1,"steps":[{"title":"x","title":"duplicate","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x","status":"pending","status":"blocked"}]}`,
		`{"revision":1,"steps":[{"title":"x","status":"pending","extra":"private"}]}`,
		`{"revision":1,"steps":[{"title":"x","status":"done"}]}`,
		`{"revision":1,"steps":[{"title":"\u2003 ","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x\ny","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x\u2028y","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x\u0000y","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x\ud800y","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x` + string([]byte{0xff}) + `y","status":"pending"}]}`,
		`{"revision":1,"steps":[{"title":"x` + escapedTitle + `","status":"pending"}]}`,
	} {
		requests = append(requests, officeTool("plan", input, planCodexRoot))
	}
	requests = append(requests, officeTool("plan", largest, planCodexRoot))
	replies := officeWire(t, opts, codexInitialize, requests...)
	for index, reply := range replies[1 : len(replies)-1] {
		if officeField(reply, "error", "code") != float64(-32602) || strings.Contains(fmt.Sprint(reply), "private") {
			t.Errorf("malformed plan %d must be rejected without reflecting its text, got %#v", index, reply)
		}
	}
	assertPlanMarker(t, replies[len(replies)-1])
	if issued != 1 {
		t.Errorf("only the bounded request may reach the issuer, got %d calls", issued)
	}
}

func TestWirePlanIssuerErrorsAndInactiveClaudeDoNotExposeInput(t *testing.T) {
	details := errors.New("private: " + planTitle)
	calls := 0
	enabled := true
	opts := Options{
		ClaudeSession: "claude-session",
		IssueClaudeReceipt: func(ClaudeCall) (string, error) {
			return planToken, nil
		},
		CheckActive: func() error {
			if !enabled {
				return details
			}
			return nil
		},
		IssueClaudePlanReceipt: func(ClaudeCall, recording.Plan) (string, error) {
			calls++
			if calls == 1 {
				return "", details
			}
			return planTitle, nil
		},
	}
	for _, test := range []struct {
		meta string
		on   bool
	}{
		{planClaudeMeta, true},
		{planClaudeMeta, true},
		{`{"claudecode/toolUseId":null}`, true},
		{`{"claudecode/toolUseId":"call","claudecode/toolUseId":"duplicate"}`, true},
		{planClaudeMeta, false},
	} {
		enabled = test.on
		reply := officeWire(t, opts, planClaudeInit, officeTool("plan", planInput, test.meta))[1]
		if !noReceipt(reply) || strings.Contains(fmt.Sprint(reply), planTitle) || strings.Contains(fmt.Sprint(reply), planSuccess) {
			t.Errorf("an unavailable plan must not issue a marker or reflect input: %#v", reply)
		}
	}
	if calls != 2 {
		t.Errorf("only correlated active requests may call the issuer, got %d", calls)
	}
}

func TestWireVisualizationSettingDisclosesPlanTitles(t *testing.T) {
	fixture := officeFixture{}
	reply := officeWire(t, fixture.options(), codexInitialize, officeTool(planSettingsRead, "{}", fixtureUI))[1]
	data := officeField(reply, "result", "structuredContent")
	description, _ := officeField(data, "schema", "properties", "visualization", "description").(string)
	if !strings.Contains(description, "step titles") || !strings.Contains(description, "sensitive") {
		t.Errorf("visualization opt-in lacks a plan-title notice: %q", description)
	}
	if strings.Contains(fmt.Sprint(reply), planTitle) || officeField(data, "values", "visualization") != false {
		t.Fatal("reading settings must not enable visualization or expose plan data")
	}
}

func TestWireOfficeStatusShowsExplicitPlanTitleConsent(t *testing.T) {
	for _, test := range []struct {
		name   string
		status office.Status
		want   bool
	}{
		{"disabled", office.Status{CleanupConfirmed: true}, false},
		{"legacy active", office.Status{Enabled: true}, false},
		{"authorized active", office.Status{Enabled: true, PlanTitlesAuthorized: true}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := officeFixture{status: test.status}
			replies := officeWire(t, fixture.options(), codexInitialize,
				officeTool("office_status", "{}", fixtureUI), officeTool("status", "{}", fixtureModel))
			if got := officeField(replies[1], "result", "structuredContent", "planTitlesAuthorized"); got != test.want {
				t.Errorf("office status plan-title consent = %#v, want %v", got, test.want)
			}
			if got := officeField(replies[2], "result", "structuredContent", "planTitlesAuthorized"); got != nil {
				t.Error("compact model status acquired app-only consent details")
			}
		})
	}
}

func TestWirePlanInputRespectsMCPFrameLimit(t *testing.T) {
	var out strings.Builder
	input, _ := json.Marshal(map[string]any{"revision": 1, "steps": []map[string]string{
		{"title": strings.Repeat("x", maxFrame), "status": "pending"},
	}})
	if err := ServeConfigured(strings.NewReader(officeTool("plan", string(input), planCodexRoot)+"\n"), &out, Options{}); err == nil || out.Len() != 0 {
		t.Error("an oversized plan frame must stop the connection before any reply")
	}
}
