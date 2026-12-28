// Package art has the hand-drawn pictures, at whatever size they're needed: the
// basketball, which is the tray icon, and the star next to the user's teams.
//
// The exe's own icon is made from the same drawing. After changing ball.png,
// remake it: see tools/appicon.
package art

import (
	"bytes"
	_ "embed" // for the pictures
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"
)

var (
	//go:embed ball.png
	ballPNG []byte
	//go:embed star.png
	starPNG []byte

	// As drawn, on a transparent background: the ball is orange with black
	// lines and a white outline, and the star is all yellow.
	ball = sync.OnceValue(func() *image.NRGBA { return decode(ballPNG) })
	star = sync.OnceValue(func() *image.NRGBA { return decode(starPNG) })
)

func decode(file []byte) *image.NRGBA {
	src, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		panic(err) // the picture is built in, and a test decodes it
	}
	img := image.NewNRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	return img
}

// Ball returns the basketball, size pixels square.
func Ball(size int) *image.NRGBA {
	return shrink(ball(), size)
}

// Star returns the star, in the middle of a square of size pixels. It's wider
// than it's high.
func Star(size int) *image.NRGBA {
	return shrink(star(), size)
}

// shrink fits img in the middle of a transparent square, size pixels wide. Each
// pixel is the average of the part of img it covers. Colors count by how opaque
// they are, so the transparent background doesn't darken the edges.
func shrink(img *image.NRGBA, size int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	side := max(w, h)
	left, top := (side-w)/2, (side-h)/2
	// In units of 1/size of a source pixel, source pixels are size wide and
	// output pixels side wide, so every overlap is a whole number.
	overlap := func(out, src int) int {
		return min((out+1)*side, (src+1)*size) - max(out*side, src*size)
	}
	for y := range size {
		for x := range size {
			var r, g, b, a int
			for sy := y * side / size; sy*size < (y+1)*side; sy++ {
				for sx := x * side / size; sx*size < (x+1)*side; sx++ {
					// Outside img this is transparent.
					c := img.NRGBAAt(sx-left, sy-top)
					weight := int(c.A) * overlap(x, sx) * overlap(y, sy)
					r += int(c.R) * weight
					g += int(c.G) * weight
					b += int(c.B) * weight
					a += weight
				}
			}
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{
					R: uint8(r / a), G: uint8(g / a), B: uint8(b / a), A: uint8(a / (side * side)),
				})
			}
		}
	}
	return out
}
