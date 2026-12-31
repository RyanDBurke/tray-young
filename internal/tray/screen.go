package tray

import (
	"image"
	"slices"
	"strings"

	"github.com/RyanDBurke/tray-young/internal/win"
)

// Screen is what the app says or asks in a window of its own, when it's installed,
// opened by hand or uninstalled. See Window.
type Screen struct {
	Title   string
	Good    bool     // it worked, so the title is green
	Note    string   // below the title; it's wrapped, and can have more than one line
	Where   bool     // says where to find the app
	Teams   bool     // has the teams to pick from, instead of the basketball and the rest
	Buttons []string // one or two. The last is the main one, and Enter picks it
	Danger  bool     // the first button is red
}

// The texts about where to find the app. "@" is where a small basketball goes.
const (
	whereTitle = "Where is it?"
	whereText  = "It's the basketball  @  in your tray, by the clock."
	hoverWord  = "HOVER"
	hoverText  = " over it for scores"
	hiddenWord = "CAN'T SEE IT?"
	hiddenText = " Click the ^ arrow by the clock, and"
	dragText   = "drag the basketball  @  onto the taskbar, to the right of the ^"
	bullet     = "•  "
)

// text is all that a screen says, for screen readers, which can't read a picture, and
// for when it can't be shown.
func (s Screen) text(newline string) string {
	parts := []string{s.Title}
	if s.Note != "" {
		parts = append(parts, s.Note)
	}
	if s.Where {
		plain := strings.NewReplacer("  @  ", " ").Replace
		parts = append(parts, plain(whereText), hoverWord+hoverText+".", hiddenWord+hiddenText+" "+plain(dragText)+".")
	}
	return strings.Join(parts, newline)
}

// screenItem is something in a screen that can be picked: a team, by its place in
// games.Teams, or a button, from firstButton on.
type screenItem int

const (
	noScreenItem screenItem = -1
	firstButton  screenItem = teamCount
)

// mainButton is the screen's main button.
func (s Screen) mainButton() screenItem { return firstButton + screenItem(len(s.Buttons)) - 1 }

// Sizes in a screen at 100% scaling, in pixels. It's as wide as the popup.
const (
	screenEdge    = 20 // above and below everything
	screenBall    = 64
	titleSize     = 26 // of the title's font
	titleRow      = 32
	screenRow     = 21 // a line of text
	screenButton  = 34
	buttonsGap    = 8 // between two buttons
	ballGap       = 10
	noteSpace     = 6  // above the note
	partSpace     = 14 // above the teams, and above where to find the app
	buttonSpace   = 18 // above the buttons
	panelPad      = 12 // above and below its text
	panelTitleRow = 24
	panelSpace    = 8 // above the first bullet, and below the panel
	bulletSpace   = 4
	smallBall     = 18
)

// screenLayout is where everything in a screen goes. What it doesn't have is empty.
type screenLayout struct {
	size        image.Point
	ball, title image.Rectangle
	notes       []image.Rectangle
	panel       image.Rectangle
	panelTitle  image.Rectangle
	where       image.Rectangle
	hover       image.Rectangle
	hidden      [2]image.Rectangle
	teams       []image.Rectangle
	buttons     []image.Rectangle
}

// layOutScreen works out where everything goes, given how many lines the note takes.
func layOutScreen(s Screen, notes, dpi int) screenLayout {
	px := func(size int) int { return scale(size, dpi) }
	var l screenLayout
	y := px(screenEdge)
	next := func(height int) image.Rectangle {
		box := image.Rect(px(pad), y, px(popupWidth)-px(pad), y+height)
		y += height
		return box
	}
	if !s.Teams {
		l.ball = next(px(screenBall))
		l.ball.Min.X += (l.ball.Dx() - px(screenBall)) / 2
		l.ball.Max.X = l.ball.Min.X + px(screenBall)
		y += px(ballGap)
	}
	l.title = next(px(titleRow))
	if notes > 0 {
		y += px(noteSpace)
		for range notes {
			l.notes = append(l.notes, next(px(screenRow)))
		}
	}
	above := px(buttonSpace)
	if s.Teams {
		y += px(partSpace)
		grid := next(teamsHeight(dpi))
		for i := range teamCount {
			l.teams = append(l.teams, teamBox(grid, i, dpi))
		}
	}
	if s.Where {
		y += px(partSpace)
		top := y
		y += px(panelPad)
		l.panelTitle = next(px(panelTitleRow))
		l.where = next(px(screenRow))
		y += px(panelSpace)
		l.hover = next(px(screenRow))
		y += px(bulletSpace)
		l.hidden[0], l.hidden[1] = next(px(screenRow)), next(px(screenRow))
		y += px(panelPad)
		l.panel = image.Rect(l.title.Min.X, top, l.title.Max.X, y)
		above = px(panelSpace)
	}
	y += above
	bar := next(px(screenButton))
	for i := range s.Buttons {
		l.buttons = append(l.buttons, column(bar, i, len(s.Buttons), px(buttonsGap)))
	}
	l.size = image.Pt(px(popupWidth), y+px(screenEdge))
	return l
}

// itemAt returns what's at a point in the screen, or noScreenItem.
func (l screenLayout) itemAt(at image.Point) screenItem {
	if i := slices.IndexFunc(l.teams, at.In); i >= 0 {
		return screenItem(i)
	}
	if i := slices.IndexFunc(l.buttons, at.In); i >= 0 {
		return firstButton + screenItem(i)
	}
	return noScreenItem
}

// screenKey returns the item that a key moves to from another one, or the same one if
// the key doesn't move. back is whether Shift is down, which turns Tab around.
func (s Screen) screenKey(from screenItem, key int, back bool) screenItem {
	first, last := firstButton, s.mainButton()
	if s.Teams {
		first = 0
	}
	onTeam := from < firstButton
	switch key {
	case win.VK_TAB:
		count := last - first + 1
		step := screenItem(1)
		if back {
			step = count - 1
		}
		return first + (from-first+step)%count
	case win.VK_LEFT:
		if onTeam && from%menuColumns == 0 {
			return from
		}
		if !onTeam {
			first = firstButton
		}
		return max(from-1, first)
	case win.VK_RIGHT:
		if onTeam && from%menuColumns == menuColumns-1 {
			return from
		}
		return min(from+1, last)
	case win.VK_UP:
		if !onTeam && s.Teams {
			return teamCount - menuColumns
		}
		if onTeam && from >= menuColumns {
			return from - menuColumns
		}
	case win.VK_DOWN:
		if onTeam && from+menuColumns < teamCount {
			return from + menuColumns
		}
		if onTeam {
			return last
		}
	}
	return from
}

// wrap breaks text into lines that aren't wider than room, by how wide width says they
// are. It breaks between words, or inside one that's too wide by itself, such as a path.
func wrap(text string, room int, width func(string) int) (lines []string) {
	if text == "" {
		return nil
	}
	for paragraph := range strings.SplitSeq(text, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			joined := strings.TrimPrefix(line+" "+word, " ")
			if width(joined) <= room {
				line = joined
				continue
			}
			if line != "" {
				lines = append(lines, line)
			}
			line = ""
			for _, r := range word {
				if line != "" && width(line+string(r)) > room {
					lines = append(lines, line)
					line = ""
				}
				line += string(r)
			}
		}
		lines = append(lines, line)
	}
	return lines
}
