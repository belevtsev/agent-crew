package claudemod

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/replay"
	"github.com/belevtsev/agent-crew/visualizer/internal/viewer"
)

func requireBoardLettering(t *testing.T, actual image.Image, label string, baseline, scale int, ink color.RGBA) {
	t.Helper()
	const center = 449
	flat := image.NewRGBA(actual.Bounds())
	lettering(flat, center, baseline, scale, label, ink)

	// Compare whole glyphs to the flat font, shifting their rows as a block
	// to follow the board. Check the gaps too, where some shifted strokes land.
	start := center - len(label)*2*scale
	var mismatches int
	for i := range label {
		left := start + i*4*scale
		glyphCenter := float64(left) + 1.5*float64(scale)
		offset := int(math.Round((glyphCenter - center) * math.Tan(math.Pi/120)))
		for x := left; x < left+4*scale; x++ {
			for y := baseline - 3; y < baseline+5*scale+3; y++ {
				wantInk := flat.RGBAAt(x, y-offset) == ink
				gotInk := color.RGBAModel.Convert(actual.At(x, y)) == ink
				if gotInk != wantInk {
					mismatches++
				}
			}
		}
	}
	if mismatches > 0 {
		t.Errorf("%q at scale %d differs from the upright, sloped board lettering at %d pixels", label, scale, mismatches)
	}
}

func TestPixelPathImplicitLines(t *testing.T) {
	paths, err := pixelPath("M1 1l3 3 3-3v7H1z")
	if err != nil {
		t.Fatal(err)
	}
	if !insidePath(paths, 1, 7) || insidePath(paths, 3, 1) {
		t.Fatal("expected the original polygon's rectangle below the notch")
	}
}

func TestOfficeRendersEveryApprovedCharacter(t *testing.T) {
	room := image.NewRGBA(image.Rect(0, 0, roomWidth, roomHeight))
	location := viewer.OfficeCoordinatorLocation()
	seat := newStation(location, "Role", "Started")
	for role := range roleLabels {
		sprite, available := viewer.OfficeCharacter(role, 1)
		if !available {
			t.Errorf("shared artwork has no sprite for %q", role)
			continue
		}
		if err := paintStation(room, seat, sprite, "Role", "Started", shade(0xa3e9f3)); err != nil {
			t.Errorf("render %s: %v", role, err)
		}
	}
	if err := paintStation(room, seat, viewer.OfficeCoordinator(), "Coordinator", "Identity not recorded", shade(0xf7c879)); err != nil {
		t.Error(err)
	}
}

func TestLetteringRendersModelVersions(t *testing.T) {
	const label = "0123456789-._"
	room := image.NewRGBA(image.Rect(0, 0, len(label)*4, 5))
	lettering(room, room.Bounds().Dx()/2, 0, 1, label, shade(0xf0f1fa))
	for i, letter := range label {
		var drawn bool
		for y := 0; y < room.Bounds().Dy(); y++ {
			for x := i * 4; x < i*4+3; x++ {
				drawn = drawn || room.RGBAAt(x, y).A != 0
			}
		}
		if !drawn {
			t.Errorf("model character %q disappeared from pixel lettering", letter)
		}
	}
}

func TestDatedModelFitsPixelDeskAtReadableScale(t *testing.T) {
	worker := officeWorker{Agent: replay.Agent{Role: "context_explorer", Status: replay.Started}}
	card := newWorkerCard(viewer.OfficeSeatLocations()[4], worker, recording.AgentSettings{
		Model: "claude-haiku-4-5-20251001", Effort: "medium", EffortPreset: true,
	})
	if len(card.notes) != 2 {
		t.Fatalf("got %d pixel labels, want model and effort", len(card.notes))
	}
	want := []string{"Haiku 4.5-20251001", "Preset medium"}
	for i, note := range card.notes {
		if note.label != want[i] || note.scale < 2 {
			t.Errorf("pixel label %q at scale %d, want %q at readable scale", note.label, note.scale, want[i])
		}
		if len(note.label)*4*note.scale+14 > card.seat.tag.Dx() || note.y+5*note.scale > card.seat.tag.Max.Y {
			t.Errorf("%q does not fit in %v", note.label, card.seat.tag)
		}
	}
	if !card.seat.tag.In(image.Rect(0, 0, roomWidth, roomHeight)) {
		t.Errorf("dated model card extends outside the room: %v", card.seat.tag)
	}
}
