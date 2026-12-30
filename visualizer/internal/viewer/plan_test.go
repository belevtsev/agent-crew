package viewer

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

func TestViewerPlanAssets(t *testing.T) {
	client := testServer(t, &fakeReader{})
	page, _ := client.get(t, "GET", "/", "", "", "", http.StatusOK)
	html := AppHTML()
	const panel = `id="coordinator-plan"`
	if !bytes.Contains(page, []byte(panel)) || !strings.Contains(html, panel) {
		t.Error("both viewer entry points must contain the plan panel")
	}
	for _, asset := range []struct {
		path, tag, mediaType, marker string
	}{
		{"/plan.css", `href="/plan.css"`, "text/css; charset=utf-8", ".plan-step-status"},
		{"/plan.js", `src="/plan.js"`, "text/javascript; charset=utf-8", "window.agentCrewPlan ="},
	} {
		if !bytes.Contains(page, []byte(asset.tag)) {
			t.Errorf("local entry point does not load %s", asset.path)
		}
		body, headers := client.get(t, "GET", asset.path, "", "", "", http.StatusOK)
		if headers.Get("Content-Type") != asset.mediaType || !bytes.Contains(body, []byte(asset.marker)) {
			t.Errorf("local viewer did not serve %s with the expected content and media type", asset.path)
		}
		if headers.Get("X-Content-Type-Options") != "nosniff" || headers.Get("Cross-Origin-Resource-Policy") != "same-origin" {
			t.Errorf("plan asset %s lacks same-origin or media type protection", asset.path)
		}
		if strings.Contains(html, asset.tag) || !strings.Contains(html, asset.marker) {
			t.Errorf("native office does not inline %s", asset.path)
		}
	}
	controller, consumer := strings.Index(html, "window.agentCrewPlan ="), strings.Index(html, "window.agentCrewPlan.render(")
	if controller < 0 || consumer < controller {
		t.Error("native office must load the plan controller before its consumer")
	}
}

func TestViewerPlanProjectionAndBudget(t *testing.T) {
	ctx := context.Background()
	reader := planFixtureReader{plan: recording.Plan{
		Revision: 7,
		Steps: []recording.PlanStep{
			{Title: "Plan review", Status: "completed"},
			{Title: "<img src=x onerror=alert(1)> 👩🏽‍💻", Status: "in_progress"},
			{Title: strings.Repeat("驗", 80), Status: "pending"},
			{Title: "Check credentials", Status: "blocked"},
			{Title: "Retire legacy flow", Status: "skipped"},
		},
	}}
	readPlan := func(data []byte, want *recording.Plan) {
		t.Helper()
		var view struct {
			Plan *recording.Plan `json:"plan"`
		}
		if err := json.Unmarshal(data, &view); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(view.Plan, want) || (want == nil && bytes.Contains(data, []byte(`"plan":`))) {
			t.Errorf("projected plan = %#v, want %#v", view.Plan, want)
		}
	}
	encode := func(value any) []byte {
		t.Helper()
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return encoded
	}

	full, err := AppView(ctx, reader, "session-A", nil)
	if err != nil {
		t.Fatal(err)
	}
	readPlan(encode(full), &reader.plan)
	fits := func(value any) bool {
		return len(encode(map[string]any{"result": map[string]any{"structuredContent": value}})) <= 1<<20
	}
	if fits(full) {
		t.Fatal("fixture does not exceed the encoded view budget")
	}
	bounded, err := AppViewBounded(ctx, reader, "session-A", nil, fits)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := bounded.(viewData)
	if !fits(bounded) || !trimmed.ActivityTruncated || len(trimmed.Activity) >= len(full.(viewData).Activity) {
		t.Fatal("bounded view did not trim activity to fit")
	}
	readPlan(encode(bounded), &reader.plan)

	client := testServer(t, reader)
	base := "/api/view?session=session-A"
	for _, replay := range []struct {
		path string
		want *recording.Plan
	}{
		{base, &reader.plan},
		{base + "&through=4", &reader.plan},
		{base + "&through=3", nil},
		{"/api/view?session=session-without-plan", nil},
	} {
		data, _ := client.get(t, "GET", replay.path, "", "", client.token, http.StatusOK)
		readPlan(data, replay.want)
	}
}

type planFixtureReader struct {
	sizeFixtureReader
	plan recording.Plan
}

func (r planFixtureReader) Read(ctx context.Context, id string, through *uint64) (recording.View, error) {
	view, err := r.sizeFixtureReader.Read(ctx, id, through)
	if id == "session-A" && view.Through >= 4 {
		view.Plan = &r.plan
	}
	return view, err
}
