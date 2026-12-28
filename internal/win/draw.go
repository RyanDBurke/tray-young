package win

import (
	"errors"
	"image"
	"image/color"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateFontIndirectW    = gdi32.NewProc("CreateFontIndirectW")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procExtTextOutW            = gdi32.NewProc("ExtTextOutW")
	procGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procSetBkColor             = gdi32.NewProc("SetBkColor")
	procSetBkMode              = gdi32.NewProc("SetBkMode")
	procSetTextColor           = gdi32.NewProc("SetTextColor")

	procBeginPaint                 = user32.NewProc("BeginPaint")
	procEndPaint                   = user32.NewProc("EndPaint")
	procSystemParametersInfoForDpi = user32.NewProc("SystemParametersInfoForDpi")
)

const (
	spiGetNonClientMetrics = 0x0029
	bkTransparent          = 1 // text is drawn over what's there
	etoOpaque              = 2 // ExtTextOut fills the box
	srcCopy                = 0x00CC0020
)

// LOGFONTW describes a font.
type LOGFONTW struct {
	Height, Width, Escapement, Orientation, Weight       int32
	Italic, Underline, StrikeOut, CharSet                uint8
	OutPrecision, ClipPrecision, Quality, PitchAndFamily uint8
	FaceName                                             [32]uint16
}

// NONCLIENTMETRICSW has the fonts and sizes Windows uses around windows.
type NONCLIENTMETRICSW struct {
	CbSize                          uint32
	BorderWidth                     int32
	ScrollWidth, ScrollHeight       int32
	CaptionWidth, CaptionHeight     int32
	CaptionFont                     LOGFONTW
	SmCaptionWidth, SmCaptionHeight int32
	SmCaptionFont                   LOGFONTW
	MenuWidth, MenuHeight           int32
	MenuFont                        LOGFONTW
	StatusFont                      LOGFONTW
	MessageFont                     LOGFONTW
	PaddedBorderWidth               int32
}

// PAINTSTRUCT is what BeginPaint says about the drawing to do.
type PAINTSTRUCT struct {
	Hdc         windows.Handle
	Erase       int32
	Paint       windows.Rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

// Font is a font at one size. Free it with Delete.
type Font struct {
	handle windows.Handle
}

// MenuFont makes the font of Windows' menus, in the size for a scaling.
func MenuFont(dpi int) (Font, error) {
	var m NONCLIENTMETRICSW
	m.CbSize = uint32(unsafe.Sizeof(m))
	ok, _, err := procSystemParametersInfoForDpi.Call(spiGetNonClientMetrics, uintptr(m.CbSize),
		uintptr(unsafe.Pointer(&m)), 0, uintptr(dpi))
	if ok == 0 {
		return Font{}, callErr("SystemParametersInfoForDpi", err)
	}
	f, _, err := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&m.MenuFont)))
	if f == 0 {
		return Font{}, callErr("CreateFontIndirectW", err)
	}
	return Font{windows.Handle(f)}, nil
}

// Delete frees the font.
func (f Font) Delete() {
	procDeleteObject.Call(uintptr(f.handle))
}

// Canvas is a picture to draw on. Text is in the font it was made with.
type Canvas struct {
	dc windows.Handle
}

// Measure calls measure with a Canvas that's only for TextSize.
func (f Font) Measure(measure func(Canvas)) error {
	dc, _, err := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return callErr("CreateCompatibleDC", err)
	}
	defer procDeleteDC.Call(dc)
	old, _, _ := procSelectObject.Call(dc, uintptr(f.handle))
	defer procSelectObject.Call(dc, old)
	measure(Canvas{windows.Handle(dc)})
	return nil
}

// Paint draws a window of the given size, in answer to WM_PAINT. The picture is
// made out of sight and copied to the window in one step, so that a half-drawn
// one never shows.
func (f Font) Paint(hwnd windows.HWND, size image.Point, draw func(Canvas)) error {
	var ps PAINTSTRUCT
	// Even if the rest fails, this tells Windows that the message was handled.
	// Otherwise it would send it again and again.
	screen, _, err := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	if screen == 0 {
		return callErr("BeginPaint", err)
	}
	defer func() { procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps))) }()

	bitmap, _, err := procCreateCompatibleBitmap.Call(screen, uintptr(size.X), uintptr(size.Y))
	if bitmap == 0 {
		return callErr("CreateCompatibleBitmap", err)
	}
	defer procDeleteObject.Call(bitmap)

	var copyErr error
	err = f.Measure(func(c Canvas) {
		old, _, _ := procSelectObject.Call(uintptr(c.dc), bitmap)
		defer procSelectObject.Call(uintptr(c.dc), old)
		procSetBkMode.Call(uintptr(c.dc), bkTransparent)
		draw(c)
		ok, _, err := procBitBlt.Call(screen, 0, 0, uintptr(size.X), uintptr(size.Y), uintptr(c.dc), 0, 0, srcCopy)
		if ok == 0 {
			copyErr = callErr("BitBlt", err)
		}
	})
	return errors.Join(err, copyErr)
}

// TextSize is how many pixels a line of text takes.
func (c Canvas) TextSize(text string) image.Point {
	u := utf16(text)
	if len(u) == 0 {
		return image.Point{}
	}
	var size struct{ X, Y int32 }
	procGetTextExtentPoint32W.Call(uintptr(c.dc), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)),
		uintptr(unsafe.Pointer(&size)))
	return image.Pt(int(size.X), int(size.Y))
}

// Text writes a line of text with its top left corner at a point.
func (c Canvas) Text(at image.Point, text string, col color.RGBA) {
	u := utf16(text)
	if len(u) == 0 {
		return
	}
	procSetTextColor.Call(uintptr(c.dc), colorRef(col))
	procExtTextOutW.Call(uintptr(c.dc), uintptr(at.X), uintptr(at.Y), 0, 0,
		uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), 0)
}

// Fill fills a box with a color.
func (c Canvas) Fill(box image.Rectangle, col color.RGBA) {
	r := windows.Rect{Left: int32(box.Min.X), Top: int32(box.Min.Y), Right: int32(box.Max.X), Bottom: int32(box.Max.Y)}
	procSetBkColor.Call(uintptr(c.dc), colorRef(col))
	// Writing no text in an opaque box only fills it.
	procExtTextOutW.Call(uintptr(c.dc), 0, 0, etoOpaque, uintptr(unsafe.Pointer(&r)), 0, 0, 0)
}

// utf16 is text the way Windows takes it along with its length, so without a
// zero at the end. Text with a zero character in it comes out empty.
func utf16(text string) []uint16 {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return nil
	}
	return u[:len(u)-1]
}

// colorRef is a color as a COLORREF: blue, green and red, from the high byte.
func colorRef(c color.RGBA) uintptr {
	return uintptr(c.B)<<16 | uintptr(c.G)<<8 | uintptr(c.R)
}
