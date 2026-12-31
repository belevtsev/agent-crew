package viewer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

type fakeReader struct {
	listCalls atomic.Int32
	readCalls atomic.Int32
	latest    atomic.Uint64
}

const hostile = `<img src=x onerror=alert(9)> & </script>`

func (reader *fakeReader) List(context.Context) ([]recording.Summary, error) {
	reader.listCalls.Add(1)
	return []recording.Summary{reader.session()}, nil
}

func (reader *fakeReader) Read(_ context.Context, id string, through *uint64) (recording.View, error) {
	reader.readCalls.Add(1)
	if id != "session/A" {
		return recording.View{}, fmt.Errorf("read: %w", recording.ErrNotFound)
	}
	session := reader.session()
	seq := session.Through
	if through != nil {
		seq = *through
	}
	if seq > session.Through {
		return recording.View{}, fmt.Errorf("read: %w", recording.ErrInvalidCursor)
	}
	session.Through = seq
	if seq == 0 {
		session.LastActivity = time.Time{}
	}
	view := recording.View{Session: session, Through: seq}
	if seq > 0 {
		view.Snapshot.Agents = []replay.Agent{{ID: "agent-A", Role: hostile, Status: replay.Started, StartObserved: true}}
		view.Activity = []recording.Activity{{Sequence: seq, Kind: "tool", Actor: "agent-A", ToolPhase: "result"}}
	}
	if seq > 1 {
		view.Snapshot.Agents[0].Status = replay.Completed
	}
	return view, nil
}

func (reader *fakeReader) session() recording.Summary {
	return recording.Summary{
		ID: "session/A", Project: hostile, Client: recording.Claude,
		StartedAt: time.Unix(0, 0).UTC(), LastActivity: time.Unix(1, 0).UTC(), Through: reader.latest.Load(),
	}
}

type localClient struct {
	host, origin, token string
	client              *http.Client
}

func testServer(t *testing.T, reader recording.Reader) localClient {
	t.Helper()
	server, err := Listen(reader)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	t.Cleanup(func() {
		if err := server.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
		if err := <-done; err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
	})
	launch, err := url.Parse(server.URL())
	if err != nil {
		t.Fatal(err)
	}
	if launch.Hostname() != "127.0.0.1" || launch.Port() == "" || launch.Scheme != "http" || launch.RawQuery != "" {
		t.Fatalf("launch address: %s", launch.Host)
	}
	fragment, err := url.ParseQuery(launch.Fragment)
	if err != nil || fragment.Get("token") == "" {
		t.Fatal("no launch token")
	}
	return localClient{launch.Host, "http://" + launch.Host, fragment.Get("token"), &http.Client{Timeout: 3 * time.Second}}
}

func (client localClient) get(t *testing.T, method, path, host, origin, auth string, want int) ([]byte, http.Header) {
	t.Helper()
	request, err := http.NewRequest(method, client.origin+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		request.Host = host
	}
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	if auth != "" {
		request.Header.Set("Authorization", "Bearer "+auth)
	}
	response, err := client.client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != want {
		t.Errorf("%s %s returned %d, want %d", method, request.URL.Path, response.StatusCode, want)
	}
	return body, response.Header
}

func TestViewerAccessBoundary(t *testing.T) {
	reader := &fakeReader{}
	client := testServer(t, reader)
	other := testServer(t, reader)
	if client.token == other.token {
		t.Error("two launches share a token")
	}
	for _, denied := range []struct {
		name, method, path, host, origin, token string
		want                                    int
	}{
		{"host", "GET", "/api/sessions", "example.test", "", client.token, 403},
		{"origin", "GET", "/api/sessions", "", "https://example.test", client.token, 403},
		{"opaque origin", "GET", "/api/sessions", "", "null", client.token, 403},
		{"missing authorization", "GET", "/api/sessions", "", "", "", 401},
		{"different launch", "GET", "/api/sessions", "", "", other.token, 401},
		{"query token", "GET", "/api/sessions?token=" + client.token, "", "", "", 401},
		{"write", "POST", "/api/view?session=session%2FA", "", client.origin, client.token, 405},
		{"preflight", "OPTIONS", "/api/sessions", "", "https://example.test", "", 403},
		{"unknown route", "GET", "/api/tool", "", client.origin, client.token, 404},
		{"malformed cursor", "GET", "/api/view?session=session%2FA&through=-1", "", client.origin, client.token, 400},
		{"ambiguous cursor", "GET", "/api/view?session=session%2FA&through=1&through=2", "", client.origin, client.token, 400},
		{"unknown argument", "GET", "/api/view?session=session%2FA&tool=run", "", client.origin, client.token, 400},
	} {
		t.Run(denied.name, func(t *testing.T) {
			_, headers := client.get(t, denied.method, denied.path, denied.host, denied.origin, denied.token, denied.want)
			if headers.Get("Access-Control-Allow-Origin") != "" {
				t.Error("unexpected CORS permission")
			}
			if headers.Get("Cache-Control") != "no-store" {
				t.Error("response permits caching")
			}
		})
	}
	if reader.listCalls.Load() != 0 || reader.readCalls.Load() != 0 {
		t.Error("denied requests called the reader")
	}
	client.get(t, "GET", "/api/sessions", "", client.origin, client.token, 200)
	if reader.listCalls.Load() != 1 || reader.readCalls.Load() != 0 {
		t.Error("valid session list called the wrong reader operations")
	}
}

func TestViewerOfficeAsset(t *testing.T) {
	reader := &fakeReader{}
	client := testServer(t, reader)
	body, headers := client.get(t, "GET", "/office.png", "", client.origin, "", 200)
	if !bytes.HasPrefix(body, []byte("\x89PNG\r\n\x1a\n")) || headers.Get("Content-Type") != "image/png" {
		t.Error("office asset is not served as a PNG")
	}
	if headers.Get("Cross-Origin-Resource-Policy") != "same-origin" || headers.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("office asset lacks same-origin or media type protection")
	}
	_, headers = client.get(t, "GET", "/", "", "", "", 200)
	directives := strings.Split(headers.Get("Content-Security-Policy"), "; ")
	if !slices.Contains(directives, "img-src 'self'") || !slices.Contains(directives, "script-src 'self'") ||
		!slices.Contains(directives, "default-src 'none'") {
		t.Error("viewer did not limit image and script sources to the same origin")
	}
	client.get(t, "GET", "/office.png", "other.test", "", "", 403)
	client.get(t, "GET", "/office.png", "", "https://other.test", "", 403)
	client.get(t, "POST", "/office.png", "", client.origin, "", 405)
	client.get(t, "GET", "/web/office.png", "", client.origin, "", 404)
	client.get(t, "GET", "/office.png.unlisted", "", client.origin, "", 404)
	if reader.listCalls.Load() != 0 || reader.readCalls.Load() != 0 {
		t.Error("static asset access called the recording reader")
	}
}

func TestViewerReplayAndInertData(t *testing.T) {
	reader := &fakeReader{}
	reader.latest.Store(2)
	client := testServer(t, reader)
	page, headers := client.get(t, "GET", "/", "", "", "", 200)
	for _, item := range []string{"Workflow visualizer", "Session", "Return to live", "Activity", "Observed agents", "/app.js", "/app.css", `role="status"`, `type="range"`} {
		if !strings.Contains(string(page), item) {
			t.Errorf("viewer page lacks %q", item)
		}
	}
	csp := headers.Get("Content-Security-Policy")
	for _, item := range []string{"script-src 'self'", "frame-ancestors 'none'", "base-uri 'none'", "connect-src 'self'"} {
		if !strings.Contains(csp, item) {
			t.Errorf("CSP lacks %q", item)
		}
	}
	if headers.Get("Referrer-Policy") != "no-referrer" || headers.Get("X-Content-Type-Options") != "nosniff" || headers.Get("Cache-Control") != "no-store" {
		t.Error("viewer page lacks security headers")
	}
	for _, path := range []string{"/app.js", "/app.css"} {
		asset, _ := client.get(t, "GET", path, "", "", "", 200)
		if len(asset) < 50 {
			t.Errorf("empty asset %s", path)
		}
		if strings.Contains(string(asset), client.token) || strings.Contains(string(asset), hostile) {
			t.Errorf("%s includes launch or recorded data", path)
		}
	}
	readAt := func(suffix string, want int) map[string]json.RawMessage {
		t.Helper()
		body, headers := client.get(t, "GET", "/api/view?session=session%2FA"+suffix, "", "", client.token, want)
		if want != 200 {
			return nil
		}
		if strings.Contains(string(body), "<") || !strings.HasPrefix(headers.Get("Content-Type"), "application/json") {
			t.Error("view includes unescaped text or lacks JSON media type")
		}
		result := make(map[string]json.RawMessage)
		if err := json.Unmarshal(body, &result); err != nil {
			t.Errorf("invalid view JSON: %v", err)
		}
		return result
	}
	view := readAt("&through=1", 200)
	if string(view["through"]) != `"1"` || !strings.Contains(string(view["agents"]), `"status":"started"`) ||
		!strings.Contains(string(view["activity"]), `"sequence":"1"`) {
		t.Errorf("replay did not read the historical boundary: %s", view["through"])
	}
	var activity []map[string]any
	if err := json.Unmarshal(view["activity"], &activity); err != nil || len(activity) != 1 || activity[0]["toolPhase"] != "result" {
		t.Fatalf("recorded tool phase did not survive: %s", view["activity"])
	}
	if text, ok := activity[0]["text"]; ok {
		t.Errorf("activity carries message text: %q", text)
	}
	initial := readAt("&through=0", 200)
	if string(initial["through"]) != `"0"` || string(initial["agents"]) != "[]" || string(initial["activity"]) != "[]" {
		t.Error("cursor zero includes later observations")
	}
	readAt("&through=3", 400)
	client.get(t, "GET", "/api/view?session=missing", "", "", client.token, 404)
	reader.latest.Store(^uint64(0))
	latest := readAt("", 200)
	if string(latest["through"]) != `"18446744073709551615"` || !strings.Contains(string(latest["agents"]), `"status":"completed"`) {
		t.Error("live view did not move to the latest cursor with full precision")
	}
	if string(readAt("&through=1", 200)["agents"]) != string(view["agents"]) {
		t.Error("historical view moved after live updates")
	}
}

func TestViewerLastActivityAtCursor(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	config := activate(t, filepath.Join(root, "visualizer"))
	store, err := recording.Open(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})

	input := recording.Input{
		Client: recording.Claude, Kind: recording.Startup, Session: "viewer-cursor",
		Project: root, Call: "enroll-call",
	}
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}
	input.Kind = recording.Enroll
	input.Receipt, err = store.IssueClaudeEnrollment(ctx, input.Session, input.Call)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Observe(ctx, input); err != nil {
		t.Fatal(err)
	}

	sessions, err := store.List(ctx)
	if err != nil || len(sessions) != 1 || sessions[0].Through != 1 || sessions[0].LastActivity.IsZero() {
		t.Fatalf("expected one recording with an observed enrollment timestamp, got %+v, %v", sessions, err)
	}
	observed, err := json.Marshal(sessions[0].LastActivity)
	if err != nil {
		t.Fatal(err)
	}
	client := testServer(t, store)
	for _, cursor := range []struct {
		value, want string
	}{
		{"0", "null"},
		{"1", string(observed)},
	} {
		t.Run(cursor.value, func(t *testing.T) {
			query := url.Values{"session": {sessions[0].ID}, "through": {cursor.value}}
			body, _ := client.get(t, "GET", "/api/view?"+query.Encode(), "", "", client.token, 200)
			var payload struct {
				Session struct {
					LastActivity json.RawMessage
				}
			}
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Fatal(err)
			}
			if got := string(payload.Session.LastActivity); got != cursor.want {
				t.Errorf("cursor %s lastActivity = %s, want %s", cursor.value, got, cursor.want)
			}
		})
	}
}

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
