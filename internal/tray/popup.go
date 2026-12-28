package tray

import (
	"image"
	"image/color"
	"slices"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// popup is the list of a day's games, shown while the mouse is on the icon or on
// the popup itself. Windows' own hover text is too short for it. Only the tray's
// thread touches it.
type popup struct {
	hwnd      windows.HWND
	failed    bool   // it couldn't be made or shown, so Windows' hover text is used
	dayPicked func() // called when the user has picked another day

	open       bool
	byKeyboard bool
	front      windows.HWND // the window in front when it opened

	// Set when it opens. The icon is only looked up then, so that the popup
	// stays where it is.
	icon, work image.Rectangle
	dpi        int
	font       win.Font
	light      bool
	day        whichDay
	ticksOff   int // how many timer ticks in a row the mouse has been elsewhere

	// What it shows. Only set while it's open.
	rows   []row
	drawn  whichDay
	layout layout
	at     image.Rectangle
}

// create makes the popup's window, hidden.
func (p *popup) create(instance windows.Handle, dayPicked func()) {
	var err error
	p.hwnd, err = win.CreatePopupWindow(windows.StringToUTF16Ptr("TrayYoungPopup"), instance, windows.NewCallback(p.wndProc))
	p.failed = err != nil
	p.dayPicked = dayPicked
}

// openAt gets the popup ready to open on today's games, by the icon. update then
// shows it.
func (p *popup) openAt(icon image.Rectangle, byKeyboard bool) error {
	work, err := win.WorkArea(icon)
	if err != nil {
		return err
	}
	dpi := win.TaskbarDPI()
	font, err := win.MenuFont(dpi)
	if err != nil {
		return err
	}
	p.open, p.byKeyboard, p.front = true, byKeyboard, windows.GetForegroundWindow()
	p.icon, p.work, p.dpi, p.font, p.light = icon, work, dpi, font, win.LightApps()
	p.day, p.ticksOff = today, 0
	return nil
}

// update brings an open popup up to date. teams are the user's.
func (p *popup) update(scores *refresh.Scores, teams []string) error {
	var days [dayCount][]row
	var all []row
	for day := range dayCount {
		days[day] = popupRows(scoresOf(scores, day), day, clockText, teams)
		all = append(all, days[day]...)
	}

	gap := scale(screenGap, p.dpi)
	var rows []row
	var l layout
	var at image.Rectangle
	if err := p.font.Measure(func(c win.Canvas) {
		textHeight := c.TextSize("0").Y
		most, tight := roomForRows(p.work.Dy()-2*gap, textHeight, p.dpi)
		rows = cutRows(days[p.day], most)
		l = layOut(all, tight, textHeight, p.dpi, func(s string) int { return c.TextSize(s).X })
		room, daysOnTop := place(l.withRows(most, false).size, p.icon, p.work, gap)
		l = l.withRows(len(rows), daysOnTop)
		at = shorten(room, l.size.Y, daysOnTop)
	}); err != nil {
		return err
	}
	if slices.Equal(rows, p.rows) && l == p.layout && p.day == p.drawn {
		return nil // nothing to redraw
	}
	p.rows, p.layout, p.drawn, p.at = rows, l, p.day, at
	return win.ShowPopup(p.hwnd, at)
}

func (p *popup) close() {
	if !p.open {
		return
	}
	win.HidePopup(p.hwnd)
	p.font.Delete()
	p.open, p.rows, p.layout, p.at = false, nil, layout{}, image.Rectangle{}
}

// left reports whether the user has moved on. It's called at every tick of the
// popup timer.
func (p *popup) left() bool {
	if p.byKeyboard {
		return windows.GetForegroundWindow() != p.front
	}
	return p.mouseLeft(mouseIn(p.icon) || mouseIn(p.at))
}

// mouseLeft reports whether the mouse has been off the icon and the popup for
// long enough to close it, given whether it's on them at this tick. Between the
// two is a gap, which takes a moment to cross.
func (p *popup) mouseLeft(on bool) bool {
	if on {
		p.ticksOff = 0
		return false
	}
	p.ticksOff++
	return p.ticksOff >= popupTicksOff
}

func mouseIn(r image.Rectangle) bool {
	at, err := win.GetCursorPos()
	return err == nil && image.Pt(int(at.X), int(at.Y)).In(r)
}

// wndProc handles every message sent to the popup's window.
func (p *popup) wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case win.WM_PAINT:
		if p.open {
			_ = p.font.Paint(hwnd, p.layout.size, p.draw) // there's nothing better to show
			return 0
		}
	case win.WM_ERASEBKGND:
		return 1 // draw covers everything, and erasing first would flicker
	case win.WM_MOUSEACTIVATE:
		return win.MA_NOACTIVATE
	case win.WM_LBUTTONDOWN:
		// lParam is where, from the popup's top left corner.
		at := image.Pt(int(int16(lParam)), int(int16(lParam>>16)))
		if day, ok := p.layout.dayAt(at); ok && p.open && day != p.day {
			p.day = day
			p.dayPicked()
		}
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

// palette is the popup's colors, which are those of Windows' menus. chipLine is
// around each team's color, so that a black one shows on a dark popup. chosen is
// behind the chosen day.
type palette struct {
	back, text, dim, chipLine, chosen color.RGBA
}

var (
	darkPalette  = palette{back: gray(0x2C), text: gray(0xFF), dim: gray(0xA6), chipLine: gray(0x80), chosen: gray(0x4A)}
	lightPalette = palette{back: gray(0xF9), text: gray(0x1B), dim: gray(0x66), chipLine: gray(0xBB), chosen: gray(0xDC)}
)

func gray(level uint8) color.RGBA {
	return color.RGBA{R: level, G: level, B: level, A: 0xFF}
}

func (p *popup) draw(c win.Canvas) {
	colors, l := darkPalette, p.layout
	if p.light {
		colors = lightPalette
	}
	c.Fill(image.Rectangle{Max: l.size}, colors.back)
	for day, box := range l.days {
		col := colors.dim
		if whichDay(day) == p.day {
			c.Fill(box, colors.chosen)
			col = colors.text
		}
		size := c.TextSize(dayNames[day])
		c.Text(box.Min.Add(box.Size().Sub(size).Div(2)), dayNames[day], col)
	}
	for i, r := range p.rows {
		col := colors.text
		if r.dim {
			col = colors.dim
		}
		top := l.top + i*l.rowHeight
		y := top + (l.rowHeight-l.textHeight)/2
		if r.text != "" {
			c.Text(image.Pt(l.sidePad, y), r.text, col)
			continue
		}
		if r.mine {
			pad, line := scale(ringPad, l.dpi), scale(ringLine, l.dpi)
			ring := image.Rect(pad, top, l.size.X-pad, top+l.rowHeight)
			if i > 0 && p.rows[i-1].mine {
				ring.Min.Y -= line // share the line between them
			}
			frame(c, ring, line, col, colors.back)
			// The star goes in the space before the status.
			left, right := l.left[colHomeScore]+l.width[colHomeScore], l.left[colStatus]
			c.Text(image.Pt((left+right-c.TextSize(star).X)/2, y), star, col)
		}
		for column, text := range r.cells {
			x := l.left[column]
			switch column {
			case colAway, colHome:
				box := image.Rect(x, y, x+l.width[column], y+l.textHeight)
				drawTeam(c, box, scale(chipLine, l.dpi), text, col, colors.chipLine)
				continue
			case colAwayScore, colHomeScore: // line up the digits
				x += l.width[column] - c.TextSize(text).X
			}
			c.Text(image.Pt(x, y), text, col)
		}
	}
}

// star marks a game of the user's teams, along with the ring around its row.
const star = "★"

// drawTeam writes a team's abbreviation in the middle of a box in its color. A
// team without one, such as an All-Star team, is only written, in textColor.
func drawTeam(c win.Canvas, box image.Rectangle, line int, abbr string, textColor, lineColor color.RGBA) {
	if team, ok := games.FindTeam(abbr); ok {
		frame(c, box, line, lineColor, team.Color)
		textColor = gray(0xFF)
		if team.BlackText {
			textColor = gray(0)
		}
	}
	x := box.Min.X + (box.Dx()-c.TextSize(abbr).X)/2
	c.Text(image.Pt(x, box.Min.Y), abbr, textColor)
}

// frame fills a box, with a line of some width just inside its edges.
func frame(c win.Canvas, box image.Rectangle, width int, line, fill color.RGBA) {
	c.Fill(box, line)
	c.Fill(box.Inset(width), fill)
}
