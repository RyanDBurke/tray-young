package win

import (
	"fmt"
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procCreateBitmap       = gdi32.NewProc("CreateBitmap")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procCreateIconIndirect = user32.NewProc("CreateIconIndirect")
	procDestroyIcon        = user32.NewProc("DestroyIcon")
)

// BITMAPINFOHEADER describes a bitmap's pixels.
type BITMAPINFOHEADER struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// ICONINFO describes an icon for CreateIconIndirect.
type ICONINFO struct {
	FIcon    int32 // 1 = icon, 0 = cursor
	XHotspot uint32
	YHotspot uint32
	HbmMask  windows.Handle
	HbmColor windows.Handle
}

// CreateIcon makes a Windows icon of img. Free it with DestroyIcon.
func CreateIcon(img *image.NRGBA) (windows.Handle, error) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	bits, pixels, err := newBitmap(w, h)
	if err != nil {
		return 0, err
	}
	copy(pixels, bgra(img))
	defer procDeleteObject.Call(uintptr(bits))

	// The mask bitmap: 1 bit per pixel, all zero. With a 32-bit color bitmap,
	// Windows uses its alpha channel for transparency instead of the mask.
	mask, _, err := procCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	if mask == 0 {
		return 0, callErr("CreateBitmap", err)
	}
	defer procDeleteObject.Call(mask)

	// CreateIconIndirect copies both bitmaps, so they're freed above.
	ii := ICONINFO{FIcon: 1, HbmMask: windows.Handle(mask), HbmColor: bits}
	icon, _, err := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	if icon == 0 {
		return 0, callErr("CreateIconIndirect", err)
	}
	return windows.Handle(icon), nil
}

// DestroyIcon frees an icon made by CreateIcon.
func DestroyIcon(icon windows.Handle) {
	procDestroyIcon.Call(uintptr(icon))
}

// newBitmap makes a 32-bit bitmap, all zero. Its pixels are 4 bytes each, top row
// first, and can be written until it's freed with DeleteObject.
func newBitmap(w, h int) (bitmap windows.Handle, pixels []byte, err error) {
	if w <= 0 || h <= 0 {
		return 0, nil, fmt.Errorf("newBitmap: %d×%d", w, h)
	}
	// A negative height means rows run top to bottom, matching Go images.
	bi := BITMAPINFOHEADER{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	bmp, _, err := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return 0, nil, callErr("CreateDIBSection", err)
	}
	return windows.Handle(bmp), unsafe.Slice((*byte)(bits), w*h*4), nil
}

// bgra returns img's pixels, top row first, as blue, green, red, alpha bytes:
// the order Windows wants.
func bgra(img *image.NRGBA) []byte {
	b := img.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			out = append(out, c.B, c.G, c.R, c.A)
		}
	}
	return out
}
