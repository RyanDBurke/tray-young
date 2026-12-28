package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"github.com/RyanDBurke/tray-young/internal/art"
)

// The exe's committed icon must match the drawing. If this fails, run the
// commands at the top of main.go.
func TestCommittedIcon(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		data, err := os.ReadFile("../../cmd/tray-young/rsrc_windows_" + arch + ".syso")
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, part := range bytes.SplitAfter(data, []byte("IEND")) {
			start := bytes.Index(part, []byte("\x89PNG\r\n\x1a\n"))
			if start < 0 {
				continue
			}
			// A PNG ends with a 4-byte checksum after IEND, which is always
			// the same.
			img, err := png.Decode(bytes.NewReader(append(bytes.Clone(part[start:]), 0xAE, 0x42, 0x60, 0x82)))
			if err != nil {
				t.Fatal(err)
			}
			found++
			if size := img.Bounds().Dx(); !same(img, art.Ball(size)) {
				t.Errorf("%s: the %d px icon isn't the current drawing", arch, size)
			}
		}
		if found != len(sizes) {
			t.Errorf("%s: has %d pictures, want %d", arch, found, len(sizes))
		}
	}
}

func same(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := range a.Bounds().Dy() {
		for x := range a.Bounds().Dx() {
			if color.NRGBAModel.Convert(a.At(x, y)) != color.NRGBAModel.Convert(b.At(x, y)) {
				return false
			}
		}
	}
	return true
}
