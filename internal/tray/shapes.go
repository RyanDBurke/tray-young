package tray

import (
	"image"
	"image/color"
	"math"
)

// shapes makes the popup's shapes, as masks for win.Canvas.Shape. The same few
// come back many times in a popup, so it keeps them.
type shapes map[shape]*image.Alpha

// shape is one of the shapes at one size, in pixels.
type shape struct {
	kind   shapeKind
	size   image.Point
	radius int // of a box's corners
	line   int // how wide an outline is
}

type shapeKind int

const (
	boxShape     shapeKind = iota // with round corners
	outlineShape                  // the edge of such a box, inside its size
	starShape
	arrowShape // points left, at the score it's next to
)

func (s shapes) mask(want shape) *image.Alpha {
	mask, ok := s[want]
	if !ok {
		mask = want.draw()
		s[want] = mask
	}
	return mask
}

// The corners of the star and the arrow, in a box 1 wide and 1 high.
var (
	starCorners = [][2]float64{
		{.5, .05}, {.633, .342}, {.95, .375}, {.717, .592}, {.783, .908},
		{.5, .75}, {.217, .908}, {.283, .592}, {.05, .375}, {.367, .342},
	}
	arrowCorners = [][2]float64{{1, 0}, {1, 1}, {0, .5}}
)

func (s shape) draw() *image.Alpha {
	switch s.kind {
	case starShape:
		return drawPolygon(s.size, starCorners)
	case arrowShape:
		return drawPolygon(s.size, arrowCorners)
	}
	mask := image.NewAlpha(image.Rectangle{Max: s.size})
	for y := range s.size.Y {
		for x := range s.size.X {
			// How much of the pixel is inside, judging by how far its middle is
			// from the edge.
			out := s.distance(x, y)
			part := cover(out)
			if s.kind == outlineShape {
				part -= cover(out + float64(s.line))
			}
			mask.SetAlpha(x, y, color.Alpha{A: uint8(math.Round(part * 255))})
		}
	}
	return mask
}

// distance is how far the middle of a pixel is outside a box with round corners.
// It's below 0 inside.
func (s shape) distance(x, y int) float64 {
	r := float64(s.radius)
	// From the straight part of the edges, which is the same on all four sides.
	dx := math.Abs(float64(x)+.5-float64(s.size.X)/2) - (float64(s.size.X)/2 - r)
	dy := math.Abs(float64(y)+.5-float64(s.size.Y)/2) - (float64(s.size.Y)/2 - r)
	return math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0) - r
}

// cover is how much of a pixel is inside an edge, from 0 to 1, when its middle is
// some distance outside it.
func cover(out float64) float64 {
	return min(max(.5-out, 0), 1)
}

// drawPolygon fills a shape with straight sides. Each pixel is as opaque as the
// part of it that's inside, of 8 by 8 points.
func drawPolygon(size image.Point, corners [][2]float64) *image.Alpha {
	const points = 8
	mask := image.NewAlpha(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			inside := 0
			for i := range points * points {
				px := (float64(x) + (float64(i%points)+.5)/points) / float64(size.X)
				py := (float64(y) + (float64(i/points)+.5)/points) / float64(size.Y)
				if within(px, py, corners) {
					inside++
				}
			}
			mask.SetAlpha(x, y, color.Alpha{A: uint8(inside * 255 / (points * points))})
		}
	}
	return mask
}

// within reports whether a point is inside a shape: a line from it to the right
// then crosses the sides an odd number of times.
func within(x, y float64, corners [][2]float64) (in bool) {
	a := corners[len(corners)-1]
	for _, b := range corners {
		if (a[1] > y) != (b[1] > y) && x < a[0]+(y-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
			in = !in
		}
		a = b
	}
	return in
}
