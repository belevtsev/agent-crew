package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/office"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

const (
	codexInitialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"codex-mcp-client","version":"1"}}}`
	fixturePlugin   = "agent-crew-visualizer@local"
	fixtureUI       = `{"threadId":"thread","progressToken":23}`
	fixtureModel    = `{"threadId":"thread","progressToken":25,"sessionId":"thread","itemId":"item","windowId":"window","callId":"call","plugin_id":"agent-crew-visualizer@local","x-codex-turn-metadata":{"turn_id":"turn"}}`
	fixtureURI      = "ui://agent-crew/office.html"
)

type officeFixture struct {
	status     office.Status
	updates    []bool
	receipts   []CodexCall
	lists      int
	reads      int
	readID     string
	through    *uint64
	updateErr  error
	statusErr  error
	recordings []recording.Summary
	beforeList func()
	readView   func(string, *uint64) (recording.View, error)
	setEnabled func(bool) (office.Status, error)
	retry      func() (office.Status, error)
	retries    int
	check      func(context.Context) office.CleanupCheck
}

// effective names the state that the flags of a fixture describe.
func (f *officeFixture) effective(status office.Status) office.Status {
	if status.Recording == "" {
		switch {
		case f.statusErr != nil:
			status = office.Status{Recording: office.Unknown, Reason: office.ReasonRecordDamaged}
		case status.Enabled:
			status.Recording = office.On
		case status.CleanupConfirmed:
			status.Recording = office.Off
		default:
			status.Recording = office.Stopping
		}
	}
	return status
}

func (f *officeFixture) Status(context.Context) (office.Status, error) {
	return f.effective(f.status), f.statusErr
}

func (f *officeFixture) CheckCleanup(ctx context.Context) office.CleanupCheck {
	if f.check != nil {
		return f.check(ctx)
	}
	return office.CheckUnknown
}

func (f *officeFixture) SetEnabled(_ context.Context, enabled bool) (office.Status, error) {
	f.updates = append(f.updates, enabled)
	if f.setEnabled != nil {
		var err error
		f.status, err = f.setEnabled(enabled)
		return f.effective(f.status), err
	}
	f.status = office.Status{Enabled: enabled, CleanupConfirmed: !enabled && f.updateErr == nil}
	return f.effective(f.status), f.updateErr
}

func (f *officeFixture) RetryCleanup(context.Context) (office.Status, error) {
	f.retries++
	if f.retry != nil {
		status, err := f.retry()
		if err != nil { // The service reports the state after a failed retry.
			status = f.status
		}
		return f.effective(status), err
	}
	return f.effective(f.status), nil
}

func (f *officeFixture) List(context.Context) ([]recording.Summary, error) {
	f.lists++
	if f.beforeList != nil {
		f.beforeList()
	}
	return f.recordings, nil
}

func (f *officeFixture) ListPage(ctx context.Context, cursor, selected string) (recording.SessionPage, error) {
	summaries, err := f.List(ctx)
	if err != nil {
		return recording.SessionPage{}, err
	}
	var page recording.SessionPage
	start := 0
	for index, summary := range summaries {
		if cursor != "" && recording.SessionCursor(summary) == cursor {
			start = index + 1
		}
		if selected != "" && summary.ID == selected {
			page.Selected = &summaries[index]
		}
	}
	const pageSize = 128
	stop := min(start+pageSize, len(summaries))
	page.Sessions = summaries[start:stop]
	page.HasMore = stop < len(summaries)
	return page, nil
}

func (f *officeFixture) Read(_ context.Context, id string, through *uint64) (recording.View, error) {
	f.reads++
	f.readID, f.through = id, through
	if f.readView != nil {
		return f.readView(id, through)
	}
	return recording.View{Session: recording.Summary{ID: id, Client: recording.Codex, Through: 4}, Through: 4}, nil
}

func (f *officeFixture) issue(call CodexCall) (string, error) {
	f.receipts = append(f.receipts, call)
	return "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", nil
}

func (f *officeFixture) options() Options {
	return Options{Office: f, CodexPluginID: fixturePlugin, IssueCodexReceipt: f.issue}
}

func officeTool(name, args, meta string) string {
	params := fmt.Sprintf(`"name":%q,"arguments":%s`, name, args)
	if meta != "" {
		params += `,"_meta":` + meta
	}
	return officeRequest("tools/call", params)
}

func officeRequest(method, params string) string {
	return fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":%q,"params":{%s}}`, method, params)
}

func officeWire(t *testing.T, options Options, init string, requests ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	frames := append([]string{init, initialized}, requests...)
	if err := ServeConfigured(strings.NewReader(strings.Join(frames, "\n")+"\n"), &out, options); err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(&out)
	replies := make([]map[string]any, 0, len(frames)-1)
	for {
		var reply map[string]any
		if err := decoder.Decode(&reply); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		replies = append(replies, reply)
	}
	if len(replies) != len(requests)+1 {
		t.Fatalf("received %d replies, want %d", len(replies), len(requests)+1)
	}
	return replies
}

func officeField(value any, path ...string) any {
	for _, key := range path {
		object, _ := value.(map[string]any)
		value = object[key]
	}
	return value
}

// noReceipt reports that a begin or plan call neither failed nor recorded.
func noReceipt(reply map[string]any) bool {
	return reply["error"] == nil && officeField(reply, "result", "isError") == false &&
		!strings.Contains(fmt.Sprint(reply), "accepted:v1")
}

func officeError(reply map[string]any) bool {
	return reply["error"] != nil || officeField(reply, "result", "isError") == true
}

func TestCodexOfficeRegistrationAndLocalResource(t *testing.T) {
	fixture := &officeFixture{}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeRequest("tools/list", ""),
		officeRequest("resources/list", ""),
		officeRequest("resources/templates/list", ""),
		officeRequest("resources/read", fmt.Sprintf(`"uri":%q,"_meta":{"progressToken":42}`, fixtureURI)),
		officeRequest("resources/read", `"uri":"ui://agent-crew/other.html"`),
		officeTool("settings_read", "{}", fixtureUI),
		officeTool("office", "{}", fixtureUI),
	)
	for _, capability := range []string{"extensions", "experimental"} {
		settings := officeField(replies[0], "result", "capabilities", capability, "openai/settings")
		if officeField(settings, "readTool") != "settings_read" || officeField(settings, "updateTool") != "settings_update" {
			t.Errorf("%s did not advertise settings: %#v", capability, settings)
		}
	}
	tools, _ := officeField(replies[1], "result", "tools").([]any)
	listed := make(map[string]any)
	for _, tool := range tools {
		name, _ := officeField(tool, "name").(string)
		listed[name] = tool
	}
	for _, name := range []string{"settings_read", "settings_update", "office", "office_status", "office_sessions", "office_view"} {
		if got := officeField(listed[name], "_meta", "ui", "visibility"); !reflect.DeepEqual(got, []any{"app"}) {
			t.Errorf("tool %q must be visible only to the app, got %#v", name, got)
		}
	}
	if officeField(listed["office"], "_meta", "ui", "resourceUri") != fixtureURI {
		t.Error("office is missing its UI resource")
	}
	entrypoints := officeField(listed["office"], "_meta", "openai/ui", "entrypoints")
	expected := []any{map[string]any{"type": "global"}, map[string]any{"type": "thread"}}
	if !reflect.DeepEqual(entrypoints, expected) {
		t.Errorf("office entrypoints = %#v, want global and thread", entrypoints)
	}
	if output := officeField(listed["settings_read"], "outputSchema", "properties"); officeField(output, "schema") == nil ||
		officeField(output, "values") == nil || officeField(output, "layout") == nil {
		t.Errorf("settings read lacks an output schema: %#v", output)
	}
	resources, _ := officeField(replies[2], "result", "resources").([]any)
	if len(resources) != 1 || officeField(resources[0], "uri") != fixtureURI || officeField(resources[0], "mimeType") != "text/html;profile=mcp-app" {
		t.Errorf("invalid MCP App resource listing: %#v", resources)
	}
	templates, _ := officeField(replies[3], "result", "resourceTemplates").([]any)
	if templates == nil || len(templates) != 0 {
		t.Errorf("expected an empty template list, got %#v", templates)
	}
	contents, _ := officeField(replies[4], "result", "contents").([]any)
	if len(contents) != 1 {
		t.Errorf("expected a single HTML resource, got %#v", replies[4])
	} else {
		html, _ := officeField(contents[0], "text").(string)
		if !strings.Contains(strings.ToLower(html), "<!doctype html>") || !strings.Contains(html, "ui/initialize") || officeField(contents[0], "uri") != fixtureURI {
			t.Error("resource did not return embedded MCP App HTML")
		}
	}
	if !officeError(replies[5]) {
		t.Error("unrecognized resource was accepted")
	}
	settings := officeField(replies[6], "result", "structuredContent")
	visualization := officeField(settings, "schema", "properties", "visualization")
	description, _ := officeField(visualization, "description").(string)
	if officeField(visualization, "type") != "boolean" || officeField(visualization, "default") != false ||
		officeField(settings, "values", "visualization") != false || !strings.Contains(description, "deletes") {
		t.Errorf("settings schema or enabled-by-default behavior changed: %#v", settings)
	}
	layout, _ := officeField(settings, "layout").([]any)
	if len(layout) != 1 {
		t.Errorf("expected one settings group, got %#v", layout)
	} else {
		items, _ := officeField(layout[0], "items").([]any)
		if officeField(layout[0], "kind") != "group" || len(items) != 2 ||
			officeField(items[0], "property") != "visualization" || officeField(items[1], "tool") != "office" {
			t.Errorf("bad settings layout: %#v", layout)
		}
	}
	if officeError(replies[7]) || len(fixture.updates)+len(fixture.receipts)+fixture.lists+fixture.reads != 0 {
		t.Error("opening the Office and reading settings must succeed without changing recording state or reading recordings")
	}
}

func TestCodexOfficeSettingsControlEnrollmentForOneConnection(t *testing.T) {
	fixture := &officeFixture{}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("begin", "{}", fixtureModel),
		officeTool("settings_update", `{"set":{"visualization":true}}`, fixtureUI),
		officeTool("begin", "{}", fixtureUI),
		officeTool("begin", "{}", strings.Replace(fixtureModel, fixturePlugin, "other@local", 1)),
		officeTool("begin", "{}", fixtureModel),
		officeTool("settings_update", `{"set":{"visualization":false}}`, `{"threadId":"thread"}`),
		officeTool("begin", "{}", fixtureModel),
		officeTool("office_status", "{}", fixtureUI),
	)
	for _, index := range []int{1, 3, 4, 7} {
		if !noReceipt(replies[index]) {
			t.Errorf("reply %d issued enrollment where it should be denied", index)
		}
	}
	for index, want := range map[int]bool{2: true, 6: false} {
		if officeError(replies[index]) || officeField(replies[index], "result", "structuredContent", "values", "visualization") != want {
			t.Errorf("reply %d should return the effective state %v, got %#v", index, want, replies[index])
		}
	}
	if officeError(replies[5]) || !reflect.DeepEqual(fixture.receipts, []CodexCall{{Session: "thread", Turn: "turn", Call: "call"}}) {
		t.Errorf("only the enabled correlated request should issue a receipt, got %#v", fixture.receipts)
	}
	status := officeField(replies[8], "result", "structuredContent")
	if officeField(status, "enabled") != false || officeField(status, "cleanupConfirmed") != true {
		t.Errorf("expected disabled with confirmed cleanup, got %#v", status)
	}
	if !reflect.DeepEqual(fixture.updates, []bool{true, false}) {
		t.Errorf("settings updates = %#v, want true, false", fixture.updates)
	}
}

func TestCodexOfficeEnableReportsUnverifiedSchedulerWhileStillEnabled(t *testing.T) {
	privateError := errors.New("private scheduler command and generation did not match")
	enableAttempts := 0
	fixture := &officeFixture{
		setEnabled: func(enabled bool) (office.Status, error) {
			if !enabled {
				return office.Status{CleanupConfirmed: true}, nil
			}
			enableAttempts++
			status := office.Status{Enabled: true, CleanupConfirmed: true}
			if enableAttempts == 1 {
				return status, nil
			}
			return status, privateError
		},
	}
	const enable = `{"set":{"visualization":true}}`
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("settings_update", enable, fixtureUI),
		officeTool("settings_update", enable, fixtureUI),
		officeTool("office_status", "{}", fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":false}}`, fixtureUI),
	)
	if officeError(replies[1]) || officeField(replies[1], "result", "structuredContent", "values", "visualization") != true {
		t.Fatalf("the initial verified enable must succeed, got %#v", replies[1])
	}
	failed := officeField(replies[2], "result", "structuredContent")
	if !officeError(replies[2]) || officeField(failed, "code") != "unavailable" ||
		officeField(failed, "values", "visualization") != true || strings.Contains(fmt.Sprint(replies[2]), privateError.Error()) {
		t.Errorf("the repeated enable must report its sanitized verification failure and current setting, got %#v", replies[2])
	}
	if officeError(replies[3]) || officeField(replies[3], "result", "structuredContent", "enabled") != true {
		t.Errorf("status must still report the enabled recording, got %#v", replies[3])
	}
	if officeError(replies[4]) || officeField(replies[4], "result", "structuredContent", "values", "visualization") != false ||
		!reflect.DeepEqual(fixture.updates, []bool{true, true, false}) {
		t.Errorf("an explicit disable must still succeed, updates=%#v reply=%#v", fixture.updates, replies[4])
	}
}

func TestCodexOfficeRejectsModelAndMalformedMutations(t *testing.T) {
	const set = `{"set":{"visualization":true}}`
	fixture := &officeFixture{}
	requests := []string{
		officeTool("settings_update", set, fixtureModel),
		officeTool("settings_update", set, ""),
		officeTool("settings_update", set, `{}`),
		officeTool("settings_update", set, `{"threadId":"thread","plugin_id":null}`),
		officeTool("settings_update", set, `{"threadId":"thread","callId":null}`),
		officeTool("settings_update", set, `{"threadId":"thread","x-codex-turn-metadata":null}`),
		officeTool("settings_update", set, `{"threadId":"thread","threadId":"other"}`),
		officeTool("settings_update", set, `{"threadId":13}`),
		officeTool("settings_update", set, `{"threadId":"thread","progressToken":{"number":13}}`),
		officeTool("settings_update", set, `{"threadId":"thread","progressToken":null}`),
		officeTool("settings_update", set, `{"threadId":"thread","sessionId":"thread"}`),
		officeRequest("tools/call", `"name":"settings_update","arguments":`+set+`,"_meta":`+fixtureUI+`,"plugin_id":"other"`),
		officeRequest("tools/call", `"name":"settings_update","arguments":`+set+`,"_meta":`+fixtureUI+`,"_meta":`+fixtureUI),
		officeTool("settings_update", `null`, fixtureUI),
		officeTool("settings_update", `{}`, fixtureUI),
		officeTool("settings_update", `{"set":{}}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":null}}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":"true"}}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":1}}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":false,"visualization":true}}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":true,"other":false}}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":true},"other":false}`, fixtureUI),
		officeTool("settings_update", set, `{"threadId":"thread","progressToken":"progress"}`),
	}
	replies := officeWire(t, fixture.options(), codexInitialize, requests...)
	for i, reply := range replies[1 : len(replies)-1] {
		if !officeError(reply) {
			t.Errorf("malformed or model call %d reached the mutation: %#v", i, reply)
		}
	}
	if final := replies[len(replies)-1]; officeError(final) || !reflect.DeepEqual(fixture.updates, []bool{true}) {
		t.Errorf("expected only the valid direct app request to mutate; updates=%#v final=%#v", fixture.updates, final)
	}
}

func TestCodexOfficeScopesReadsAndReportsUnconfirmedCleanup(t *testing.T) {
	fixture := &officeFixture{
		status:     office.Status{Enabled: true},
		recordings: []recording.Summary{{ID: "fixture", Client: recording.Codex, Through: 4}},
		updateErr:  errors.New("private filesystem location"),
	}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("office_sessions", "{}", fixtureModel),
		officeTool("office_view", `{"session":"fixture"}`, fixtureModel),
		officeTool("office_view", `{"session":"fixture","through":4}`, fixtureUI),
		officeTool("office_view", `{"session":"fixture","through":"18446744073709551616"}`, fixtureUI),
		officeTool("office_view", `{"session":""}`, fixtureUI),
		officeTool("office_view", `{"session":"fixture","through":"4","other":null}`, fixtureUI),
		officeTool("office_sessions", "{}", fixtureUI),
		officeTool("office_view", `{"session":"fixture","through":"4"}`, fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":false}}`, fixtureUI),
		officeTool("office_sessions", "{}", fixtureUI),
		officeTool("office_view", `{"session":"fixture"}`, fixtureUI),
		officeTool("status", "{}", fixtureModel),
	)
	for index, reply := range replies[1:7] {
		if !officeError(reply) {
			t.Errorf("blocked data request %d returned data", index)
		}
	}
	sessions, _ := officeField(replies[7], "result", "structuredContent", "sessions").([]any)
	if len(sessions) != 1 || officeField(sessions[0], "id") != "fixture" || officeField(sessions[0], "through") != "4" {
		t.Errorf("session data not projected as expected: %#v", replies[7])
	}
	view := officeField(replies[8], "result", "structuredContent")
	if officeField(view, "through") != "4" || officeField(view, "session", "id") != "fixture" ||
		fixture.lists != 1 || fixture.reads != 1 || fixture.readID != "fixture" || fixture.through == nil || *fixture.through != 4 {
		t.Errorf("view did not use bounded projection or call the backend exactly once: %#v", view)
	}
	for _, index := range []int{10, 11} {
		if !officeError(replies[index]) || officeField(replies[index], "result", "structuredContent", "code") != "disabled" {
			t.Errorf("disabled read %d did not report disabled: %#v", index, replies[index])
		}
	}
	if !officeError(replies[9]) || officeField(replies[9], "result", "structuredContent", "values", "visualization") != false ||
		strings.Contains(fmt.Sprint(replies[9]), "private filesystem") {
		t.Errorf("cleanup failure must preserve effective state and sanitize error: %#v", replies[9])
	}
	status := officeField(replies[12], "result", "structuredContent")
	if officeField(status, "enabled") != false || officeField(status, "cleanupConfirmed") != false ||
		strings.Contains(fmt.Sprint(replies[12]), "fixture") {
		t.Errorf("compact status must show cleanup uncertainty without recording data: %#v", replies[12])
	}
}

func TestOfficeIgnoresOtherClientAndClaudeKeepsEnrollmentOnly(t *testing.T) {
	f := &officeFixture{status: office.Status{Enabled: true}}
	claude := Options{Office: f, ClaudeSession: "claude", IssueClaudeReceipt: func(ClaudeCall) (string, error) {
		return "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", nil
	}}
	for _, test := range []struct {
		label   string
		options Options
	}{
		{"wrong client", f.options()},
		{"Claude", claude},
		{"missing plugin ID", Options{Office: f, IssueCodexReceipt: f.issue}},
	} {
		t.Run(test.label, func(t *testing.T) {
			init := initialize
			if test.label == "missing plugin ID" {
				init = codexInitialize
			}
			replies := officeWire(t, test.options, init,
				officeRequest("tools/list", ""),
				officeTool("settings_update", `{"set":{"visualization":false}}`, fixtureUI),
				officeRequest("resources/list", ""),
				officeTool("begin", "{}", fixtureModel),
			)
			tools, _ := officeField(replies[1], "result", "tools").([]any)
			if len(tools) != 1 || officeField(tools[0], "name") != "begin" ||
				officeField(replies[0], "result", "capabilities", "extensions") != nil ||
				!officeError(replies[2]) || !officeError(replies[3]) || !noReceipt(replies[4]) {
				t.Error("unexpected office or model enrollment access for this client")
			}
		})
	}
	if len(f.updates)+len(f.receipts) != 0 {
		t.Error("unexpected activation or enrollment")
	}
}

func TestCodexOfficeKeepsSessionsAvailableWhenActivityIsLarge(t *testing.T) {
	const latest = 12000
	activity := make([]recording.Activity, 0, latest)
	for sequence := uint64(1); sequence <= latest; sequence++ {
		kind := string(recording.Tool)
		if sequence%3 == 2 {
			kind = string(recording.ModelUsage)
		}
		activity = append(activity, recording.Activity{
			Sequence: sequence, Kind: kind, Actor: "coordinator", Tool: strings.Repeat("<tool>", 10),
		})
	}
	summary := func(id string, through uint64) recording.Summary {
		return recording.Summary{ID: id, Through: through, Client: recording.Codex}
	}
	big, tooBig, small := summary("busy", latest), summary("wide", 1), summary("small", 1)
	agent := replay.Agent{ID: "agent", Status: replay.Completed}
	largeSnapshot := make([]replay.Agent, 6000)
	for i := range largeSnapshot {
		largeSnapshot[i] = replay.Agent{ID: fmt.Sprintf("%04d", i) + strings.Repeat("a", 180), Status: replay.Started}
	}

	fixture := &officeFixture{
		status:     office.Status{Enabled: true},
		recordings: []recording.Summary{big, tooBig, small},
		readView: func(id string, through *uint64) (recording.View, error) {
			switch id {
			case big.ID:
				cursor, tokens := uint64(latest), "18446744073709551618"
				if through != nil {
					cursor, tokens = *through, "17"
				}
				return recording.View{
					Session: big, Through: cursor, RecordedTokens: tokens, Activity: activity[:cursor],
					Snapshot: replay.Snapshot{Agents: []replay.Agent{agent}},
				}, nil
			case tooBig.ID:
				return recording.View{
					Session: tooBig, Through: 1, Snapshot: replay.Snapshot{Agents: largeSnapshot},
				}, nil
			case small.ID:
				return recording.View{Session: small, Through: 1, Activity: activity[:1]}, nil
			default:
				return recording.View{}, recording.ErrNotFound
			}
		},
	}
	// The response ID contributes to the same 1 MiB budget as the view.
	latestRequest := strings.Replace(officeTool("office_view", `{"session":"busy"}`, fixtureUI), `"id":2`,
		`"id":"`+strings.Repeat("r", 16*1024)+`"`, 1)
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("office_sessions", "{}", fixtureUI),
		latestRequest,
		officeTool("office_view", `{"session":"busy","through":"4"}`, fixtureUI),
		officeTool("office_view", `{"session":"wide"}`, fixtureUI),
		officeTool("office_view", `{"session":"missing"}`, fixtureUI),
		officeTool("office_view", `{"session":"small"}`, fixtureUI),
		officeTool("office_sessions", "{}", fixtureUI),
	)

	for _, index := range []int{1, 7} {
		sessions, _ := officeField(replies[index], "result", "structuredContent", "sessions").([]any)
		if len(sessions) != 3 || officeField(sessions[0], "id") != "busy" || officeField(sessions[2], "id") != "small" {
			t.Errorf("session picker data was lost at response %d", index)
		}
	}
	if officeError(replies[2]) {
		t.Errorf("large activity should return a bounded view; got %v", officeField(replies[2], "result", "structuredContent", "code"))
	} else {
		encoded, err := json.Marshal(replies[2])
		if err != nil || len(encoded)+1 > maxOfficeResult {
			t.Errorf("large view wire response is %d bytes, budget %d: %v", len(encoded)+1, maxOfficeResult, err)
		}
		view := officeField(replies[2], "result", "structuredContent")
		rows, _ := officeField(view, "activity").([]any)
		agents, _ := officeField(view, "agents").([]any)
		if officeField(view, "activityTruncated") != true || officeField(view, "through") != "12000" ||
			officeField(view, "recordedTokens") != "18446744073709551618" ||
			officeField(view, "session", "through") != "12000" ||
			len(agents) != 1 || officeField(agents[0], "id") != agent.ID {
			t.Error("a compact replay must preserve the original cursor, session, full snapshot and token total")
		}
		if len(rows) == 0 || len(rows) >= 8000 || officeField(rows[len(rows)-1], "sequence") != "12000" {
			t.Errorf("compact replay must retain a nonempty suffix ending at the original sequence: %d rows", len(rows))
		} else {
			expected := uint64(latest)
			for i := len(rows) - 1; i >= 0; i-- {
				if officeField(rows[i], "sequence") != strconv.FormatUint(expected, 10) ||
					officeField(rows[i], "kind") == string(recording.ModelUsage) {
					t.Fatalf("unexpected visible sequence in compact replay at index %d", i)
				}
				expected--
				if expected%3 == 2 {
					expected--
				}
			}
		}
	}

	earlier := officeField(replies[3], "result", "structuredContent")
	earlierRows, _ := officeField(earlier, "activity").([]any)
	if officeError(replies[3]) || officeField(earlier, "through") != "4" ||
		officeField(earlier, "recordedTokens") != "17" || officeField(earlier, "activityTruncated") != nil ||
		len(earlierRows) != 3 || officeField(earlierRows[0], "sequence") != "1" || officeField(earlierRows[2], "sequence") != "4" {
		t.Error("requesting an earlier cursor must return complete activity at that cursor, excluding usage rows")
	}
	for index, code := range map[int]string{4: "view_too_large", 5: "view_unavailable"} {
		if !officeError(replies[index]) || officeField(replies[index], "result", "structuredContent", "code") != code {
			t.Errorf("view-specific error %d should be %q, got %#v", index, code, replies[index])
		}
	}
	smallView := officeField(replies[6], "result", "structuredContent")
	smallRows, _ := officeField(smallView, "activity").([]any)
	if officeError(replies[6]) || officeField(smallView, "session", "id") != "small" ||
		officeField(smallView, "activityTruncated") != nil || len(smallRows) != 1 {
		t.Error("small session must remain readable after the rejected view")
	}
}

func TestCodexOfficeCleanupRetainsKnownOffStateAndRecoversRetry(t *testing.T) {
	attempt := 0
	fixture := &officeFixture{
		status: office.Status{Enabled: true},
		setEnabled: func(bool) (office.Status, error) {
			attempt++
			if attempt == 1 {
				return office.Status{}, errors.New("private job cleanup error")
			}
			return office.Status{CleanupConfirmed: true}, errors.New("private acknowledgement error")
		},
	}
	const disable = `{"set":{"visualization":false}}`
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("settings_update", disable, fixtureUI),
		officeTool("office_status", "{}", fixtureUI),
		officeTool("office_view", `{"session":"fixture"}`, fixtureUI),
		officeTool("settings_update", disable, fixtureUI),
		officeTool("office_status", "{}", fixtureUI),
	)
	pending := officeField(replies[1], "result", "structuredContent")
	hint := fmt.Sprint(officeField(replies[1], "result", "content"))
	if !officeError(replies[1]) || officeField(pending, "code") != "cleanup_unconfirmed" ||
		officeField(pending, "values", "visualization") != false || !strings.Contains(hint, "cleanup is complete") ||
		strings.Contains(hint, "private") {
		t.Errorf("known-off cleanup error should allow a retry and avoid claiming deletion failed, got %#v", replies[1])
	}
	for index, confirmed := range map[int]bool{2: false, 5: true} {
		status := officeField(replies[index], "result", "structuredContent")
		if officeError(replies[index]) || officeField(status, "enabled") != false || officeField(status, "cleanupConfirmed") != confirmed {
			t.Errorf("cleanup status %d should report off with confirmed=%v, got %#v", index, confirmed, replies[index])
		}
	}
	if officeField(replies[3], "result", "structuredContent", "code") != "disabled" || fixture.reads != 0 {
		t.Error("known-off status must hide activity while cleanup is pending")
	}
	if officeError(replies[4]) || officeField(replies[4], "result", "structuredContent", "values", "visualization") != false ||
		!reflect.DeepEqual(fixture.updates, []bool{false, false}) {
		t.Errorf("retry with an uncertain acknowledgement should return success when cleanup is confirmed, got %#v", replies[4])
	}
}

func TestCodexOfficeCleanupRetryCannotDisableLaterRecording(t *testing.T) {
	fixture := &officeFixture{}
	fixture.setEnabled = func(enabled bool) (office.Status, error) {
		if enabled {
			fixture.recordings = []recording.Summary{{ID: "new-recording", Client: recording.Codex, Through: 4}}
		} else {
			fixture.recordings = nil
		}
		return office.Status{Enabled: enabled}, nil
	}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("office_status", "{}", fixtureUI),
		officeTool("settings_update", `{"set":{"visualization":true}}`, `{"threadId":"other-window"}`),
		officeTool("office_retry_cleanup", "{}", fixtureUI),
		officeTool("office_sessions", "{}", fixtureUI),
		officeTool("office_view", `{"session":"new-recording"}`, fixtureUI),
	)

	before := officeField(replies[1], "result", "structuredContent")
	if officeField(before, "enabled") != false || officeField(before, "cleanupConfirmed") != false ||
		officeField(replies[2], "result", "structuredContent", "values", "visualization") != true {
		t.Fatalf("test setup did not observe pending cleanup followed by re-enabling")
	}
	retried := officeField(replies[3], "result", "structuredContent")
	if officeError(replies[3]) || officeField(retried, "enabled") != true || officeField(retried, "cleanupConfirmed") != false {
		t.Errorf("stale cleanup retry must return effective enabled status, got %#v", replies[3])
	}
	sessions, _ := officeField(replies[4], "result", "structuredContent", "sessions").([]any)
	if len(sessions) != 1 || officeField(sessions[0], "id") != "new-recording" ||
		officeField(replies[5], "result", "structuredContent", "session", "id") != "new-recording" {
		t.Error("stale cleanup retry interfered with access to the newly recorded session")
	}
	if fixture.retries != 1 || !reflect.DeepEqual(fixture.updates, []bool{true}) {
		t.Errorf("expected one guarded retry and only the original enable, got retries=%d updates=%#v", fixture.retries, fixture.updates)
	}
}

func TestCodexOfficeCleanupRetryReportsEffectiveStatus(t *testing.T) {
	private := errors.New("private cleanup backend error")
	for _, test := range []struct {
		name      string
		retry     office.Status
		retryErr  error
		effective office.Status
		statusErr error
		code      string
	}{
		{name: "clean off", retry: office.Status{CleanupConfirmed: true}, effective: office.Status{CleanupConfirmed: true}},
		{name: "pending off", code: "cleanup_unconfirmed"},
		{name: "failed with known pending off", retryErr: private, code: "cleanup_unconfirmed"},
		{name: "lost acknowledgement", retryErr: private, effective: office.Status{CleanupConfirmed: true}},
		{name: "enabled after a failed retry", retryErr: private, effective: office.Status{Enabled: true}},
		{name: "failed and status unknown", retryErr: private, statusErr: private, code: "cleanup_unconfirmed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := &officeFixture{status: test.effective, statusErr: test.statusErr,
				retry: func() (office.Status, error) { return test.retry, test.retryErr },
			}
			replies := officeWire(t, fixture.options(), codexInitialize, officeTool("office_retry_cleanup", "{}", fixtureUI))
			reply := replies[1]
			status := officeField(reply, "result", "structuredContent")
			var code any
			if test.code != "" {
				code = test.code
			}
			if officeError(reply) != (code != nil) || officeField(status, "code") != code || strings.Contains(fmt.Sprint(reply), private.Error()) {
				t.Errorf("unexpected or unsanitized retry reply %#v", reply)
			}
			if officeField(status, "enabled") != test.effective.Enabled || officeField(status, "cleanupConfirmed") != test.effective.CleanupConfirmed ||
				(officeField(status, "recording") == "unknown") != (test.statusErr != nil) {
				t.Errorf("retry did not return effective status %#v", status)
			}
			if fixture.retries != 1 || len(fixture.updates) != 0 {
				t.Errorf("retry must call the dedicated operation once, got retries=%d updates=%#v", fixture.retries, fixture.updates)
			}
		})
	}
}

func TestCodexOfficeCleanupRetryRejectsModelAndMalformedRequests(t *testing.T) {
	fixture := &officeFixture{status: office.Status{CleanupConfirmed: true}}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeRequest("tools/list", ""),
		officeTool("office_retry_cleanup", "{}", fixtureModel),
		officeTool("office_retry_cleanup", "{}", ""),
		officeTool("office_retry_cleanup", "{}", `{"threadId":"thread","threadId":"other"}`),
		officeTool("office_retry_cleanup", "{}", `{"threadId":"thread","callId":null}`),
		officeRequest("tools/call", `"name":"office_retry_cleanup","_meta":`+fixtureUI),
		officeTool("office_retry_cleanup", "null", fixtureUI),
		officeTool("office_retry_cleanup", "[]", fixtureUI),
		officeTool("office_retry_cleanup", `{"set":{"visualization":false}}`, fixtureUI),
		officeRequest("tools/call", `"name":"office_retry_cleanup","arguments":{},"_meta":`+fixtureUI+`,"unexpected":true`),
		officeTool("office_retry_cleanup", "{}", fixtureUI),
	)
	tools, _ := officeField(replies[1], "result", "tools").([]any)
	var descriptor any
	for _, tool := range tools {
		if officeField(tool, "name") == "office_retry_cleanup" {
			descriptor = tool
			break
		}
	}
	if !reflect.DeepEqual(officeField(descriptor, "_meta", "ui", "visibility"), []any{"app"}) ||
		officeField(descriptor, "inputSchema", "type") != "object" ||
		officeField(descriptor, "inputSchema", "additionalProperties") != false ||
		officeField(descriptor, "annotations", "readOnlyHint") == true {
		t.Errorf("cleanup retry must be an app-only mutation with a strict empty input schema, got %#v", descriptor)
	}
	for i, reply := range replies[2 : len(replies)-1] {
		if officeField(reply, "error", "code") != float64(-32602) {
			t.Errorf("model or malformed retry %d was not rejected with invalid parameters: %#v", i, reply)
		}
	}
	if valid := replies[len(replies)-1]; officeError(valid) || fixture.retries != 1 || len(fixture.updates) != 0 {
		t.Errorf("only the valid direct request should reach retry. replies=%#v retries=%d updates=%#v", valid, fixture.retries, fixture.updates)
	}
}

func TestCodexOfficeSessionsPagePreservesLargeWorkspace(t *testing.T) {
	const total = 4000
	latest := time.Now().UTC().Truncate(time.Second)
	fixture := &officeFixture{status: office.Status{Enabled: true}, recordings: make([]recording.Summary, total)}
	for index := range fixture.recordings {
		at := latest.Add(-time.Duration(index) * time.Second)
		fixture.recordings[index] = recording.Summary{
			ID: fmt.Sprintf("%064x", index+1), Project: fmt.Sprintf("%064x", total-index),
			Client: recording.Codex, StartedAt: at, LastActivity: at, Through: 1,
		}
	}
	pin := fixture.recordings[total-1].ID
	requestID := strings.Repeat("r", 16*1024)
	arg := "{}"
	cursor := ""
	seen := 0
	pinnedFromOtherPage := false
	for page := 0; page <= total; page++ {
		request := strings.Replace(officeTool("office_sessions", arg, fixtureUI), `"id":2`, fmt.Sprintf(`"id":%q`, requestID), 1)
		reply := officeWire(t, fixture.options(), codexInitialize, request)[1]
		if officeError(reply) {
			t.Fatalf("page %d must keep the session picker usable; code=%v", page, officeField(reply, "result", "structuredContent", "code"))
		}
		encoded, err := json.Marshal(reply)
		if err != nil || len(encoded)+1 > maxOfficeResult || reply["id"] != requestID {
			t.Fatalf("page %d exceeded its reply budget or failed to preserve the request ID; %d bytes (%v)", page, len(encoded)+1, err)
		}
		data := officeField(reply, "result", "structuredContent")
		rows, ok := officeField(data, "sessions").([]any)
		if !ok || len(rows) == 0 || seen+len(rows) > total {
			t.Fatalf("page %d did not advance the list; %d rows", page, len(rows))
		}
		for index, row := range rows {
			expected := fixture.recordings[seen+index]
			if officeField(row, "id") != expected.ID || officeField(row, "through") != "1" ||
				officeField(row, "project") != expected.Project {
				t.Fatalf("wrong session at offset %d", seen+index)
			}
		}
		seen += len(rows)
		next, ok := officeField(data, "nextCursor").(string)
		if !ok {
			t.Fatal("session page omitted nextCursor")
		}
		if cursor != "" && seen < total {
			if officeField(data, "selectedSession", "id") != pin {
				t.Fatal("session selected outside this page was not pinned")
			}
			pinnedFromOtherPage = true
		}
		if next == "" {
			break
		}
		if page == 0 {
			// Pin the oldest session while loading the first page again, without
			// advancing the traversal until the following call.
			pinnedArg := fmt.Sprintf(`{"selected":%q}`, pin)
			pinnedReply := officeWire(t, fixture.options(), codexInitialize,
				strings.Replace(officeTool("office_sessions", pinnedArg, fixtureUI), `"id":2`, fmt.Sprintf(`"id":%q`, requestID), 1))[1]
			payload := officeField(pinnedReply, "result", "structuredContent")
			pinnedRows, _ := officeField(payload, "sessions").([]any)
			if officeError(pinnedReply) || officeField(payload, "selectedSession", "id") != pin || len(pinnedRows) == 0 || len(pinnedRows) >= total {
				t.Fatal("first page did not pin the oldest session beyond its visible rows")
			}
			pinnedFromOtherPage = true
		}
		last := fixture.recordings[seen-1]
		expectedCursor := fmt.Sprintf("%d:%s", last.LastActivity.UnixNano(), last.ID)
		if next == cursor || next != expectedCursor {
			t.Fatal("next cursor does not identify the last visible row")
		}
		cursor = next
		arg = fmt.Sprintf(`{"cursor":%q,"selected":%q}`, cursor, pin)
	}
	if seen != total || !pinnedFromOtherPage {
		t.Fatalf("traversal saw %d of %d sessions and pinned=%v", seen, total, pinnedFromOtherPage)
	}
}

func TestCodexOfficeSessionsRejectsMalformedOrNonHostRequests(t *testing.T) {
	id := strings.Repeat("a", 64)
	cursor := "1730000000000000000:" + id
	fixture := &officeFixture{status: office.Status{Enabled: true}}
	replies := officeWire(t, fixture.options(), codexInitialize,
		officeTool("office_sessions", "{}", fixtureModel),
		officeTool("office_sessions", "{}", ""),
		officeTool("office_sessions", `{"cursor":null}`, fixtureUI),
		officeTool("office_sessions", `{"cursor":1}`, fixtureUI),
		officeTool("office_sessions", `{"cursor":""}`, fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"cursor":%q}`, "0"+cursor), fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"cursor":%q}`, "+"+cursor), fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"cursor":%q}`, "9223372036854775808:"+id), fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"cursor":%q}`, strings.ToUpper(cursor)), fixtureUI),
		officeTool("office_sessions", `{"selected":null}`, fixtureUI),
		officeTool("office_sessions", `{"selected":""}`, fixtureUI),
		officeTool("office_sessions", `{"selected":"legacy-id"}`, fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"selected":%q}`, strings.ToUpper(id)), fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"selected":%q,"selected":%q}`, id, id), fixtureUI),
		officeTool("office_sessions", `{"unknown":false}`, fixtureUI),
		officeTool("office_sessions", fmt.Sprintf(`{"cursor":%q,"selected":%q}`, cursor, id), fixtureUI),
	)
	for index, reply := range replies[1 : len(replies)-1] {
		if officeField(reply, "error", "code") != float64(-32602) {
			t.Errorf("malformed or non-host request %d is not an invalid parameter response", index)
		}
	}
	valid := replies[len(replies)-1]
	if officeError(valid) || officeField(valid, "result", "structuredContent", "nextCursor") != "" || fixture.lists != 1 {
		t.Errorf("only the valid cursor and selected ID may call the backend, got reads=%d reply=%#v", fixture.lists, valid)
	}
}

func TestCodexOfficeSessionPageUnavailableKeepsRevocationDistinct(t *testing.T) {
	t.Run("unrepresentable", func(t *testing.T) {
		fixture := &officeFixture{
			status: office.Status{Enabled: true},
			recordings: []recording.Summary{{
				ID: strings.Repeat("a", 64), Project: strings.Repeat("x", maxOfficeResult),
			}},
		}
		reply := officeWire(t, fixture.options(), codexInitialize, officeTool("office_sessions", "{}", fixtureUI))[1]
		if !officeError(reply) || officeField(reply, "result", "structuredContent", "code") != "sessions_unavailable" {
			t.Error("a page that cannot be represented must report a session-list error")
		}
	})
	t.Run("revoked", func(t *testing.T) {
		fixture := &officeFixture{
			status:     office.Status{Enabled: true},
			recordings: []recording.Summary{{ID: strings.Repeat("b", 64), Through: 1}},
		}
		fixture.beforeList = func() { fixture.status = office.Status{CleanupConfirmed: true} }
		reply := officeWire(t, fixture.options(), codexInitialize, officeTool("office_sessions", "{}", fixtureUI))[1]
		if !officeError(reply) || officeField(reply, "result", "structuredContent", "code") != "disabled" ||
			officeField(reply, "result", "structuredContent", "sessions") != nil {
			t.Error("a revoked page must report disabled and keep session data private")
		}
	})
}
