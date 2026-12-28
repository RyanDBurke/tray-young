package tray

import (
	"image"
	"image/color"
	"slices"
	"time"

	"golang.org/x/sys/windows"

	"github.com/RyanDBurke/tray-young/internal/games"
	"github.com/RyanDBurke/tray-young/internal/refresh"
	"github.com/RyanDBurke/tray-young/internal/win"
)

// popup is the list of games shown while the mouse is on the icon. Windows'
// own hover text is too short for it. Only the tray's thread touches it.
type popup struct {
	hwnd   windows.HWND
	failed bool // it couldn't be made or shown, so Windows' hover text is used

	open       bool
	byKeyboard bool
	front      windows.HWND // the window in front when it opened

	// Only set while it's open.
	rows   []row
	layout layout
	font   win.Font
	light  bool
}

// create makes the popup's window, hidden.
func (p *popup) create(instance windows.Handle) {
	var err error
	p.hwnd, err = win.CreatePopupWindow(windows.StringToUTF16Ptr("TrayYoungPopup"), instance, windows.NewCallback(p.wndProc))
	p.failed = err != nil
}

// show opens the popup by the icon, or brings an open one up to date. icon is
// where the icon is, and teams the user's teams.
func (p *popup) show(icon image.Rectangle, scores *refresh.Scores, teams []string) error {
	work, err := win.WorkArea(icon)
	if err != nil {
		return err
	}
	dpi := win.TaskbarDPI()
	if !p.open {
		if p.font, err = win.MenuFont(dpi); err != nil {
			return err
		}
		p.open, p.light, p.front = true, win.LightApps(), windows.GetForegroundWindow()
	}

	today, lastNight := popupRows(scores, time.Now(), clockText, teams)
	var rows []row
	var l layout
	gap := scale(screenGap, dpi)
	if err := p.font.Measure(func(c win.Canvas) {
		textHeight := c.TextSize("0").Y
		most, mostTight := rowsThatFit(work.Dy()-2*gap, textHeight, dpi)
		var tight bool
		rows, tight = joinRows(today, lastNight, most, mostTight)
		l = layOut(rows, tight, textHeight, dpi, func(s string) int { return c.TextSize(s).X })
	}); err != nil {
		p.close()
		return err
	}
	if slices.Equal(rows, p.rows) && l == p.layout {
		return nil // nothing to redraw
	}
	p.rows, p.layout = rows, l
	if err := win.ShowPopup(p.hwnd, place(l.size, icon, work, gap)); err != nil {
		p.close()
		return err
	}
	return nil
}

func (p *popup) close() {
	if !p.open {
		return
	}
	win.HidePopup(p.hwnd)
	p.font.Delete()
	p.open, p.rows, p.layout = false, nil, layout{}
}

// left reports whether the user has moved on, given where the icon is.
func (p *popup) left(icon image.Rectangle) bool {
	if p.byKeyboard {
		return windows.GetForegroundWindow() != p.front
	}
	return !mouseIn(icon)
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
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

// palette is the popup's colors, which are those of Windows' menus. chipLine is
// around each team's color, so that a black one shows on a dark popup.
type palette struct {
	back, text, dim, chipLine color.RGBA
}

var (
	darkPalette  = palette{back: gray(0x2C), text: gray(0xFF), dim: gray(0xA6), chipLine: gray(0x80)}
	lightPalette = palette{back: gray(0xF9), text: gray(0x1B), dim: gray(0x66), chipLine: gray(0xBB)}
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
