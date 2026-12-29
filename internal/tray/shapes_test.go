package tray

import (
	"image"
	"testing"
)

func TestShapes(t *testing.T) {
	kept := shapes{}
	for _, size := range []int{12, 18, 24, 46, 92} {
		at := func(s shape, x, y int) uint8 { return kept.mask(s).AlphaAt(x, y).A }
		full := image.Pt(size, size)
		middle := size / 2

		box := shape{kind: boxShape, size: full, radius: 5}
		if at(box, 0, 0) != 0 || at(box, middle, middle) != 255 || at(box, 0, middle) != 255 {
			t.Errorf("box of %d: corner %d, middle %d, side %d", size, at(box, 0, 0), at(box, middle, middle), at(box, 0, middle))
		}
		outline := shape{kind: outlineShape, size: full, radius: 5, line: 2}
		if at(outline, 0, 0) != 0 || at(outline, 1, middle) != 255 || at(outline, 2, middle) != 0 || at(outline, middle, middle) != 0 {
			t.Errorf("outline of %d isn't 2 wide", size)
		}
		arrow := shape{kind: arrowShape, size: full}
		if at(arrow, 0, 0) != 0 || at(arrow, 0, size-1) != 0 || at(arrow, size-2, middle) != 255 {
			t.Errorf("arrow of %d doesn't point left", size)
		}
		gear := shape{kind: gearShape, size: full}
		if at(gear, 0, 0) != 0 || at(gear, middle, middle) != 0 || at(gear, middle, size/4) != 255 {
			t.Errorf("gear of %d: corner %d, hole %d, ring %d", size, at(gear, 0, 0), at(gear, middle, middle), at(gear, middle, size/4))
		}
		glow := shape{kind: glowShape, size: full, line: size / 4}
		if at(glow, 0, 0) != 0 || at(glow, 0, middle) > 10 || at(glow, middle, middle) != 255 {
			t.Errorf("glow of %d: corner %d, side %d, middle %d", size, at(glow, 0, 0), at(glow, 0, middle), at(glow, middle, middle))
		}
		for x := range middle {
			if at(glow, x, middle) > at(glow, x+1, middle) {
				t.Errorf("glow of %d gets fainter toward the middle, at %d", size, x)
			}
		}
		for _, s := range []shape{box, outline, arrow, gear, glow} {
			mask, soft := kept.mask(s), 0
			if mask.Bounds() != (image.Rectangle{Max: full}) {
				t.Errorf("%+v: got %v", s, mask.Bounds())
			}
			for _, a := range mask.Pix {
				if a > 0 && a < 255 {
					soft++
				}
			}
			if soft == 0 {
				t.Errorf("%+v has no smooth edges", s)
			}
		}
	}
	if len(kept) != 5*5 {
		t.Errorf("kept %d shapes, want 25", len(kept))
	}
}
