package tray

import "image"

// Sizes in the popup at 100% scaling, in pixels.
const (
	edgePad       = 8  // above and below the rows
	sidePad       = 14 // left and right of them
	rowSpace      = 8  // added to the text's height
	rowSpaceTight = 4  // the same, when there are many rows
	scoreGap      = 10 // between a team and its score
	columnGap     = 22 // between the teams, and before the status
	screenGap     = 8  // from the taskbar, the icon and the screen's sides
	chipPad       = 4  // left and right of a team, on its color
	chipLine      = 1  // around a team's color
	ringPad       = 6  // from the popup's sides to the ring around the user's teams
	ringLine      = 2
)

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
}

// scale turns a size at 100% scaling, which is 96 DPI, into pixels.
func scale(size, dpi int) int {
	return size * dpi / 96
}

// rowsThatFit is how many rows fit in a height, spaced as usual and tightly.
func rowsThatFit(height, textHeight, dpi int) (most, mostTight int) {
	height -= 2 * scale(edgePad, dpi)
	return height / (textHeight + scale(rowSpace, dpi)), height / (textHeight + scale(rowSpaceTight, dpi))
}

// layOut works out the popup's size and columns. textWidth is how wide some
// text is.
func layOut(rows []row, tight bool, textHeight, dpi int, textWidth func(string) int) layout {
	l := layout{sidePad: scale(sidePad, dpi), top: scale(edgePad, dpi), textHeight: textHeight, dpi: dpi}
	l.rowHeight = textHeight + scale(rowSpace, dpi)
	if tight {
		l.rowHeight = textHeight + scale(rowSpaceTight, dpi)
	}

	games, widest := false, 0
	// The usual widest texts always have room, so that the popup doesn't change
	// size whenever a clock or a score does.
	for col, text := range [columns]string{colAwayScore: "100", colHomeScore: "100", colStatus: "Halftime"} {
		l.width[col] = textWidth(text)
	}
	for _, r := range rows {
		if r.text != "" {
			widest = max(widest, textWidth(r.text))
			continue
		}
		games = true
		for col, text := range r.cells {
			l.width[col] = max(l.width[col], textWidth(text))
		}
	}
	if games {
		team := max(l.width[colAway], l.width[colHome]) + 2*scale(chipPad, dpi)
		l.width[colAway], l.width[colHome] = team, team
		x := 0
		for col, gap := range [columns]int{colAwayScore: scoreGap, colHome: columnGap, colHomeScore: scoreGap, colStatus: columnGap} {
			x += scale(gap, dpi)
			l.left[col] = l.sidePad + x
			x += l.width[col]
		}
		widest = max(widest, x)
	}
	l.size = image.Pt(widest+2*l.sidePad, len(rows)*l.rowHeight+2*l.top)
	return l
}

// place is where the popup goes: by the icon, toward the middle of the screen.
// work is the part of the screen the taskbar doesn't cover.
func place(size image.Point, icon, work image.Rectangle, gap int) image.Rectangle {
	middle := icon.Min.Add(icon.Max).Div(2)
	at := middle.Sub(size.Div(2))
	above, below := icon.Min.Y-gap-size.Y, icon.Max.Y+gap
	switch {
	// The taskbar can be on any side of the screen.
	case middle.Y >= work.Max.Y:
		at.Y = work.Max.Y - gap - size.Y
	case middle.Y < work.Min.Y:
		at.Y = work.Min.Y + gap
	case middle.X >= work.Max.X:
		at.X = work.Max.X - gap - size.X
	case middle.X < work.Min.X:
		at.X = work.Min.X + gap
	// Otherwise the icon is in the overflow area, or on a taskbar that hides
	// itself.
	case above >= work.Min.Y:
		at.Y = above
	case below+size.Y <= work.Max.Y:
		at.Y = below
	case icon.Min.X-gap-size.X >= work.Min.X:
		at.X = icon.Min.X - gap - size.X
	default:
		at.X = icon.Max.X + gap
	}
	at.X = max(work.Min.X, min(at.X, work.Max.X-gap-size.X))
	at.Y = max(work.Min.Y, min(at.Y, work.Max.Y-gap-size.Y))
	return image.Rectangle{Min: at, Max: at.Add(size)}
}
