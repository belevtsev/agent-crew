package claudemod

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/belevtsev/agent-crew/visualizer/internal/viewer"
)

const (
	roomWidth  = 768
	roomHeight = 432
)

type station struct {
	point image.Point
	tag   image.Rectangle
}

const spriteHeight = 52

func newStation(position [2]int, label, status string) station {
	point := image.Pt(position[0]*roomWidth/1000, position[1]*roomHeight/1000)
	width := max(len(label)*8, len(status)*4) + 14
	return station{point: point, tag: image.Rect(point.X-width/2, point.Y+9, point.X+width/2, point.Y+35)}
}

func (seat station) characterTop() int { return seat.tag.Min.Y - 1 - spriteHeight }

func (seat station) occupiedAreas() [2]image.Rectangle {
	const maxSpriteHalfWidth = 26
	character := image.Rect(seat.point.X-maxSpriteHalfWidth, seat.characterTop(), seat.point.X+maxSpriteHalfWidth, seat.tag.Min.Y-1)
	return [2]image.Rectangle{character, seat.tag.Union(seat.tag.Add(image.Pt(2, 3)))}
}

func officeRoom() (*image.RGBA, error) {
	source, err := png.Decode(bytes.NewReader(viewer.OfficeArtwork()))
	if err != nil {
		return nil, errors.New("cannot load the Agent Crew office artwork")
	}
	room := image.NewRGBA(image.Rect(0, 0, roomWidth, roomHeight))
	resize(room, source, room.Bounds())
	return room, nil
}

func resize(dst draw.Image, src image.Image, target image.Rectangle) {
	source := src.Bounds()
	for y := target.Min.Y; y < target.Max.Y; y++ {
		for x := target.Min.X; x < target.Max.X; x++ {
			sx := source.Min.X + (x-target.Min.X)*source.Dx()/target.Dx()
			sy := source.Min.Y + (y-target.Min.Y)*source.Dy()/target.Dy()
			pixel := src.At(sx, sy)
			_, _, _, alpha := pixel.RGBA()
			if alpha != 0 {
				dst.Set(x, y, pixel)
			}
		}
	}
}

func paintStation(room *image.RGBA, seat station, sprite viewer.OfficeSprite, title, subtitle string, accent color.RGBA) error {
	canvas, err := rasterSprite(sprite)
	if err != nil {
		return err
	}
	spriteWidth := sprite.Width * spriteHeight / sprite.Height
	bottom := seat.tag.Min.Y - 1
	resize(room, canvas, image.Rect(seat.point.X-spriteWidth/2, bottom-spriteHeight, seat.point.X+spriteWidth/2, bottom))

	fill(room, seat.tag.Add(image.Pt(2, 3)), shade(0x101227))
	fill(room, seat.tag, accent)
	fill(room, seat.tag.Inset(2), shade(0x171b32))
	lettering(room, seat.point.X, seat.tag.Min.Y+4, 2, title, shade(0xf0f1fa))
	lettering(room, seat.point.X, seat.tag.Min.Y+17, 1, subtitle, accent)
	return nil
}

const outcomeChipSize = 10

func paintActivityBadge(room *image.RGBA, seat station, icon, phase string, occupied []image.Rectangle) (image.Rectangle, error) {
	sprite, ok := viewer.OfficeAction(icon)
	if !ok {
		return image.Rectangle{}, errors.New("cannot load an Agent Crew office activity icon")
	}
	canvas, err := rasterSprite(sprite)
	if err != nil {
		return image.Rectangle{}, err
	}
	withOutcome := phase == "result" || phase == "failure"
	box, footprint := placeActivityBadge(room.Bounds(), seat, canvas.Bounds().Size().Add(image.Pt(2, 2)), withOutcome, occupied)
	if box.Empty() {
		return image.Rectangle{}, nil
	}
	fill(room, box, shade(0x6f84a5))
	fill(room, box.Inset(1), shade(0x171b32))
	draw.Draw(room, box.Inset(1), canvas, image.Point{}, draw.Over)

	if withOutcome {
		mark, ok := viewer.OfficeAction(phase)
		if !ok {
			return image.Rectangle{}, errors.New("cannot load an Agent Crew office activity result icon")
		}
		mask, err := rasterSprite(mark)
		if err != nil {
			return image.Rectangle{}, err
		}
		min := image.Pt(box.Max.X-1-outcomeChipSize/2, box.Max.Y-outcomeChipSize)
		chip := image.Rectangle{Min: min, Max: min.Add(image.Pt(outcomeChipSize, outcomeChipSize))}
		fill(room, chip, shade(0x171b32))
		draw.Draw(room, chip, mask, image.Pt((mark.Width-outcomeChipSize)/2, (mark.Height-outcomeChipSize)/2), draw.Over)
	}
	return footprint, nil
}

func placeActivityBadge(room image.Rectangle, seat station, size image.Point, withOutcome bool, occupied []image.Rectangle) (image.Rectangle, image.Rectangle) {
	bottom := seat.characterTop() - 2
	anchor := image.Pt(seat.point.X-size.X/2, bottom-size.Y)
	// Keep the badge above the head when possible. A lower worker can sit
	// just beneath an expanded nameplate, so try alongside the head as well.
	for _, dy := range [...]int{0, 4, 8, 12, 16, 20, 24, 28, 32} {
		for _, dx := range [...]int{0, -8, 8, -16, 16, -24, 24, -32, 32, -40, 40} {
			start := anchor.Add(image.Pt(dx, dy))
			box := image.Rectangle{Min: start, Max: start.Add(size)}
			footprint := box
			if withOutcome {
				footprint.Max.X += outcomeChipSize/2 - 1
			}
			if footprint.In(room) && !slices.ContainsFunc(occupied, footprint.Overlaps) {
				return box, footprint
			}
		}
	}
	return image.Rectangle{}, image.Rectangle{}
}

func rasterSprite(sprite viewer.OfficeSprite) (*image.RGBA, error) {
	if sprite.Width < 1 || sprite.Height < 1 || sprite.Width > 32 || sprite.Height > 32 {
		return nil, errors.New("invalid Agent Crew office sprite dimensions")
	}
	canvas := image.NewRGBA(image.Rect(0, 0, sprite.Width, sprite.Height))
	for _, layer := range sprite.Paths {
		value, err := strconv.ParseUint(strings.TrimPrefix(layer.Fill, "#"), 16, 24)
		if err != nil {
			return nil, errors.New("invalid Agent Crew office sprite color")
		}
		polygons, err := pixelPath(layer.D)
		if err != nil {
			return nil, err
		}
		for y := 0; y < sprite.Height; y++ {
			for x := 0; x < sprite.Width; x++ {
				if insidePath(polygons, x, y) {
					canvas.SetRGBA(x, y, shade(uint32(value)))
				}
			}
		}
	}
	return canvas, nil
}

// pixelPath reads the closed polygons used by the embedded pixel artwork.
// Coordinates are small integers and the original layers use straight edges.
func pixelPath(path string) ([][]image.Point, error) {
	var polygons [][]image.Point
	var polygon []image.Point
	var point image.Point
	var command byte
	for i := 0; i < len(path); {
		switch value := path[i]; {
		case value == ' ' || value == ',':
			i++
			continue
		case value >= 'A' && value <= 'Z', value >= 'a' && value <= 'z':
			command = value
			i++
		}
		if command == 'z' || command == 'Z' {
			if len(polygon) < 3 {
				return nil, errors.New("invalid Agent Crew office character path")
			}
			polygons = append(polygons, polygon)
			point = polygon[0]
			polygon = nil
			command = 0
			continue
		}
		a, ok := pathNumber(path, &i)
		if !ok {
			return nil, errors.New("invalid Agent Crew office character point")
		}
		switch command {
		case 'M', 'm', 'L', 'l':
			b, ok := pathNumber(path, &i)
			if !ok {
				return nil, errors.New("invalid Agent Crew office character point")
			}
			if command == 'm' || command == 'l' {
				point = point.Add(image.Pt(a, b))
			} else {
				point = image.Pt(a, b)
			}
			if command == 'M' {
				command = 'L'
			} else if command == 'm' {
				command = 'l'
			}
		case 'h':
			point.X += a
		case 'v':
			point.Y += a
		case 'H':
			point.X = a
		case 'V':
			point.Y = a
		default:
			return nil, errors.New("unsupported Agent Crew office character path")
		}
		polygon = append(polygon, point)
	}
	if len(polygon) != 0 || len(polygons) == 0 {
		return nil, errors.New("invalid Agent Crew office character path")
	}
	return polygons, nil
}

func pathNumber(path string, cursor *int) (int, bool) {
	i := *cursor
	for i < len(path) && (path[i] == ' ' || path[i] == ',') {
		i++
	}
	start := i
	if i < len(path) && path[i] == '-' {
		i++
	}
	for i < len(path) && path[i] >= '0' && path[i] <= '9' {
		i++
	}
	*cursor = i
	value, err := strconv.Atoi(path[start:i])
	return value, err == nil
}

func insidePath(polygons [][]image.Point, x, y int) bool {
	winding := 0
	// Double coordinates to test the center of each pixel using integers.
	x, y = x*2+1, y*2+1
	for _, polygon := range polygons {
		from := polygon[len(polygon)-1]
		for _, to := range polygon {
			cross := (to.X-from.X)*(y-2*from.Y) - (to.Y-from.Y)*(x-2*from.X)
			if 2*from.Y <= y && 2*to.Y > y && cross > 0 {
				winding++
			}
			if 2*from.Y > y && 2*to.Y <= y && cross < 0 {
				winding--
			}
			from = to
		}
	}
	return winding != 0
}

func shade(value uint32) color.RGBA {
	return color.RGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

func fill(room *image.RGBA, rect image.Rectangle, value color.RGBA) {
	draw.Draw(room, rect, image.NewUniform(value), image.Point{}, draw.Src)
}

var glyphs = map[rune][5]uint8{
	'A': {2, 5, 7, 5, 5}, 'B': {6, 5, 6, 5, 6}, 'C': {7, 4, 4, 4, 7},
	'D': {6, 5, 5, 5, 6}, 'E': {7, 4, 6, 4, 7}, 'F': {7, 4, 6, 4, 4},
	'G': {7, 4, 5, 5, 7}, 'H': {5, 5, 7, 5, 5}, 'I': {7, 2, 2, 2, 7},
	'J': {1, 1, 1, 5, 7}, 'K': {5, 5, 6, 5, 5}, 'L': {4, 4, 4, 4, 7},
	'M': {5, 7, 7, 5, 5}, 'N': {5, 7, 7, 7, 5}, 'O': {7, 5, 5, 5, 7},
	'P': {7, 5, 7, 4, 4}, 'Q': {7, 5, 5, 7, 1}, 'R': {6, 5, 6, 5, 5},
	'S': {7, 4, 7, 1, 7}, 'T': {7, 2, 2, 2, 2}, 'U': {5, 5, 5, 5, 7},
	'V': {5, 5, 5, 5, 2}, 'W': {5, 5, 7, 7, 5}, 'X': {5, 5, 2, 5, 5},
	'Y': {5, 5, 2, 2, 2}, 'Z': {7, 1, 2, 4, 7},
	'0': {7, 5, 5, 5, 7}, '1': {2, 6, 2, 2, 7}, '2': {7, 1, 7, 4, 7},
	'3': {7, 1, 7, 1, 7}, '4': {5, 5, 7, 1, 1}, '5': {7, 4, 7, 1, 7},
	'6': {7, 4, 7, 5, 7}, '7': {7, 1, 2, 2, 2}, '8': {7, 5, 7, 5, 7},
	'9': {7, 5, 7, 1, 7}, '-': {0, 0, 7, 0, 0}, '.': {0, 0, 0, 0, 2},
	'_': {0, 0, 0, 0, 7}, '/': {1, 1, 2, 4, 4},
}

func lettering(room *image.RGBA, center, y, scale int, label string, ink color.RGBA) {
	drawLettering(room, center, y, scale, label, ink, 0)
}

func boardLettering(room *image.RGBA, y, scale int, label string, ink color.RGBA) {
	const boardCenter = 449
	const boardAngle = 1.5 * math.Pi / 180
	drawLettering(room, boardCenter, y, scale, label, ink, math.Tan(boardAngle))
}

func paintPlanBoard(room *image.RGBA, progress string) {
	const center = 608
	const angle = 4 * math.Pi / 180
	ink := shade(0x2d2145)
	slope := math.Tan(angle)
	drawLettering(room, center, 69, 2, "Plan", ink, slope)
	drawLettering(room, center, 87, 2, progress, ink, slope)
	drawLettering(room, center, 102, 1, "Done", ink, slope)
}

func drawLettering(room *image.RGBA, center, y, scale int, label string, ink color.RGBA, slope float64) {
	x := center - len(label)*2*scale
	for _, letter := range strings.ToUpper(label) {
		// Step the whole glyph so its pixels stay upright and sharp.
		glyphCenter := float64(x-center) + 1.5*float64(scale)
		glyphY := y + int(math.Round(glyphCenter*slope))
		for row, bits := range glyphs[letter] {
			for col := 0; col < 3; col++ {
				if bits&(4>>col) != 0 {
					p := image.Pt(x+col*scale, glyphY+row*scale)
					fill(room, image.Rectangle{Min: p, Max: p.Add(image.Pt(scale, scale))}, ink)
				}
			}
		}
		x += 4 * scale
	}
}
