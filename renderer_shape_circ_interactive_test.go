//go:build interactive

package shapes

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// go test -tags interactive -run ^TestFillCircle$ . -count 1
func TestFillCircle(t *testing.T) {
	var animatedPos, animatedRadius, killCorner bool
	var radius float32 = 90.0
	var flags flagList

	updater := func(ctx TestAppCtx) {
		animatedPos = updateToggle(ctx, ebiten.KeyP, animatedPos)
		animatedRadius = updateToggle(ctx, ebiten.KeyA, animatedRadius)
		killCorner = updateToggle(ctx, ebiten.KeyK, killCorner)
		radius = updateParam(ctx, ebiten.KeyR, radius, 0.0, 128.0, 1.5)
		flags.UpdateFlag(Hull, ebiten.KeyH)
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC) // only allowed while Hull is in use! (for testing)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [R]\nHull: %t [H]\nColorIntrinsic: %t [C]\nAnimated Position: %t [P]\nAnimated Radius: %t [A]\nKill Corner: %t [K]",
			radius, flags.Has(Hull), flags.Has(ColorIntrinsic), animatedPos, animatedRadius, killCorner,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		cw, ch := rectSizeF32(canvas.Bounds())
		var sx, sy, sr float32 = 0.0, 0.0, 0.0
		if animatedPos {
			sx, sy = float32(-4.0+ctx.DistAnim(8.0, 0.666)), float32(-4.0+ctx.DistAnim(8.0, 0.5))
		}
		if animatedRadius {
			sr = float32(-16.0 + ctx.DistAnim(32.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		tcsVivid4.Apply(ctx.Renderer)
		if killCorner {
			ctx.Renderer.SetColorF32(0.0, 0.0, 0.0, 0.0, 2)
		}

		ctx.Renderer.FillCircle(canvas, cw/2+sx, ch/2+sy, max(radius+sr, 0), flags...)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillCircleSoft$ . -count 1
func TestFillCircleSoft(t *testing.T) {
	var animatedPos, animatedRadius bool
	var radius, softEdge float32 = 90.0, 16.0
	var flags flagList

	updater := func(ctx TestAppCtx) {
		animatedPos = updateToggle(ctx, ebiten.KeyP, animatedPos)
		animatedRadius = updateToggle(ctx, ebiten.KeyA, animatedRadius)
		radius = updateParam(ctx, ebiten.KeyR, radius, 0.0, 128.0, 1.5)
		softEdge = updateParam(ctx, ebiten.KeyS, softEdge, -64.0, 64.0, 2.0)
		flags.UpdateFlag(Hull, ebiten.KeyH)
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC) // only allowed while Hull is in use! (for testing)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [R]\nSoftEdge: %.02f [S]\nHull: %t [H]\nColorIntrinsic: %t [C]\nAnimated Position: %t [P]\nAnimated Radius: %t [A]",
			radius, softEdge, flags.Has(Hull), flags.Has(ColorIntrinsic), animatedPos, animatedRadius,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		cw, ch := rectSizeF32(canvas.Bounds())
		var sx, sy, sr float32 = 0.0, 0.0, 0.0
		if animatedPos {
			sx, sy = float32(-4.0+ctx.DistAnim(8.0, 0.666)), float32(-4.0+ctx.DistAnim(8.0, 0.5))
		}
		if animatedRadius {
			sr = float32(-16.0 + ctx.DistAnim(32.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		effectiveRadius := max(radius+sr, 0)
		tcsPastel4.Apply(ctx.Renderer)
		if ebiten.IsKeyPressed(ebiten.KeyQ) {
			size := int(ceilF32(effectiveRadius) * 2)
			temp := ctx.Renderer.UnsafeTemp(1, size, size, true)
			ctx.Renderer.FillCircle(temp, float32(size/2), float32(size/2), effectiveRadius)
			origin := CTR.AdjustXY(temp, cw/2+sx, ch/2+sy)
			ctx.Renderer.SetColorF32A(tcWhite)
			if softEdge < 0 {
				ctx.Renderer.DrawAt(canvas, temp, origin.X, origin.Y, 1.0)
			} else {
				ctx.Renderer.Blur2(canvas, temp, origin.X, origin.Y, softEdge, softEdge)
			}
		} else {
			ctx.Renderer.FillCircleSoft(canvas, cw/2+sx, ch/2+sy, max(radius+sr, 0), softEdge, flags...)
		}
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeCircle$ . -count 1
func TestStrokeCircle(t *testing.T) {
	var animatedPos, animatedRadius, animatedThickness bool
	var radius, thickness float32 = 90.0, 8.0
	var flags flagList
	colorSets := newTestColorSets(
		tcsVivid4, tcsSingle("Pink", tcPink),
		tcsTTB("OrangeAzure", tcOrange, tcAzure), tcsTTB("WhiteClear", tcWhite, tcClear),
	)

	updater := func(ctx TestAppCtx) {
		animatedPos = updateToggle(ctx, ebiten.KeyP, animatedPos)
		animatedRadius = updateToggle(ctx, ebiten.KeyA, animatedRadius)
		animatedThickness = updateToggle(ctx, ebiten.KeyK, animatedThickness)
		colorSets.Update(ebiten.KeyS)
		radius = updateParam(ctx, ebiten.KeyR, radius, 0.0, 128.0, 1.5)
		thickness = updateParam(ctx, ebiten.KeyT, thickness, -32.0, 32.0, 1.0)
		flags.UpdateFlag(AABB, ebiten.KeyH)
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC) // only allowed while Hull is in use! (for testing)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [R]\nThickness: %.02f [T]\nAABB: %t [H]\nColorIntrinsic: %t [C]\nColorSet: %s [S]\nAnim Position: %t [P]\nAnim Radius: %t [A]\nAnim Thick: %t [K]",
			radius, thickness, flags.Has(AABB), flags.Has(ColorIntrinsic), colorSets.Info(), animatedPos, animatedRadius, animatedThickness,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		cw, ch := rectSizeF32(canvas.Bounds())
		var sx, sy, sr, st float32 = 0.0, 0.0, 0.0, 0.0
		if animatedPos {
			sx, sy = float32(-4.0+ctx.DistAnim(8.0, 0.666)), float32(-4.0+ctx.DistAnim(8.0, 0.5))
		}
		if animatedRadius {
			sr = float32(-16.0 + ctx.DistAnim(32.0, 1.0))
		}
		if animatedThickness {
			st = float32(-8.0 + ctx.DistAnim(16.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		colorSets.Apply(ctx.Renderer)
		ctx.Renderer.StrokeCircle(canvas, cw/2+sx, ch/2+sy, max(radius+sr, 0), thickness+st, flags...)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeCircleSoft$ . -count 1
func TestStrokeCircleSoft(t *testing.T) {
	var animatedRadius, animatedThickness bool
	var radius, thickness, softEdge float32 = 90.0, 16.0, 8.0
	var flags flagList

	updater := func(ctx TestAppCtx) {
		radius = updateParam(ctx, ebiten.KeyR, radius, 0.0, 128.0, 1.5)
		animatedRadius = updateToggle(ctx, ebiten.KeyA, animatedRadius)
		thickness = updateParam(ctx, ebiten.KeyT, thickness, -64.0, 64.0, 1.0)
		animatedThickness = updateToggle(ctx, ebiten.KeyK, animatedThickness)
		softEdge = updateParam(ctx, ebiten.KeyE, softEdge, -32.0, 32.0, 2.0) // Blur2 limit
		flags.UpdateFlag(AABB, ebiten.KeyH)
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC) // only allowed while Hull is in use
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [R], anim: %t [A]\n"+
				"Thickness: %.02f [T], anim: %t [K]\n"+
				"SoftEdge: %.02f [E]\n"+
				"AABB: %t [H], ColorIntrinsic: %t [C]\n"+
				"Reference: hold [Q]",
			radius, animatedRadius, thickness, animatedThickness, softEdge,
			flags.Has(AABB), flags.Has(ColorIntrinsic),
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		cw, ch := rectSizeF32(canvas.Bounds())
		var sr, st float32 = 0.0, 0.0
		if animatedRadius {
			sr = float32(-16.0 + ctx.DistAnim(32.0, 1.0))
		}
		if animatedThickness {
			st = float32(-8.0 + ctx.DistAnim(16.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		cx, cy := cw/2, ch/2
		effectiveRadius, effectiveThickness := max(radius+sr, 0), thickness+st
		tcsPastel4.Apply(ctx.Renderer)
		if ebiten.IsKeyPressed(ebiten.KeyQ) {
			outRadius := effectiveRadius + max(effectiveThickness, 0)/2
			size := int(ceilF32(outRadius)) * 2
			temp := ctx.Renderer.UnsafeTemp(1, size, size, true)
			ctx.Renderer.StrokeCircle(temp, float32(size/2), float32(size/2), effectiveRadius, effectiveThickness, flags...)
			origin := CTR.AdjustXY(temp, cx, cy)
			ctx.Renderer.SetColorF32A(tcWhite)
			if softEdge < 0 {
				ctx.Renderer.DrawAt(canvas, temp, origin.X, origin.Y, 1.0)
			} else {
				ctx.Renderer.Blur2(canvas, temp, origin.X, origin.Y, softEdge, softEdge)
			}
		} else {
			ctx.Renderer.StrokeCircleSoft(canvas, cx, cy, effectiveRadius, effectiveThickness, softEdge, flags...)
		}
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeArc$ . -count 1
func TestStrokeArc(t *testing.T) {
	var animatedThickness bool
	var startRads, endRads = 0.2, RadsBottomRight
	var radius, thickness float32 = 96.0, 16.0
	var flags flagList

	updater := func(ctx TestAppCtx) {
		radius = updateParam(ctx, ebiten.KeyR, radius, 0, 256.0, 16.0)
		thickness = updateParam(ctx, ebiten.KeyT, thickness, -128.0, 128.0, 2.0)
		animatedThickness = updateToggle(ctx, ebiten.KeyK, animatedThickness)
		startRads = updateParam(ctx, ebiten.KeyS, startRads, 0, 2*math.Pi, math.Pi/6.0)
		endRads = updateParam(ctx, ebiten.KeyE, endRads, 0, 2*math.Pi, math.Pi/6.0)
		flags.UpdateFlag(Hull, ebiten.KeyH)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [R]\n"+
				"Thickness: %.02f [T], anim: %t [K]\n"+
				"Rads: %.02f [S] to %.02f [E]\n"+
				"Hull: %t [H]\n"+
				"Reference sector: hold [Q]",
			radius, thickness, animatedThickness, startRads, endRads, flags.Has(Hull),
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		var st float32
		if animatedThickness {
			st = float32(-8.0 + ctx.DistAnim(16.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		cw, ch := rectSizeF32(canvas.Bounds())
		cx, cy := cw/2, ch/2
		tcsVivid4.Apply(ctx.Renderer)
		ctx.Renderer.StrokeArc(canvas, float64(cx), float64(cy), float64(radius), startRads, endRads, float64(thickness+st), flags...)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver

		// the sector up to the radius, to see where the stroke sits
		if ebiten.IsKeyPressed(ebiten.KeyQ) {
			ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcMagenta, 0.5))
			ctx.Renderer.FillRadialSector(canvas, cx, cy, 0, radius, startRads, endRads, 0)
		}
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillEllipse$ . -count 1
func TestFillEllipse(t *testing.T) {
	updater := func(ctx TestAppCtx) {}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		lc := ctx.LeftClickF32()
		rc := ctx.RightClickF32()

		ctx.Renderer.SetColorF32(0.5, 0.5, 0.5, 0.5)
		ctx.Renderer.FillCircle(canvas, lc.X, lc.Y, 64.0)
		ctx.Renderer.FillCircle(canvas, rc.X, rc.Y, 32.0)

		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillEllipse(canvas, lc.X, lc.Y, 24.0, 64.0, ctx.RadsAnim(1.0))
		ctx.Renderer.FillEllipse(canvas, rc.X, rc.Y, 32.0, 16.0, 0)

		ctx.Renderer.SetColorF32(0.0, 0.5, 0.5, 0.5)
		ctx.Renderer.FillCircle(canvas, lc.X, lc.Y, 24.0)
		ctx.Renderer.FillCircle(canvas, rc.X, rc.Y, 16.0)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillEllipseSoft$ . -count 1
func TestFillEllipseSoft(t *testing.T) {
	var animatedRotation bool
	var horzRadius, vertRadius, softEdge float32 = 120.0, 48.0, 16.0

	updater := func(ctx TestAppCtx) {
		horzRadius = updateParam(ctx, ebiten.KeyH, horzRadius, 1.0, 200.0, 2.0)
		vertRadius = updateParam(ctx, ebiten.KeyV, vertRadius, 1.0, 200.0, 2.0)
		softEdge = updateParam(ctx, ebiten.KeyE, softEdge, -32.0, 32.0, 2.0) // Blur2 limit
		animatedRotation = updateToggle(ctx, ebiten.KeyA, animatedRotation)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [H], %.02f [V]\n"+
				"SoftEdge: %.02f [E]\n"+
				"Anim Rotation: %t [A]\n"+
				"Reference: hold [Q]",
			horzRadius, vertRadius, softEdge, animatedRotation,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		var rads float64
		if animatedRotation {
			rads = ctx.RadsAnim(0.25)
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		cw, ch := rectSizeF32(canvas.Bounds())
		tcsPastel4.Apply(ctx.Renderer)
		if ebiten.IsKeyPressed(ebiten.KeyQ) {
			size := int(ceilF32(max(horzRadius, vertRadius))) * 2
			temp := ctx.Renderer.UnsafeTemp(1, size, size, true)
			ctx.Renderer.FillEllipse(temp, float32(size/2), float32(size/2), horzRadius, vertRadius, rads)
			origin := CTR.AdjustXY(temp, cw/2, ch/2)
			ctx.Renderer.SetColorF32A(tcWhite)
			if softEdge < 0 {
				ctx.Renderer.DrawAt(canvas, temp, origin.X, origin.Y, 1.0)
			} else {
				ctx.Renderer.Blur2(canvas, temp, origin.X, origin.Y, softEdge, softEdge)
			}
		} else {
			ctx.Renderer.FillEllipseSoft(canvas, cw/2, ch/2, horzRadius, vertRadius, softEdge, rads)
		}
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeEllipse$ . -count 1
func TestStrokeEllipse(t *testing.T) {
	var animatedRotation, animatedThickness bool
	var horzRadius, vertRadius, thickness float32 = 120.0, 48.0, 8.0

	updater := func(ctx TestAppCtx) {
		horzRadius = updateParam(ctx, ebiten.KeyH, horzRadius, 1.0, 200.0, 2.0)
		vertRadius = updateParam(ctx, ebiten.KeyV, vertRadius, 1.0, 200.0, 2.0)
		thickness = updateParam(ctx, ebiten.KeyT, thickness, -128.0, 128.0, 1.0)
		animatedRotation = updateToggle(ctx, ebiten.KeyA, animatedRotation)
		animatedThickness = updateToggle(ctx, ebiten.KeyK, animatedThickness)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [H], %.02f [V]\n"+
				"Thickness: %.02f [T], anim: %t [K]\n"+
				"Anim Rotation: %t [A]",
			horzRadius, vertRadius, thickness, animatedThickness, animatedRotation,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		var rads float64
		var st float32
		if animatedRotation {
			rads = ctx.RadsAnim(0.25)
		}
		if animatedThickness {
			st = float32(-8.0 + ctx.DistAnim(16.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		cw, ch := rectSizeF32(canvas.Bounds())
		tcsVivid4.Apply(ctx.Renderer)
		ctx.Renderer.StrokeEllipse(canvas, cw/2, ch/2, horzRadius, vertRadius, thickness+st, rads)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeEllipseSoft$ . -count 1
func TestStrokeEllipseSoft(t *testing.T) {
	var animatedRotation, animatedThickness bool
	var horzRadius, vertRadius, thickness, softEdge float32 = 120.0, 48.0, 16.0, 8.0

	updater := func(ctx TestAppCtx) {
		horzRadius = updateParam(ctx, ebiten.KeyH, horzRadius, 1.0, 200.0, 2.0)
		vertRadius = updateParam(ctx, ebiten.KeyV, vertRadius, 1.0, 200.0, 2.0)
		thickness = updateParam(ctx, ebiten.KeyT, thickness, -128.0, 128.0, 1.0)
		softEdge = updateParam(ctx, ebiten.KeyE, softEdge, -32.0, 32.0, 2.0) // Blur2 limit
		animatedRotation = updateToggle(ctx, ebiten.KeyA, animatedRotation)
		animatedThickness = updateToggle(ctx, ebiten.KeyK, animatedThickness)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Radius: %.02f [H], %.02f [V]\n"+
				"Thickness: %.02f [T], anim: %t [K]\n"+
				"SoftEdge: %.02f [E]\n"+
				"Anim Rotation: %t [A]\n"+
				"Reference: hold [Q]",
			horzRadius, vertRadius, thickness, animatedThickness, softEdge, animatedRotation,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		var rads float64
		var st float32
		if animatedRotation {
			rads = ctx.RadsAnim(0.25)
		}
		if animatedThickness {
			st = float32(-8.0 + ctx.DistAnim(16.0, 1.0))
		}
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		cw, ch := rectSizeF32(canvas.Bounds())
		effectiveThickness := thickness + st
		tcsPastel4.Apply(ctx.Renderer)
		if ebiten.IsKeyPressed(ebiten.KeyQ) {
			outRadius := max(horzRadius, vertRadius) + max(effectiveThickness, 0)/2
			size := int(ceilF32(outRadius)) * 2
			temp := ctx.Renderer.UnsafeTemp(1, size, size, true)
			ctx.Renderer.StrokeEllipse(temp, float32(size/2), float32(size/2), horzRadius, vertRadius, effectiveThickness, rads)
			origin := CTR.AdjustXY(temp, cw/2, ch/2)
			ctx.Renderer.SetColorF32A(tcWhite)
			if softEdge < 0 {
				ctx.Renderer.DrawAt(canvas, temp, origin.X, origin.Y, 1.0)
			} else {
				ctx.Renderer.Blur2(canvas, temp, origin.X, origin.Y, softEdge, softEdge)
			}
		} else {
			ctx.Renderer.StrokeEllipseSoft(canvas, cw/2, ch/2, horzRadius, vertRadius, effectiveThickness, softEdge, rads)
		}
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillCircularSectorInner$ . -count 1
func TestFillCircularSectorInner(t *testing.T) {
	var animRounding, animSpin, debugBounds bool
	updater := func(ctx TestAppCtx) {
		animRounding = updateToggle(ctx, ebiten.KeyR, animRounding)
		animSpin = updateToggle(ctx, ebiten.KeyS, animSpin)
		debugBounds = updateToggle(ctx, ebiten.KeyB, debugBounds)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(color.RGBA{0, 0, 128, 255})
		w, h := rectSizeF32(canvas.Bounds())
		cx, cy := w/2.0, h/2.0

		startRads, endRads := -math.Pi/6, math.Pi/6
		radius := 120.0
		rounding := -8.0
		if animRounding {
			rounding -= ctx.DistAnim(48.0, 1.0)
		}
		if animSpin {
			shift := math.Pi/2.0 - ctx.DistAnim(math.Pi, 0.666)
			startRads = uradsAddCW(startRads, shift)
			endRads = uradsAddCW(endRads, shift)
		}
		ctx.Renderer.SetColorF32A(tcWhite)
		if debugBounds {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		ctx.Renderer.fillCircularSector(canvas, cx, cy, radius, startRads, endRads, rounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32(0.0, 0.5, 0.5, 0.5)
		ctx.Renderer.FillRadialSector(canvas, cx, cy, 0, float32(radius), startRads, endRads, 0.0)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRadialSector$ . -count 1
func TestFillRadialSector(t *testing.T) {
	updater := func(ctx TestAppCtx) {}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		w, h := rectSizeF32(canvas.Bounds())
		cx, cy := w/2.0, h/2.0
		startRads := ctx.ModAnim(2*math.Pi, 1.0)
		endRads := startRads + 0.4 + ctx.DistAnim(1.6, 1.0)
		inRadius, outRadius := float32(48.0), float32(128.0)
		if ctx.SpacePressed {
			inRadius = 0.0
		}

		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillRadialSector(canvas, cx, cy, inRadius, outRadius, startRads, endRads, float32(-16.0+ctx.DistAnim(32.0, 1.0)))
		ctx.Renderer.SetColorF32(0.0, 0.5, 0.5, 0.5)
		ctx.Renderer.FillRadialSector(canvas, cx, cy, inRadius, outRadius, startRads, endRads, 0.0)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRadialSectorRounding$ . -count 1
func TestFillRadialSectorRounding(t *testing.T) {
	var startRads, aperture float64 = 0, math.Pi / 4.0
	var inRadius, outRadius float32 = 64.0, 128.0
	var rounding float32 = -16.0
	var animAperture, animRounding bool

	updater := func(ctx TestAppCtx) {
		const StartRadsChange, ApertureChange = math.Pi / 12.0, math.Pi / 32.0
		const RadiusChange = 16.0
		startRads = updateParam(ctx, ebiten.KeyS, startRads, 0, 2.0*math.Pi, StartRadsChange)
		aperture = updateParam(ctx, ebiten.KeyA, aperture, 0, 2.0*math.Pi, ApertureChange)
		inRadius = updateParam(ctx, ebiten.KeyQ, inRadius, 0, outRadius, RadiusChange)
		outRadius = updateParam(ctx, ebiten.KeyW, outRadius, inRadius, 384.0, RadiusChange)
		roundingChange := float32(4.0)
		if (rounding > 0 && rounding < 24) || rounding < -16 {
			roundingChange = float32(2.0)
		}
		if (rounding > 0 && rounding < 10) || rounding < -30 {
			roundingChange = float32(1.0)
		}
		rounding = updateParam(ctx, ebiten.KeyR, rounding, -48.0, 48.0, roundingChange)
		animAperture = updateToggle(ctx, ebiten.KeyE, animAperture)
		animRounding = updateToggle(ctx, ebiten.KeyT, animRounding)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"startRads: %.02f [S]\naperture: %.02f [A]\nin/out radius: %.02f / %.02f [Q / W]\nrounding: %.02f [R]\nAnim aperture/rounding: %t, %t [E / T]",
			startRads, aperture, inRadius, outRadius, rounding, animAperture, animRounding,
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		var apertureAnim float64
		if animAperture {
			apertureAnim = -math.Pi/8.0 + ctx.DistAnim(math.Pi/4.0, 1.0)
		}

		var roundingAnim float32
		if animRounding {
			roundingAnim = float32(-8.0 + ctx.DistAnim(16.0, 1.0))
		}

		w, h := rectSizeF32(canvas.Bounds())
		cx, cy := w/2.0, h/2.0

		endRads := startRads + clamp(aperture+apertureAnim, 0, 2.0*math.Pi)
		if ctx.SpacePressed {
			ctx.Renderer.SetColorF32(0.5, 0.5, 0.5, 0.5)
			ctx.Renderer.FillRadialSector(canvas, cx, cy, inRadius, outRadius, startRads, endRads, 0)
		} else {
			ctx.Renderer.SetColorF32A(tcWhite)
			ctx.Renderer.FillRadialSector(canvas, cx, cy, inRadius, outRadius, startRads, endRads, rounding+roundingAnim)
		}
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRadialWedge$ . -count 1
func TestFillRadialWedge(t *testing.T) {
	var inRate, outRate = 0.2, 0.35
	var rotate = true
	var showBounds bool

	updater := func(ctx TestAppCtx) {
		rotate = updateToggle(ctx, ebiten.KeyR, rotate)
		showBounds = updateToggle(ctx, ebiten.KeyB, showBounds)
		inRate = updateParam(ctx, ebiten.KeyI, inRate, 0.0, 1.0, 0.05)
		outRate = updateParam(ctx, ebiten.KeyO, outRate, 0.0, 1.0, 0.05)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		info := fmt.Sprintf(
			"In/OutRate: %.02f / %.02f [I/O]\nRotate: %t [R]\nShow bounds: %t [B]",
			inRate, outRate, rotate, showBounds,
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 12, 12, TextOpts(1.0, TopLeft.Snap(CapLine)))

		w, h := rectSizeF32(canvas.Bounds())
		cx, cy := w/2.0, h/2.0
		inRadius, outRadius := 128.0, 192.0

		// draw guidelines
		ctx.Renderer.SetColorF32(0.4, 0.4, 0.4, 1.0)
		ctx.Renderer.StrokeCircle(canvas, cx, cy, float32(inRadius), 3.0)
		ctx.Renderer.StrokeCircle(canvas, cx, cy, float32(outRadius), 3.0)
		centerDir := ctx.ModAnim(2*math.Pi, 0.5)
		if !rotate {
			centerDir = 0.0
		}
		sin, cos := math.Sincos(centerDir)
		r := outRadius + 32.0
		ctx.Renderer.StrokeLine(canvas, PtF32(cx, cy), PtF32(cx+float32(r*cos), cy+float32(r*sin)), 3.0)

		// draw wedge
		ctx.Renderer.SetColorF32A(tcWhite)
		rounding := -16.0 + ctx.DistAnim(32.0, 1.0)
		if showBounds {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		ctx.Renderer.fillRadialWedge(canvas, float64(cx), float64(cy), inRadius, outRadius, centerDir, inRate*2*math.Pi, outRate*2*math.Pi, rounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}
