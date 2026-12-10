//go:build interactive

package shapes

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// go test -tags interactive -run ^TestDrawAt$ . -count 1
func TestDrawAt(t *testing.T) {
	var flags flagList
	updater := func(TestAppCtx) {
		flags.UpdateFlag(Bilinear, ebiten.KeyB)
		flags.UpdateFlag(Dithered, ebiten.KeyD)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(color.Black)

		lc := ctx.LeftClickF32()
		lc = CTR.Adjust(ctx.Images[0], lc)
		lc.X += -8.0 + float32(ctx.DistAnim(16, 0.75))
		lc.Y += -8.0 + float32(ctx.DistAnim(16, 1.0))
		if !ebiten.IsKeyPressed(ebiten.KeySpace) {
			ctx.Renderer.DrawAt(canvas, ctx.Images[0], lc.X, lc.Y, 1.0, flags...)
		} else {
			mark := image.Rectangle{Max: canvas.Bounds().Max}
			mark.Min = mark.Max.Sub(image.Pt(16, 8))
			Paint(canvas, mark, [4]float32{0.5, 0.5, 0, 1.0}, ebiten.BlendSourceOver)

			var opts ebiten.DrawImageOptions
			if flags.Has(Bilinear) {
				opts.Filter = ebiten.FilterLinear
			}
			opts.GeoM.Translate(float64(lc.X), float64(lc.Y))
			canvas.DrawImage(ctx.Images[0], &opts)
		}

		rc := ctx.RightClickF32()
		rc = CTR.Adjust(ctx.Images[1], rc)
		ctx.Renderer.SetTint(0.5 + float32(ctx.DistAnim(0.5, 1.0)))
		alpha := float32(ctx.DistAnim(1.0, 0.333))
		ctx.Renderer.DrawAt(canvas, ctx.Images[1], rc.X, rc.Y, alpha, flags...)
		ctx.Renderer.SetTint(0)

		cw, ch := rectSizeF32(canvas.Bounds())
		alpha = float32(0.025 + ctx.DistAnim(0.025, 1.0))
		ctx.Renderer.SetTint(1)
		o := CTR.AdjustXY(ctx.Images[1], cw/2, ch/2)
		o.Y += float32(-4 + ctx.DistAnim(8.0, 1.0))
		ctx.Renderer.DrawAt(canvas, ctx.Images[1], o.X, o.Y, alpha, flags...)
		ctx.Renderer.SetTint(0)

		info := fmt.Sprintf(
			"Bilinear: %t [B]\nDither: %t [D]\nEbitengine comparison: [Space] (top-left image)",
			flags.Has(Bilinear), flags.Has(Dithered),
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))
	}

	const RW, RH = 96 * 2, 64 * 2
	const CR = 72
	app := NewTestApp(updater, drawer)
	rect := ebiten.NewImage(RW, RH)
	gradientOpts := GradientOpts(color.RGBA{255, 230, 200, 255}, color.RGBA{200, 230, 255, 255}, false)
	app.Renderer.Gradient(rect, gradientOpts, DirRadsBLTR)
	circ := app.Renderer.NewFilledCircle(CR)
	app.Renderer.Options().Blend = ebiten.BlendSourceIn
	gradientOpts = GradientOpts(color.RGBA{0, 230, 200, 255}, color.RGBA{255, 0, 236, 255}, false)
	app.Renderer.Gradient(circ, gradientOpts, DirRadsTTB)
	app.Renderer.Options().Blend = ebiten.BlendSourceOver
	app.Images = append(app.Images, rect, circ)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestDrawImgShader$ . -count 1
func TestDrawImgShader(t *testing.T) {
	updater := func(TestAppCtx) {}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(color.Black)

		for i := range 2 {
			ox, oy := float32(i)*200+8+float32(ctx.DistAnim(16, 1.0)), 96+float32(ctx.DistAnim(16, 0.5))
			if ebiten.IsKeyPressed(ebiten.KeySpace) {
				var bilinearOpts ebiten.DrawImageOptions
				bilinearOpts.Filter = ebiten.FilterLinear
				bilinearOpts.GeoM.Translate(float64(ox), float64(oy))
				canvas.DrawImage(ctx.Images[i], &bilinearOpts)

				var nearestOpts ebiten.DrawImageOptions
				nearestOpts.GeoM.Translate(float64(ox+16), float64(oy+72))
				canvas.DrawImage(ctx.Images[i], &nearestOpts)
			} else {
				ctx.Renderer.setFlatCustomVAs01(1, 1)
				ctx.Renderer.DrawImgShader(canvas, ctx.Images[i], ox, oy, NoMargins, RegionExact, shaderBilinear.Load())
				ctx.Renderer.DrawAt(canvas, ctx.Images[i], ox+16, oy+72, 1.0)
			}
		}

		for i := range 2 {
			ox, oy := float32(i)*200+8+float32(ctx.DistAnim(16, 1.0)), 340+float32(ctx.DistAnim(16, 0.5))
			bounds := ctx.Images[i].Bounds()
			subox, suboy := int(ox)+16, int(oy)+72
			subRect := image.Rect(subox, suboy, subox+32, suboy+24)
			sub := canvas.SubImage(subRect).(*ebiten.Image)
			if ebiten.IsKeyPressed(ebiten.KeySpace) {
				var opts ebiten.DrawRectShaderOptions
				opts.GeoM.Translate(float64(ox), float64(oy))
				canvas.DrawRectShader(bounds.Dx(), bounds.Dy(), shaderDefault.Load(), &opts)
				sub.Fill(color.White)
			} else {
				ctx.Renderer.setFlatCustomVAs01(1, 1)
				ctx.Renderer.DrawRectShader(canvas, ox, oy, float32(bounds.Dx()), float32(bounds.Dy()), NoMargins, RegionExact, shaderDefault.Load())
				sox, soy, sw, sh := rectOriginSizeF32(subRect)
				ctx.Renderer.DrawRectShader(sub, sox, soy, sw, sh, NoMargins, RegionExact, shaderDefault.Load())
			}
		}

		info := "Rows:\n1. DrawImgShader (exact, bilinear, transparent outside)\n2. DrawAt (nearest)\n3. DrawRectShader\n4. DrawRectShader on non-zero-origin target\nColumns: zero / non-zero source origin\nEbitengine comparisons: [Space]"
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))
	}

	app := NewTestApp(updater, drawer)
	rect := app.Renderer.NewFilledRect(64, 48)
	rectO := ebiten.NewImageWithOptions(image.Rect(16, 16, 16+64, 16+48), nil)
	rectO.Fill(color.White)
	app.Images = append(app.Images, rect, rectO)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestDrawCircShader$ . -count 1
func TestDrawCircShader(t *testing.T) {
	var startDegs float32
	var degs float32 = 360
	var tolerance float32
	var radius float32 = 200.0
	var thickness float32 = 25.0
	var endPadding float32

	updater := func(ctx TestAppCtx) {
		startDegs = updateParam(ctx, ebiten.KeyS, startDegs, 0, 360, 15)
		degs = updateParam(ctx, ebiten.KeyD, degs, 0, 360, 15)
		tolerance = updateParam(ctx, ebiten.KeyT, tolerance, 0, 10.0, 0.25)
		radius = updateParam(ctx, ebiten.KeyR, radius, 0.0, 600.0, 15.0)
		thickness = updateParam(ctx, ebiten.KeyH, thickness, -40.0, 80.0, 5.0)
		endPadding = updateParam(ctx, ebiten.KeyP, endPadding, 0, 40.0, 2.0)
		if thickness < 0.1 && thickness > 0 {
			thickness = 0.0 // floating point error correction
		}
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(color.Black)
		info := fmt.Sprintf(
			"Radius: %.02f [R]\n"+
				"Thickness: %.02f [H]\n"+
				"Start: %.02fº [S], length: %.02fº [D]\n"+
				"Tolerance: %.02f [T] (0 uses the default)\n"+
				"EndPadding: %.02f [P]\n"+
				"Hide the region: hold [Space]",
			radius, thickness, startDegs, degs, tolerance, endPadding,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		w, h := rectSizeF32(canvas.Bounds())
		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcWhite, 0.5))
		ctx.Renderer.StrokeCircle(canvas, w/2, h/2, radius, thickness)

		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcRed, 0.5))
		opts := CircShaderOpts(radius, thickness)
		opts.StartAngle = startDegs * math.Pi / 180
		if degs >= 359.999 {
			opts.EndAngle = opts.StartAngle + degs*math.Pi/180
		} else {
			opts.EndAngle = uradsAddCW(opts.StartAngle, degs*math.Pi/180)
		}
		opts.Tolerance = tolerance
		opts.EndPadding = endPadding
		if !ctx.SpacePressed {
			ctx.Renderer.DrawCircShader(canvas, w/2, h/2, opts, shaderDefault.Load())
		}
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}
