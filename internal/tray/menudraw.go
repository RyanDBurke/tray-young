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
	subtextGap   = 5 // before (recommended), and before why?
	dotGap       = 7 // from the dot to the update button's text
	whyRoom      = 3 // from why? to the line around it when it's lit
	glowReach    = 8 // how far the current size's glow goes, if the row has room

	fadedAlpha = 0xA6 // how much a team that can't be picked fades
	dullAlpha  = 0x99 // and the basketball of a size that isn't the current one
)

// menuTitle is above the teams.
const menuTitle = "Favorites"

// menu draws the whole menu. teams are the user's, starts is whether the app starts
// with Windows, size is the current size, balls has a basketball for each size shown,
// updating is how an update is going, and lit is the item that the mouse or the keyboard
// is on.
func (p painter) menu(l menuLayout, teams []string, starts bool, size int, balls []*image.NRGBA, updating updateState, lit menuItem) {
	p.Fill(p.back)

	p.write(p.fonts.notice, l.head, 0, menuTitle, p.text)
	if lit >= 0 && lit < teamCount {
		p.write(p.fonts.day, l.head, 2, games.Teams[lit].Name, p.text)
	} else {
		p.write(p.fonts.day, l.head, 2, fmt.Sprintf("%d of %d", len(teams), maxTeams), p.dim)
	}
	for i, team := range games.Teams {
		p.menuTeam(team.Abbr, l.items[i], teams, menuItem(i) == lit)
	}
	p.startRow(l.items[startItem], starts, lit)
	p.sizeRow(l, size, balls, lit)

	if updating != noUpdate {
		p.updateButton(l.items[updateItem], updating, lit == updateItem)
	}
	clearColor := p.text
	if len(teams) == 0 {
		clearColor = p.dim
	}
	p.sideButton("Clear teams", l.items[clearItem], clearColor, lit == clearItem)
	p.sideButton("Quit app", l.items[quitItem], p.quit, lit == quitItem)
	// See games is what most people want next, so it looks like the popup's
	// chosen day.
	p.mainButton("See games", l.items[gamesItem], lit == gamesItem)
}

// updateButton draws the button for an update. It has the same dot as the popup's gear,
// except while it's downloading, when it can't be picked.
func (p painter) updateButton(box image.Rectangle, updating updateState, lit bool) {
	text := updateTexts[updating]
	if updating.busy() {
		p.sideButton(text, box, p.dim, lit)
		return
	}
	p.sideButton("", box, p.text, lit)
	before := p.scale(dotSize) + p.scale(dotGap)
	size := p.TextSize(p.fonts.day, text)
	at := textIn(box, size.Add(image.Pt(before, 0)), 1)
	p.dotAt(image.Pt(at.X+p.scale(dotSize)/2, box.Min.Y+box.Dy()/2))
	p.Text(p.fonts.day, at.Add(image.Pt(before, 0)), text, p.text)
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

// What the Start with Windows row says.
const (
	startText       = "Start with Windows"
	recommendedText = "(recommended)"
	whyText         = "why?"
)

// startRow draws Start with Windows, and its switch. When that's on, it's filled and
// its knob is on the other side, so it doesn't depend on color.
func (p painter) startRow(box image.Rectangle, on bool, lit menuItem) {
	line := p.over
	if lit == startItem {
		line = p.upcoming
		p.box(box, tileRadius, p.fill)
	}
	p.outline(box, tileRadius, tileLine, line)
	inside := box
	inside.Min.X += p.scale(rowPad)
	inside.Max.X -= p.scale(rowPad)
	p.write(p.fonts.day, inside, 0, startText, p.text)

	recommended, why := p.startSubtext(box)
	p.write(p.fonts.subtext, recommended, 0, recommendedText, p.dim)
	whyColor := p.dim
	if lit == whyItem {
		whyColor = p.text
		p.outline(why.Inset(-p.scale(whyRoom)), litRadius, tileLine, p.upcoming)
	}
	p.write(p.fonts.subtext, why, 0, whyText, whyColor)
	why.Min.Y = why.Max.Y - p.scale(tileLine) // the line under it
	p.box(why, 0, whyColor)

	track, knob := switchParts(inside, on, p.dpi)
	if on {
		p.box(track, switchHeight/2, p.text)
		p.box(knob, switchHeight/2-switchPad, p.back)
	} else {
		p.outline(track, switchHeight/2, tileLine, p.upcoming)
		p.box(knob, switchHeight/2-switchPad, p.dim)
	}
}

// startSubtext returns where the small text after Start with Windows goes, in its row.
func (p painter) startSubtext(row image.Rectangle) (recommended, why image.Rectangle) {
	x := row.Min.X + p.scale(rowPad) + p.TextSize(p.fonts.day, startText).X
	// next returns where the next text goes, from the left.
	next := func(text string) image.Rectangle {
		size := p.TextSize(p.fonts.subtext, text)
		x += p.scale(subtextGap)
		at := image.Pt(x, row.Min.Y+(row.Dy()-size.Y)/2)
		x += size.X
		return image.Rectangle{Min: at, Max: at.Add(size)}
	}
	recommended = next(recommendedText)
	return recommended, next(whyText)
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
			p.box(box, litRadius, behind)
			p.outline(box, litRadius, tileLine, p.upcoming)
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

// What the box that why? opens says. Each note is a line.
const whyTitle = "Why start with Windows?"

var whyNotes = [...]string{
	"Tray Young is lightweight, and it's ready",
	"as soon as you turn on your PC. Otherwise,",
	"you'd have to open it yourself every time.",
}

// boxOnTop dims a menu of some size and draws an empty box on top of it.
func (p painter) boxOnTop(menu image.Point, box image.Rectangle) {
	p.box(image.Rectangle{Max: menu}, 0, p.veil)
	p.box(box, questionRadius, p.back)
	p.outline(box, questionRadius, tileLine, p.upcoming)
}

// why dims a menu of some size and says why to start with Windows on top of it. lit is
// Got it if the mouse or the keyboard is on that.
func (p painter) why(menu image.Point, w whyLayout, lit menuItem) {
	p.boxOnTop(menu, w.box)
	p.write(p.fonts.notice, w.title, 1, whyTitle, p.text)
	for i, note := range whyNotes {
		p.write(p.fonts.small, w.notes[i], 1, note, p.dim)
	}
	p.mainButton("Got it", w.gotIt, lit == gotItItem)
}

// question dims a menu of some size and asks whether to quit on top of it. lit is the
// button that the mouse or the keyboard is on.
func (p painter) question(menu image.Point, q questionLayout, lit menuItem) {
	p.boxOnTop(menu, q.box)
	p.write(p.fonts.notice, q.title, 1, quitTitle, p.text)
	p.write(p.fonts.small, q.note, 1, quitNote, p.dim)
	p.sideButton("Quit", q.confirm, p.quit, lit == confirmItem)
	p.mainButton("Cancel", q.cancel, lit == cancelItem)
}

// mainButton draws the button that most people want.
func (p painter) mainButton(text string, box image.Rectangle, lit bool) {
	p.box(box, buttonRadius, p.text)
	p.menuButton(text, box, p.back, lit)
}

// sideButton draws any other button.
func (p painter) sideButton(text string, box image.Rectangle, col color.NRGBA, lit bool) {
	p.plate(box)
	p.menuButton(text, box, col, lit)
}

// plate draws such a button without its text.
func (p painter) plate(box image.Rectangle) {
	p.box(box, buttonRadius, p.fill)
	if p.buttonLine.A > 0 {
		p.outline(box, buttonRadius, tileLine, p.buttonLine)
	}
}

// menuButton writes a button's text, with a line around it if it's lit.
func (p painter) menuButton(text string, box image.Rectangle, col color.NRGBA, lit bool) {
	if lit {
		p.outline(box.Inset(p.scale(buttonInset)), litRadius-buttonInset, tileLine, col)
	}
	p.write(p.fonts.day, box, 1, text, col)
}
