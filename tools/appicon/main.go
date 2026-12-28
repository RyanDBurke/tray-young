// Command appicon makes dist/tray-young.ico, the exe's icon, from the
// basketball in internal/art. It's a developer tool, not part of the app.
//
// After changing the drawing, run these from the repo root and commit the .syso
// files, which `go build` links in by itself:
//
//	go run ./tools/appicon
//	go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64,arm64 --manifest none --icon dist/tray-young.ico --out cmd/tray-young/rsrc
//
// go-winres could take the drawing itself, but leaves stray black pixels around
// it at the small sizes.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"os"

	"github.com/RyanDBurke/tray-young/internal/art"
)

// sizes are what Explorer, the taskbar and Task Manager use at the usual
// display scalings.
var sizes = []int{16, 20, 24, 32, 40, 48, 64, 96, 128, 256}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "appicon:", err)
		os.Exit(1)
	}
}

func run() error {
	ico, err := makeICO()
	if err != nil {
		return err
	}
	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}
	return os.WriteFile("dist/tray-young.ico", ico, 0o644)
}

// makeICO returns an .ico file with the basketball at every size: a header, an
// entry for each picture, then the pictures as PNGs.
func makeICO() ([]byte, error) {
	const headerSize, entrySize = 6, 16
	var entries, pictures []byte
	for _, size := range sizes {
		var b bytes.Buffer
		if err := png.Encode(&b, art.Ball(size)); err != nil {
			return nil, err
		}
		offset := headerSize + entrySize*len(sizes) + len(pictures)
		// The width and height are a byte each, so 256 becomes 0, as it should.
		// Then come the palette's size, a zero, 1 plane and 32 bits per pixel.
		entries = append(entries, byte(size), byte(size), 0, 0, 1, 0, 32, 0)
		entries = binary.LittleEndian.AppendUint32(entries, uint32(b.Len()))
		entries = binary.LittleEndian.AppendUint32(entries, uint32(offset))
		pictures = append(pictures, b.Bytes()...)
	}
	header := []byte{0, 0, 1, 0, byte(len(sizes)), 0} // 1 means icon
	return append(append(header, entries...), pictures...), nil
}
