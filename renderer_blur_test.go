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
	rgb := [3]float32{0.9, 0.8, 0.9}
	left, right := [4]float32{1, 0, 0, 1}, [4]float32{0, 0.1, 0.4, 0.5}
	light, dark := color.RGBA{230, 210, 220, 255}, color.RGBA{50, 30, 40, 255}

	type symmetryOp struct {
		name             string
		mask, background color.RGBA
		radiuses         [][2]float32
		draw             func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32)
	}
	radiuses := [][2]float32{{16, 16}, {32, 5}, {5, 32}, {16, 0}, {0, 16}}
	ops := []symmetryOp{
		{"Blur2", light, dark, radiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.Blur2(target, mask, Pad, Pad, horzRadius, vertRadius)
		}},
		{"Glow2", light, dark, radiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.Glow2(target, mask, Pad, Pad, horzRadius, vertRadius, 0.4, 0.7)
		}},
		{"GlowDark2", dark, light, radiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.GlowDark2(target, mask, Pad, Pad, horzRadius, vertRadius, 0.7, 0.4)
		}},
		{"GlowColor2", light, dark, radiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
			r.GlowColor2(target, mask, Pad, Pad, horzRadius, vertRadius, rgb, 0.4, 0.7)
		}},
	}

	// kernel versions, with and without downscaling
	kernelRadiuses := [][2]float32{{7, 7}, {7, 2}, {2, 7}}
	for _, downscaling := range []Downscaling{DownscaleNone, DownscaleX4} {
		kernel := func(horzRadius, vertRadius float32) KernelOptions {
			opts := KernelOpts(downscaling, GaussK3)
			opts.HorzKernel = GaussK3 + GaussKernel(horzRadius-1)
			opts.VertKernel = GaussK3 + GaussKernel(vertRadius-1)
			return opts
		}
		suffix := fmt.Sprintf(" x%d", downscaling.Factor())
		ops = append(ops,
			symmetryOp{"BlurK" + suffix, light, dark, kernelRadiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
				r.BlurK(target, mask, Pad, Pad, kernel(horzRadius, vertRadius))
			}},
			symmetryOp{"GlowK" + suffix, light, dark, kernelRadiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
				r.GlowK(target, mask, Pad, Pad, 0.4, 0.7, kernel(horzRadius, vertRadius))
			}},
			symmetryOp{"GlowDarkK" + suffix, dark, light, kernelRadiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
				r.GlowDarkK(target, mask, Pad, Pad, 0.7, 0.4, kernel(horzRadius, vertRadius))
			}},
			symmetryOp{"GlowColorK" + suffix, light, dark, kernelRadiuses, func(r *Renderer, target, mask *ebiten.Image, horzRadius, vertRadius float32) {
				r.GlowColorK(target, mask, Pad, Pad, rgb, 0.4, 0.7, kernel(horzRadius, vertRadius))
			}},
		)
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
				for _, pair := range op.radiuses {
					along, across := pair[0], pair[1]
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

// Checks that [Renderer.BlurVogel] with downscaling supports subimages without
// bleeding edges, and that it respects the blend.
func TestBlurVogelDownscaled(t *testing.T) {
	const Size, Pad = 40, 30
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 1}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		draw := func(mask *ebiten.Image, downscaling Downscaling, blend ebiten.Blend) *ebiten.Image {
			target := ebiten.NewImage(Size+2*Pad, Size+2*Pad)
			target.Fill(color.White)
			r.Options().Blend = blend
			r.BlurVogel(target, mask, Pad, Pad, 1, 32, downscaling, 0)
			r.Options().Blend = ebiten.BlendSourceOver
			return target
		}

		for _, downscaling := range []Downscaling{DownscaleX2, DownscaleX4, DownscaleX8} {
			label := fmt.Sprintf("x%d", downscaling.Factor())
			alone := ebiten.NewImage(Size, Size)
			atlas := ebiten.NewImage(256, 256)
			atlas.Fill(color.RGBA{255, 0, 0, 255}) // must not bleed into the subimage
			subimage := atlas.SubImage(RectWithSize(13, 7, Size, Size)).(*ebiten.Image)
			for _, mask := range []*ebiten.Image{alone, subimage} {
				ox, oy := rectOriginF32(mask.Bounds())
				mask.Fill(color.RGBA{128, 128, 128, 255})
				r.SetColorF32(0, 0, 0.5, 1)
				r.FillCircle(mask, ox+8, oy+8, 3)
				r.SetColorF32(1, 1, 1, 1)
			}

			got, want := draw(subimage, downscaling, ebiten.BlendSourceOver), draw(alone, downscaling, ebiten.BlendSourceOver)
			report.Compare(label+", subimage", got, want)

			multiplied := pixcheck.Read(draw(alone, downscaling, BlendMultiply))
			if clr := multiplied.RGBAAt(Pad+Size/2, Pad+Size/2); clr.R > 140 {
				t.Errorf("%s: multiply gave %v, expected around 128", label, clr)
			}
		}
	})
	report.Check(t)
}
