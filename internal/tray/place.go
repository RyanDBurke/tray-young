package tray

import (
	"image"

	"github.com/RyanDBurke/tray-young/internal/games"
)

// Sizes in the popup at 100% scaling, in pixels.
const (
	edgePad       = 8  // above and below everything
	sidePad       = 14 // left and right of the rows
	rowSpace      = 8  // added to the text's height
	rowSpaceTight = 4  // the same, when there isn't room for a full day otherwise
	scoreGap      = 10 // between a team and its score
	columnGap     = 22 // between the teams, and before the status
	screenGap     = 8  // from the taskbar, the icon and the screen's sides
	chipPad       = 4  // left and right of a team, on its color
	chipLine      = 1  // around a team's color
	ringPad       = 6  // from the popup's sides to the ring around the user's teams
	ringLine      = 2
	daysGap       = 6 // between the rows and the day selector
	dayPad        = 6 // left and right of a day's name in it
)

// fullDay is how many rows the popup keeps room for: 15 games, the most that 30
// teams can play, and two lines about what's wrong.
const fullDay = 15 + 2

// layout is where everything in the popup goes.
type layout struct {
	size       image.Point
	left       [columns]int // where each column starts
	width      [columns]int
	sidePad    int
	top        int // of the first row
	rowHeight  int
	textHeight int
	dpi        int
	days       [dayCount]image.Rectangle // the day selector
}

// scale turns a size at 100% scaling, which is 96 DPI, into pixels.
func scale(size, dpi int) int {
	return size * dpi / 96
}

// daysHeight is how high the day selector is.
func daysHeight(textHeight, dpi int) int {
	return textHeight + scale(rowSpace, dpi)
}

// roomForRows is how many rows to keep room for in a popup of some height at
// most, and whether they have to be closer together than usual. That's the same
// for every day, so the popup looks the same.
func roomForRows(height, textHeight, dpi int) (most int, tight bool) {
	height -= 2*scale(edgePad, dpi) + scale(daysGap, dpi) + daysHeight(textHeight, dpi)
	if height >= fullDay*(textHeight+scale(rowSpace, dpi)) {
		return fullDay, false
	}
	return max(1, min(fullDay, height/(textHeight+scale(rowSpaceTight, dpi)))), true
}

// layOut works out the popup's columns and width. all is the rows of every day,
// so that they're the same whichever one is shown. textWidth is how wide some
// text is. withRows does the rest.
func layOut(all []row, tight bool, textHeight, dpi int, textWidth func(string) int) layout {
	l := layout{sidePad: scale(sidePad, dpi), textHeight: textHeight, dpi: dpi}
	l.rowHeight = textHeight + scale(rowSpace, dpi)
	if tight {
		l.rowHeight = textHeight + scale(rowSpaceTight, dpi)
	}

	widest := 0
	for _, name := range dayNames {
		widest = max(widest, int(dayCount)*(textWidth(name)+2*scale(dayPad, dpi)))
	}
	// The usual widest texts always have room, so that the popup doesn't change
	// size whenever a clock or a score does.
	for _, t := range games.Teams {
		l.width[colAway] = max(l.width[colAway], textWidth(t.Abbr))
	}
	l.width[colAwayScore], l.width[colHomeScore] = textWidth("100"), textWidth("100")
	for _, status := range []string{"Halftime", "Postponed", "Final/2OT"} {
		l.width[colStatus] = max(l.width[colStatus], textWidth(status))
	}
	for _, r := range all {
		if r.text != "" {
			widest = max(widest, textWidth(r.text))
			continue
		}
		for col, text := range r.cells {
			l.width[col] = max(l.width[col], textWidth(text))
		}
	}
	team := max(l.width[colAway], l.width[colHome]) + 2*scale(chipPad, dpi)
	l.width[colAway], l.width[colHome] = team, team
	x := 0
	for col, gap := range [columns]int{colAwayScore: scoreGap, colHome: columnGap, colHomeScore: scoreGap, colStatus: columnGap} {
		x += scale(gap, dpi)
		l.left[col] = l.sidePad + x
		x += l.width[col]
	}
	l.size.X = max(widest, x) + 2*l.sidePad
	return l
}

// withRows returns the layout for a number of rows, with the day selector above
// or below them.
func (l layout) withRows(n int, daysOnTop bool) layout {
	pad, gap, height := scale(edgePad, l.dpi), scale(daysGap, l.dpi), daysHeight(l.textHeight, l.dpi)
	rows := n * l.rowHeight
	l.size.Y = 2*pad + rows + gap + height
	l.top = pad
	daysTop := pad + rows + gap
	if daysOnTop {
		l.top, daysTop = pad+height+gap, pad
	}
	inside := l.size.X - 2*l.sidePad
	for i := range l.days {
		l.days[i] = image.Rect(l.sidePad+inside*i/len(l.days), daysTop, l.sidePad+inside*(i+1)/len(l.days), daysTop+height)
	}
	return l
}

// dayAt returns which day of the selector is at a point in the popup.
func (l layout) dayAt(at image.Point) (day whichDay, ok bool) {
	for i, box := range l.days {
		if at.In(box) {
			return whichDay(i), true
		}
	}
	return 0, false
}

// place is where the popup goes on a day that needs all the room it keeps, which
// is full: by the icon, toward the middle of the screen. work is the part of the
// screen the taskbar doesn't cover.
//
// On other days it's shorter, and stays at the edge with the day selector, so
// that the selector doesn't move. daysOnTop says which edge that is. It's the
// one nearest the taskbar or the icon.
func place(full image.Point, icon, work image.Rectangle, gap int) (room image.Rectangle, daysOnTop bool) {
	middle := icon.Min.Add(icon.Max).Div(2)
	at := middle.Sub(full.Div(2))
	above, below := icon.Min.Y-gap-full.Y, icon.Max.Y+gap
	beside := false
	switch {
	// The taskbar can be on any side of the screen.
	case middle.Y >= work.Max.Y:
		at.Y = work.Max.Y - gap - full.Y
	case middle.Y < work.Min.Y:
		at.Y, daysOnTop = work.Min.Y+gap, true
	case middle.X >= work.Max.X:
		at.X, beside = work.Max.X-gap-full.X, true
	case middle.X < work.Min.X:
		at.X, beside = work.Min.X+gap, true
	// Otherwise the icon is in the overflow area, or on a taskbar that hides
	// itself.
	case above >= work.Min.Y:
		at.Y = above
	case below+full.Y <= work.Max.Y:
		at.Y, daysOnTop = below, true
	case icon.Min.X-gap-full.X >= work.Min.X:
		at.X, beside = icon.Min.X-gap-full.X, true
	default:
		at.X, beside = icon.Max.X+gap, true
	}
	if beside {
		// Level with the icon, so that a short day isn't far from it.
		if daysOnTop = middle.Y < (work.Min.Y+work.Max.Y)/2; daysOnTop {
			at.Y = icon.Min.Y
		} else {
			at.Y = icon.Max.Y - full.Y
		}
	}
	at.X = max(work.Min.X, min(at.X, work.Max.X-gap-full.X))
	at.Y = max(work.Min.Y, min(at.Y, work.Max.Y-gap-full.Y))
	return image.Rectangle{Min: at, Max: at.Add(full)}, daysOnTop
}

// shorten returns the part of room for a popup of some height, at the edge with
// the day selector.
func shorten(room image.Rectangle, height int, daysOnTop bool) image.Rectangle {
	if daysOnTop {
		room.Max.Y = room.Min.Y + height
	} else {
		room.Min.Y = room.Max.Y - height
	}
	return room
}
