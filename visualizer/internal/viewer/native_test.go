package viewer

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
)

func TestNativeOfficeResource(t *testing.T) {
	html := AppHTML()
	if !strings.Contains(html, "<style>") || !strings.Contains(html, "ui/initialize") || !strings.Contains(html, "tools/call") {
		t.Fatal("native resource must carry its stylesheet and MCP Apps bridge")
	}
	for _, fixtureOnly := range []string{`href="/app.css"`, `src="/app.js"`, `src="/characters.js"`, `src="/local.js"`, `src="/office.png"`, "/api/view", "/api/sessions", "fetch("} {
		if strings.Contains(html, fixtureOnly) {
			t.Errorf("native resource refers to fixture transport %q", fixtureOnly)
		}
	}
	if len(html) > 5<<19 {
		t.Errorf("native resource is %d bytes, exceeds the 2.5 MiB budget", len(html))
	}
	const prefix = "data:image/png;base64,"
	if strings.Count(html, prefix) != 1 {
		t.Fatal("native resource must bundle exactly one copy of the office image")
	}
	_, image, _ := strings.Cut(html, prefix)
	end := strings.IndexAny(image, `"'<>`)
	if end < 0 {
		t.Fatal("native office image URI has no closing delimiter")
	}
	image = image[:end]
	decoded, err := base64.StdEncoding.DecodeString(image)
	if err != nil {
		t.Fatalf("decode native office image: %v", err)
	}
	original, err := assets.ReadFile("web/office.png")
	if err != nil || !bytes.Equal(decoded, original) {
		t.Fatal("native office image differs from the approved artwork")
	}
}

func TestNativeOfficeBridgeInWebKit(t *testing.T) { runViewerInWebKit(t, "native") }

func TestNativeRecordingStatesInWebKit(t *testing.T) { runViewerInWebKit(t, "native-states") }

func TestNativeOfficeBoundedViewsInWebKit(t *testing.T) { runViewerInWebKit(t, "native-bounded") }

func TestNativeOfficeSessionPagesInWebKit(t *testing.T) { runViewerInWebKit(t, "native-paged") }

func TestAppSessionPageFitsAndContinuesFromLastDelivered(t *testing.T) {
	ctx := context.Background()
	reader := &sessionPageFixture{rows: make([]recording.Summary, 12000)}
	for i := range reader.rows {
		id := fmt.Sprintf("%064x", i+1)
		reader.rows[i] = recording.Summary{
			ID: id, Project: strings.Repeat("f", 64), Client: recording.Codex, Through: 10,
			StartedAt: time.Unix(1767000000, 0), LastActivity: time.Unix(1767000000-int64(i/2), 0),
		}
	}
	encode := func(value any) []byte {
		t.Helper()
		data, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": "viewer-control", "result": map[string]any{"content": []any{}, "structuredContent": value}})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	legacy, err := AppSessions(ctx, reader)
	if err != nil || len(encode(legacy)) < 1<<20 {
		t.Fatalf("12,000 small sessions must exceed the old aggregate transport budget: %v", err)
	}
	type wirePage struct {
		Sessions        []sessionData
		NextCursor      *string
		SelectedSession *sessionData
	}
	decode := func(value any, err error) wirePage {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var page wirePage
		if err := json.Unmarshal(data, &page); err != nil {
			t.Fatal(err)
		}
		if page.Sessions == nil || page.NextCursor == nil {
			t.Fatalf("expected an object with sessions array and nextCursor, got %s", data)
		}
		return page
	}
	const limit = 1100
	fits := func(value any) bool { return len(encode(value))+1 <= limit }
	selected := reader.rows[len(reader.rows)-1].ID
	value, err := AppSessionPage(ctx, reader, "", selected, fits)
	page := decode(value, err)
	if !fits(value) || len(page.Sessions) != 2 || page.SelectedSession == nil || page.SelectedSession.ID != selected ||
		*page.NextCursor != recording.SessionCursor(reader.rows[1]) || page.Sessions[1].ID != reader.rows[1].ID {
		t.Fatalf("page did not fit the exact budget with a selected session and continuation across a tie: %+v", page)
	}
	page = decode(AppSessionPage(ctx, reader, *page.NextCursor, selected, fits))
	if page.Sessions[0].ID != reader.rows[2].ID || *page.NextCursor != recording.SessionCursor(reader.rows[3]) {
		t.Fatalf("continuation skipped or repeated a session: %+v", page)
	}
	page = decode(AppSessionPage(ctx, reader, recording.SessionCursor(reader.rows[len(reader.rows)-2]), selected, fits))
	if len(page.Sessions) != 1 || page.Sessions[0].ID != selected || *page.NextCursor != "" {
		t.Fatalf("last page should deliver the oldest session and stop: %+v", page)
	}
	page = decode(AppSessionPage(ctx, reader, recording.SessionCursor(reader.rows[len(reader.rows)-1]), "", fits))
	if len(page.Sessions) != 0 || *page.NextCursor != "" || page.SelectedSession != nil {
		t.Fatalf("empty page advanced or retained an absent selection: %+v", page)
	}
	if value, err := AppSessionPage(ctx, reader, "", selected, func(any) bool { return false }); err == nil || value != nil {
		t.Fatalf("unrepresentable page should return an error without advancing: %v", err)
	}
	if _, err := AppSessionPage(ctx, reader, "bad cursor", "", fits); !errors.Is(err, recording.ErrInvalidCursor) {
		t.Fatalf("invalid cursor did not reach the caller: %v", err)
	}
}

type sessionPageFixture struct {
	*workflowReader
	rows []recording.Summary
}

func (reader *sessionPageFixture) List(context.Context) ([]recording.Summary, error) {
	return reader.rows, nil
}

func (reader *sessionPageFixture) ListPage(_ context.Context, cursor, selected string) (recording.SessionPage, error) {
	var page recording.SessionPage
	start := 0
	for i := range reader.rows {
		summary := &reader.rows[i]
		if cursor != "" && recording.SessionCursor(*summary) == cursor {
			start = i + 1
		}
		if summary.ID == selected {
			page.Selected = summary
		}
	}
	if cursor != "" && start == 0 {
		return page, recording.ErrInvalidCursor
	}
	end := min(start+128, len(reader.rows))
	page.Sessions = reader.rows[start:end]
	page.HasMore = end < len(reader.rows)
	return page, nil
}

func TestAppViewBoundedPreservesSnapshotAndLargestSuffix(t *testing.T) {
	reader := sizeFixtureReader{}
	ctx := context.Background()
	fullValue, err := AppView(ctx, reader, "session-A", nil)
	if err != nil {
		t.Fatal(err)
	}
	full := fullValue.(viewData)
	const capBytes = 1 << 20
	fits := func(value any) bool {
		t.Helper()
		// Include JSON escaping and the enclosing RPC result framing.
		encoded, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": "viewer-control", "result": map[string]any{"content": []any{}, "structuredContent": value}})
		if err != nil {
			t.Fatal(err)
		}
		return len(encoded)+1 <= capBytes
	}
	if len(full.Activity) != 11999 || fits(full) {
		t.Fatal("control must exceed the budget after model usage is filtered")
	}
	latest := uint64(12000)
	boundedValue, err := AppViewBounded(ctx, reader, "session-A", &latest, fits)
	if err != nil {
		t.Fatal(err)
	}
	bounded := boundedValue.(viewData)
	if !bounded.ActivityTruncated || !fits(bounded) || len(bounded.Activity) == 0 {
		t.Fatalf("oversized view did not return a bounded, marked suffix: %d events, truncated=%t", len(bounded.Activity), bounded.ActivityTruncated)
	}
	if bounded.Session != full.Session || bounded.Through != "12000" || bounded.RecordedTokens != "9007199254740993" ||
		len(bounded.Agents) != 2 || bounded.Agents[0].Status != "completed" || bounded.Agents[0].Ordinal != 2 ||
		bounded.Agents[1].Ordinal != 1 || len(bounded.Issues) != 1 {
		t.Fatalf("truncation changed the full snapshot, recorded token total or cursor: %+v %+v", bounded.Session, bounded.Agents)
	}
	first := len(full.Activity) - len(bounded.Activity)
	if first < 1 || bounded.Activity[0] != full.Activity[first] || bounded.Activity[len(bounded.Activity)-1].Sequence != "12000" {
		t.Fatal("truncation did not preserve the original contiguous visible suffix")
	}
	bounded.Activity = full.Activity[first-1:]
	if fits(bounded) {
		t.Fatal("one more event fits in the encoded response")
	}
	earlier := uint64(12)
	value, err := AppViewBounded(ctx, reader, "session-A", &earlier, fits)
	if err != nil || value.(viewData).ActivityTruncated || value.(viewData).Through != "12" || len(value.(viewData).Activity) != 11 {
		t.Fatalf("earlier replay request should fit in full: %v", err)
	}
	value, err = AppViewBounded(ctx, reader, "session-too-large", nil, fits)
	if !errors.Is(err, ErrViewTooLarge) || value != nil {
		t.Fatalf("oversized core snapshot returned data or wrong error: %T, %v", value, err)
	}
	value, err = AppViewBounded(ctx, reader, "session-A", &earlier, func(value any) bool { return len(value.(viewData).Activity) == 0 })
	if err != nil || !value.(viewData).ActivityTruncated || value.(viewData).Activity == nil || len(value.(viewData).Activity) != 0 {
		t.Fatalf("snapshot-only response lost truncation or JSON-array shape: %v", err)
	}
}

func TestLiveViewKeepsTheNewestRows(t *testing.T) {
	ctx := context.Background()
	fits := func(any) bool { return true }
	value, err := AppViewBounded(ctx, sizeFixtureReader{}, "session-A", nil, fits)
	if err != nil {
		t.Fatal(err)
	}
	live := value.(viewData)
	if len(live.Activity) != 500 || live.Activity[0].Sequence != "11501" || live.Activity[499].Sequence != "12000" || !live.ActivityTruncated {
		t.Errorf("live view has %d rows, truncated=%t", len(live.Activity), live.ActivityTruncated)
	}
	if live.Through != "12000" || len(live.Agents) != 2 || live.Agents[0].Ordinal != 2 || live.Agents[1].Ordinal != 1 {
		t.Errorf("a shorter timeline changed the snapshot: %+v", live.Agents)
	}
	earlier := uint64(12000)
	value, err = AppViewBounded(ctx, sizeFixtureReader{}, "session-A", &earlier, fits)
	if err != nil || len(value.(viewData).Activity) != 11999 || value.(viewData).ActivityTruncated {
		t.Errorf("replay must keep every row that fits: %v", err)
	}
	few, err := AppViewBounded(ctx, &workflowReader{}, "session-A", nil, fits)
	if err != nil || few.(viewData).ActivityTruncated {
		t.Errorf("a short recording is marked as limited: %v", err)
	}
}

type sizeFixtureReader struct{ *workflowReader }

func (sizeFixtureReader) Read(_ context.Context, id string, through *uint64) (recording.View, error) {
	cursor := uint64(12000)
	if through != nil {
		cursor = *through
	}
	started := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	view := recording.View{
		Session: recording.Summary{ID: id, Client: recording.Codex, StartedAt: started, Through: 12000},
		Through: cursor, RecordedTokens: "9007199254740993",
		Snapshot: replay.Snapshot{
			Agents: []replay.Agent{{ID: "agent-a", Role: "reviewer", Status: replay.Completed, StartObserved: true}, {ID: "agent-b", Role: "coder", Status: replay.Started, StartObserved: true}},
			Issues: []replay.Issue{{Kind: replay.UnknownParent, AgentID: "agent-a", From: 2, Through: 2}},
		},
	}
	if id == "session-too-large" {
		for i := 0; i < 12000; i++ {
			view.Snapshot.Issues = append(view.Snapshot.Issues, replay.Issue{Kind: replay.ConflictingStatus, AgentID: strings.Repeat("q", 64), From: uint64(i + 1), Through: uint64(i + 1)})
		}
		return view, nil
	}
	for seq := uint64(1); seq <= cursor; seq++ {
		item := recording.Activity{Sequence: seq, At: started.Add(time.Duration(seq) * time.Second), Kind: "tool", Actor: "agent-a", Tool: "file", ToolPhase: "after"}
		switch seq {
		case 1:
			item.Actor, item.Kind = "agent-b", "start"
		case 3:
			item.Kind = string(recording.ModelUsage)
		case 12000:
			item.Kind, item.Target = "handoff", "agent-b"
		default:
			item.Text = strings.Repeat("<&>", int(seq%83))
		}
		view.Activity = append(view.Activity, item)
	}
	return view, nil
}

func nativeHostFile(t *testing.T, reader *workflowReader, scenario string) string {
	t.Helper()
	fixture, err := os.ReadFile("testdata/office_host.html")
	if err != nil {
		t.Fatal(err)
	}
	views := make(map[string]viewData)
	started := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	for _, cursor := range []uint64{9, 10, 24, 86} {
		view, err := reader.Read(context.Background(), "session-A", &cursor)
		if err != nil {
			t.Fatal(err)
		}
		view.Session.Client = recording.Codex
		view.Session.Project = strings.Repeat("a", 64)
		view.Session.StartedAt = started
		view.Session.LastActivity = started.Add(time.Duration(cursor) * time.Second)
		for index := range view.Activity {
			item := &view.Activity[index]
			item.At = started.Add(time.Duration(item.Sequence) * time.Second)
		}
		views[sequence(cursor)] = viewFrom(view)
	}
	payload := map[string]any{"html": AppHTML(), "views": views}
	if scenario == "native-bounded" {
		largeReader := sizeFixtureReader{}
		latestRaw, _ := largeReader.Read(context.Background(), "session-A", nil)
		latest := viewFrom(latestRaw)
		latest.Activity = latest.Activity[len(latest.Activity)-75:]
		latest.ActivityTruncated = true
		// Keep the rendered case metadata-only even though the Go sizing test uses escaped text.
		for i := range latest.Activity {
			latest.Activity[i].Text = ""
		}
		earlierCursor := uint64(12)
		earlierRaw, _ := largeReader.Read(context.Background(), "session-A", &earlierCursor)
		earlier := viewFrom(earlierRaw)
		for i := range earlier.Activity {
			earlier.Activity[i].Text = ""
		}
		small := views["10"]
		small.Session.ID, small.Session.Through = "session-B", "10"
		payload["bounded"] = map[string]any{"latest": latest, "earlier": earlier, "small": small}
	}
	if scenario == "native-paged" {
		var pages []sessionData
		for _, letter := range []string{"a", "b", "c", "d"} {
			summary := views["86"].Session
			summary.ID = strings.Repeat(letter, 64)
			pages = append(pages, summary)
		}
		payload["paged"] = map[string]any{"recent": pages[:2], "older": pages[2:], "cursor": "1798534886000000000:" + pages[1].ID}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "office-host.html")
	if err := os.WriteFile(path, bytes.Replace(fixture, []byte("/* fixture data */"), data, 1), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
