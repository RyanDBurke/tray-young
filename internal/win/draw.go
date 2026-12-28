package win

import (
	"errors"
	"image"
	"image/color"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procAddFontMemResourceEx  = gdi32.NewProc("AddFontMemResourceEx")
	procBitBlt                = gdi32.NewProc("BitBlt")
	procCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	procCreateFontIndirectW   = gdi32.NewProc("CreateFontIndirectW")
	procDeleteDC              = gdi32.NewProc("DeleteDC")
	procExtTextOutW           = gdi32.NewProc("ExtTextOutW")
	procGdiFlush              = gdi32.NewProc("GdiFlush")
	procGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")
	procSelectObject          = gdi32.NewProc("SelectObject")
	procSetBkMode             = gdi32.NewProc("SetBkMode")
	procSetTextColor          = gdi32.NewProc("SetTextColor")

	procBeginPaint = user32.NewProc("BeginPaint")
	procEndPaint   = user32.NewProc("EndPaint")
)

const (
	bkTransparent  = 1 // text is drawn over what's there
	defaultCharSet = 1 // DEFAULT_CHARSET, any the font has
	srcCopy        = 0x00CC0020
)

// LOGFONTW describes a font.
type LOGFONTW struct {
	Height, Width, Escapement, Orientation, Weight       int32
	Italic, Underline, StrikeOut, CharSet                uint8
	OutPrecision, ClipPrecision, Quality, PitchAndFamily uint8
	FaceName                                             [32]uint16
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

// AddFont makes a font from a font file's contents, for this program only. It
// stays until the program ends.
func AddFont(file []byte) error {
	if len(file) == 0 {
		return errors.New("AddFont: an empty file")
	}
	var count uint32
	r, _, err := procAddFontMemResourceEx.Call(uintptr(unsafe.Pointer(&file[0])), uintptr(len(file)), 0,
		uintptr(unsafe.Pointer(&count)))
	if r == 0 {
		return callErr("AddFontMemResourceEx", err)
	}
	return nil
}

// Font is a font at one size. Free it with Delete.
type Font struct {
	handle windows.Handle
}

// NewFont makes a font. name is what Windows calls it, weight is 400 for regular
// and 700 for bold, and size is in pixels, as in CSS. If there's no such font,
// Windows uses another one without a word.
func NewFont(name string, weight, size int) (Font, error) {
	// A negative height is the letters' size. A positive one would be the
	// line's.
	lf := LOGFONTW{Height: -int32(size), Weight: int32(weight), CharSet: defaultCharSet}
	copy(lf.FaceName[:len(lf.FaceName)-1], utf16(name))
	f, _, err := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	if f == 0 {
		return Font{}, callErr("CreateFontIndirectW", err)
	}
	return Font{windows.Handle(f)}, nil
}

// Delete frees the font.
func (f Font) Delete() {
	procDeleteObject.Call(uintptr(f.handle))
}

// Canvas is a picture to draw on.
type Canvas struct {
	dc     windows.Handle
	size   image.Point
	pixels []byte // blue, green, red and an unused byte each, top row first
}

// Measure calls measure with a Canvas that's only for TextSize.
func Measure(measure func(Canvas)) error {
	dc, _, err := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return callErr("CreateCompatibleDC", err)
	}
	defer procDeleteDC.Call(dc)
	measure(Canvas{dc: windows.Handle(dc)})
	return nil
}

// drawPicture calls draw with a Canvas of the given size, and then done, while
// the picture still exists.
func drawPicture(size image.Point, draw, done func(Canvas)) error {
	bitmap, pixels, err := newBitmap(size.X, size.Y)
	if err != nil {
		return err
	}
	defer procDeleteObject.Call(uintptr(bitmap))
	return Measure(func(c Canvas) {
		old, _, _ := procSelectObject.Call(uintptr(c.dc), uintptr(bitmap))
		defer procSelectObject.Call(uintptr(c.dc), old)
		procSetBkMode.Call(uintptr(c.dc), bkTransparent)
		c.size, c.pixels = size, pixels
		draw(c)
		done(c)
	})
}

// Paint draws a window of the given size, in answer to WM_PAINT. The picture is
// made out of sight and copied to the window in one step, so that a half-drawn
// one never shows.
func Paint(hwnd windows.HWND, size image.Point, draw func(Canvas)) error {
	var ps PAINTSTRUCT
	// Even if the rest fails, this tells Windows that the message was handled.
	// Otherwise it would send it again and again.
	screen, _, err := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	if screen == 0 {
		return callErr("BeginPaint", err)
	}
	defer func() { procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps))) }()

	var copyErr error
	err = drawPicture(size, draw, func(c Canvas) {
		ok, _, err := procBitBlt.Call(screen, 0, 0, uintptr(size.X), uintptr(size.Y), uintptr(c.dc), 0, 0, srcCopy)
		if ok == 0 {
			copyErr = callErr("BitBlt", err)
		}
	})
	return errors.Join(err, copyErr)
}

// use has the text functions use a font, until the function it returns is
// called. A font in use can't be freed.
func (c Canvas) use(f Font) (restore func()) {
	old, _, _ := procSelectObject.Call(uintptr(c.dc), uintptr(f.handle))
	return func() { procSelectObject.Call(uintptr(c.dc), old) }
}

// TextSize is how many pixels a line of text takes.
func (c Canvas) TextSize(f Font, text string) image.Point {
	u := utf16(text)
	if len(u) == 0 {
		return image.Point{}
	}
	defer c.use(f)()
	var size struct{ X, Y int32 }
	procGetTextExtentPoint32W.Call(uintptr(c.dc), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)),
		uintptr(unsafe.Pointer(&size)))
	return image.Pt(int(size.X), int(size.Y))
}

// Text writes a line of text with its top left corner at a point.
func (c Canvas) Text(f Font, at image.Point, text string, col color.NRGBA) {
	u := utf16(text)
	if len(u) == 0 {
		return
	}
	defer c.use(f)()
	procSetTextColor.Call(uintptr(c.dc), colorRef(col))
	procExtTextOutW.Call(uintptr(c.dc), uintptr(at.X), uintptr(at.Y), 0, 0,
		uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), 0)
}

// Fill gives the whole picture one color.
func (c Canvas) Fill(col color.NRGBA) {
	procGdiFlush.Call()
	for i := 0; i < len(c.pixels); i += 4 {
		copy(c.pixels[i:], []byte{col.B, col.G, col.R, 0xFF})
	}
}

// Shape colors the picture through a mask, whose top left corner goes at a point.
// Where the mask or the color is partly transparent, what's below shows through.
// Windows can't draw smooth edges like that without another library.
func (c Canvas) Shape(at image.Point, mask *image.Alpha, col color.NRGBA) {
	// Windows may still have text to write. It would end up on top.
	procGdiFlush.Call()
	box := mask.Rect.Sub(mask.Rect.Min).Add(at).Intersect(image.Rectangle{Max: c.size})
	from := mask.Rect.Min.Sub(at)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c.blend(x, y, col, int(mask.AlphaAt(x+from.X, y+from.Y).A)*int(col.A)/255)
		}
	}
}

// Image draws a picture with its top left corner at a point. What's below shows
// through where it's transparent.
func (c Canvas) Image(at image.Point, img *image.NRGBA) {
	procGdiFlush.Call() // see Shape
	box := img.Rect.Sub(img.Rect.Min).Add(at).Intersect(image.Rectangle{Max: c.size})
	from := img.Rect.Min.Sub(at)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			col := img.NRGBAAt(x+from.X, y+from.Y)
			c.blend(x, y, col, int(col.A))
		}
	}
}

// blend mixes a color into a pixel. alpha is how much of it, up to 255.
func (c Canvas) blend(x, y int, col color.NRGBA, alpha int) {
	pixel := c.pixels[(y*c.size.X+x)*4:]
	for i, paint := range [3]uint8{col.B, col.G, col.R} {
		pixel[i] = uint8((int(pixel[i])*(255-alpha) + int(paint)*alpha + 127) / 255)
	}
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
func colorRef(c color.NRGBA) uintptr {
	return uintptr(c.B)<<16 | uintptr(c.G)<<8 | uintptr(c.R)
}
