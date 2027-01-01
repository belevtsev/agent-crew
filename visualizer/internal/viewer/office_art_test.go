package viewer

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSharedOfficeArt(t *testing.T) {
	approved, err := assets.ReadFile("web/office.png")
	if err != nil {
		t.Fatal(err)
	}
	if art := OfficeArtwork(); !bytes.Equal(art, approved) || !strings.Contains(AppHTML(), base64.StdEncoding.EncodeToString(art)) {
		t.Error("native and terminal office must share the byte-exact approved room")
	}
	positions := [][2]int{{188, 510}, {850, 510}, {225, 753}, {782, 751}, {505, 813}}
	if !slices.Equal(OfficeSeatLocations(), positions) {
		t.Errorf("terminal seat locations differ from the original layout: %v", OfficeSeatLocations())
	}
	if OfficeCoordinatorLocation() != [2]int{505, 516} {
		t.Errorf("desktop coordinator location differs from the original layout: %v", OfficeCoordinatorLocation())
	}
	for _, role := range characterRoles[:14] {
		sprite, ok := OfficeCharacter(role, 1)
		if !ok || sprite.Width != 30 || sprite.Height != 32 || len(sprite.Paths) < 8 {
			t.Errorf("original pixel character for %q missing or incomplete: %+v", role, sprite)
		}
	}
	if _, ok := OfficeCharacter("unknown", 1); ok {
		t.Error("unknown role acquired a character")
	}
	architect, _ := OfficeCharacter("architect", 2)
	if len(architect.Paths) < 9 || architect.Paths[1].Fill != "#4e638e" || architect.Paths[3].Fill != "#bf8968" ||
		architect.Paths[8].D != "M3 25h3v4H3zM4 24h1v3H4z" {
		t.Error("role colors, ordinal skin tone or original accessories changed")
	}
	coordinator := OfficeCoordinator()
	if coordinator.Width != 30 || coordinator.Height != 30 || len(coordinator.Paths) != 11 ||
		coordinator.Paths[9].D != "M4 9h3v7H4zM23 9h3v8h-3zM19 17h5v1h-5z" {
		t.Error("coordinator no longer uses the original eleven layers and headset")
	}
}

func TestSharedOfficeActionArt(t *testing.T) {
	var art struct {
		ActionSize [2]int
		Actions    map[string][][2]string
	}
	script := officeDesignScript()
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(script, "const officeDesign = "), ";\n")), &art); err != nil {
		t.Fatal(err)
	}
	if art.ActionSize != [2]int{16, 16} {
		t.Fatalf("action art uses a %v pixel grid, want 16×16", art.ActionSize)
	}
	if !strings.Contains(AppHTML(), script) {
		t.Error("the native app must receive the shared action art")
	}

	// Fill each integer-aligned rectangle to verify distinct, unclipped pixel masks.
	rect := regexp.MustCompile(`^M([0-9]+) ([0-9]+)h([0-9]+)v([0-9]+)H([0-9]+)z`)
	color := regexp.MustCompile(`^#[[:xdigit:]]{6}$`)
	type mask [16][16]bool
	seen := make(map[mask]string)
	for _, name := range []string{"working", "search", "file", "shell", "web", "transfer", "result", "failure"} {
		t.Run(name, func(t *testing.T) {
			var pixels mask
			margin := 1
			minimumArea := 40
			if name == "result" || name == "failure" {
				margin = 4
				minimumArea = 15
			}
			for _, layer := range art.Actions[name] {
				if !color.MatchString(layer[0]) || layer[1] == "" {
					t.Fatalf("invalid layer: %v", layer)
				}
				for path := layer[1]; path != ""; {
					match := rect.FindStringSubmatch(path)
					if match == nil {
						t.Fatalf("invalid pixel rectangle: %q", path)
					}
					var values [5]int
					for i, number := range match[1:] {
						value, err := strconv.Atoi(number)
						if err != nil {
							t.Fatal(err)
						}
						values[i] = value
					}
					x, y, w, h, left := values[0], values[1], values[2], values[3], values[4]
					if x != left || x < margin || y < margin || w < 1 || h < 1 || x+w > 16-margin || y+h > 16-margin {
						t.Fatalf("rectangle %q exceeds the %d pixel margin", match[0], margin)
					}
					for row := y; row < y+h; row++ {
						for col := x; col < x+w; col++ {
							pixels[row][col] = true
						}
					}
					path = path[len(match[0]):]
				}
			}
			area := 0
			for _, row := range pixels {
				for _, painted := range row {
					if painted {
						area++
					}
				}
			}
			if area < minimumArea {
				t.Errorf("action mask paints %d pixels, want at least %d", area, minimumArea)
			}
			if other := seen[pixels]; other != "" {
				t.Errorf("action mask has the same silhouette as %s", other)
			}
			seen[pixels] = name
		})
	}
}

func TestOfficeAction(t *testing.T) {
	sprite, ok := OfficeAction("search")
	if !ok || sprite.Width != 16 || sprite.Height != 16 || len(sprite.Paths) < 2 {
		t.Fatalf("search has no layered 16×16 office action: %+v", sprite)
	}
	first := sprite.Paths[0]
	sprite.Paths[0] = OfficePath{}
	if next, _ := OfficeAction("search"); next.Paths[0] != first {
		t.Error("editing one action sprite changed subsequent lookups")
	}
	if _, ok := OfficeAction("unknown"); ok {
		t.Error("unknown action acquired a sprite")
	}
}
