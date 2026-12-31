package tray

import (
	_ "embed" // for the font
	"image"
	"sync"

	"github.com/RyanDBurke/tray-young/internal/win"
)

// fontFile is Barlow Condensed. Its license is in font/OFL.txt.
//
//go:embed font/BarlowCondensed-SemiBold.ttf
var fontFile []byte

// FontLicense has to come with every copy of the font, so with every copy of the exe.
//
//go:embed font/OFL.txt
var FontLicense []byte

// Windows' name for it, and its weight.
const (
	fontName   = "Barlow Condensed SemiBold"
	fontWeight = 600
)

// addFont gives the font to Windows, once.
var addFont = sync.OnceValue(func() error { return win.AddFont(fontFile) })

// Subtext is much smaller than the rest. At the menu's smallest size on a screen
// without scaling, it would be too small to read, so there's a limit, in real pixels.
const (
	subtextSize  = 10 // at 100% scaling
	leastSubtext = 9
)

// fonts is what the popup's text is written in, at one scaling.
type fonts struct {
	subtext, small, day, notice, score win.Font

	digit int // how wide the widest digit of a score is
}

func makeFonts(dpi int) (f fonts, err error) {
	if err := addFont(); err != nil {
		return f, err
	}
	for _, want := range []struct {
		font *win.Font
		size int // in pixels
	}{
		{&f.subtext, max(scale(subtextSize, dpi), leastSubtext)},
		{&f.small, scale(14, dpi)},
		{&f.day, scale(15, dpi)},
		{&f.notice, scale(18, dpi)},
		{&f.score, scale(19, dpi)},
	} {
		if *want.font, err = win.NewFont(fontName, fontWeight, want.size); err != nil {
			f.delete()
			return fonts{}, err
		}
	}
	err = win.Measure(func(c win.Canvas) {
		for digit := '0'; digit <= '9'; digit++ {
			f.digit = max(f.digit, c.TextSize(f.score, string(digit)).X)
		}
	})
	if err != nil {
		f.delete()
		return fonts{}, err
	}
	return f, nil
}

func (f fonts) delete() {
	for _, font := range []win.Font{f.subtext, f.small, f.day, f.notice, f.score} {
		font.Delete()
	}
}

// textIn returns where to write text of some size in a box, in the middle of its
// height. across is 0 for the left, 1 for the middle and 2 for the right.
func textIn(box image.Rectangle, size image.Point, across int) image.Point {
	return image.Pt(box.Min.X+(box.Dx()-size.X)*across/2, box.Min.Y+(box.Dy()-size.Y)/2)
}
