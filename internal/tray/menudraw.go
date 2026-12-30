package tray

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/RyanDBurke/tray-young/internal/games"
)

// Sizes in the menu at 100% scaling, in pixels.
const (
	mineLine     = 2  // around the user's teams
	rowPad       = 10 // left and right in the Start with Windows row
	switchWidth  = 30
	switchHeight = 16
	switchPad    = 3 // around its knob
	buttonInset  = 2 // from a button's edge to the line around a lit one's text
	glowReach    = 8 // how far the current size's glow goes, if the row has room

	fadedAlpha = 0xA6 // how much a team that can't be picked fades
	dullAlpha  = 0x99 // and the basketball of a size that isn't the current one
)

// menu draws the whole menu. teams are the user's, starts is whether the app starts
// with Windows, size is the current size, balls has a basketball for each size shown, and
// lit is the item that the mouse or the keyboard is on.
func (p painter) menu(l menuLayout, teams []string, starts bool, size int, balls []*image.NRGBA, lit menuItem) {
	p.Fill(p.back)

	p.write(p.fonts.notice, l.head, 0, "My teams", p.text)
	if lit >= 0 && lit < teamCount {
		p.write(p.fonts.day, l.head, 2, games.Teams[lit].Name, p.text)
	} else {
		p.write(p.fonts.day, l.head, 2, fmt.Sprintf("%d of %d", len(teams), maxTeams), p.dim)
	}
	for i, team := range games.Teams {
		p.menuTeam(team.Abbr, l.items[i], teams, menuItem(i) == lit)
	}
	p.startRow(l.items[startItem], starts, lit == startItem)
	p.sizeRow(l, size, balls, lit)

	p.box(l.bar, pickerRadius, p.fill)
	clearColor := p.text
	if len(teams) == 0 {
		clearColor = p.dim
	}
	p.menuButton("Clear teams", l.items[clearItem], clearColor, lit == clearItem)
	p.menuButton("Quit app", l.items[quitItem], p.quit, lit == quitItem)
	// See games is what most people want next, so it looks like the popup's
	// chosen day.
	p.box(l.items[gamesItem], dayRadius, p.text)
	p.menuButton("See games", l.items[gamesItem], p.back, lit == gamesItem)
}

// menuTeam draws a team. The user's have a border, and a star like their games in
// the popup.
func (p painter) menuTeam(abbr string, box image.Rectangle, teams []string, lit bool) {
	mine := slices.Contains(teams, abbr)
	behind := p.back
	if lit {
		behind = p.fill
		p.box(box, tileRadius, behind)
	}
	switch {
	case mine:
		p.outline(box, tileRadius, mineLine, p.text)
		if lit {
			// The border is the same either way, so there's another inside it.
			p.outline(box.Inset(p.scale(mineLine+1)), tileRadius-mineLine-1, tileLine, p.upcoming)
		}
	case lit:
		p.outline(box, tileRadius, tileLine, p.upcoming)
	default:
		p.outline(box, tileRadius, tileLine, p.over)
	}

	chip := box
	chip.Min.X += p.scale(tilePad)
	chip.Max.X = chip.Min.X + p.scale(chipWidth)
	chip.Min.Y += (box.Dy() - p.scale(chipHeight)) / 2
	chip.Max.Y = chip.Min.Y + p.scale(chipHeight)
	p.chip(abbr, chip, p.text)
	if mine {
		star := box
		star.Max.X -= p.scale(tilePad)
		p.drawStar(textIn(star, p.star.Rect.Size(), 2))
	} else if len(teams) >= maxTeams {
		behind.A = fadedAlpha
		p.box(chip.Inset(-p.scale(chipLine)), 0, behind)
	}
}

// startRow draws Start with Windows, and its switch. When that's on, it's filled and
// its knob is on the other side, so it doesn't depend on color.
func (p painter) startRow(box image.Rectangle, on, lit bool) {
	line := p.over
	if lit {
		line = p.upcoming
		p.box(box, tileRadius, p.fill)
	}
	p.outline(box, tileRadius, tileLine, line)
	inside := box
	inside.Min.X += p.scale(rowPad)
	inside.Max.X -= p.scale(rowPad)
	p.write(p.fonts.day, inside, 0, "Start with Windows", p.text)

	track, knob := switchParts(inside, on, p.dpi)
	if on {
		p.box(track, switchHeight/2, p.text)
		p.box(knob, switchHeight/2-switchPad, p.back)
	} else {
		p.outline(track, switchHeight/2, tileLine, p.upcoming)
		p.box(knob, switchHeight/2-switchPad, p.dim)
	}
}

// switchParts returns where a switch and its knob go, at the right end of a row.
func switchParts(row image.Rectangle, on bool, dpi int) (track, knob image.Rectangle) {
	track = row
	track.Min.X = track.Max.X - scale(switchWidth, dpi)
	track.Min.Y += (row.Dy() - scale(switchHeight, dpi)) / 2
	track.Max.Y = track.Min.Y + scale(switchHeight, dpi)
	knob = track.Inset(scale(switchPad, dpi))
	if on {
		knob.Min.X = knob.Max.X - knob.Dy()
	} else {
		knob.Max.X = knob.Min.X + knob.Dy()
	}
	return track, knob
}

// sizeRow draws the size, and a basketball for each one that can be picked, from the
// smallest up. The current one glows, and the others are dull. The number is the size that the mouse
// or the keyboard is on, or else the current one.
func (p painter) sizeRow(l menuLayout, size int, balls []*image.NRGBA, lit menuItem) {
	p.outline(l.sizes, tileRadius, tileLine, p.over)
	inside := l.sizes
	inside.Min.X += p.scale(rowPad)
	p.write(p.fonts.day, inside, 0, "Size", p.text)
	shown, isLit := sizeOf(lit)
	if !isLit {
		shown = size
	}
	number := inside
	number.Max.X = l.items[sizeItem].Min.X - p.scale(sizesPad)
	p.write(p.fonts.day, number, 2, fmt.Sprintf("%d%%", shown), p.dim)

	for i, ball := range balls {
		item := sizeItem + menuItem(i)
		box, behind := l.items[item], p.back
		if item == lit {
			behind = p.fill
			p.box(box, dayRadius, behind)
			p.outline(box, dayRadius, tileLine, p.upcoming)
		}
		at := image.Rectangle{Max: ball.Rect.Size()}.Add(textIn(box, ball.Rect.Size(), 1))
		if sizes[i] == size {
			reach := min(p.scale(glowReach), (l.sizes.Dy()-at.Dy())/2-p.scale(tileLine))
			glow := shape{kind: glowShape, line: reach}
			p.shapeOf(at.Inset(-reach), glow, p.glow)
		}
		p.Image(at.Min, ball)
		if sizes[i] != size {
			behind.A = dullAlpha
			p.box(at, 0, behind)
		}
	}
}

// What the question says.
const (
	quitTitle = "Quit?"
	quitNote  = "You won't see scores until you reopen the app."
)

// question dims a menu of some size and asks whether to quit on top of it. lit is the
// button that the mouse or the keyboard is on.
func (p painter) question(menu image.Point, q questionLayout, lit menuItem) {
	p.box(image.Rectangle{Max: menu}, 0, p.veil)
	p.box(q.box, questionRadius, p.back)
	p.outline(q.box, questionRadius, tileLine, p.upcoming)
	p.write(p.fonts.notice, q.title, 1, quitTitle, p.text)
	p.write(p.fonts.small, q.note, 1, quitNote, p.dim)
	p.box(q.confirm, pickerRadius, p.fill)
	p.menuButton("Quit", q.confirm, p.quit, lit == confirmItem)
	p.box(q.cancel, pickerRadius, p.text)
	p.menuButton("Cancel", q.cancel, p.back, lit == cancelItem)
}

// menuButton writes a button's text, with a line around it if it's lit.
func (p painter) menuButton(text string, box image.Rectangle, col color.NRGBA, lit bool) {
	if lit {
		p.outline(box.Inset(p.scale(buttonInset)), dayRadius-buttonInset, tileLine, col)
	}
	p.write(p.fonts.day, box, 1, text, col)
}
