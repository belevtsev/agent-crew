package claudemod

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/viewer"
)

type frameReader struct {
	sessions []recording.Summary
	view     recording.View
	readID   string
	err      error
}

func (r *frameReader) List(context.Context) ([]recording.Summary, error) {
	return r.sessions, r.err
}

func (r *frameReader) Read(_ context.Context, id string, _ *uint64) (recording.View, error) {
	r.readID = id
	if id != r.view.Session.ID {
		return recording.View{}, recording.ErrNotFound
	}
	return r.view, nil
}

func TestBuildFrameUsesClaudeMetadata(t *testing.T) {
	claude := recording.Summary{ID: "private-claude-id", Client: recording.Claude}
	view := recording.View{Session: claude, Snapshot: replay.Snapshot{Agents: []replay.Agent{
		{ID: "private-architect-id", Role: "architect", Status: replay.Completed, StartObserved: true},
		{ID: "private-unrecognized-id", Role: "private-role", Status: replay.Conflicting, StartObserved: true},
		{ID: "private-no-status-id", Role: "debugger"},
		{ID: "private-disputed-status-id", Role: "jira", Status: replay.Conflicting},
		{ID: "private-coder-id", Role: "coder_pro", Status: replay.Started, StartObserved: true},
		{ID: "private-verifier-id", Role: "verifier", Status: replay.Completed, StartObserved: true},
		{ID: "private-reviewer-id", Role: "reviewer", ParentID: "private-coder-id", Status: replay.Started, StartObserved: true},
		{ID: "private-risk-id", Role: "risk_reviewer", Status: replay.Stopped, StartObserved: true},
	}}, Activity: []recording.Activity{
		{Kind: string(recording.Dispatch), Target: "private-architect-id"},
		{Kind: string(recording.Dispatch), Target: "private-coder-id", Text: "private instruction"},
		{Kind: string(recording.Dispatch), Target: "private-unrecognized-id", Text: "private instruction"},
		{Kind: string(recording.Complete), Actor: "private-verifier-id"},
		{Kind: string(recording.Handoff), Actor: "private-coder-id", Target: "private-reviewer-id", Text: "private message"},
		{Kind: string(recording.Tool), Tool: "file", ToolPhase: "after", Text: "private output"},
		{Kind: string(recording.ModelUsage)},
	}}
	r := &frameReader{sessions: []recording.Summary{
		{ID: "private-codex-id", Client: recording.Codex}, claude,
	}, view: view}
	frame, _, err := BuildFrame(context.Background(), r, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.readID != claude.ID {
		t.Fatalf("read %q, want the Claude session", r.readID)
	}
	for _, label := range []string{"Session desk", "Architect: Completed · Assignment received", "Reviewer: Started · Handoff received", "Coder Pro: Started · Handoff sent", "Verifier: Completed", "Risk Reviewer: Stopped", "Last activity: File tool finished", "Handoff"} {
		if !strings.Contains(frame.Text, label) {
			t.Errorf("frame text %q does not contain %q", frame.Text, label)
		}
	}
	if strings.Contains(frame.Text, "private") || bytes.Contains(frame.PNG, []byte("private")) {
		t.Fatal("frame exposed recording identifiers, unrecognized roles or excerpts")
	}
	for _, absent := range []string{"Role not recorded", "Status not recorded", "Jira", "Debugger"} {
		if strings.Contains(frame.Text, absent) {
			t.Errorf("frame included %q before both role and status were known", absent)
		}
	}
	if strings.Contains(frame.Text, "Blue: Dispatch") || strings.Contains(frame.Text, "Gold: Handoff") {
		t.Error("compact office retained the route legend")
	}

	pixels, err := png.Decode(bytes.NewReader(frame.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if pixels.Bounds().Dx() != 768 || pixels.Bounds().Dy() != 432 {
		t.Errorf("office dimensions %v, want preserved 16:9 room at 768×432", pixels.Bounds())
	}
	if len(frame.PNG) > 512<<10 {
		t.Fatalf("compact frame encoded to %d bytes", len(frame.PNG))
	}
	sourceFile, err := os.Open("../viewer/web/office.png")
	if err != nil {
		t.Fatal(err)
	}
	defer sourceFile.Close()
	source, err := png.Decode(sourceFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, point := range [][2]int{{11, 11}, {95, 48}, {299, 17}, {303, 31}} {
		x, y := point[0], point[1]
		want := source.At(x*source.Bounds().Dx()/pixels.Bounds().Dx(), y*source.Bounds().Dy()/pixels.Bounds().Dy())
		if pixels.At(x, y) != want {
			t.Errorf("room at %d,%d is %v, want original artwork %v", x, y, pixels.At(x, y), want)
		}
	}
	if path := os.Getenv("AGENT_CREW_CLAUDE_FRAME_ARTIFACT"); path != "" {
		if err := os.WriteFile(path, frame.PNG, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	r.view.Snapshot.Agents = []replay.Agent{
		view.Snapshot.Agents[0], view.Snapshot.Agents[4], view.Snapshot.Agents[5],
		view.Snapshot.Agents[6], view.Snapshot.Agents[7],
	}
	r.view.Activity = []recording.Activity{
		view.Activity[0], view.Activity[1], view.Activity[3], view.Activity[4], view.Activity[5], view.Activity[6],
	}
	known, _, err := BuildFrame(context.Background(), r, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(known.PNG, frame.PNG) || known.Text != frame.Text {
		t.Fatal("unknown roles or statuses changed the shown desks, labels or badges")
	}

	r.view.Activity = []recording.Activity{
		view.Activity[0], view.Activity[1], view.Activity[3],
		{Kind: string(recording.Handoff), Actor: "private-reviewer-id", Target: "private-coder-id"},
		view.Activity[5], view.Activity[6],
	}
	reversed, _, err := BuildFrame(context.Background(), r, "", "")
	if err != nil {
		t.Fatal(err)
	}
	before, after := decodeOfficePNG(t, *frame), decodeOfficePNG(t, *reversed)
	regions := workerBadgeRegions()
	for _, count := range requireOfficeChangesWithin(t, before, after, regions[1], regions[3]) {
		if count == 0 {
			t.Error("reversing the handoff did not move the envelope to the new sender")
		}
	}
	for _, line := range []string{"Reviewer: Started · Handoff sent", "Coder Pro: Started · Handoff received"} {
		if !strings.Contains(reversed.Text, line) {
			t.Errorf("reversed handoff is missing %q from compact text:\n%s", line, reversed.Text)
		}
	}
}

func TestBuildFrameEmptyAndReadFailure(t *testing.T) {
	r := &frameReader{sessions: []recording.Summary{{ID: "private-codex-id", Client: recording.Codex}}}
	frame, _, err := BuildFrame(context.Background(), r, "", "")
	if err != nil || r.readID != "" || frame.Text != "No recorded Claude workflows yet." {
		t.Fatalf("empty Claude office: text %q, read %q, error %v", frame.Text, r.readID, err)
	}
	if _, err := png.Decode(bytes.NewReader(frame.PNG)); err != nil {
		t.Fatal(err)
	}

	r.err = errors.New("read failed")
	_, _, err = BuildFrame(context.Background(), r, "", "")
	if !errors.Is(err, r.err) {
		t.Fatalf("error = %v, want %v", err, r.err)
	}
}

func TestBuildFramePrioritizesActiveAndRecentWorkersOnOverflow(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "architect", Role: "architect", Status: replay.Completed},
		{ID: "coder", Role: "coder", Status: replay.Completed},
		{ID: "reviewer", Role: "reviewer", Status: replay.Completed},
		{ID: "verifier", Role: "verifier", Status: replay.Completed},
		{ID: "writer", Role: "docs_writer", Status: replay.Completed},
		{ID: "lookup", Role: "lookup", Status: replay.Started},
		{ID: "arbitrary-role", Role: "unrecognized", Status: replay.Started},
		{ID: "unknown-status", Role: "debugger", Status: replay.Conflicting},
	})
	reader.view.Activity = append(reader.view.Activity,
		recording.Activity{Kind: string(recording.Handoff), Actor: "verifier", Target: "writer"},
		recording.Activity{Kind: string(recording.Tool), Actor: "arbitrary-role", Tool: "mcp", ToolPhase: "after"},
		recording.Activity{Kind: string(recording.Tool), Actor: "unknown-status", Tool: "mcp", ToolPhase: "after"},
		recording.Activity{Kind: string(recording.Handoff), Actor: "architect", Target: "arbitrary-role"},
	)
	first := buildOfficeFixture(t, reader)
	want := []string{
		"Lookup: Started · Agent started",
		"Verifier: Completed · Handoff sent",
		"Docs Writer: Completed · Handoff received",
		"Reviewer: Completed · Agent completed",
		"Coder: Completed · Agent completed",
	}
	requireOfficeDesks(t, first, want)
	if !strings.Contains(first.Text, "\n1 more observed agent\n") ||
		!strings.Contains(first.Text, "Last activity: Handoff recorded") {
		t.Errorf("unexpected overflow count or latest action:\n%s", first.Text)
	}

	// The worker identities and statuses stay the same. A new observation
	// should bring the hidden worker back onto the office floor.
	reader.view.Activity = append(reader.view.Activity,
		recording.Activity{Kind: string(recording.Tool), Actor: "architect", Tool: "file", ToolPhase: "after"},
	)
	refreshed := buildOfficeFixture(t, reader)
	requireOfficeDesks(t, refreshed, []string{
		want[0], "Architect: Completed · File tool finished", want[1], want[2], want[3],
	})
	if !strings.Contains(refreshed.Text, "Last activity: File tool finished") {
		t.Errorf("missing latest activity after refresh:\n%s", refreshed.Text)
	}
	if path := os.Getenv("AGENT_CREW_CLAUDE_OVERFLOW_ARTIFACT"); path != "" {
		if err := os.WriteFile(path, refreshed.PNG, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildFrameShowsOffscreenActivityInCompactText(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "architect", Role: "architect", Status: replay.Started},
		{ID: "coder", Role: "coder", Status: replay.Started},
		{ID: "reviewer", Role: "reviewer", Status: replay.Started},
		{ID: "writer", Role: "docs_writer", Status: replay.Started},
		{ID: "lookup", Role: "lookup", Status: replay.Started},
		{ID: "verifier", Role: "verifier", Status: replay.Completed},
	})
	reader.view.Activity = append(reader.view.Activity,
		recording.Activity{Kind: string(recording.Handoff), Actor: "verifier", Target: "coder"},
		recording.Activity{Kind: string(recording.Handoff), Actor: "reviewer", Target: "verifier"},
		recording.Activity{Kind: string(recording.Tool), Actor: "verifier", Tool: "file", ToolPhase: "after"},
	)
	frame := buildOfficeFixture(t, reader)
	requireOfficeDesks(t, frame, []string{
		"Reviewer: Started · Handoff sent",
		"Coder: Started · Handoff received",
		"Lookup: Started · Agent started",
		"Docs Writer: Started · Agent started",
		"Architect: Started · Agent started",
	})
	if !strings.Contains(frame.Text, "Last activity: File tool finished") || strings.Contains(frame.Text, "Gold: Handoff") {
		t.Errorf("expected the hidden worker's latest action in compact text:\n%s", frame.Text)
	}
}

func TestBuildFrameDrawsBadgesAboveActiveWorkers(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "architect", Role: "architect", Status: replay.Started},
		{ID: "coder", Role: "coder", Status: replay.Started},
		{ID: "reviewer", Role: "reviewer", Status: replay.Started},
		{ID: "verifier", Role: "verifier", Status: replay.Started},
		{ID: "writer", Role: "docs_writer", Status: replay.Started, StartObserved: true},
	})
	coordinatorAction := recording.Activity{Kind: string(recording.Tool), Tool: "file", ToolPhase: "after"}
	// Metadata fixes desk ordering while remaining independent of any badge.
	reader.view.Activity = []recording.Activity{
		{Kind: string(recording.ModelUsage), Actor: "architect"}, {Kind: string(recording.ModelUsage), Actor: "coder"},
		{Kind: string(recording.ModelUsage), Actor: "reviewer"}, {Kind: string(recording.ModelUsage), Actor: "verifier"},
		{Kind: string(recording.ModelUsage), Actor: "writer"}, coordinatorAction,
	}
	base := buildOfficeFixture(t, reader)
	reader.view.Activity = append(reader.view.Activity[:5],
		recording.Activity{Kind: string(recording.Tool), Actor: "architect", Tool: "search", ToolPhase: "before"},
		recording.Activity{Kind: string(recording.Tool), Actor: "coder", Tool: "shell", ToolPhase: "failure"},
		recording.Activity{Kind: string(recording.Tool), Actor: "reviewer", Tool: "file", ToolPhase: "after"},
		recording.Activity{Kind: string(recording.Tool), Actor: "verifier", Tool: "web", ToolPhase: "before"},
		recording.Activity{Kind: string(recording.Start), Actor: "writer"}, coordinatorAction,
	)
	frame := buildOfficeFixture(t, reader)
	requireOfficeDesks(t, frame, []string{
		"Architect: Started · Search tool started", "Coder: Started · Shell tool failed",
		"Reviewer: Started · File tool finished", "Verifier: Started · Web tool started", "Docs Writer: Started · Agent started",
	})
	before, after := decodeOfficePNG(t, base), decodeOfficePNG(t, frame)
	regions := workerBadgeRegions()
	for i, count := range requireOfficeChangesWithin(t, before, after, regions...) {
		if count < 80 {
			t.Errorf("active desk %d should show its badge above the worker, changed %d pixels", i+1, count)
		}
		bright := 0
		region := regions[i]
		for y := region.Min.Y; y < region.Max.Y; y++ {
			for x := region.Min.X; x < region.Max.X; x++ {
				pixel := after.At(x, y)
				r, g, b, _ := pixel.RGBA()
				if pixel != before.At(x, y) && min(r, g, b)>>8 >= 145 {
					bright++
				}
			}
		}
		if bright < 15 {
			t.Errorf("desk %d badge lacks a bright glyph against the night room, %d visible bright pixels", i+1, bright)
		}
	}
	if path := os.Getenv("AGENT_CREW_CLAUDE_BADGE_ARTIFACT"); path != "" {
		if err := os.WriteFile(path, frame.PNG, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildFrameClearsBadgesAcrossSessionBoundary(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{{ID: "coder", Role: "coder", Status: replay.Started, StartObserved: true}})
	start := reader.view.Activity[0]
	before := decodeOfficePNG(t, buildOfficeFixture(t, reader))
	reader.view.Activity = append(reader.view.Activity,
		recording.Activity{Kind: string(recording.SessionEnd)},
		recording.Activity{Kind: string(recording.Resume)},
		recording.Activity{Kind: string(recording.Tool), Tool: "search", ToolPhase: "before"},
	)
	resumed := decodeOfficePNG(t, buildOfficeFixture(t, reader))
	reader.view.Activity = reader.view.Activity[1:]
	unattributed := decodeOfficePNG(t, buildOfficeFixture(t, reader))
	badge := workerBadgeRegions()[0]
	if sameOfficePixels(before, unattributed, badge) || !sameOfficePixels(resumed, unattributed, badge) {
		t.Error("a known pre-session badge persisted after resume without a new owned activity")
	}
	reader.view.Activity = append(reader.view.Activity, start)
	if !sameOfficePixels(before, decodeOfficePNG(t, buildOfficeFixture(t, reader)), badge) {
		t.Error("a newly observed owned start should restore the working badge")
	}
}

func TestBuildFrameCombinesPlanModelsAndWorkerBadges(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "architect", Role: "architect", Status: replay.Started, StartObserved: true},
		{ID: "coder", Role: "coder", Status: replay.Started, StartObserved: true},
		{ID: "reviewer", Role: "reviewer", Status: replay.Started, StartObserved: true},
		{ID: "verifier", Role: "verifier", Status: replay.Started, StartObserved: true},
		{ID: "writer", Role: "docs_writer", Status: replay.Started, StartObserved: true},
	})
	reader.view.Observed = map[string]recording.ModelObservation{
		"architect": {Model: "claude-opus-5-6", Effort: "high"}, "coder": {Model: "claude-opus-5-6"},
		"reviewer": {Model: "claude-sonnet-4-6", Effort: "medium"}, "verifier": {Model: "claude-haiku-5-5", Effort: "low"},
	}
	reader.view.Activity = append(reader.view.Activity,
		recording.Activity{Kind: string(recording.Tool), Actor: "architect", Tool: "search", ToolPhase: "before"},
		recording.Activity{Kind: string(recording.Tool), Actor: "coder", Tool: "shell", ToolPhase: "failure"},
		recording.Activity{Kind: string(recording.Handoff), Actor: "reviewer", Target: "architect"},
		recording.Activity{Kind: string(recording.Tool), Actor: "verifier", Tool: "web", ToolPhase: "before"},
		recording.Activity{Kind: string(recording.Tool), Actor: "writer", Tool: "file", ToolPhase: "after"},
	)
	base := buildOfficeFixture(t, reader)
	reader.view.Plan = &recording.Plan{Revision: 4, Steps: []recording.PlanStep{
		{Title: "Review the office layout", Status: "completed"},
		{Title: "Verify action badges", Status: "in_progress"},
		{Title: "Check native controls", Status: "pending"},
	}}
	frame := buildOfficeFixture(t, reader)
	for _, label := range []string{"Effort high", "Preset medium", "Handoff received", "Handoff sent", "Last activity: File tool finished"} {
		if !strings.Contains(frame.Text, label) {
			t.Errorf("composed frame is missing %q", label)
		}
	}
	if len(frame.PNG) > 512<<10 {
		t.Errorf("the composed PNG uses %d bytes", len(frame.PNG))
	}
	if requireOfficeChangesWithin(t, decodeOfficePNG(t, base), decodeOfficePNG(t, frame), planBoardRegion)[0] < 80 {
		t.Error("the composed frame does not contain the plan board lettering")
	}
	if path := os.Getenv("AGENT_CREW_CLAUDE_COMBINED_ARTIFACT"); path != "" {
		if err := os.WriteFile(path, frame.PNG, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Compare the same five workers, settings, and boards with and without
	// badges. Check every changed pixel at any allowed head-adjacent placement.
	reader.view.Activity = slices.Clone(reader.view.Activity[:5])
	for i := range reader.view.Activity {
		reader.view.Activity[i].Kind = string(recording.ModelUsage)
	}
	reader.view.Activity = append(reader.view.Activity, recording.Activity{Kind: string(recording.Tool), Tool: "file", ToolPhase: "after"})
	unbadged := decodeOfficePNG(t, buildOfficeFixture(t, reader))
	badged := decodeOfficePNG(t, frame)
	locations := viewer.OfficeSeatLocations()
	var regions []image.Rectangle
	coordinator := newStation(viewer.OfficeCoordinatorLocation(), "Coordinator", "Identity not recorded")
	occupied := []image.Rectangle{
		coordinator.tag.Union(coordinator.tag.Add(image.Pt(2, 3))),
		image.Rect(coordinator.point.X-26, coordinator.point.Y-44, coordinator.point.X+26, coordinator.point.Y+8),
	}
	for i, worker := range observedWorkers(reader.view) {
		card := newWorkerCard(locations[i], worker, reader.view.AgentSettings(worker.Agent))
		p := card.seat.point
		regions = append(regions, image.Rect(p.X-55, p.Y-70, p.X+55, p.Y-16))
		occupied = append(occupied, card.seat.tag.Union(card.seat.tag.Add(image.Pt(2, 3))), image.Rect(p.X-24, p.Y-44, p.X+24, p.Y+8))
	}
	for _, rect := range occupied {
		if !sameOfficePixels(unbadged, badged, rect) {
			t.Errorf("an activity badge overlaps an occupied nameplate or character at %v", rect)
		}
	}
	for i, count := range requireOfficeChangesWithin(t, unbadged, badged, regions...) {
		if count < 80 {
			t.Errorf("desk %d is missing its badge in the composed frame", i+1)
		}
	}
}

func TestBuildFrameDistinguishesPhasesAndHidesUnverifiedBadges(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{{ID: "coder", Role: "coder", Status: replay.Started}})
	render := func(status replay.Status, ended bool, tool, phase string) image.Image {
		reader.view.Snapshot.Agents[0].Status, reader.view.Session.Ended = status, ended
		reader.view.Activity = []recording.Activity{{Kind: string(recording.ModelUsage), Actor: "coder"}}
		if tool != "" {
			reader.view.Activity = append(reader.view.Activity, recording.Activity{Kind: string(recording.Tool), Actor: "coder", Tool: tool, ToolPhase: phase})
		}
		// Unattributed session activity must never be assigned to the nearby worker.
		reader.view.Activity = append(reader.view.Activity, recording.Activity{Kind: string(recording.Tool), Tool: "web", ToolPhase: "after"})
		return decodeOfficePNG(t, buildOfficeFixture(t, reader))
	}
	badge := workerBadgeRegions()[0]
	active := render(replay.Started, false, "shell", "before")
	result := render(replay.Started, false, "shell", "after")
	failure := render(replay.Started, false, "shell", "failure")
	empty := render(replay.Started, false, "", "")
	if sameOfficePixels(active, empty, badge) || sameOfficePixels(result, active, badge) || sameOfficePixels(failure, active, badge) || sameOfficePixels(result, failure, badge) {
		t.Error("active, result, failed and absent badges need distinct appearances")
	}
	for _, tt := range []struct {
		name   string
		status replay.Status
		ended  bool
		tool   string
		phase  string
	}{
		{"unknown tool", replay.Started, false, "mcp", "before"},
		{"unknown phase", replay.Started, false, "search", "unknown"},
		{"completed worker", replay.Completed, false, "search", "after"},
		{"stopped worker", replay.Stopped, false, "search", "before"},
		{"ended session", replay.Started, true, "search", "before"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !sameOfficePixels(empty, render(tt.status, tt.ended, tt.tool, tt.phase), badge) {
				t.Error("drew a badge without an active worker and supported activity")
			}
		})
	}
}

func workerBadgeRegions() []image.Rectangle {
	var regions []image.Rectangle
	for _, coordinate := range viewer.OfficeSeatLocations() {
		x, y := coordinate[0]*roomWidth/1000, coordinate[1]*roomHeight/1000
		regions = append(regions, image.Rect(x-14, y-68, x+14, y-46))
	}
	return regions
}

var planBoardRegion = image.Rect(570, 56, 645, 117)

func requireOfficeChangesWithin(t *testing.T, before, after image.Image, regions ...image.Rectangle) []int {
	t.Helper()
	counts := make([]int, len(regions))
	for y := 0; y < roomHeight; y++ {
		for x := 0; x < roomWidth; x++ {
			if before.At(x, y) == after.At(x, y) {
				continue
			}
			found := false
			for i, region := range regions {
				if image.Pt(x, y).In(region) {
					counts[i]++
					found = true
				}
			}
			if !found {
				t.Fatalf("frame changed outside the intended regions at %d,%d", x, y)
			}
		}
	}
	return counts
}

func decodeOfficePNG(t *testing.T, frame Frame) image.Image {
	t.Helper()
	image, err := png.Decode(bytes.NewReader(frame.PNG))
	if err != nil {
		t.Fatal(err)
	}
	return image
}

func sameOfficePixels(a, b image.Image, rect image.Rectangle) bool {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

func TestBuildFrameKeepsSmallTeamInEncounterOrder(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "lookup", Role: "lookup", Status: replay.Completed},
		{ID: "coder", Role: "coder", Status: replay.Started},
		{ID: "reviewer", Role: "reviewer", Status: replay.Completed},
	})
	reader.view.Activity = append(reader.view.Activity,
		recording.Activity{Kind: string(recording.Tool), Actor: "reviewer", Tool: "file", ToolPhase: "after"},
	)
	requireOfficeDesks(t, buildOfficeFixture(t, reader), []string{
		"Lookup: Completed · Agent completed",
		"Coder: Started · Agent started",
		"Reviewer: Completed · File tool finished",
	})
}

func TestBuildFrameShowsModelAndEffortForSameRole(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "first-coder", Role: "coder", Status: replay.Started},
		{ID: "second-coder", Role: "coder", Status: replay.Completed},
	})
	noSettings := buildOfficeFixture(t, reader)
	reader.view.Observed = map[string]recording.ModelObservation{
		"first-coder":  {Model: "claude-opus-5-6"},
		"second-coder": {Model: "claude-haiku-4-5-20251001", Effort: "high"},
	}
	frame := buildOfficeFixture(t, reader)
	requireOfficeDesks(t, frame, []string{
		"Coder: Started · Agent started",
		"  Opus 5.6 · Preset medium",
		"Coder: Completed · Agent completed",
		"  Haiku 4.5-20251001 · Effort high",
	})
	if strings.Contains(frame.Text, "#") {
		t.Errorf("worker label includes an ordinal: %s", frame.Text)
	}
	if bytes.Equal(frame.PNG, noSettings.PNG) {
		t.Error("observed settings did not change the pixel office")
	}
	if len(frame.PNG) > 512<<10 {
		t.Errorf("PNG with model details uses %d bytes", len(frame.PNG))
	}
	if path := os.Getenv("AGENT_CREW_CLAUDE_MODEL_ARTIFACT"); path != "" {
		if err := os.WriteFile(path, frame.PNG, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildFrameOmitsUnavailableAndHiddenSettings(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "model-only", Role: "reviewer", Status: replay.Started},
		{ID: "effort-only", Role: "architect", Status: replay.Completed},
		{ID: "not-reported", Role: "verifier", Status: replay.Started},
		{ID: "hidden-role", Role: "unrecognized", Status: replay.Started},
		{ID: "hidden-status", Role: "lookup", Status: replay.Conflicting},
	})
	reader.view.Observed = map[string]recording.ModelObservation{
		"model-only":    {Model: "claude-haiku-4-5-20251001"},
		"effort-only":   {Effort: "high"},
		"hidden-role":   {Model: "claude-opus-5-6", Effort: "xhigh"},
		"hidden-status": {Model: "claude-sonnet-4-6"},
	}
	frame := buildOfficeFixture(t, reader)
	requireOfficeDesks(t, frame, []string{
		"Reviewer: Started · Agent started",
		"  Haiku 4.5-20251001",
		"Architect: Completed · Agent completed",
		"  Effort high",
		"Verifier: Started · Agent started",
	})
	for _, unwanted := range []string{"unknown", "Opus", "Sonnet", "Lookup", "Preset", "xhigh"} {
		if strings.Contains(frame.Text, unwanted) {
			t.Errorf("frame included %q for a hidden worker or missing setting:\n%s", unwanted, frame.Text)
		}
	}
	delete(reader.view.Observed, "hidden-role")
	delete(reader.view.Observed, "hidden-status")
	withoutHidden := buildOfficeFixture(t, reader)
	if !bytes.Equal(withoutHidden.PNG, frame.PNG) || withoutHidden.Text != frame.Text {
		t.Error("settings for hidden workers changed the office")
	}
}

func TestBuildFrameBoardTextFollowsGlass(t *testing.T) {
	for _, tc := range []struct {
		name     string
		activity recording.Activity
		label    string
		scale    int
	}{
		{"large label", recording.Activity{Kind: string(recording.Complete), Actor: "coder"}, "Agent completed", 2},
		{"long label", recording.Activity{Kind: string(recording.Dispatch), Target: "coder"}, "Assignment dispatched", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := claudeOfficeFixture([]replay.Agent{{ID: "coder", Role: "coder", Status: replay.Started}})
			reader.view.Activity = append(reader.view.Activity, tc.activity)
			frame := buildOfficeFixture(t, reader)
			if !strings.Contains(frame.Text, "Last activity: "+tc.label) {
				t.Fatalf("missing board text in compact frame: %s", frame.Text)
			}
			pixels, err := png.Decode(bytes.NewReader(frame.PNG))
			if err != nil {
				t.Fatal(err)
			}
			requireBoardLettering(t, pixels, "Last activity", 60, 2, shade(0xa3e9f3))
			requireBoardLettering(t, pixels, tc.label, 79, tc.scale, shade(0xf0f1fa))
		})
	}
}

func TestBuildFrameShowsCoordinatorPlan(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{{ID: "coder", Role: "coder", Status: replay.Started}})
	base := buildOfficeFixture(t, reader)
	reader.view.Plan = &recording.Plan{Revision: 2, Steps: []recording.PlanStep{
		{Title: "Read rapport café", Status: "completed"},
		{Title: "調査 **レビュー** 🐙", Status: "in_progress"},
		{Title: "Check [work] (locally)", Status: "blocked"},
		{Title: "Write the summary", Status: "pending"},
		{Title: "Archive drafts", Status: "skipped"},
	}}
	frame := buildOfficeFixture(t, reader)
	wire, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Plan *struct {
			Progress string
			Current  string
			Next     string
			Steps    []string
		}
	}
	if err := json.Unmarshal(wire, &envelope); err != nil || envelope.Plan == nil {
		t.Fatalf("no safe Coordinator plan in the frame (error %v)", err)
	}
	plan := envelope.Plan
	if plan.Progress != "Coordinator plan · 1/5 completed" || plan.Current != "Current: 調査 **レビュー** 🐙" || plan.Next != "Next: Write the summary" {
		t.Errorf("unexpected Coordinator plan summary: %+v", plan)
	}
	wantSteps := []string{"1. Completed · Read rapport café", "2. In progress · 調査 **レビュー** 🐙", "3. Blocked · Check [work] (locally)", "4. Pending · Write the summary", "5. Skipped · Archive drafts"}
	if !slices.Equal(plan.Steps, wantSteps) {
		t.Errorf("shown steps = %q, want ordered plain text %q", plan.Steps, wantSteps)
	}
	if frame.Text != base.Text {
		t.Error("the full plan was added to the room's activity text")
	}
	before, after := decodeOfficePNG(t, base), decodeOfficePNG(t, frame)
	changed := requireOfficeChangesWithin(t, before, after, planBoardRegion)[0]
	if changed < 80 {
		t.Errorf("no readable progress painted inside the plan board, changed %d pixels", changed)
	}
	if path := os.Getenv("AGENT_CREW_CLAUDE_PLAN_ARTIFACT"); path != "" {
		if err := os.WriteFile(path, frame.PNG, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildFrameBoundsAndClearsCoordinatorPlan(t *testing.T) {
	reader := claudeOfficeFixture(nil)
	base := buildOfficeFixture(t, reader)
	long := strings.Repeat("際", 80)
	longPlan := &recording.Plan{Revision: 1, Steps: make([]recording.PlanStep, 12)}
	for i := range longPlan.Steps {
		longPlan.Steps[i] = recording.PlanStep{Title: long, Status: "pending"}
	}
	reader.view.Plan = longPlan
	wire, err := json.Marshal(buildOfficeFixture(t, reader))
	if err != nil || strings.Count(string(wire), long) != 13 || !bytes.Contains(wire, []byte("0/12 completed")) {
		t.Errorf("complete Unicode titles and progress should be available in the expanded plan (error %v)", err)
	}
	if bytes.Contains(wire, []byte(`"current"`)) {
		t.Error("a plan with only pending steps claimed a current step")
	}
	for i := range longPlan.Steps {
		longPlan.Steps[i].Status = "completed"
	}
	finished := buildOfficeFixture(t, reader)
	if requireOfficeChangesWithin(t, decodeOfficePNG(t, base), decodeOfficePNG(t, finished), planBoardRegion)[0] < 80 {
		t.Error("maximum progress did not fit inside the plan board")
	}
	for _, plan := range []*recording.Plan{
		nil,
		{Revision: 0, Steps: []recording.PlanStep{{Title: "Unsafe revision", Status: "pending"}}},
		{Revision: 1, Steps: []recording.PlanStep{{Title: "Unsafe\x1b[31m title", Status: "pending"}}},
		{Revision: 1, Steps: []recording.PlanStep{{Title: "Unsafe\u202e title", Status: "pending"}}},
		{Revision: 1, Steps: []recording.PlanStep{{Title: "Unsafe\n title", Status: "pending"}}},
		{Revision: 1, Steps: []recording.PlanStep{{Title: long + "長", Status: "pending"}}},
		{Revision: 1, Steps: []recording.PlanStep{{Title: "Valid words", Status: "mystery"}}},
	} {
		reader.view.Plan = plan
		frame := buildOfficeFixture(t, reader)
		wire, err := json.Marshal(frame)
		if err != nil || bytes.Contains(wire, []byte(`"plan"`)) || !bytes.Equal(frame.PNG, base.PNG) || frame.Text != base.Text {
			t.Error("an absent or unsafe plan changed the room or returned step data")
		}
	}
}

func claudeOfficeFixture(workers []replay.Agent) *frameReader {
	session := recording.Summary{ID: "claude-office-fixture", Client: recording.Claude}
	view := recording.View{Session: session, Snapshot: replay.Snapshot{Agents: workers}}
	for _, worker := range workers {
		kind := recording.Start
		if worker.Status == replay.Completed {
			kind = recording.Complete
		}
		view.Activity = append(view.Activity, recording.Activity{Kind: string(kind), Actor: worker.ID})
	}
	return &frameReader{sessions: []recording.Summary{session}, view: view}
}

func buildOfficeFixture(t *testing.T, reader *frameReader) Frame {
	t.Helper()
	frame, _, err := BuildFrame(context.Background(), reader, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return *frame
}

func requireOfficeDesks(t *testing.T, frame Frame, want []string) {
	t.Helper()
	expected := "Session desk · Coordinator identity not recorded\n" + strings.Join(want, "\n")
	lines := strings.Split(frame.Text, "\n")
	if len(lines) <= len(want) || strings.Join(lines[:len(want)+1], "\n") != expected {
		t.Errorf("unexpected desks:\n%s\nWant desks:\n%s", frame.Text, expected)
	}
}

func TestEveryStatusReachesWireAndFrame(t *testing.T) {
	app, err := os.ReadFile("../viewer/web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		status      replay.Status
		wire, label string
	}{
		{replay.Started, "started", "Started"},
		{replay.Stopped, "stopped", "Stopped"},
		{replay.Completed, "completed", "Completed"},
		{replay.Interrupted, "interrupted", "Interrupted"},
		{replay.EndNotObserved, "end_not_observed", "End not observed"},
	} {
		reader := claudeOfficeFixture([]replay.Agent{{ID: "worker", Role: "coder", Status: tc.status, StartObserved: true}})
		visible := buildOfficeFixture(t, reader)
		reader.view.Activity = append(reader.view.Activity,
			recording.Activity{Kind: string(recording.Active), Actor: "worker"}, recording.Activity{Kind: string(recording.ModelUsage)})
		wire, err := viewer.AppViewBounded(context.Background(), reader, reader.view.Session.ID, nil, func(any) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(wire)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(encoded), `"status":"`+tc.wire+`"`) || strings.Contains(string(encoded), `"kind":"active"`) {
			t.Errorf("wire view of %q = %s", tc.wire, encoded)
		}
		frame := buildOfficeFixture(t, reader)
		if !strings.Contains(frame.Text, "Coder: "+tc.label) {
			t.Errorf("frame text for %q = %q", tc.wire, frame.Text)
		}
		if frame.Text != visible.Text || !bytes.Equal(frame.PNG, visible.PNG) {
			t.Errorf("hidden rows changed the frame for %q", tc.wire)
		}
		if !strings.Contains(string(app), `["`+tc.wire+`", "`+tc.label+`"]`) || strings.Count(string(app), `"`+tc.wire+`"`) < 3 {
			t.Errorf("browser office does not name, show and count %q", tc.wire)
		}
	}
}

func TestBuildFrameNamesInterruptions(t *testing.T) {
	reader := claudeOfficeFixture([]replay.Agent{
		{ID: "caller", Role: "architect", Status: replay.Started, StartObserved: true},
		{ID: "worker", Role: "coder", Status: replay.Interrupted, StartObserved: true},
	})
	reader.view.Activity = []recording.Activity{{Kind: string(recording.Interrupted), Actor: "caller", Target: "worker"}}
	frame := buildOfficeFixture(t, reader)
	for _, want := range []string{"Architect: Started · Interrupt sent", "Coder: Interrupted · Interrupt received", "Last activity: Agent interrupted"} {
		if !strings.Contains(frame.Text, want) {
			t.Errorf("frame text %q does not contain %q", frame.Text, want)
		}
	}
}

func TestBuildFrameDimsWorkersThatEndedWithoutAResult(t *testing.T) {
	for _, status := range []replay.Status{replay.Interrupted, replay.EndNotObserved, replay.Started} {
		reader := claudeOfficeFixture([]replay.Agent{{ID: "worker", Role: "coder", Status: status, StartObserved: true}})
		seat := newStation(viewer.OfficeSeatLocations()[0], "Coder", statusLabel(status))
		border := color.RGBAModel.Convert(decodeOfficePNG(t, buildOfficeFixture(t, reader)).At(seat.tag.Min.X, seat.tag.Min.Y))
		if active := border == shade(0xa3e9f3); active != (status == replay.Started) {
			t.Errorf("desk of a worker with status %q has the active color: %t", statusLabel(status), active)
		}
	}
}
