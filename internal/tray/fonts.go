package tray

import (
	_ "embed" // for the fonts
	"errors"
	"image"
	"sync"

	"github.com/RyanDBurke/tray-young/internal/win"
)

// Barlow Condensed. Its license is in font/OFL.txt.
var (
	//go:embed font/BarlowCondensed-SemiBold.ttf
	semiBoldFont []byte
	//go:embed font/BarlowCondensed-Bold.ttf
	boldFont []byte
)

// Windows' names for them.
const (
	semiBoldName = "Barlow Condensed SemiBold"
	boldName     = "Barlow Condensed"
)

// addFonts gives the fonts to Windows, once.
var addFonts = sync.OnceValue(func() error {
	return errors.Join(win.AddFont(semiBoldFont), win.AddFont(boldFont))
})

// fonts is what the popup's text is written in, at one scaling.
type fonts struct {
	small, tag, day, notice, score win.Font

	digit int // how wide the widest digit of a score is
}

func makeFonts(dpi int) (f fonts, err error) {
	if err := addFonts(); err != nil {
		return f, err
	}
	for _, want := range []struct {
		font   *win.Font
		name   string
		weight int
		size   int // at 100% scaling
	}{
		{&f.small, semiBoldName, 600, 14},
		{&f.tag, boldName, 700, 14},
		{&f.day, semiBoldName, 600, 15},
		{&f.notice, semiBoldName, 600, 18},
		{&f.score, semiBoldName, 600, 19},
	} {
		if *want.font, err = win.NewFont(want.name, want.weight, scale(want.size, dpi)); err != nil {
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
	for _, font := range []win.Font{f.small, f.tag, f.day, f.notice, f.score} {
		font.Delete()
	}
}

// textIn returns where to write text of some size in a box, in the middle of its
// height. across is 0 for the left, 1 for the middle and 2 for the right.
func textIn(box image.Rectangle, size image.Point, across int) image.Point {
	return image.Pt(box.Min.X+(box.Dx()-size.X)*across/2, box.Min.Y+(box.Dy()-size.Y)/2)
}
