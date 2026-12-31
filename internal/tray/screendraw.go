package tray

import (
	"image"
	"image/color"
	"strings"

	"github.com/RyanDBurke/tray-young/internal/art"
	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// screenArt is what a screen is drawn with, at one scaling.
type screenArt struct {
	fonts     fonts
	title     win.Font
	shapes    shapes
	ball      *image.NRGBA
	smallBall *image.NRGBA
	star      *image.NRGBA
}

func makeScreenArt(dpi int) (a screenArt, err error) {
	if a.fonts, err = makeFonts(dpi); err != nil {
		return a, err
	}
	if a.title, err = win.NewFont(fontName, fontWeight, scale(titleSize, dpi)); err != nil {
		a.fonts.delete()
		return screenArt{}, err
	}
	a.shapes = shapes{}
	a.ball, a.smallBall = art.Ball(scale(screenBall, dpi)), art.Ball(scale(smallBall, dpi))
	a.star = art.Star(scale(starSize, dpi))
	return a, nil
}

func (a screenArt) delete() {
	a.fonts.delete()
	a.title.Delete()
}

// screen draws a whole screen. notes are the note's lines, teams are the ones picked so
// far, and lit is what the mouse or the keyboard is on, or noScreenItem.
func (p painter) screen(s Screen, l screenLayout, a screenArt, notes, teams []string, lit screenItem) {
	p.Fill(p.back)
	if !s.Teams {
		p.Image(l.ball.Min, a.ball)
	}
	titleColor := p.text
	if s.Good {
		titleColor = p.good
	}
	p.write(a.title, l.title, 1, s.Title, titleColor)
	for i, note := range notes {
		p.write(p.fonts.day, l.notes[i], 1, note, p.dim)
	}
	for i, box := range l.teams {
		p.menuTeam(games.Teams[i].Abbr, box, teams, screenItem(i) == lit)
	}
	if s.Where {
		p.where(l, a.smallBall)
	}
	for i, box := range l.buttons {
		item := firstButton + screenItem(i)
		if item == s.mainButton() {
			p.mainButton(s.Buttons[i], box, item == lit)
			continue
		}
		col := p.text
		if s.Danger {
			col = p.quit
		}
		p.sideButton(s.Buttons[i], box, col, item == lit)
	}
}

// where says where to find the app. Its lines start at the left, and the widest is in
// the middle of the panel.
func (p painter) where(l screenLayout, ball *image.NRGBA) {
	p.box(l.panel, buttonRadius, p.panel)
	p.outline(l.panel, buttonRadius, tileLine, p.upcoming)

	indent := p.TextSize(p.fonts.day, bullet).X
	left := (l.panel.Dx() - p.whereWidth(ball)) / 2
	from := func(box image.Rectangle, x int) image.Rectangle {
		box.Min.X += x
		return box
	}
	p.write(p.fonts.notice, from(l.panelTitle, left), 0, whereTitle, p.text)
	p.withBall(from(l.where, left), whereText, ball, p.dim)
	for _, line := range []struct {
		box        image.Rectangle
		word, text string
	}{{l.hover, hoverWord, hoverText}, {l.hidden[0], hiddenWord, hiddenText}} {
		p.write(p.fonts.day, from(line.box, left), 0, bullet, p.text)
		p.write(p.fonts.day, from(line.box, left+indent), 0, line.word, p.text)
		p.write(p.fonts.day, from(line.box, left+indent+p.TextSize(p.fonts.day, line.word).X), 0, line.text, p.dim)
	}
	p.withBall(from(l.hidden[1], left+indent), dragText, ball, p.dim)
}

// whereWidth is how wide the widest line of where is.
func (p painter) whereWidth(ball *image.NRGBA) int {
	before, after, _ := strings.Cut(dragText, "@")
	return p.TextSize(p.fonts.day, bullet).X + p.TextSize(p.fonts.day, before).X + ball.Rect.Dx() + p.TextSize(p.fonts.day, after).X
}

// withBall writes a line from the left, with a basketball in place of "@".
func (p painter) withBall(box image.Rectangle, text string, ball *image.NRGBA, col color.NRGBA) {
	before, after, _ := strings.Cut(text, "@")
	p.write(p.fonts.day, box, 0, before, col)
	box.Min.X += p.TextSize(p.fonts.day, before).X
	p.Image(textIn(box, ball.Rect.Size(), 0), ball)
	box.Min.X += ball.Rect.Dx()
	p.write(p.fonts.day, box, 0, after, col)
}
