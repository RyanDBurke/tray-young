package tray

import "image"

// Sizes in the popup at 100% scaling, in pixels.
const (
	popupWidth    = 372
	pad           = 8 // around everything, and between the message, the games and the days
	messageHeight = 16
	messagePad    = 8 // left of the message
	tileHeight    = 46
	tileGap       = 4
	daysHeight    = 32
	daysPad       = 2 // around the days and between them
	screenGap     = 8 // from the taskbar, the icon and the screen's sides
)

const (
	// mostGames is the most that 30 teams can play in a day.
	mostGames = 15
	// fullRows is how many rows of tiles the popup keeps room for, if it can: the
	// most games, with a row for each of maxTeams.
	fullRows = maxTeams + (mostGames-maxTeams)/2
	// leastRows is how many it has on the smallest screen. When there are no
	// games, the text saying so takes as much room.
	leastRows = 2
)

// layout is where everything in the popup goes.
type layout struct {
	size    image.Point
	message image.Rectangle
	empty   image.Rectangle // for the text that's there instead of games
	tiles   []image.Rectangle
	picker  image.Rectangle           // the day selector, and the gear
	days    [dayCount]image.Rectangle // in it
	gear    image.Rectangle           // at its right end
}

// scale turns a size at 100% scaling, which is 96 DPI, into pixels. Below that, thin
// lines stay a pixel wide.
func scale(size, dpi int) int {
	if size > 0 {
		return max(size*dpi/96, 1)
	}
	return size * dpi / 96
}

// rowsHeight is how high some rows of tiles are.
func rowsHeight(rows, dpi int) int {
	return rows*scale(tileHeight, dpi) + (rows-1)*scale(tileGap, dpi)
}

// roomSize is how big the popup is with some rows of tiles and a message.
func roomSize(rows, dpi int) image.Point {
	return image.Pt(scale(popupWidth, dpi),
		4*scale(pad, dpi)+scale(messageHeight, dpi)+rowsHeight(rows, dpi)+scale(daysHeight, dpi))
}

// roomForRows is how many rows of tiles to keep room for in a popup of some
// height at most. There's always room for a message too, so that the games don't
// change when one appears.
func roomForRows(height, dpi int) int {
	rows := fullRows
	for rows > leastRows && roomSize(rows, dpi).Y > height {
		rows--
	}
	return rows
}

// layOut works out where everything goes, with the day selector above or below
// the rest.
func layOut(v view, daysOnTop bool, dpi int) layout {
	width, gap := scale(popupWidth, dpi), scale(pad, dpi)
	left, right := gap, width-gap
	var l layout
	y := gap
	// next returns the next part of the popup, from the top down.
	next := func(height int) image.Rectangle {
		box := image.Rect(left, y, right, y+height)
		y += height + gap
		return box
	}

	if daysOnTop {
		l.picker = next(scale(daysHeight, dpi))
	}
	if v.message != "" {
		l.message = next(scale(messageHeight, dpi))
	}
	if len(v.tiles) == 0 {
		l.empty = next(rowsHeight(leastRows, dpi))
	} else {
		l.tiles = layOutTiles(len(v.tiles), v.wide, next, dpi)
	}
	if !daysOnTop {
		l.picker = next(scale(daysHeight, dpi))
	}
	l.size = image.Pt(width, y) // y includes the space below the last part

	inside, between := l.picker.Inset(scale(daysPad, dpi)), scale(daysPad, dpi)
	l.gear = inside
	l.gear.Min.X = l.gear.Max.X - l.gear.Dy() // square
	inside.Max.X = l.gear.Min.X - between
	for i := range l.days {
		l.days[i] = column(inside, i, len(l.days), between)
	}
	return l
}

// layOutTiles puts some tiles in two columns, below the first few, which have a
// whole row each.
func layOutTiles(count, wide int, next func(height int) image.Rectangle, dpi int) []image.Rectangle {
	all := next(rowsHeight(rowsOf(count, wide), dpi))
	height, gap := scale(tileHeight, dpi), scale(tileGap, dpi)

	boxes := make([]image.Rectangle, count)
	for i := range boxes {
		at := max(i-wide, 0) // among those in two columns
		row := all
		row.Min.Y += (min(i, wide) + at/2) * (height + gap)
		row.Max.Y = row.Min.Y + height
		boxes[i] = row
		if i >= wide {
			boxes[i] = column(row, at%2, 2, gap)
		}
	}
	return boxes
}

// column returns one of count equal columns of a box, with a gap between them.
func column(box image.Rectangle, i, count, gap int) image.Rectangle {
	width := box.Dx() + gap
	return image.Rect(box.Min.X+width*i/count, box.Min.Y, box.Min.X+width*(i+1)/count-gap, box.Max.Y)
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
