package viewer

import (
	"encoding/json"
	"slices"
	"sync"
)

// OfficePath describes one filled layer of pixel artwork.
type OfficePath struct{ Fill, D string }

// OfficeSprite contains the intrinsic dimensions and paint order of pixel artwork.
type OfficeSprite struct {
	Width, Height int
	Paths         []OfficePath
}

type officeRole struct {
	Colors [2]string   `json:"colors"`
	Paths  [][2]string `json:"paths"`
}

type officeDesign struct {
	Seats               [][2]int               `json:"seats"`
	CoordinatorLocation [2]int                 `json:"coordinatorLocation"`
	CoordinatorSize     [2]int                 `json:"coordinatorSize"`
	Coordinator         [][2]string            `json:"coordinator"`
	CharacterSize       [2]int                 `json:"characterSize"`
	SkinTones           []string               `json:"skinTones"`
	Base                [][2]string            `json:"base"`
	Roles               map[string]officeRole  `json:"roles"`
	ActionSize          [2]int                 `json:"actionSize"`
	Actions             map[string][][2]string `json:"actions"`
}

var loadOfficeDesign = sync.OnceValue(func() officeDesign {
	var design officeDesign
	if err := json.Unmarshal(officeAsset("characters.json"), &design); err != nil {
		panic(err)
	}
	return design
})

func officeAsset(name string) []byte {
	// These files are declared in the embed directive.
	data, err := assets.ReadFile("web/" + name)
	if err != nil {
		panic(err)
	}
	return data
}

func officeDesignScript() string {
	return "const officeDesign = " + string(officeAsset("characters.json")) + ";\n"
}

// OfficeArtwork returns the embedded PNG of the approved room.
func OfficeArtwork() []byte { return officeAsset("office.png") }

// OfficeCharacter returns the ordered pixel layers for a known role and display ordinal.
func OfficeCharacter(role string, ordinal int) (OfficeSprite, bool) {
	design := loadOfficeDesign()
	character, ok := design.Roles[role]
	if !ok {
		return OfficeSprite{}, false
	}
	paths := make([]OfficePath, 0, len(design.Base)+len(character.Paths))
	for _, pair := range design.Base {
		fill := pair[0]
		switch fill {
		case "coat":
			fill = character.Colors[0]
		case "trim":
			fill = character.Colors[1]
		case "skin":
			fill = design.SkinTones[(max(1, ordinal)-1)%len(design.SkinTones)]
		}
		paths = append(paths, OfficePath{fill, pair[1]})
	}
	for _, pair := range character.Paths {
		paths = append(paths, OfficePath{pair[0], pair[1]})
	}
	return OfficeSprite{design.CharacterSize[0], design.CharacterSize[1], paths}, true
}

// OfficeCoordinator returns the headset character for the session desk.
func OfficeCoordinator() OfficeSprite {
	design := loadOfficeDesign()
	paths := make([]OfficePath, 0, len(design.Coordinator))
	for _, pair := range design.Coordinator {
		paths = append(paths, OfficePath{pair[0], pair[1]})
	}
	return OfficeSprite{design.CoordinatorSize[0], design.CoordinatorSize[1], paths}
}

// OfficeAction returns the ordered pixel layers for a known action or outcome.
func OfficeAction(name string) (OfficeSprite, bool) {
	design := loadOfficeDesign()
	layers, ok := design.Actions[name]
	if !ok {
		return OfficeSprite{}, false
	}
	paths := make([]OfficePath, 0, len(layers))
	for _, layer := range layers {
		paths = append(paths, OfficePath{layer[0], layer[1]})
	}
	return OfficeSprite{design.ActionSize[0], design.ActionSize[1], paths}, true
}

// OfficeSeatLocations returns the ordinary desk centers in thousandths of the room dimensions.
func OfficeSeatLocations() [][2]int { return slices.Clone(loadOfficeDesign().Seats) }

// OfficeCoordinatorLocation returns the desktop session desk center in thousandths of the room dimensions.
func OfficeCoordinatorLocation() [2]int { return loadOfficeDesign().CoordinatorLocation }
