package tray

import (
	"image"
	"slices"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// maxTeams is how many teams the user can have. More wouldn't leave room for a row
// each in the popup.
const maxTeams = 3

// menuItem is something in the menu that can be picked: a team, by its place in
// games.Teams, or one of those below it.
type menuItem int

const noItem menuItem = -1

// teamCount is how many teams games.Teams has, which a test checks.
const teamCount = 30

const sizeCount = menuItem(len(sizes))

// What's below the teams.
const (
	startItem menuItem = teamCount + iota // Start with Windows
	sizeItem                              // the first of sizes, and the rest after it
)

const (
	quitItem menuItem = sizeItem + sizeCount + iota
	clearItem
	gamesItem // back to the popup
	itemCount
)

// Sizes in the menu at 100% scaling, in pixels. It's as wide as the popup, and has
// the same space around everything.
const (
	menuColumns    = 5
	menuRows       = teamCount / menuColumns
	menuHeadHeight = 22
	menuHeadPad    = 2 // left and right of the top line
	menuTeamHeight = 34
	menuRowHeight  = 30 // Start with Windows

	sizesHeight    = 34
	sizesPad       = 3  // around the basketballs, and between them
	sizesTextWidth = 76 // left of them
	leastBall      = 12 // the smallest one
	ballStep       = 3  // from one to the next
)

// menuLayout is where everything in the menu goes.
type menuLayout struct {
	size  image.Point
	head  image.Rectangle
	sizes image.Rectangle            // the row with a basketball for each size
	bar   image.Rectangle            // around the buttons
	items [itemCount]image.Rectangle // empty for a size that isn't shown
}

// layOutMenu works out where everything goes, with the first few of sizes.
func layOutMenu(shownSizes, dpi int) menuLayout {
	s := func(size int) int { return scale(size, dpi) }
	left, right := s(pad), s(popupWidth)-s(pad)
	var l menuLayout
	y := s(pad)
	// next returns the next part of the menu, from the top down.
	next := func(height int) image.Rectangle {
		box := image.Rect(left, y, right, y+height)
		y += height + s(pad)
		return box
	}

	l.head = next(s(menuHeadHeight))
	l.head.Min.X += s(menuHeadPad)
	l.head.Max.X -= s(menuHeadPad)
	grid := next(menuRows*s(menuTeamHeight) + (menuRows-1)*s(tileGap))
	for i := range teamCount {
		row := grid
		row.Min.Y += i / menuColumns * (s(menuTeamHeight) + s(tileGap))
		row.Max.Y = row.Min.Y + s(menuTeamHeight)
		l.items[i] = column(row, i%menuColumns, menuColumns, s(tileGap))
	}
	l.items[startItem] = next(s(menuRowHeight))
	l.sizes = next(s(sizesHeight))
	balls := l.sizes.Inset(s(sizesPad))
	balls.Min.X = l.sizes.Min.X + s(sizesTextWidth)
	for i := range shownSizes {
		l.items[sizeItem+menuItem(i)] = column(balls, i, shownSizes, s(sizesPad))
	}
	l.bar = next(s(daysHeight))
	// See games is where the popup's gear is, so that a click too many only goes
	// back and forth. Quit app is as far from there as it can be.
	inside := l.bar.Inset(s(daysPad))
	for i, item := range []menuItem{quitItem, clearItem, gamesItem} {
		l.items[item] = column(inside, i, 3, s(daysPad))
	}
	l.size = image.Pt(s(popupWidth), y) // y includes the space below the last part
	return l
}

// sizeOf returns the size that an item is for.
func sizeOf(item menuItem) (size int, ok bool) {
	if item < sizeItem || item >= sizeItem+sizeCount {
		return 0, false
	}
	return sizes[item-sizeItem], true
}

// ballSize is how big the basketball of one of sizes is. They grow
// evenly, so that any two next to each other look different.
func ballSize(i, dpi int) int { return scale(leastBall+i*ballStep, dpi) }

// itemAt returns what's at a point in the menu, or noItem.
func (l menuLayout) itemAt(at image.Point) menuItem {
	for i, box := range l.items {
		if at.In(box) {
			return menuItem(i)
		}
	}
	return noItem
}

// keyItem returns the item that a key moves to from another one, or the same one
// if the key doesn't move. back is whether Shift is down, which turns Tab around.
// Only the first few of sizes are shown, and no key moves to the others.
func keyItem(from menuItem, key int, back bool, shownSizes int) menuItem {
	switch key {
	case win.VK_TAB, win.VK_LEFT, win.VK_RIGHT, win.VK_UP, win.VK_DOWN:
	default:
		return from
	}
	if from == noItem {
		return 0
	}
	lastSize := sizeItem + menuItem(shownSizes) - 1
	if key == win.VK_TAB {
		switch {
		case from == lastSize && !back:
			return quitItem
		case from == quitItem && back:
			return lastSize
		}
		step := menuItem(1)
		if back {
			step = itemCount - 1
		}
		return (from + step) % itemCount
	}

	first := from%menuColumns == 0 // in its row
	last := from%menuColumns == menuColumns-1
	_, isSize := sizeOf(from)
	switch {
	case from < teamCount && key == win.VK_LEFT && !first:
		return from - 1
	case from < teamCount && key == win.VK_RIGHT && !last:
		return from + 1
	case from < teamCount && key == win.VK_UP && from >= menuColumns:
		return from - menuColumns
	case from < teamCount && key == win.VK_DOWN:
		return min(from+menuColumns, startItem) // which is below the last row

	case from == startItem && key == win.VK_UP:
		return teamCount - menuColumns
	case from == startItem && key == win.VK_DOWN:
		return sizeItem

	case isSize && key == win.VK_UP:
		return startItem
	case isSize && key == win.VK_DOWN:
		return gamesItem
	case isSize && key == win.VK_RIGHT:
		return min(from+1, lastSize)
	case isSize && key == win.VK_LEFT:
		return max(from-1, sizeItem)

	case from >= quitItem && key == win.VK_UP:
		return sizeItem
	case from >= quitItem && key == win.VK_RIGHT:
		return min(from+1, gamesItem)
	case from >= quitItem && key == win.VK_LEFT:
		return max(from-1, quitItem)
	}
	return from
}

// pickItem returns the user's teams after an item is picked: a team is added or,
// if it was there, removed, and Clear teams removes them all. It reports false if
// that changes nothing.
func pickItem(teams []string, item menuItem) (now []string, ok bool) {
	if item == clearItem {
		return nil, len(teams) > 0
	}
	if item < 0 || item >= teamCount {
		return teams, false
	}
	abbr := games.Teams[item].Abbr
	if slices.Contains(teams, abbr) {
		return slices.DeleteFunc(slices.Clone(teams), func(t string) bool { return t == abbr }), true
	}
	if len(teams) >= maxTeams {
		return teams, false
	}
	return realTeams(append(slices.Clone(teams), abbr)), true
}

// realTeams returns the teams that exist, each once, in the order of
// games.Teams, and no more than maxTeams. What's in the registry could be
// anything.
func realTeams(abbrs []string) (teams []string) {
	for _, t := range games.Teams {
		if len(teams) < maxTeams && slices.Contains(abbrs, t.Abbr) {
			teams = append(teams, t.Abbr)
		}
	}
	return teams
}
