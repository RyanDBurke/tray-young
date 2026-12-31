package tray

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// Text needs a contrast of 4.5 to be easy to read, and other parts 3 to be easy
// to see.
func TestColors(t *testing.T) {
	yellow := color.NRGBA{R: 0xF6, G: 0xE9, A: 0xFF} // the star
	for name, p := range map[string]palette{"dark": darkPalette, "light": lightPalette} {
		for _, tt := range []struct {
			what  string
			a, b  color.NRGBA
			least float64
		}{
			{"text", p.text, p.back, 4.5},
			{"text on a live game", p.text, p.fill, 4.5},
			{"dimmed text", p.dim, p.back, 4.5},
			{"dimmed text on a live game", p.dim, p.fill, 4.5},
			{"the outline of an upcoming game", p.upcoming, p.back, 3},
			{"the outline of a live game", p.outlineOf(liveTile), p.back, 3},
			{"Quit app and Quit", p.quit, p.fill, 4.5},
			{"See games and Cancel", p.back, p.text, 4.5},
			{"the switch when it's on", p.text, p.fill, 3},
			{"its knob when it's off", p.dim, p.fill, 3},
			{"Clear teams, when there are none", p.dim, p.fill, 4.5},
			{"the title when it worked", p.good, p.back, 4.5},
			{"where to find the app", p.text, p.panel, 4.5},
			{"the rest of that", p.dim, p.panel, 4.5},
			{"the line around it", p.upcoming, p.back, 3},
			{"the dot for an update", p.dot, p.fill, 3},
			{"Downloading", p.dim, p.fill, 4.5},
		} {
			if got := contrast(tt.a, tt.b); got < tt.least {
				t.Errorf("%s, %s: the contrast is %.2f, want %.1f", name, tt.what, got, tt.least)
			}
		}
		if name == "light" && contrast(p.buttonLine, p.back) < 3 {
			t.Errorf("light: the line around a button is %.2f", contrast(p.buttonLine, p.back))
		}
		// The star needs an outline where it's too close to what's behind it.
		if edge := p.starLine; edge.A == 0 {
			edge = yellow
			if got := contrast(edge, p.back); got < 3 {
				t.Errorf("%s: the star has no outline, and a contrast of %.2f", name, got)
			}
		} else if contrast(edge, p.back) < 3 || contrast(edge, yellow) < 3 {
			t.Errorf("%s: the star's outline doesn't stand out", name)
		}
		if live, clear := contrast(p.outlineOf(liveTile), p.back), contrast(p.outlineOf(upcomingTile), p.back); clear >= live*2/3 {
			t.Errorf("%s: the outline of an upcoming game is %.2f, too close to a live one's %.2f", name, clear, live)
		}
		if clear, faint := contrast(p.upcoming, p.back), contrast(p.over, p.back); faint >= clear*2/3 {
			t.Errorf("%s: the outline of a game that's over is %.2f, too close to an upcoming one's %.2f", name, faint, clear)
		}
	}
}

// contrast is how different two colors are in brightness, by WCAG's formula.
func contrast(a, b color.NRGBA) float64 {
	brightness := func(c color.NRGBA) (sum float64) {
		for i, v := range []uint8{c.R, c.G, c.B} {
			part := float64(v) / 255
			if part <= 0.03928 {
				part /= 12.92
			} else {
				part = math.Pow((part+0.055)/1.055, 2.4)
			}
			sum += part * []float64{0.2126, 0.7152, 0.0722}[i]
		}
		return sum
	}
	x, y := brightness(a), brightness(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// The widest texts fit where they go, in the real fonts.
func TestTextFits(t *testing.T) {
	for _, dpi := range everyDPI() {
		f, err := makeFonts(dpi)
		if err != nil {
			t.Fatal(err)
		}
		defer f.delete()
		s := func(size int) int { return scale(size, dpi) }
		half := (s(popupWidth)-2*s(pad)-s(tileGap))/2 - 2*s(tilePad)
		sides := s(chipWidth) + 2*s(scoreGap) + scoreDigits*f.digit + s(arrowWidth)
		room := half - sides - s(starGap) - s(starSize) - s(networkMargin)

		if err := win.Measure(func(c win.Canvas) {
			fits := func(font win.Font, text string, room int) {
				t.Helper()
				if got := c.TextSize(font, text).X; got > room {
					t.Errorf("%d DPI: %q is %d wide, and there's room for %d", dpi, text, got, room)
				}
			}
			for _, team := range games.Teams {
				fits(f.small, team.Abbr, s(chipWidth)-2)
			}
			for _, text := range []string{"Halftime", "End 2OT", "Q3 12:00", "2OT 4:44", "10:30 PM", "Final/2OT", "Postponed", "Canceled", games.LeaguePass, "Prime Video", "ABC/ESPN"} {
				fits(f.small, text, room)
			}
			days, buttons := layOut(view{}, false, dpi).days, layOutMenu(len(sizes), true, dpi).items
			for day, name := range dayNames {
				fits(f.day, name, days[day].Dx()-2*s(buttonInset))
			}
			for item, name := range map[menuItem]string{clearItem: "Clear teams", gamesItem: "See games", quitItem: "Quit app"} {
				fits(f.day, name, buttons[item].Dx()-2*s(buttonInset))
			}
			for updating, text := range updateTexts {
				room := buttons[updateItem].Dx() - 2*s(rowPad)
				if !updating.busy() {
					room -= s(dotSize) + s(dotGap)
				}
				fits(f.day, text, room)
			}
			question := layOutQuestion(layOutMenu(len(sizes), false, dpi).size, dpi)
			fits(f.notice, quitTitle, question.title.Dx())
			fits(f.small, quitNote, question.note.Dx())
			fits(f.day, "Quit", question.confirm.Dx()-2*s(buttonInset))
			fits(f.day, "Cancel", question.cancel.Dx()-2*s(buttonInset))
			sizeText := s(sizesTextWidth) - s(rowPad) - s(sizesPad)
			fits(f.day, "200%", sizeText-c.TextSize(f.day, "Size").X-s(menuHeadPad))
			inside := s(popupWidth) - 2*s(pad)
			why := layOutWhy(layOutMenu(len(sizes), false, dpi).size, dpi)
			fits(f.notice, whyTitle, why.title.Dx())
			for i, note := range whyNotes {
				fits(f.small, note, why.notes[i].Dx())
			}
			fits(f.day, "Got it", why.gotIt.Dx()-2*s(buttonInset))
			// All of why? can be clicked, and it's clear of the switch.
			row := buttons[startItem]
			_, text := painter{Canvas: c, fonts: f, dpi: dpi}.startSubtext(row)
			if !text.In(buttons[whyItem]) {
				t.Errorf("%d DPI: why? is at %v, and can be clicked at %v", dpi, text, buttons[whyItem])
			}
			row.Max.X -= s(rowPad)
			if track, _ := switchParts(row, true, dpi); buttons[whyItem].Max.X+s(pad) > track.Min.X {
				t.Errorf("%d DPI: why? at %v is too close to the switch at %v", dpi, buttons[whyItem], track)
			}
			fits(f.small, "Schedule from 10:30 PM. 15 games couldn't be read", inside-2*s(messagePad))
			fits(f.notice, "Getting yesterday's games…", inside)
			head := inside - 2*s(menuHeadPad) - c.TextSize(f.notice, menuTitle).X - s(pad)
			for _, team := range games.Teams {
				fits(f.day, team.Name, head)
			}
			for _, digit := range strings.Split("0123456789", "") {
				fits(f.score, digit, f.digit)
			}
		}); err != nil {
			t.Fatal(err)
		}
	}
}

// Windows uses another font, without a word, when it doesn't know a name.
func TestFontName(t *testing.T) {
	f, err := makeFonts(192)
	if err != nil {
		t.Fatal(err)
	}
	defer f.delete()
	const text = "Getting yesterday's games"
	width := func(font win.Font) (width int) {
		if err := win.Measure(func(c win.Canvas) { width = c.TextSize(font, text).X }); err != nil {
			t.Fatal(err)
		}
		return width
	}
	other, err := win.NewFont("No such font", fontWeight, scale(14, 192))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Delete()
	if got, not := width(f.small), width(other); got >= not {
		t.Errorf("%s: the text is %d wide, and %d in a font that isn't condensed", fontName, got, not)
	}
}
