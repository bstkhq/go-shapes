package shapes

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/bstkhq/go-shapes/internal/pixcheck"
	"github.com/hajimehoshi/ebiten/v2"
)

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

// Exercises the multi-step downscaling of the K effects: a small dot must keep
// the same brightness while it moves.
func TestKernelMultiStepDownscaling(t *testing.T) {
	const Size, Moves, MaxChange = 128, 16, 8
	light, dark := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}
	ops := []struct {
		name            string
		dot, background color.RGBA
		draw            func(r *Renderer, target, mask *ebiten.Image, opts KernelOptions)
	}{
		{"BlurK", light, dark, func(r *Renderer, target, mask *ebiten.Image, opts KernelOptions) {
			r.BlurK(target, mask, 0, 0, opts)
		}},
		{"GlowK", light, dark, func(r *Renderer, target, mask *ebiten.Image, opts KernelOptions) {
			r.GlowK(target, mask, 0, 0, 0.4, 0.7, opts)
		}},
		{"GlowDarkK", dark, light, func(r *Renderer, target, mask *ebiten.Image, opts KernelOptions) {
			r.GlowDarkK(target, mask, 0, 0, 0.6, 0.3, opts)
		}},
		{"GlowColorK", light, dark, func(r *Renderer, target, mask *ebiten.Image, opts KernelOptions) {
			r.GlowColorK(target, mask, 0, 0, [3]float32{1, 1, 1}, 0.4, 0.7, opts)
		}},
	}

	pixcheck.Run(t, func() {
		r := NewRenderer()
		mask, target := ebiten.NewImage(Size, Size), ebiten.NewImage(Size, Size)
		for _, op := range ops {
			for _, downscaling := range []Downscaling{DownscaleX4, DownscaleX8, DownscaleX16} {
				lowest, highest := 255, 0
				for i := range Moves {
					offset := float32(i) * 16 / Moves // a full pixel at x16
					mask.Clear()
					r.SetColor(op.dot)
					r.FillCircle(mask, 56+offset, 56+offset*0.6, 4)
					target.Fill(op.background)
					r.SetColor(light)
					op.draw(r, target, mask, KernelOpts(downscaling, GaussK9))

					// largest difference with the background
					img, effect := pixcheck.Read(target), 0
					for p := 0; p < len(img.Pix); p += 4 {
						change := int(img.Pix[p]) - int(op.background.R)
						effect = max(effect, change, -change)
					}
					lowest, highest = min(lowest, effect), max(highest, effect)
				}
				if highest-lowest > MaxChange {
					t.Errorf("%s x%d: brightness goes from %d to %d while moving", op.name, downscaling.Factor(), lowest, highest)
				}
			}
		}
	})
}
