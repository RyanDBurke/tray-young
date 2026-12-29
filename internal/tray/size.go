package tray

import (
	"image"
	"slices"
)

// sizes are the ones the user can pick for the popup and the menu, in percent. They
// come on top of Windows' scaling.
var sizes = [...]int{80, normalSize, 125, 150, 200}

const normalSize = 100

// allRows is how many rows of tiles the most games in a day need, all in two columns.
const allRows = (mostGames + 1) / 2

// sizeChoice is what the menu's size setting shows.
type sizeChoice struct {
	now   int
	shown int // how many of sizes fit on the screen; the menu only has those
}

// realSize returns a size that can be picked. What's in the registry could be
// anything.
func realSize(size int) int {
	if slices.Contains(sizes[:], size) {
		return size
	}
	return normalSize
}

// sizedDPI is the scaling to draw at, for one of sizes and Windows' own scaling.
func sizedDPI(size, dpi int) int { return dpi * size / 100 }

// sizeFits reports whether a full day's games fit on the screen at a size. The menu
// is lower than that. Up to 100% is always fine: the popup then leaves out games if
// it has to.
func sizeFits(size, dpi int, work image.Rectangle) bool {
	if size <= normalSize {
		return true
	}
	dpi = sizedDPI(size, dpi)
	need := roomSize(allRows, dpi).Add(image.Pt(2, 2).Mul(scale(screenGap, dpi)))
	return need.X <= work.Dx() && need.Y <= work.Dy()
}

// chooseSize returns the size to use on a screen, given the one the user picked:
// that one, or the biggest that fits. dpi is Windows' scaling. Those up to 100% always
// fit, so there's always one to use.
func chooseSize(picked, dpi int, work image.Rectangle) sizeChoice {
	shown := 0
	for shown < len(sizes) && sizeFits(sizes[shown], dpi, work) {
		shown++
	}
	return sizeChoice{now: min(realSize(picked), sizes[shown-1]), shown: shown}
}
