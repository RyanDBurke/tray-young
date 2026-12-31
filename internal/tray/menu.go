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
	whyItem                               // why?, which is in the same row
	sizeItem                              // the first of sizes, and the rest after it
)

const (
	updateItem menuItem = sizeItem + sizeCount + iota
	quitItem
	clearItem
	gamesItem // back to the popup
	itemCount
)

// What's in the question that Quit app asks, which is on top of the rest.
const (
	confirmItem menuItem = itemCount + iota // Quit
	cancelItem
	gotItItem // in the box that why? opens instead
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

	// Where a click is on why?, from the left of that row. It's wider than the text,
	// which isn't in quite the same place at every scaling.
	whyLeft  = 157
	whyWidth = 52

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
	bar   image.Rectangle            // the row with the last three buttons
	items [itemCount]image.Rectangle // empty for a size or an update button that isn't shown
}

// layOutMenu works out where everything goes, with the first few of sizes. update is
// whether there's a button for an update.
func layOutMenu(shownSizes int, update bool, dpi int) menuLayout {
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
	grid := next(teamsHeight(dpi))
	for i := range teamCount {
		l.items[i] = teamBox(grid, i, dpi)
	}
	row := next(s(menuRowHeight))
	l.items[startItem] = row
	row.Min.X += s(whyLeft)
	row.Max.X = row.Min.X + s(whyWidth)
	l.items[whyItem] = row
	l.sizes = next(s(sizesHeight))
	balls := l.sizes.Inset(s(sizesPad))
	balls.Min.X = l.sizes.Min.X + s(sizesTextWidth)
	for i := range shownSizes {
		l.items[sizeItem+menuItem(i)] = column(balls, i, shownSizes, s(sizesPad))
	}
	if update {
		l.items[updateItem] = next(s(daysHeight))
	}
	l.bar = next(s(daysHeight))
	// See games is where the popup's gear is, so that a click too many only goes
	// back and forth. Quit app is as far from there as it can be.
	for i, item := range []menuItem{quitItem, clearItem, gamesItem} {
		l.items[item] = column(l.bar, i, 3, s(buttonsGap))
	}
	l.size = image.Pt(s(popupWidth), y) // y includes the space below the last part
	return l
}

// teamsHeight is how high all the teams are together.
func teamsHeight(dpi int) int {
	return menuRows*scale(menuTeamHeight, dpi) + (menuRows-1)*scale(tileGap, dpi)
}

// teamBox returns where a team goes in a box for all of them.
func teamBox(grid image.Rectangle, i, dpi int) image.Rectangle {
	row, gap := grid, scale(tileGap, dpi)
	row.Min.Y += i / menuColumns * (scale(menuTeamHeight, dpi) + gap)
	row.Max.Y = row.Min.Y + scale(menuTeamHeight, dpi)
	return column(row, i%menuColumns, menuColumns, gap)
}

// Sizes in the question at 100% scaling, in pixels.
const (
	questionWidth  = 272
	questionPad    = 16 // inside its edges, and above the buttons
	questionRadius = 8
	titleHeight    = 22
	noteGap        = 4 // between the title and the note
	noteHeight     = 18
	answerHeight   = 32
	answerGap      = 8
)

// questionLayout is where everything in the question goes.
type questionLayout struct {
	box, title, note image.Rectangle
	confirm, cancel  image.Rectangle
}

// layOutQuestion puts the question in the middle of a menu of some size.
func layOutQuestion(menu image.Point, dpi int) questionLayout {
	s := func(size int) int { return scale(size, dpi) }
	size := image.Pt(s(questionWidth), 3*s(questionPad)+s(titleHeight)+s(noteGap)+s(noteHeight)+s(answerHeight))
	at := menu.Sub(size).Div(2)
	var q questionLayout
	q.box = image.Rectangle{Min: at, Max: at.Add(size)}
	inside := q.box.Inset(s(questionPad))
	q.title, q.note = inside, inside
	q.title.Max.Y = q.title.Min.Y + s(titleHeight)
	q.note.Min.Y = q.title.Max.Y + s(noteGap)
	q.note.Max.Y = q.note.Min.Y + s(noteHeight)
	answers := inside
	answers.Min.Y = answers.Max.Y - s(answerHeight)
	q.confirm, q.cancel = column(answers, 0, 2, s(answerGap)), column(answers, 1, 2, s(answerGap))
	return q
}

// itemAt returns the button at a point in the menu, or noItem.
func (q questionLayout) itemAt(at image.Point) menuItem {
	switch {
	case at.In(q.confirm):
		return confirmItem
	case at.In(q.cancel):
		return cancelItem
	}
	return noItem
}

// whyLayout is where everything in the box that why? opens goes.
type whyLayout struct {
	box, title image.Rectangle
	notes      [len(whyNotes)]image.Rectangle
	gotIt      image.Rectangle
}

// layOutWhy puts that box in the middle of a menu of some size. It looks like the
// question.
func layOutWhy(menu image.Point, dpi int) whyLayout {
	s := func(size int) int { return scale(size, dpi) }
	size := image.Pt(s(questionWidth), 3*s(questionPad)+s(titleHeight)+s(noteGap)+len(whyNotes)*s(noteHeight)+s(answerHeight))
	at := menu.Sub(size).Div(2)
	var w whyLayout
	w.box = image.Rectangle{Min: at, Max: at.Add(size)}
	inside := w.box.Inset(s(questionPad))
	w.title, w.gotIt = inside, inside
	w.title.Max.Y = w.title.Min.Y + s(titleHeight)
	y := w.title.Max.Y + s(noteGap)
	for i := range w.notes {
		w.notes[i] = image.Rect(inside.Min.X, y, inside.Max.X, y+s(noteHeight))
		y += s(noteHeight)
	}
	w.gotIt.Min.Y = w.gotIt.Max.Y - s(answerHeight)
	return w
}

// itemAt returns the button at a point in the menu, or noItem.
func (w whyLayout) itemAt(at image.Point) menuItem {
	if at.In(w.gotIt) {
		return gotItItem
	}
	return noItem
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
	// First, because it's inside the row that turns starting with Windows on or off.
	if at.In(l.items[whyItem]) {
		return whyItem
	}
	for i, box := range l.items {
		if at.In(box) {
			return menuItem(i)
		}
	}
	return noItem
}

// keyItem returns the item that a key moves to from another one, or the same one
// if the key doesn't move. back is whether Shift is down, which turns Tab around.
// Only the first few of sizes are shown, and the update button only if update is set. No
// key moves to the others.
func keyItem(from menuItem, key int, back bool, shownSizes int, update bool) menuItem {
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
		step := menuItem(1)
		if back {
			step = itemCount - 1
		}
		for {
			from = (from + step) % itemCount
			if !(from > lastSize && from < updateItem || from == updateItem && !update) {
				return from
			}
		}
	}
	belowSizes, aboveButtons := gamesItem, sizeItem
	if update {
		belowSizes, aboveButtons = updateItem, updateItem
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

	case (from == startItem || from == whyItem) && key == win.VK_UP:
		return teamCount - menuColumns
	case (from == startItem || from == whyItem) && key == win.VK_DOWN:
		return sizeItem
	case from == startItem && key == win.VK_RIGHT:
		return whyItem
	case from == whyItem && key == win.VK_LEFT:
		return startItem

	case isSize && key == win.VK_UP:
		return startItem
	case isSize && key == win.VK_DOWN:
		return belowSizes
	case isSize && key == win.VK_RIGHT:
		return min(from+1, lastSize)
	case isSize && key == win.VK_LEFT:
		return max(from-1, sizeItem)

	case from == updateItem && key == win.VK_UP:
		return sizeItem
	case from == updateItem && key == win.VK_DOWN:
		return gamesItem

	case from >= quitItem && key == win.VK_UP:
		return aboveButtons
	case from >= quitItem && key == win.VK_RIGHT:
		return min(from+1, gamesItem)
	case from >= quitItem && key == win.VK_LEFT:
		return max(from-1, quitItem)
	}
	return from
}

// questionKey is keyItem for the question. Its two buttons are next to each other.
func questionKey(from menuItem, key int) menuItem {
	switch key {
	case win.VK_TAB, win.VK_LEFT, win.VK_RIGHT, win.VK_UP, win.VK_DOWN:
	default:
		return from
	}
	switch {
	case from == noItem, key == win.VK_RIGHT, key == win.VK_TAB && from == confirmItem:
		return cancelItem
	case key == win.VK_LEFT, key == win.VK_TAB:
		return confirmItem
	}
	return from
}

// whyKey is keyItem for the box that why? opens, which has only one button.
func whyKey(from menuItem, key int) menuItem {
	switch key {
	case win.VK_TAB, win.VK_LEFT, win.VK_RIGHT, win.VK_UP, win.VK_DOWN:
		return gotItItem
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
