package shapes

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bstkhq/go-shapes/internal/pixcheck"
)

func TestFillRect4RCopyBounds(t *testing.T) {
	background := color.RGBA{R: 255, A: 255}
	type sample struct {
		point image.Point
		want  color.RGBA
	}
	tests := []struct {
		name      string
		roundings [4]float32
		samples   []sample
	}{
		{
			name:      "asymmetric inset",
			roundings: [4]float32{-120, 0, 0, 0},
			samples: []sample{
				{image.Pt(0, 90), background},  // left of the visible bounds
				{image.Pt(95, 0), background},  // above the visible bounds
				{image.Pt(4, 4), color.RGBA{}}, // cut corner inside the bounds
				{image.Pt(90, 90), color.RGBA{255, 255, 255, 255}},
			},
		},
		{
			name:      "bottom-right inset",
			roundings: [4]float32{0, 0, -120, 0},
			samples: []sample{
				{image.Pt(99, 9), background},
				{image.Pt(4, 99), background},
				{image.Pt(95, 95), color.RGBA{}},
				{image.Pt(9, 9), color.RGBA{255, 255, 255, 255}},
			},
		},
		{
			name:      "intersecting adjacent corners",
			roundings: [4]float32{-80, -80, 0, 0},
			samples: []sample{
				{image.Pt(50, 5), background},
				{image.Pt(10, 6), color.RGBA{}},
				{image.Pt(50, 10), color.RGBA{255, 255, 255, 255}},
			},
		},
		{
			name:      "intersecting opposite corners",
			roundings: [4]float32{-170, 0, -170, 0},
			samples: []sample{
				{image.Pt(42, 50), background},
				{image.Pt(50, 42), background},
				{image.Pt(57, 50), background},
				{image.Pt(50, 57), background},
				{image.Pt(43, 43), color.RGBA{}},
			},
		},
		{
			name:      "uniform overlapping corners",
			roundings: [4]float32{-80, -80, -80, -80},
			samples: []sample{
				{image.Pt(5, 50), background},
				{image.Pt(50, 5), background},
				{image.Pt(94, 50), background},
				{image.Pt(50, 94), background},
				{image.Pt(50, 50), color.RGBA{255, 255, 255, 255}},
			},
		},
		{
			name:      "collapsed",
			roundings: [4]float32{-180, 0, -180, 0},
			samples:   []sample{{image.Pt(50, 50), background}},
		},
	}

	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.White)
		r.Options().Blend = ebiten.BlendCopy
		for _, test := range tests {
			target := ebiten.NewImage(100, 100)
			target.Fill(background)
			roundings := test.roundings
			r.FillRect4R(target, 0, 0, 100, 100, roundings[0], roundings[1], roundings[2], roundings[3])
			got := pixcheck.Read(target)
			for _, sample := range test.samples {
				if pixel := got.RGBAAt(sample.point.X, sample.point.Y); pixel != sample.want {
					t.Errorf("%s, pixel %v = %v, want %v", test.name, sample.point, pixel, sample.want)
				}
			}
		}
	})
}

// A stroke covers the rect a fill of its outer edge would, except for a hole
// inset by the total thickness, which disappears once the stroke is thick
// enough to cover the whole rect. With a translucent color, triangles that
// overlap would blend some pixels twice, which happened when thick strokes
// inverted the inner rect.
func TestStrokeIntRectNoOverlap(t *testing.T) {
	sizes := []image.Point{{60, 24}, {61, 25}, {80, 1}, {80, 0}, {0, 0}}
	var thicknesses []struct{ in, out int }
	for in := range 15 { // inner thickness only, up to past half of every size
		thicknesses = append(thicknesses, struct{ in, out int }{in, 0})
	}
	thicknesses = append(thicknesses, []struct{ in, out int }{{40, 0}, {0, 3}, {4, 4}, {10, 10}, {3, 12}}...)

	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 1}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{128, 128, 128, 128})
		for _, size := range sizes {
			for _, thick := range thicknesses {
				if thick.in+thick.out == 0 {
					continue // nothing to draw
				}
				rect := RectWithSize(8, 8, size.X, size.Y)
				outer := rect.Inset(-thick.out)
				stroke := ebiten.NewImage(100, 60)
				r.StrokeIntRect(stroke, rect, thick.in, thick.out)
				fill := ebiten.NewImage(100, 60)
				r.FillIntRect(fill, outer, 0)

				// Inset returns an empty rect near the center when the
				// thickness is more than half of a side
				want := pixcheck.Read(fill)
				hole := outer.Inset(thick.in + thick.out)
				for y := hole.Min.Y; y < hole.Max.Y; y++ {
					for x := hole.Min.X; x < hole.Max.X; x++ {
						want.SetRGBA(x, y, color.RGBA{})
					}
				}
				label := fmt.Sprintf("size %v, in %d, out %d", size, thick.in, thick.out)
				report.CompareRGBA(label, pixcheck.Read(stroke), want)
			}
		}
	})
	report.Check(t)
}
