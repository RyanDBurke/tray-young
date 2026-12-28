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

// The two looks must differ by more than color, and the outline must stay
// visible at the smallest sizes.
func TestOutline(t *testing.T) {
	for _, size := range sizes {
		for _, light := range []bool{false, true} {
			img := Outline(size, light)
			if share := solid(img) * 100 / (size * size); share < 15 || share > 55 {
				t.Errorf("size %d, light %v: %d%% is filled", size, light, share)
			}
			for i := 0; i < len(img.Pix); i += 4 {
				if p := img.Pix[i:]; p[3] != 0 && (p[0] != p[1] || p[1] != p[2] || light != (p[0] < 128)) {
					t.Fatalf("size %d, light %v: has a pixel of %v", size, light, p[:4])
				}
			}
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
