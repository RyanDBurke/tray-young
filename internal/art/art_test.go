package art

import (
	"image"
	"image/color"
	"testing"
)

// 100% to 300% scaling, and an odd one.
var sizes = []int{16, 20, 24, 32, 40, 48, 19}

// solid counts img's pixels that are mostly opaque.
func solid(img *image.NRGBA) (n int) {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 127 {
			n++
		}
	}
	return n
}

func TestBall(t *testing.T) {
	for _, size := range sizes {
		img := Ball(size)
		if img.Bounds() != image.Rect(0, 0, size, size) {
			t.Errorf("size %d: got %v", size, img.Bounds())
		}
		// A circle fills 78% of its square.
		if share := solid(img) * 100 / (size * size); share < 70 || share > 85 {
			t.Errorf("size %d: %d%% is filled", size, share)
		}
		if c := img.NRGBAAt(0, 0); c.A != 0 {
			t.Errorf("size %d: the corner is %v, want transparent", size, c)
		}
	}
}

func TestStar(t *testing.T) {
	for _, size := range []int{14, 21, 28, 42} {
		img := Star(size)
		if img.Bounds() != image.Rect(0, 0, size, size) {
			t.Errorf("size %d: got %v", size, img.Bounds())
		}
		if share := solid(img) * 100 / (size * size); share < 25 || share > 50 {
			t.Errorf("size %d: %d%% is filled", size, share)
		}
		if c := img.NRGBAAt(size/2, size/2); c.A != 255 || c.R < 200 || c.G < 200 || c.B > 50 {
			t.Errorf("size %d: the middle is %v, want yellow", size, c)
		}
	}
}

func TestShrink(t *testing.T) {
	// Two pixels wide and one high: opaque red, then transparent green.
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 200, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{G: 200})
	got := shrink(img, 1).NRGBAAt(0, 0)
	if want := (color.NRGBA{R: 200, A: 63}); got != want {
		t.Errorf("got %v, want %v: a quarter opaque, with no green", got, want)
	}
}
