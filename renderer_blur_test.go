package shapes

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/bstkhq/go-shapes/internal/pixcheck"
	"github.com/hajimehoshi/ebiten/v2"
)

// Checks that blurs and glows treat both axes the same: a left-right gradient
// must give the same result as a top-bottom one, transposed.
func TestBlurGradientSymmetry(t *testing.T) {
	const Pad = 34
	left, right := [4]float32{1, 0, 0, 1}, [4]float32{0, 0.1, 0.4, 0.5}
	light, dark := color.RGBA{230, 210, 220, 255}, color.RGBA{50, 30, 40, 255}

	ops := []struct {
		name             string
		mask, background color.RGBA
		draw             func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32)
	}{
		{"Blur2", light, dark, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.Blur2(target, mask, Pad, Pad, horzRadius, vertRadius)
		}},
		{"Glow2", light, dark, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.Glow2(target, mask, Pad, Pad, horzRadius, vertRadius, 0.4, 0.7)
		}},
		{"GlowDark2", dark, light, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.GlowDark2(target, mask, Pad, Pad, horzRadius, vertRadius, 0.7, 0.4)
		}},
		{"GlowColor2", light, dark, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.GlowColor2(target, mask, Pad, Pad, horzRadius, vertRadius, [3]float32{0.9, 0.8, 0.9}, 0.4, 0.7)
		}},
	}

	// both passes round to 8 bits, in a different order for each axis
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 2}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		for _, op := range ops {
			mask := ebiten.NewImage(40, 40)
			mask.Fill(op.mask)
			render := func(colors [4][4]float32, tint, horzRadius, vertRadius float32) *image.RGBA {
				target := ebiten.NewImage(40+2*Pad, 40+2*Pad)
				target.Fill(op.background)
				for i, clr := range colors {
					r.SetColorF32A(clr, i)
				}
				r.SetTint(tint)
				op.draw(r, target, mask, horzRadius, vertRadius)
				r.SetTint(0)
				return pixcheck.Read(target)
			}

			for _, tint := range []float32{0, 0.5, 1} {
				for _, radiuses := range [][2]float32{{16, 16}, {32, 5}, {5, 32}, {16, 0}, {0, 16}} {
					along, across := radiuses[0], radiuses[1]
					horz := render([4][4]float32{left, right, right, left}, tint, along, across)
					vert := render([4][4]float32{left, left, right, right}, tint, across, along)
					label := fmt.Sprintf("%s, tint %g, radiuses %g and %g", op.name, tint, along, across)
					report.CompareRGBA(label, horz, transposed(vert))
				}
			}
		}
	})
	report.Check(t)
}

// transposed returns img with the x and y axes swapped.
func transposed(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, img.Rect.Dy(), img.Rect.Dx()))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			out.SetRGBA(x, y, img.RGBAAt(y, x))
		}
	}
	return out
}

// Checks the renderer colors on kernel blurs and glows, against the versions
// with two radiuses. Kernels of size 31 are the same as a radius of 15.
func TestKernelColors(t *testing.T) {
	const Radius, Pad = 15, 32
	kernel := KernelOpts(DownscaleNone, GaussK31)
	rgb := [3]float32{0.9, 0.8, 0.9}
	light, dark := color.RGBA{230, 210, 220, 255}, color.RGBA{50, 30, 40, 255}

	ops := []struct {
		name             string
		mask, background color.RGBA
		kernel, radiuses func(r *Renderer, target, mask *ebiten.Image)
	}{
		{
			"BlurK", light, dark,
			func(r *Renderer, target, mask *ebiten.Image) { r.BlurK(target, mask, Pad, Pad, kernel) },
			func(r *Renderer, target, mask *ebiten.Image) { r.Blur2(target, mask, Pad, Pad, Radius, Radius) },
		},
		{
			"GlowK", light, dark,
			func(r *Renderer, target, mask *ebiten.Image) { r.GlowK(target, mask, Pad, Pad, 0.4, 0.7, kernel) },
			func(r *Renderer, target, mask *ebiten.Image) {
				r.Glow2(target, mask, Pad, Pad, Radius, Radius, 0.4, 0.7)
			},
		},
		{
			"GlowDarkK", dark, light,
			func(r *Renderer, target, mask *ebiten.Image) { r.GlowDarkK(target, mask, Pad, Pad, 0.7, 0.4, kernel) },
			func(r *Renderer, target, mask *ebiten.Image) {
				r.GlowDark2(target, mask, Pad, Pad, Radius, Radius, 0.7, 0.4)
			},
		},
		{
			"GlowColorK", light, dark,
			func(r *Renderer, target, mask *ebiten.Image) {
				r.GlowColorK(target, mask, Pad, Pad, rgb, 0.4, 0.7, kernel)
			},
			func(r *Renderer, target, mask *ebiten.Image) {
				r.GlowColor2(target, mask, Pad, Pad, Radius, Radius, rgb, 0.4, 0.7)
			},
		},
	}

	// the passes round to 8 bits, in a different order for each version
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 2}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColorF32(0.5, 0.1, 0, 0.5)
		for _, op := range ops {
			mask := ebiten.NewImage(40, 40)
			mask.Fill(op.mask)
			for _, tint := range []float32{0, 0.5, 1} {
				r.SetTint(tint)
				got, want := ebiten.NewImage(40+2*Pad, 40+2*Pad), ebiten.NewImage(40+2*Pad, 40+2*Pad)
				got.Fill(op.background)
				want.Fill(op.background)
				op.kernel(r, got, mask)
				op.radiuses(r, want, mask)
				report.Compare(fmt.Sprintf("%s, tint %g", op.name, tint), got, want)
			}
		}
	})
	report.Check(t)
}
