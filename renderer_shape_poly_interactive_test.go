//go:build interactive

package shapes

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// go test -tags interactive -run ^TestDrawShapes$ . -count 1
func TestDrawShapes(t *testing.T) {
	updater := func(TestAppCtx) {}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(color.Black)
		ctx.Renderer.SetColor(color.RGBA{255, 255, 255, 255})
		lc := ctx.LeftClickF32()
		rc := ctx.RightClickF32()
		ctx.Renderer.StrokeLine(canvas, lc, rc, 6.0)

		x, y := float64(160), float64(40)
		var points [3]PointF32
		points[0] = PointF32{X: float32(x), Y: float32(y)}
		points[1] = points[0].AddXY(30, 10)
		points[2] = points[0].AddXY(16, 50)
		ctx.Renderer.FillTriangle(canvas, points, 0)

		x, y = float64(80), float64(260)
		ctx.Renderer.SetColor(color.RGBA{240, 48, 48, 255})
		points[0] = PointF32{X: float32(x), Y: float32(y)}
		points[1] = points[0].AddXY(70, -20)
		points[2] = points[0].AddXY(114, 80)
		ctx.Renderer.FillTriangle(canvas, points, 0)
		ctx.Renderer.SetColor(color.RGBA{255, 255, 255, 255})
		ctx.Renderer.FillTriangle(canvas, points, -8)
		x, y = float64(200), float64(300)
		points[1] = PointF32{X: float32(x), Y: float32(y)}
		points[0] = points[1].AddXY(70, -20)
		points[2] = points[1].AddXY(114, 80)
		ctx.Renderer.StrokeTriangle(canvas, points, 4, -8)
		v := uint8(32 + ctx.DistAnim(196-32, 1.0))
		ctx.Renderer.SetColor(color.RGBA{v, 0, 0, v})
		ctx.Renderer.StrokeTriangle(canvas, points, -4, 0)

		rads := ctx.RadsAnim(1.0)
		ctx.Renderer.FillHexagon(canvas, 540, 80, 60, 0, float32(rads))

		rounding := float32(ctx.DistAnim(48.0, 1.0))
		ctx.Renderer.SetColorF32A(tcAzure)
		ctx.Renderer.FillHexagon(canvas, 100, 400, 60, rounding, float32(rads))
		ctx.Renderer.ScaleAlphaBy(0.5)
		ctx.Renderer.FillHexagon(canvas, 540, 80, 60, rounding, float32(rads))
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeLine$ . -count 1
func TestStrokeLine(t *testing.T) {
	var flags flagList
	var thick float32 = 8.0
	var softMode bool
	var softEdge float32 = 8.0

	updater := func(ctx TestAppCtx) {
		flags.UpdateFlag(AABB, ebiten.KeyA)
		flags.UpdateFlag(ColorAABB, ebiten.KeyC)
		thick = updateParam(ctx, ebiten.KeyT, thick, 0.0, 32.0, 1.0)
		softMode = updateToggle(ctx, ebiten.KeyS, softMode)
		softEdge = updateParam(ctx, ebiten.KeyE, softEdge, -32.0, 32.0, 1.0)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Thickness: %.02f [T]\nColorAABB: %t [C]\nAABB: %t [A]\nSoftMode: %t [S]",
			thick, flags.Has(ColorAABB), flags.Has(AABB), softMode,
		)
		if softMode {
			info += fmt.Sprintf("\nSoftEdge: %.02f [E]", softEdge)
		}
		ctx.Renderer.Text(canvas, info, 12, 12, TextOpts(1.0, TopLeft.Snap(CapLine)))

		cw, ch := rectSizeF32(canvas.Bounds())
		center := PtF32(cw, ch).Scale(0.5)

		s, c := math.Sincos(ctx.RadsAnim(0.666))
		scale := 64.0 + float32(ctx.DistAnim(64.0, 1.0))
		dir := PtF32(s, c)
		origin := center.Sub(dir.Scale(scale))
		end := center.Add(dir.Scale(scale))

		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		setColorsLR(ctx.Renderer, tcMagenta, tcCyan)
		if softMode {
			ctx.Renderer.StrokeLineSoft(canvas, origin, end, thick, softEdge, flags...)
		} else {
			ctx.Renderer.StrokeLine(canvas, origin, end, thick, flags...)
		}

		br := PtF32(cw-16, ch-16)
		ctx.Renderer.StrokeLine(canvas, br, br, thick, flags...)

		// color check
		tcsPastel4.Apply(ctx.Renderer)
		bl := PtF32(16, ch-16)
		blf := bl.Add(PtF32(32, 0))
		ctx.Renderer.StrokeLine(canvas, bl, blf, thick*2.0, flags...)
		ctx.Renderer.FillRect(canvas, bl.X-thick, bl.Y-32, 32+thick*2.0, thick*2.0, -thick)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, bl.X+32+thick*2.0, bl.Y, thick)

		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeTriangle$ . -count 1
func TestStrokeTriangle(t *testing.T) {
	var thick float32
	updater := func(TestAppCtx) {
		thick = 8.0
		if ebiten.IsKeyPressed(ebiten.KeyT) {
			thick = -thick
		}
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(color.Black)
		const a = 0.5

		cw, ch := rectSizeF32(canvas.Bounds())
		cw3, ch3 := cw/3.0, ch/3.0

		var points [3][3]PointF32
		for x := range 3 {
			points[x][0] = PointF32{X: 32.0 + float32(x)*cw3, Y: 32.0}
			points[x][1] = points[x][0].AddXY(cw3*0.7, ch3*0.2)
			points[x][2] = points[x][0].AddXY(cw3*0.35, ch3*0.6)
		}

		r := float32(ctx.DistAnim(24.0, 1.0))
		if ctx.SpacePressed {
			r *= 3.0
		}
		ctx.Renderer.SetColorF32(a, a, a, a)
		ctx.Renderer.FillTriangle(canvas, points[0], 0.0) // no rounding
		ctx.Renderer.FillTriangle(canvas, points[1], r)   // outer rounding
		ctx.Renderer.FillTriangle(canvas, points[2], -r)  // inner rounding
		ctx.Renderer.SetColorF32(a, 0, a, a)
		ctx.Renderer.StrokeTriangle(canvas, points[0], thick, 0.0)
		ctx.Renderer.StrokeTriangle(canvas, points[1], thick, r)
		ctx.Renderer.StrokeTriangle(canvas, points[2], thick, -r)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillTriangles$ . -count 1
func TestFillTriangles(t *testing.T) {
	updater := func(ctx TestAppCtx) {}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		cw, ch := rectSizeF32(canvas.Bounds())
		outRounding := float32(ctx.DistAnim(16.0, 1.0))
		inRounding := -float32(ctx.DistAnim(48.0, 1.0))

		baseBlend := ebiten.BlendSourceOver
		if ctx.SpacePressed {
			baseBlend = ebiten.BlendCopy
		}

		var pointsL [3]PointF32
		pointsL[0] = PointF32{X: 24, Y: 24}
		pointsL[1] = pointsL[0].AddXY(108, 12)
		pointsL[2] = pointsL[0].AddXY(23, 48)
		var pointsM [3]PointF32
		pointsM[0] = PointF32{X: cw / 2, Y: 24}
		pointsM[1] = pointsM[0].AddXY(64, 24)
		pointsM[2] = pointsM[0].AddXY(-32, 56)

		// first row, filled
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Options().Blend = baseBlend
		ctx.Renderer.FillTriangle(canvas, pointsL, outRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32(0.3, 0, 0.3, 0.3)
		ctx.Renderer.FillCircle(canvas, pointsL[0].X, pointsL[0].Y, outRounding)
		ctx.Renderer.FillCircle(canvas, pointsL[1].X, pointsL[1].Y, outRounding)
		ctx.Renderer.FillCircle(canvas, pointsL[2].X, pointsL[2].Y, outRounding)

		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Options().Blend = baseBlend
		ctx.Renderer.FillTriangle(canvas, pointsM, inRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32(0.3, 0, 0.3, 0.3)
		ctx.Renderer.StrokeTriangle(canvas, pointsM, -3.0, inRounding)

		// second row, balanced stroke
		const CVOffset = -24
		for i, p := range pointsL {
			pointsL[i] = p.AddXY(0, -24+ch/2+CVOffset)
		}
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Options().Blend = baseBlend
		ctx.Renderer.StrokeTriangle(canvas, pointsL, 8.0, outRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32(0.3, 0, 0.3, 0.3)
		ctx.Renderer.FillCircle(canvas, pointsL[0].X, pointsL[0].Y, outRounding)
		ctx.Renderer.FillCircle(canvas, pointsL[1].X, pointsL[1].Y, outRounding)
		ctx.Renderer.FillCircle(canvas, pointsL[2].X, pointsL[2].Y, outRounding)

		for i, p := range pointsM {
			pointsM[i] = p.AddXY(0, -24+ch/2+CVOffset)
		}
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Options().Blend = baseBlend
		ctx.Renderer.StrokeTriangle(canvas, pointsM, 8.0, inRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver

		// third row, inner stroke
		const LVOffset = -60
		for i, p := range pointsL {
			pointsL[i] = p.AddXY(0, ch/2+LVOffset)
		}
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Options().Blend = baseBlend
		ctx.Renderer.StrokeTriangle(canvas, pointsL, -8.0, outRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32(0.3, 0, 0.3, 0.3)
		ctx.Renderer.FillCircle(canvas, pointsL[0].X, pointsL[0].Y, outRounding)
		ctx.Renderer.FillCircle(canvas, pointsL[1].X, pointsL[1].Y, outRounding)
		ctx.Renderer.FillCircle(canvas, pointsL[2].X, pointsL[2].Y, outRounding)

		for i, p := range pointsM {
			pointsM[i] = p.AddXY(0, ch/2+LVOffset)
		}
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Options().Blend = baseBlend
		ctx.Renderer.StrokeTriangle(canvas, pointsM, -8.0, inRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestTriangleHull$ . -count 1
func TestTriangleHull(t *testing.T) {
	var drag pointsDragger
	var triangle [3]PointF32
	var flags flagList
	var rounding float32 = 0.0
	var thickness float32
	pendingInit := true

	updater := func(ctx TestAppCtx) {
		drag.Update(triangle[:])
		flags.UpdateFlag(AABB, ebiten.KeyB)
		flags.UpdateFlag(ColorAABB, ebiten.KeyC)
		thickness = updateParam(ctx, ebiten.KeyT, thickness, -32.0, 32.0, 1.0)
		rounding = updateParam(ctx, ebiten.KeyR, rounding, -64.0, 64.0, 1.0)
	}

	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		if pendingInit {
			pendingInit = false
			w, h := rectSizeF32(canvas.Bounds())
			triangle[0] = PtF32(w/2, h/4)
			triangle[1] = PtF32(w/2+w/4, h-h/4)
			triangle[2] = PtF32(w/2-w/4, h-h/4)
		}

		canvas.Fill(backTestColor)
		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Thickness: %.02f [T]\nRounding: %.02f [R]\nAABB: %t [B]\nColorAABB: %t [C]\n\nDrag to move the vertices",
			thickness, rounding, flags.Has(AABB), flags.Has(ColorAABB),
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		tcsPastel4.Apply(ctx.Renderer)
		if thickness != 0 {
			ctx.Renderer.StrokeTriangle(canvas, triangle, thickness, rounding, flags...)
		} else {
			ctx.Renderer.FillTriangle(canvas, triangle, rounding, flags...)
		}
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver

		memo := ctx.Renderer.memorizeColors()
		ctx.Renderer.applyTriangleHull(triangle, rounding, memo) // NOTE: triangle is not canonicalized here

		var vs []ebiten.Vertex
		vs = append(vs, ctx.Renderer.vertices...)
		ctx.Renderer.vertices = ctx.Renderer.vertices[:4]
		ctx.Renderer.restoreIndices()
		ctx.Renderer.restoreColors(memo)

		ctx.Renderer.SetColorF32A(tcRed)
		for _, v := range vs {
			ctx.Renderer.FillCircle(canvas, v.DstX, v.DstY, 1.5)
		}

		for i, v := range vs {
			p := PtF32(v.DstX, v.DstY)
			minDist := float32(999.9)
			for _, tv := range triangle {
				minDist = min(minDist, p.Sub(tv).Length())
			}
			if i&1 == 1 {
				ctx.Renderer.SetColorF32(0.5, 0, 0.3, 0.5)
			} else {
				ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcGreen, 0.5))
			}
			ctx.Renderer.Text(canvas, fmt.Sprintf("p%d dist: %.02f", i, minDist), p.X, p.Y-3, TextOpts(1.0, BottomCenter))
		}
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillHexagons$ . -count 1
func TestFillHexagons(t *testing.T) {
	const Pad, MinRadius, MaxRadius = 16, 48, 64
	const MinApothem = MinRadius * Sqrt3Div2
	manRounding := float32(0.0)

	updater := func(ctx TestAppCtx) {
		// manual control
		ebiten.SetWindowTitle(fmt.Sprintf("%s  [rounding: %.02f (up/down), apothem: %.02f]", ctx.Title(), manRounding, MinApothem))
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
			manRounding += 1.0
		} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
			manRounding -= 1.0
		}
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		cw, ch := rectSizeF32(canvas.Bounds())

		radius := MinRadius + float32(ctx.DistAnim(MaxRadius-MinRadius, 1.0))
		rads := float32(ctx.RadsAnim(1.0))

		// radius bounded hexagon, no roundness
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, Pad+MaxRadius, Pad+MaxRadius, radius)
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillHexagon(canvas, Pad+MaxRadius, Pad+MaxRadius, radius, 0.0, rads)

		// radius bounded hexagon with animated roundness
		roundness := float32(ctx.DistAnim(MaxRadius+16, 0.5))
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, cw/2, Pad+MaxRadius, radius)
		ctx.Renderer.SetColorF32A(tcBlue)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillCircle(canvas, cw/2, Pad+MaxRadius, roundness)
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillHexagon(canvas, cw/2, Pad+MaxRadius, radius, roundness, rads)

		// apothem bounded hexagon, no rounding
		apothem := radius * Sqrt3Div2
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, Pad+MaxRadius, ch/2, apothem)
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillHexagonApothem(canvas, Pad+MaxRadius, ch/2, apothem, 0.0, rads)

		// apothem bounded hexagon, outwards rounding
		rounding := float32(ctx.DistAnim(24.0, 1.0))
		ctx.Renderer.SetColorF32A(tcBlue)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillCircle(canvas, cw/2, ch/2, apothem+rounding)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, cw/2, ch/2, apothem)
		ctx.Renderer.SetColorF32A(tcBlue)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillCircle(canvas, cw/2, ch/2, rounding)
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillHexagonApothem(canvas, cw/2, ch/2, apothem, rounding, rads)

		// apothem bounded hexagon, inwards rounding
		inRounding := float32(ctx.DistAnim(MinApothem, 0.5))
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, cw-16-MaxRadius, ch/2, apothem)
		ctx.Renderer.SetColorF32A(tcBlue)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillCircle(canvas, cw-16-MaxRadius, ch/2, inRounding)
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillHexagonApothem(canvas, cw-16-MaxRadius, ch/2, apothem, -inRounding, rads)

		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.FillCircle(canvas, 16+MaxRadius, ch-16-MaxRadius, MinApothem)
		ctx.Renderer.SetColorF32A(tcBlue)
		ctx.Renderer.ScaleAlphaBy(0.666)
		if manRounding < 0 {
			ctx.Renderer.FillCircle(canvas, 16+MaxRadius, ch-16-MaxRadius, -manRounding)
		} else {
			ctx.Renderer.FillCircle(canvas, 16+MaxRadius, ch-16-MaxRadius, MinApothem+manRounding)
		}
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.ScaleAlphaBy(0.666)
		ctx.Renderer.FillHexagonApothem(canvas, 16+MaxRadius, ch-16-MaxRadius, MinApothem, manRounding, 0.0)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRect$ . -count 1
func TestFillRect(t *testing.T) {
	var smoothMovement bool
	updater := func(ctx TestAppCtx) {
		smoothMovement = updateToggle(ctx, ebiten.KeyM, smoothMovement)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		collapseRounding := -float32(ctx.DistAnim(196.0, 0.5))
		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Collapse rounding: %.02f\nSmooth movement: %t [M]\nCollapse copy blend: [Space]",
			collapseRounding, smoothMovement,
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))
		rectBlend := ebiten.BlendSourceOver
		if ctx.SpacePressed {
			rectBlend = ebiten.BlendCopy
		}

		lc := ctx.LeftClickF32()
		rc := ctx.RightClickF32()

		ctx.Renderer.SetColorF32A(tcWhite)
		w1, h1 := float32(128), float32(48)
		w2, h2 := float32(48), float32(128)
		ctx.Renderer.Options().Blend = rectBlend
		ctx.Renderer.FillRect(canvas, lc.X-w1/2, lc.Y-h1/2, w1, h1, -float32(ctx.DistAnim(float64(min(w1, h1))/2.0, 1.0)))
		ctx.Renderer.FillRect(canvas, rc.X-w2/2, rc.Y-h2/2, w2, h2, float32(ctx.DistAnim(float64(min(w1, h1))/2.0, 1.0)))

		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcMagenta, 0.2))
		ctx.Renderer.FillCircle(canvas, lc.X, lc.Y, max(w1, h1)/2.0)
		ctx.Renderer.FillCircle(canvas, rc.X, rc.Y, max(w2, h2)/2.0)

		cw, ch := rectSizeF32(canvas.Bounds())
		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcWhite, 0.5))
		ctx.Renderer.Options().Blend = rectBlend
		ctx.Renderer.FillRect(canvas, 16, ch-16, 128, -128, 0)
		ctx.Renderer.FillRect(canvas, 32, ch-32, 128-32, -(128 - 32), float32(ctx.DistAnim(16, 1.0)))

		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.FillCircle(canvas, 164+32, ch-16-32, 32)
		ctx.Renderer.FillCircle(canvas, 164+128-32, ch-16-128+32, 32)
		ctx.Renderer.Options().Blend = rectBlend
		ctx.Renderer.FillRect(canvas, 164, ch-16, 128, -128, -float32(ctx.DistAnim(32, 1.0)))

		const CRW, CRH = 128, 96
		shiftX, shiftY := float32(0), float32(0)
		if smoothMovement {
			shiftX = float32(-4.0 + ctx.DistAnim(8.0, 0.666))
			shiftY = float32(-4.0 + ctx.DistAnim(8.0, 0.5))
		}
		collapseCX, collapseCY := cw-CRW/2-16+shiftX, 16+CRH/2+shiftY
		ctx.Renderer.Options().Blend = rectBlend
		ctx.Renderer.FillRect(canvas, collapseCX-CRW/2, collapseCY-CRH/2, CRW, CRH, collapseRounding)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcMagenta, 0.2))
		ctx.Renderer.FillCircle(canvas, collapseCX, collapseCY, min(abs(collapseRounding), CRW/2, CRH/2))
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRect4R$ . -count 1
func TestFillRect4R(t *testing.T) {
	rtl, rtr, rbr, rbl := float32(24), float32(-48), float32(0), float32(-12)
	updater := func(ctx TestAppCtx) {
		rtl = updateParam(ctx, ebiten.KeyDigit1, rtl, -320, 64, 4)
		rtr = updateParam(ctx, ebiten.KeyDigit2, rtr, -320, 64, 4)
		rbr = updateParam(ctx, ebiten.KeyDigit3, rbr, -320, 64, 4)
		rbl = updateParam(ctx, ebiten.KeyDigit4, rbl, -320, 64, 4)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		const w, h = 192, 112
		ox, oy, cw, ch := rectOriginSizeF32(canvas.Bounds())
		x, y := ox+(cw-w)/2, oy+(ch-h)/2
		ctx.Renderer.SetColorF32A(tcAzure)
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		ctx.Renderer.FillRect4R(canvas, x, y, w, h, Corners{TL: rtl, TR: rtr, BR: rbr, BL: rbl})
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcWhite, 0.65))
		ctx.Renderer.StrokeRect(canvas, x, y, w, h, 1, 0, 0, AABB)

		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Top left: %+.0f [1] | Top right: %+.0f [2] | Bottom left: %+.0f [4] | "+
				"Bottom right: %+.0f [3]\nShared outset: %.0f",
			rtl, rtr, rbl, rbr, max(0, rtl, rtr, rbr, rbl),
		)
		ctx.Renderer.Text(canvas, info, ox+12, oy+12, TextOpts(1, TopLeft.Snap(CapLine)))
	}

	app := NewTestApp(updater, drawer)
	ebiten.SetWindowSize(560, 400)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRectPrecise$ . -count 1
func TestFillRectPrecise(t *testing.T) {
	updater := func(ctx TestAppCtx) {}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		ctx.Renderer.SetColorF32A(tcMagenta)
		ctx.Renderer.FillIntRect(canvas, image.Rect(0, 0, 258, 258), 0)
		ctx.DrawAtF32(canvas, ctx.Images[0], 1, 1)
		ctx.DrawAtF32(canvas, ctx.Images[1], 2, 2)

		ctx.DrawAtF32(canvas, ctx.Images[2], 270, 1)
		ctx.DrawAtF32(canvas, ctx.Images[3], 271, 2)
	}

	app := NewTestApp(updater, drawer)
	box := ebiten.NewImage(256, 256)
	app.Renderer.FillRect(box, 1, 1, 254, 254, 0)
	box2 := ebiten.NewImage(254, 254)
	app.Renderer.SetColorF32A(tcRed)
	app.Renderer.FillRect(box2, 1, 1, 252, 252, 0)

	box3 := ebiten.NewImage(256, 256)
	app.Renderer.SetColorF32A(tcWhite)
	app.Renderer.FillRect(box3, 1, 1, 254, 254, -6.0)
	box4 := ebiten.NewImage(254, 254)
	app.Renderer.SetColorF32A(tcRed)
	app.Renderer.FillRect(box4, 1, 1, 252, 252, -6.0)

	app.Renderer.SetColorF32A(tcWhite)

	app.Images = append(app.Images, box, box2, box3, box4)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeIntRect$ . -count 1
func TestStrokeIntRect(t *testing.T) {
	var flags flagList
	colorSets := newTestColorSets(
		tcsVivid4, tcsPastel4, tcsNoCrease4, tcsTTB("OrangeAzure", tcOrange, tcAzure),
		tcsSingle("HalfWhite", ScaleAlphaF32A(tcWhite, 0.5)), // overlapping triangles would show brighter
	)

	w, h, inThick, outThick := 80, 48, 8, 8
	updater := func(ctx TestAppCtx) {
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC)
		w = updateParam(ctx, ebiten.KeyW, w, -128, 512, 8)
		h = updateParam(ctx, ebiten.KeyH, h, -128, 256, 8)
		inThick = updateParam(ctx, ebiten.KeyI, inThick, 0, 64, 1)
		outThick = updateParam(ctx, ebiten.KeyO, outThick, 0, 64, 1)
		colorSets.Update(ebiten.KeyS)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"ColorIntrinsic: %t [C]\nWidth/Height: %d/%d [W/H]\nThickness in/out: %d/%d [I/O]\nColorSet: %s [S]",
			flags.Has(ColorIntrinsic), w, h, inThick, outThick, colorSets.Info(),
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		lcx, lcy := ctx.LeftClick.X, ctx.LeftClick.Y
		ctx.Renderer.SetColor(color.RGBA{255, 255, 255, 255})
		ctx.Renderer.FillIntRect(canvas, RectWithSize(lcx, lcy, 200, 50), 0)
		ctx.Renderer.SetColor(color.RGBA{0, 255, 0, 255})
		ctx.Renderer.StrokeIntRect(canvas, RectWithSize(lcx-1, lcy-1, 200+2, 50+2), 1, 0, flags...)

		ctx.Renderer.SetColor(color.RGBA{0, 128, 0, 128})
		ctx.Renderer.StrokeIntRect(canvas, RectWithSize(lcx, lcy, 200, 50), 0, 1, flags...)

		rcx, rcy := ctx.RightClick.X, ctx.RightClick.Y
		ctx.Renderer.SetColor(color.RGBA{240, 0, 240, 255}, 0, 2)
		ctx.Renderer.StrokeIntRect(canvas, RectWithSize(rcx, rcy, 100, 50), 4, 4, flags...)

		ctx.Renderer.SetColor(color.RGBA{64, 128, 64, 128})
		ctx.Renderer.FillIntRect(canvas, RectWithSize(rcx, rcy, 100, 50), 0)

		colorSets.Apply(ctx.Renderer)
		if ctx.SpacePressed {
			ctx.Renderer.FillIntRect(canvas, RectWithSize(lcx, rcy, w, h).Inset(-outThick), 0)
		} else {
			ctx.Renderer.StrokeIntRect(canvas, RectWithSize(lcx, rcy, w, h), inThick, outThick, flags...)
		}
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeRect$ . -count 1
func TestStrokeRect(t *testing.T) {
	var flags flagList
	colorSets := newTestColorSets(
		tcsVivid4, tcsBase4, tcsNoCrease4, tcsTTB("OrangeAzure", tcOrange, tcAzure),
		tcsSingle("HalfWhite", ScaleAlphaF32A(tcWhite, 0.5)), // overlapping triangles would show brighter
	)
	var w, h, inThick, outThick, rounding float32 = 240, 160, 12, 0, 60
	var animate, animateThick bool

	updater := func(ctx TestAppCtx) {
		w = updateParam(ctx, ebiten.KeyW, w, 40, 600, 20)
		h = updateParam(ctx, ebiten.KeyH, h, 40, 400, 20)
		inThick = updateParam(ctx, ebiten.KeyI, inThick, 0, 80, 2)
		outThick = updateParam(ctx, ebiten.KeyO, outThick, 0, 80, 2)
		rounding = updateParam(ctx, ebiten.KeyR, rounding, -40, 300, 4)
		animateThick = updateToggle(ctx, ebiten.KeyK, animateThick)
		flags.UpdateFlag(AABB, ebiten.KeyA)
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC) // only allowed while Hull is in use! (for testing)
		colorSets.Update(ebiten.KeyS)
		animate = updateToggle(ctx, ebiten.KeyM, animate)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		r := rounding
		if animate {
			r = float32(ctx.DistAnim(float64(min(w, h)), 0.5))
		}
		inThickNow := inThick
		if animateThick {
			inThickNow = max(inThick-8+float32(ctx.DistAnim(16, 1.0)), 0)
		}
		info := fmt.Sprintf(
			"Size: %.0fx%.0f [W/H]\nThickness: %.1f (%.1f/%.0f) [I/O], anim: %t [K]\nRounding: %.1f [R]\nAnimate rounding: %t [M]\n"+
				"AABB: %t [A]\nColorIntrinsic: %t [C]\nColorSet: %s [S]",
			w, h, inThickNow+outThick, inThickNow, outThick, animateThick, r, animate, flags.Has(AABB), flags.Has(ColorIntrinsic), colorSets.Info(),
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		cw, ch := rectSizeF32(canvas.Bounds())
		ox, oy := (cw-w)/2, (ch-h)/2
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		colorSets.Apply(ctx.Renderer)
		ctx.Renderer.StrokeRect(canvas, ox, oy, w, h, inThickNow, outThick, r, flags...)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeRect4R$ . -count 1
func TestStrokeRect4R(t *testing.T) {
	rtl, rtr, rbr, rbl := float32(48), float32(-24), float32(0), float32(12)
	var inThick, outThick float32 = 8, 4
	var flags flagList

	updater := func(ctx TestAppCtx) {
		rtl = updateParam(ctx, ebiten.KeyDigit1, rtl, -160, 160, 4)
		rtr = updateParam(ctx, ebiten.KeyDigit2, rtr, -160, 160, 4)
		rbr = updateParam(ctx, ebiten.KeyDigit3, rbr, -160, 160, 4)
		rbl = updateParam(ctx, ebiten.KeyDigit4, rbl, -160, 160, 4)
		inThick = updateParam(ctx, ebiten.KeyI, inThick, 0, 80, 2)
		outThick = updateParam(ctx, ebiten.KeyO, outThick, 0, 80, 2)
		flags.UpdateFlag(AABB, ebiten.KeyH)
		flags.UpdateFlag(ColorIntrinsic, ebiten.KeyC) // only allowed while Hull is in use
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		info := fmt.Sprintf(
			"Top left: %+.0f [1], top right: %+.0f [2]\n"+
				"Bottom left: %+.0f [4], bottom right: %+.0f [3]\n"+
				"Thickness: in %.0f [I], out %.0f [O]\n"+
				"AABB: %t [H], ColorIntrinsic: %t [C]",
			rtl, rtr, rbl, rbr, inThick, outThick, flags.Has(AABB), flags.Has(ColorIntrinsic),
		)
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		const w, h = 320, 200
		cw, ch := rectSizeF32(canvas.Bounds())
		ox, oy := (cw-w)/2, (ch-h)/2
		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		tcsPastel4.Apply(ctx.Renderer)
		corners := Corners{TL: rtl, TR: rtr, BR: rbr, BL: rbl}
		ctx.Renderer.StrokeRect4R(canvas, ox, oy, w, h, inThick, outThick, corners, flags...)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver

		// the rect before the stroke thickness is applied
		ctx.Renderer.SetColorF32A(ScaleAlphaF32A(tcWhite, 0.65))
		ctx.Renderer.StrokeRect(canvas, ox, oy, w, h, 1, 0, 0, AABB)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestStrokeRectAnim$ . -count 1
func TestStrokeRectAnim(t *testing.T) {
	var flags flagList
	updater := func(ctx TestAppCtx) {
		flags.UpdateFlag(AABB, ebiten.KeyA)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		info := fmt.Sprintf("AABB: %t [A]", flags.Has(AABB))
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}

		lc := ctx.LeftClickF32()
		ctx.Renderer.SetColor(color.RGBA{255, 255, 255, 255})
		ctx.Renderer.FillRect(canvas, lc.X, lc.Y, 200, 50, 16)
		ctx.Renderer.SetColor(color.RGBA{0, 255, 0, 255})
		ctx.Renderer.StrokeRect(canvas, lc.X, lc.Y, 200, 50, 0, 2, 16, flags...)

		ctx.Renderer.SetColor(color.RGBA{128, 0, 0, 128})
		ctx.Renderer.StrokeRect(canvas, lc.X, lc.Y, 200, 50, 2, 0, 16, flags...)

		rc := ctx.RightClickF32()
		ctx.Renderer.SetColor(color.RGBA{240, 0, 240, 255}, 0, 2)
		ctx.Renderer.StrokeRect(canvas, rc.X, rc.Y, 100, 50, 4, 4, 25, flags...)

		a := uint8(ctx.DistAnim(144.0, 1.0))
		ctx.Renderer.SetColor(color.RGBA{a, a, a, a})
		ctx.Renderer.FillIntRect(canvas, RectWithSize(int(rc.X), int(rc.Y), 100, 50), 0)

		tcsVivid4.Apply(ctx.Renderer)
		extra := float32(ctx.DistAnim(16, 1.0))
		subRounding := float32(ctx.DistAnim(20, 1.0))
		ctx.Renderer.StrokeRect(canvas, lc.X, rc.Y, 80+extra, 50, 8, 8, 25-subRounding, flags...)

		w, h := rectSizeF32(canvas.Bounds())
		ctx.Renderer.SetColor(color.RGBA{255, 255, 255, 255})
		ctx.Renderer.StrokeRect(canvas, w-16, 16, -200, 64, 0, 8, 32, flags...)
		ctx.Renderer.SetColor(color.RGBA{128, 0, 0, 128})
		ctx.Renderer.FillCircle(canvas, w-16-32+8, 16+32-8, 32)

		ctx.Renderer.SetColor(color.RGBA{255, 255, 255, 255})
		ctx.Renderer.StrokeRect(canvas, 16, h-16, 96, -64, 0, 8, -32.0, flags...)
		ctx.Renderer.SetColor(color.RGBA{128, 0, 0, 128})
		ctx.Renderer.FillCircle(canvas, 16+32, h-16-32, 32)

		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRectRounding$ . -count 1
func TestFillRectRounding(t *testing.T) {
	var inThick, outThick float32
	updater := func(ctx TestAppCtx) {
		inThick, outThick = float32(8.0), float32(8.0)
		if ebiten.IsKeyPressed(ebiten.KeyI) {
			inThick = 0.0
		}
		if ebiten.IsKeyPressed(ebiten.KeyP) {
			outThick = 0.0
		}
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		const rw, rh, ra = 196, 128, 0.5
		ctx.Renderer.SetColorF32(ra, ra, ra, ra)

		cw, ch := rectSizeF32(canvas.Bounds())
		rounding := float32(-16.0 + ctx.DistAnim(32.0, 1.0))
		ctx.Renderer.FillRect(canvas, cw/2-rw-16, ch/2-rh/2, rw, rh, rounding)
		ctx.Renderer.StrokeRect(canvas, cw/2+16, ch/2-rh/2, rw, rh, inThick, outThick, rounding)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillQuad$ . -count 1
func TestFillQuad(t *testing.T) {
	regions := [][2]PointF32{ // origin and sizes
		{PtF32(0.0, 0.0), PtF32(0.333, 0.5)},
		{PtF32(0.333, 0.0), PtF32(0.333, 0.5)},
		{PtF32(0.666, 0.0), PtF32(0.333, 0.5)},
		{PtF32(0.0, 0.5), PtF32(0.333, 0.5)},
		{PtF32(0.333, 0.5), PtF32(0.333, 0.5)},
		{PtF32(0.666, 0.5), PtF32(0.333, 0.5)},
	}
	quads := [][4]PointF32{
		{PtF32(0.1, 0.1), PtF32(0.9, 0.9), PtF32(0.4, 0.6), PtF32(0.6, 0.4)}, // self-intersecting (doesn't have to render properly, but don't panic)
		{PtF32(0.5, 0.1), PtF32(0.8, 0.8), PtF32(0.5, 0.4), PtF32(0.2, 0.8)}, // arrow quad (concave)
		{PtF32(0.2, 0.1), PtF32(0.25, 0.2), PtF32(0.75, 0.75), PtF32(0.25, 0.9)},
		{PtF32(0.2, 0.9), PtF32(0.7, 0.8), PtF32(0.8, 0.2), PtF32(0.1, 0.1)},  // CCW quad
		{PtF32(0.1, 0.1), PtF32(0.9, 0.1), PtF32(0.1, 0.9), PtF32(0.9, 0.9)},  // symmetric bow-tie (self-intersecting)
		{PtF32(0.1, 0.1), PtF32(0.9, 0.1), PtF32(0.1, 0.9), PtF32(0.9, 0.18)}, // asymmetric bow-tie (independent lobe collapse)
	}
	if len(regions) != len(quads) {
		panic("each quad must have a region defined")
	}

	rounding := float32(0.0)
	animRounding, smoothMovement := false, false
	updater := func(ctx TestAppCtx) {
		rounding = updateParam(ctx, ebiten.KeyR, rounding, -100.0, +100.0, 2.0)
		animRounding = updateToggle(ctx, ebiten.KeyA, animRounding)
		smoothMovement = updateToggle(ctx, ebiten.KeyM, smoothMovement)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Rounding: %.02f [R]\nAnim Rounding: %t [A]\nSmooth movement: %t [M]",
			rounding, animRounding, smoothMovement,
		)
		ctx.Renderer.Text(canvas, info, 12, 12, TextOpts(1.0, TopLeft.Snap(CapLine)))

		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		roundingOffset := float32(0.0)
		if animRounding {
			roundingOffset = -8.0 + float32(ctx.DistAnim(16.0, 1.0))
		}
		shift := PointF32{}
		if smoothMovement {
			shift.X = float32(-4.0 + ctx.DistAnim(8.0, 0.666))
			shift.Y = float32(-4.0 + ctx.DistAnim(8.0, 0.5))
		}

		tcsPastel4.Apply(ctx.Renderer)
		w, h := rectSizeF32(canvas.Bounds())
		size := PtF32(w, h)
		for i, region := range regions {
			quad := quads[i]
			for v := range 4 {
				point := region[0].Mul(size).Add(quad[v].Mul(size).Mul(region[1]))
				quad[v] = point.Add(shift)
			}
			ctx.Renderer.FillQuad(canvas, quad, rounding+roundingOffset)
		}
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillQuadSoft$ . -count 1
func TestFillQuadSoft(t *testing.T) {
	const W, H = 128, 64
	rounding := float32(0)
	softEdge := float32(0)
	var smoothMovement bool

	updater := func(ctx TestAppCtx) {
		rounding = updateParam(ctx, ebiten.KeyR, rounding, -32, 32, 1)
		softEdge = updateParam(ctx, ebiten.KeyS, softEdge, -32, 32, 1)
		smoothMovement = updateToggle(ctx, ebiten.KeyM, smoothMovement)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)

		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Rounding: %.02f [R]\nSoft Edge: %.02f [S]\nSmooth movement: %t [M]",
			rounding, softEdge, smoothMovement,
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		w, h := rectSizeF32(canvas.Bounds())
		ox, oy := w*0.25-W/2, h*0.25-H/2
		if smoothMovement {
			ox += float32(-4.0 + ctx.DistAnim(8.0, 0.666))
			oy += float32(-4.0 + ctx.DistAnim(8.0, 0.5))
		}
		ox2, oy2 := ox+w*0.5, oy+h*0.5
		quad := [4]PointF32{
			{X: ox, Y: oy},
			{X: ox + W, Y: oy},
			{X: ox + W, Y: oy + H},
			{X: ox, Y: oy + H},
		}

		if ctx.SpacePressed {
			ctx.Renderer.Options().Blend = ebiten.BlendCopy
		}
		ctx.Renderer.FillQuadSoft(canvas, quad, rounding, softEdge)
		ctx.Renderer.FillRectSoft(canvas, ox2, oy, W, H, rounding, softEdge)

		quad2 := [4]PointF32{
			{X: ox, Y: oy2},
			{X: ox + W, Y: oy2},
			{X: ox + W/3, Y: oy2 + H/3},
			{X: ox, Y: oy2 + H},
		}
		ctx.Renderer.FillQuadSoft(canvas, quad2, rounding, softEdge)

		quad3 := [4]PointF32{
			{X: ox2 + W/2, Y: oy2},
			{X: ox2 + W, Y: oy2 + H/2},
			{X: ox2 + W/2, Y: oy2 + H},
			{X: ox2, Y: oy2 + H/2},
		}
		ctx.Renderer.FillQuadSoft(canvas, quad3, rounding, softEdge)

		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}

// go test -tags interactive -run ^TestFillRectSoft$ . -count 1
func TestFillRectSoft(t *testing.T) {
	const (
		W, H                   = 128, 64
		minRounding            = -256.0
		maxRounding            = +128.0
		maxSoftEdge            = 16.0
		animatedParameterRange = 16.0
	)
	roundingSign := 0
	softEdgeSign := 0
	var roundingBase, softEdgeBase float32
	var smoothMovement bool

	updater := func(ctx TestAppCtx) {
		roundingSign = updateParam(ctx, ebiten.KeyR, roundingSign, -1, 1, 1)
		softEdgeSign = updateParam(ctx, ebiten.KeyS, softEdgeSign, -1, 1, 1)
		roundingStep := mapBool(ebiten.IsKeyPressed(ebiten.KeyControl), float32(1), float32(8))
		roundingBase = updateParam(ctx, ebiten.KeyC, roundingBase, minRounding, maxRounding, roundingStep)
		softEdgeBase = updateParam(ctx, ebiten.KeyE, softEdgeBase, -maxSoftEdge, maxSoftEdge, 1)
		smoothMovement = updateToggle(ctx, ebiten.KeyM, smoothMovement)
	}
	drawer := func(canvas *ebiten.Image, ctx TestAppCtx) {
		canvas.Fill(backTestColor)
		cw, ch := rectSizeF32(canvas.Bounds())

		roundingAnim := float32(roundingSign) * float32(ctx.DistAnim(animatedParameterRange, 1.000))
		softEdgeAnim := float32(softEdgeSign) * float32(ctx.DistAnim(animatedParameterRange, 0.666))
		rounding := clamp(roundingBase+roundingAnim, minRounding, maxRounding)
		softEdge := clamp(softEdgeBase+softEdgeAnim, -maxSoftEdge, maxSoftEdge)

		ctx.Renderer.SetColorF32A(tcWhite)
		info := fmt.Sprintf(
			"Rounding: %.02f (base %.02f [C, Ctrl x8], anim %+d [R])\nSoftEdge: %.02f (base %.02f [E], anim %+d [S])\nSmooth movement: %t [M]",
			rounding, roundingBase, roundingSign, softEdge, softEdgeBase, softEdgeSign, smoothMovement,
		)
		ctx.Renderer.Text(canvas, info, 8, 8, TextOpts(1.0, TopLeft.Snap(CapLine)))

		shift := PointF32{}
		if smoothMovement {
			shift.X = float32(-4.0 + ctx.DistAnim(8.0, 0.666))
			shift.Y = float32(-4.0 + ctx.DistAnim(8.0, 0.5))
		}
		analyticBlend := ebiten.BlendSourceOver
		if ctx.SpacePressed {
			analyticBlend = ebiten.BlendCopy
		}

		rect := image.Rect(0, 0, W, H)
		leftOrigin := CTR.AdjustXY(rect, cw*0.25, ch*0.25).Add(shift)
		rightOrigin := CTR.AdjustXY(rect, cw*0.75, ch*0.25).Add(shift)
		comparisonOrigin := CTR.AdjustXY(rect, cw*0.5, ch*0.65).Add(shift)
		compareWithBlur := ebiten.IsKeyPressed(ebiten.KeyQ)
		hasBlurReference := softEdge >= 0

		// Prepare the FillRect + Blur reference used by the right and bottom
		// drawings. Blur can't reproduce inward (negative) soft edges.
		var blurMask *ebiten.Image
		var maskPadding float32
		if hasBlurReference {
			padding := max(int(math.Ceil(float64(rounding))), 0) + int(math.Ceil(float64(softEdge))) + 1
			maskPadding = float32(padding)
			blurMask = ctx.Renderer.UnsafeTemp(0, W+padding*2, H+padding*2, true)
			ctx.Renderer.FillRect(blurMask, maskPadding, maskPadding, W, H, rounding)
		}

		// Top row: FillRectSoft on the left, FillRect + Blur on the right.
		ctx.Renderer.Options().Blend = analyticBlend
		ctx.Renderer.FillRectSoft(canvas, leftOrigin.X, leftOrigin.Y, W, H, rounding, softEdge)
		ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
		if hasBlurReference {
			ctx.Renderer.Blur(canvas, blurMask, rightOrigin.X-maskPadding, rightOrigin.Y-maskPadding, softEdge)
		}

		// Bottom-center: hold Q to replace FillRectSoft with the blur reference.
		bottomLabel := "Blur doesn't support negative SoftEdge"
		if !compareWithBlur {
			ctx.Renderer.Options().Blend = analyticBlend
			ctx.Renderer.FillRectSoft(canvas, comparisonOrigin.X, comparisonOrigin.Y, W, H, rounding, softEdge)
			ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
			bottomLabel = "FillRectSoft [hold Q]"
		} else if hasBlurReference {
			ctx.Renderer.Blur(canvas, blurMask, comparisonOrigin.X-maskPadding, comparisonOrigin.Y-maskPadding, softEdge)
			bottomLabel = "FillRect + Blur [release Q]"
		}

		// Keep labels below the full outward extent and centered on each result.
		outset := max(rounding, 0) + max(softEdge, 0)
		labelOffsetY := H + outset + 8
		labelOpts := TextOpts(1.0, TopCenter.Snap(CapLine))
		ctx.Renderer.SetColorF32A(tcWhite)
		ctx.Renderer.Text(canvas, "FillRectSoft", leftOrigin.X+W/2, leftOrigin.Y+labelOffsetY, labelOpts)
		if hasBlurReference {
			ctx.Renderer.Text(canvas, "FillRect + Blur", rightOrigin.X+W/2, rightOrigin.Y+labelOffsetY, labelOpts)
		} else {
			ctx.Renderer.Text(canvas, "Blur doesn't support negative SoftEdge", rightOrigin.X+W/2, rightOrigin.Y+labelOffsetY, labelOpts)
		}
		ctx.Renderer.Text(canvas, bottomLabel, comparisonOrigin.X+W/2, comparisonOrigin.Y+labelOffsetY, labelOpts)
	}

	app := NewTestApp(updater, drawer)
	if err := ebiten.RunGame(app); err != nil {
		t.Fatal(err)
	}
}
