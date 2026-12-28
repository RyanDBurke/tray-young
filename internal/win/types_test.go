package win

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The sizes must match the Windows headers exactly, or Windows reads the wrong
// bytes. These are for 64-bit, both x64 and ARM64.
func TestStructSizes(t *testing.T) {
	tests := []struct {
		name      string
		got, want uintptr
	}{
		{"NOTIFYICONDATAW", unsafe.Sizeof(NOTIFYICONDATAW{}), 976},
		{"WNDCLASSEXW", unsafe.Sizeof(WNDCLASSEXW{}), 80},
		{"MSG", unsafe.Sizeof(MSG{}), 48},
		{"BITMAPINFOHEADER", unsafe.Sizeof(BITMAPINFOHEADER{}), 40},
		{"ICONINFO", unsafe.Sizeof(ICONINFO{}), 32},
		{"NOTIFYICONIDENTIFIER", unsafe.Sizeof(NOTIFYICONIDENTIFIER{}), 40},
		{"MONITORINFO", unsafe.Sizeof(MONITORINFO{}), 40},
		{"LOGFONTW", unsafe.Sizeof(LOGFONTW{}), 92},
		{"PAINTSTRUCT", unsafe.Sizeof(PAINTSTRUCT{}), 72},
		{"TRACKMOUSEEVENT", unsafe.Sizeof(TRACKMOUSEEVENT{}), 24},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("sizeof(%s) = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestSetTip(t *testing.T) {
	tests := []struct{ name, tip, want string }{
		{"short", "2 live", "2 live"},
		{"too long", strings.Repeat("x", 300), strings.Repeat("x", 127)},
		{"with a zero character", "a\x00b", "a b"},
	}
	for _, tt := range tests {
		var n NOTIFYICONDATAW
		n.SetTip(tt.tip)
		if got := windows.UTF16ToString(n.SzTip[:]); got != tt.want || n.SzTip[127] != 0 {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestCreateIcon(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 2))
	img.SetNRGBA(0, 1, color.NRGBA{R: 1, G: 2, B: 3, A: 4})
	if got, want := bgra(img), []byte{0, 0, 0, 0, 3, 2, 1, 4}; !slices.Equal(got, want) {
		t.Errorf("bgra: got %v, want %v", got, want)
	}
	icon, err := CreateIcon(img)
	if err != nil {
		t.Fatal(err)
	}
	DestroyIcon(icon)
}

func TestShape(t *testing.T) {
	mask := image.NewAlpha(image.Rect(0, 0, 2, 2))
	mask.Pix = []uint8{255, 0, 255, 51}
	red := color.NRGBA{R: 200, A: 255}
	var got []byte
	draw := func(c Canvas) {
		c.Fill(color.NRGBA{R: 100, G: 100, B: 100, A: 255})
		c.Shape(image.Pt(0, 0), mask, red)
		c.Shape(image.Pt(2, -1), mask, red) // partly outside, which is left out
	}
	if err := drawPicture(image.Pt(3, 2), draw, func(c Canvas) { got = slices.Clone(c.pixels) }); err != nil {
		t.Fatal(err)
	}
	gray, full, part := []byte{100, 100, 100, 255}, []byte{0, 0, 200}, []byte{80, 80, 120}
	for i, want := range [][]byte{full, gray, full, full, part, gray} {
		if pixel := got[i*4:][:len(want)]; !slices.Equal(pixel, want) {
			t.Errorf("pixel %d: got %v, want %v", i, pixel, want)
		}
	}
}

func TestImage(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{R: 200, A: 51})
	var got []byte
	if err := drawPicture(image.Pt(2, 1), func(c Canvas) {
		c.Fill(color.NRGBA{R: 100, G: 100, B: 100, A: 255})
		c.Image(image.Pt(0, 0), img)
		c.Image(image.Pt(5, 5), img) // outside, which is left out
	}, func(c Canvas) { got = slices.Clone(c.pixels) }); err != nil {
		t.Fatal(err)
	}
	if want := []byte{3, 2, 1, 255, 80, 80, 120, 255}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestText(t *testing.T) {
	font, err := NewFont("Segoe UI", 400, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer font.Delete()
	var got []byte
	if err := drawPicture(image.Pt(60, 30), func(c Canvas) {
		c.Fill(color.NRGBA{A: 255})
		c.Text(font, image.Pt(0, 0), "Q3", color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		short, long, none := c.TextSize(font, "Q3"), c.TextSize(font, "Q3 4:44"), c.TextSize(font, "a\x00b")
		if short.X <= 0 || long.X <= short.X || none != (image.Point{}) {
			t.Errorf("sizes %v, %v and %v", short, long, none)
		}
	}, func(c Canvas) { procGdiFlush.Call(); got = slices.Clone(c.pixels) }); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got, 255) || slices.Max(got[:3]) != 0 {
		t.Error("the text isn't there")
	}
}

func TestAddFont(t *testing.T) {
	for _, file := range [][]byte{nil, []byte("not a font")} {
		if AddFont(file) == nil {
			t.Errorf("no error for %q", file)
		}
	}
}

func TestTrayIconSize(t *testing.T) {
	if size := TrayIconSize(); size < 16 || size > 80 {
		t.Errorf("got %d", size)
	}
}
