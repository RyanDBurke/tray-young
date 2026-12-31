package tray

import (
	"image"
	"image/color"
	"strings"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// Sizes in a tile at 100% scaling, in pixels.
const (
	tilePad       = 8 // left and right
	tileRadius    = 5
	tileLine      = 1  // around it
	sideHeight    = 19 // a team's line
	statusHeight  = 17 // the status, and the network
	lineGap       = 2  // between two lines
	chipWidth     = 34 // a team's color
	chipHeight    = 17
	chipRadius    = 3
	chipLine      = 1 // around it
	scoreGap      = 6 // before the score and the arrow
	scoreDigits   = 3
	arrowWidth    = 6
	arrowHeight   = 8
	starSize      = 14 // its width
	starLine      = 1  // around it, if it has an outline
	starGap       = 2  // the least between the teams and the star
	buttonRadius  = 6
	litRadius     = 4 // of the line inside a lit button, and of other small boxes
	networkMargin = 2 // the least between a network and what's left of it
	gearSize      = 16
	dotSize       = 7 // for an update
	dotRing       = 2 // around it, so that it stands out from the gear
	dotInset      = 2 // from the gear's corner to its middle
)

// palette is the popup's colors.
type palette struct {
	back, text, dim color.NRGBA
	fill            color.NRGBA // of a live game, and of buttons
	upcoming        color.NRGBA // of an upcoming game
	over            color.NRGBA // of one that's over, which is fainter
	quit            color.NRGBA // the text of Quit app, and of Quit in its question
	veil            color.NRGBA // over the menu while a box is on top of it
	starLine        color.NRGBA // around the star, which is yellow and hard to see on white
	chipLine        color.NRGBA // so that a black team shows on a dark popup
	glow            color.NRGBA // around the current size's basketball
	buttonLine      color.NRGBA // around a button that's hard to see on white
	good            color.NRGBA // the title of a screen that says it worked
	panel           color.NRGBA // behind where to find the app
	dot             color.NRGBA // for an update
}

var (
	darkPalette = palette{
		back: hex(0x12161C), text: hex(0xFFFFFF), dim: hex(0xA3ACB8),
		fill: hex(0x232A34), upcoming: hex(0x5F6B7C), over: hex(0x343D4A), quit: hex(0xFF7B72), chipLine: color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x66},
		glow: hex(0xFFDC85), veil: color.NRGBA{A: 0x99}, good: hex(0x4ADE80), panel: hex(0x2C3542),
		dot: hex(0xFF8A3D),
	}
	lightPalette = palette{
		back: hex(0xFFFFFF), text: hex(0x12161C), dim: hex(0x5A6370),
		fill: hex(0xE9EDF2), upcoming: hex(0x8A94A2), over: hex(0xCBD2DB), quit: hex(0xC62828), chipLine: color.NRGBA{A: 0x40},
		starLine: hex(0x12161C), glow: hex(0xFFC53D), veil: color.NRGBA{A: 0x73}, good: hex(0x15803D), panel: hex(0xDCE2EA),
		buttonLine: hex(0x8A94A2), dot: hex(0xD9480F),
	}

	black, white = hex(0x000000), hex(0xFFFFFF)
)

// outlineOf is the color around a kind of tile. Whose game it is makes no
// difference, so that only live games have the clearest one.
func (p palette) outlineOf(kind tileKind) color.NRGBA {
	switch kind {
	case liveTile:
		return p.text
	case upcomingTile:
		return p.upcoming
	}
	return p.over
}

func hex(c uint32) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 0xFF}
}

// painter draws the popup.
type painter struct {
	win.Canvas
	palette
	fonts  fonts
	shapes shapes
	star   *image.NRGBA
	dpi    int
}

func (p painter) scale(size int) int { return scale(size, p.dpi) }

// draw draws the whole popup, with one day chosen in the day selector. dot is whether
// the gear has the dot for an update.
func (p painter) draw(v view, l layout, chosen whichDay, dot bool) {
	p.Fill(p.back)

	message := l.message
	message.Min.X += p.scale(messagePad)
	p.write(p.fonts.small, message, 0, v.message, p.text)
	p.write(p.fonts.notice, l.empty, 1, v.empty, p.text)
	for i, t := range v.tiles {
		p.tile(t, l.tiles[i])
	}

	for day, box := range l.days {
		if whichDay(day) == chosen {
			p.mainButton(dayNames[day], box, false)
		} else {
			p.sideButton(dayNames[day], box, p.text, false)
		}
	}
	p.plate(l.gear)
	gear := image.Pt(p.scale(gearSize), p.scale(gearSize))
	at := textIn(l.gear, gear, 1)
	p.shape(image.Rectangle{Min: at, Max: at.Add(gear)}, gearShape, p.text)
	if dot {
		p.dotAt(image.Pt(at.X+gear.X-p.scale(dotInset), at.Y+p.scale(dotInset)))
	}
}

// dotAt draws the dot for an update on a button, with its middle at a point.
func (p painter) dotAt(middle image.Point) {
	size, ring := p.scale(dotSize), p.scale(dotRing)
	at := middle.Sub(image.Pt(size/2, size/2))
	box := image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))}
	p.shapeOf(box.Inset(-ring), shape{kind: boxShape, radius: size/2 + ring}, p.fill)
	p.shapeOf(box, shape{kind: boxShape, radius: size / 2}, p.dot)
}

func (p painter) tile(t tile, box image.Rectangle) {
	if t.more != "" {
		p.write(p.fonts.small, box, 1, t.more, p.dim)
		return
	}
	if t.kind == liveTile {
		p.box(box, tileRadius, p.fill)
	}
	p.outline(box, tileRadius, tileLine, p.outlineOf(t.kind))

	inside := box
	inside.Min.X += p.scale(tilePad)
	inside.Max.X -= p.scale(tilePad)
	end := 0 // of what's at the left
	for i, line := range p.lines(inside, 2, sideHeight) {
		end = p.side(t.sides[i], line)
	}
	if !t.mine {
		p.status(t, inside, end)
		return
	}
	start := p.status(t, inside, end+p.scale(starGap)+p.star.Rect.Dx())
	if wide := p.scale(popupWidth) / 2; box.Dx() > wide {
		end, start = box.Min.X, box.Max.X
	}
	// In the middle of the tile, or of what's empty in a narrow one.
	free := image.Rect(end, box.Min.Y, start, box.Max.Y)
	p.drawStar(textIn(free, p.star.Rect.Size(), 1))
}

// drawStar draws the star with its top left corner at a point.
func (p painter) drawStar(at image.Point) {
	if p.starLine.A > 0 {
		// The same shape, moved a little each way, shows around the edges.
		mask := image.NewAlpha(p.star.Rect)
		for i := range mask.Pix {
			mask.Pix[i] = p.star.Pix[i*4+3]
		}
		line := p.scale(starLine)
		for y := -line; y <= line; y += line {
			for x := -line; x <= line; x += line {
				p.Shape(at.Add(image.Pt(x, y)), mask, p.starLine)
			}
		}
	}
	p.Image(at, p.star)
}

// lines returns some lines in a box, in the middle of its height.
func (p painter) lines(box image.Rectangle, count, height int) []image.Rectangle {
	high, gap := p.scale(height), p.scale(lineGap)
	y := box.Min.Y + (box.Dy()-count*high-(count-1)*gap)/2
	lines := make([]image.Rectangle, count)
	for i := range lines {
		lines[i] = image.Rect(box.Min.X, y, box.Max.X, y+high)
		y += high + gap
	}
	return lines
}

// side draws a team and its score, and returns where they end.
func (p painter) side(s side, line image.Rectangle) (end int) {
	col := p.text
	if s.dim {
		col = p.dim
	}
	chip := line
	chip.Max.X = chip.Min.X + p.scale(chipWidth)
	chip.Min.Y += (line.Dy() - p.scale(chipHeight)) / 2
	chip.Max.Y = chip.Min.Y + p.scale(chipHeight)
	p.chip(s.team, chip, col)
	if s.score == "" {
		return chip.Max.X
	}

	// The digits are written one by one, because the font's aren't all as wide
	// and the scores would move sideways as they change.
	x := chip.Max.X + p.scale(scoreGap) + scoreDigits*p.fonts.digit
	end = x + p.scale(scoreGap) + p.scale(arrowWidth)
	for i, digit := range s.score {
		at := line
		at.Min.X = x - (len(s.score)-i)*p.fonts.digit
		at.Max.X = at.Min.X + p.fonts.digit
		p.write(p.fonts.score, at, 1, string(digit), col)
	}
	if s.leads {
		top := line.Min.Y + (line.Dy()-p.scale(arrowHeight))/2
		p.shape(image.Rect(end-p.scale(arrowWidth), top, end, top+p.scale(arrowHeight)), arrowShape, p.text)
	}
	return end
}

// chip writes a team's abbreviation on its color. A team without one, such as an
// All-Star team, is only written.
func (p painter) chip(abbr string, box image.Rectangle, col color.NRGBA) {
	team, ok := games.FindTeam(abbr)
	if !ok {
		p.write(p.fonts.small, box, 1, abbr, col)
		return
	}
	line := p.scale(chipLine)
	p.shapeOf(box.Inset(-line), shape{kind: outlineShape, radius: p.scale(chipRadius) + line, line: line}, p.chipLine)
	p.box(box, chipRadius, team.Color)
	col = white
	if team.BlackText {
		col = black
	}
	p.write(p.fonts.small, box, 1, abbr, col)
}

// status writes the clock and so on at the right of a tile, above the network if
// there is one, and returns where they start. What's at the left ends at leftEnd.
func (p painter) status(t tile, inside image.Rectangle, leftEnd int) (start int) {
	network := t.network
	if room := inside.Max.X - leftEnd - p.scale(networkMargin); p.TextSize(p.fonts.small, network).X > room {
		network, _, _ = strings.Cut(network, "/") // only the first one
	}
	count := 1
	if network != "" {
		count = 2
	}
	lines := p.lines(inside, count, statusHeight)

	start = inside.Max.X - p.TextSize(p.fonts.small, t.status).X
	col := p.text
	if t.kind == overTile {
		col = p.dim
	}
	p.write(p.fonts.small, lines[0], 2, t.status, col)
	if network != "" {
		p.write(p.fonts.small, lines[1], 2, network, p.dim)
		start = min(start, inside.Max.X-p.TextSize(p.fonts.small, network).X)
	}
	return start
}

// write writes text in a box; see textIn.
func (p painter) write(f win.Font, box image.Rectangle, across int, text string, col color.NRGBA) {
	p.Text(f, textIn(box, p.TextSize(f, text), across), text, col)
}

// box fills a box with round corners. The radius is at 100% scaling.
func (p painter) box(box image.Rectangle, radius int, col color.NRGBA) {
	p.shapeOf(box, shape{kind: boxShape, radius: p.scale(radius)}, col)
}

// outline draws a line just inside such a box's edge.
func (p painter) outline(box image.Rectangle, radius, line int, col color.NRGBA) {
	p.shapeOf(box, shape{kind: outlineShape, radius: p.scale(radius), line: p.scale(line)}, col)
}

func (p painter) shape(box image.Rectangle, kind shapeKind, col color.NRGBA) {
	p.shapeOf(box, shape{kind: kind}, col)
}

// shapeOf draws a shape as big as a box.
func (p painter) shapeOf(box image.Rectangle, s shape, col color.NRGBA) {
	s.size = box.Size()
	p.Shape(box.Min, p.shapes.mask(s), col)
}
