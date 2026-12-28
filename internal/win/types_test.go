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

func TestTrayIconSize(t *testing.T) {
	if size := TrayIconSize(); size < 16 || size > 80 {
		t.Errorf("got %d", size)
	}
}
