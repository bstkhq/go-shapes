package main

import (
	"math"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
)

func pageShapesPoly() Page {
	return Page{
		Title: "Polygonal Shapes",
		Panels: []Panel{
			// rects
			{Title: "FillRect", Renderer: renderShapesPolyFillRect, Parameters: paramsShapesPolyFillRect()},
			{Title: "StrokeRect", Renderer: renderShapesPolyStrokeRect, Parameters: paramsShapesPolyStrokeRect()},
			{Title: "FillRect4R", Renderer: renderShapesPolyFillRect4R, Parameters: paramsShapesPolyFillRect4R()},
			{Title: "StrokeRect4R", Renderer: renderShapesPolyStrokeRect4R, Parameters: paramsShapesPolyStrokeRect4R()},

			// soft rect, quads and hexagon
			{Title: "FillRectSoft", Renderer: renderShapesPolyFillRectSoft, Parameters: paramsShapesPolyFillRectSoft()},
			{Title: "FillQuad", Renderer: renderShapesPolyQuad, Parameters: paramsShapesPolyQuad(), Points: pointsShapesPolyQuad()},
			{Title: "FillQuadSoft", Renderer: renderShapesPolyQuadSoft, Parameters: paramsShapesPolyQuadSoft(), Points: pointsShapesPolyQuad()},
			{Title: "FillHexagon", Renderer: renderShapesPolyHexagon, Parameters: paramsShapesPolyHexagon()},

			// lines and triangles
			{Title: "StrokeLine", Renderer: renderShapesPolyLine, Parameters: paramsShapesPolyLine(), Points: pointsShapesPolyLine()},
			{Title: "StrokeLineSoft", Renderer: renderShapesPolyLineSoft, Parameters: paramsShapesPolyLineSoft(), Points: pointsShapesPolyLine()},
			{Title: "FillTriangle", Renderer: renderShapesPolyTriangle, Parameters: paramsShapesPolyTriangle(), Points: pointsShapesPolyTriangle()},
			{Title: "StrokeTriangle", Renderer: renderShapesPolyStrokeTriangle, Parameters: paramsShapesPolyStrokeTriangle(), Points: pointsShapesPolyTriangle()},
		},
	}
}

func paramsShapesPolyFillRect() []Parameter {
	return []Parameter{
		NewSlider("Width").AtValue(0.8, 0.3).AtColumn(1),
		NewSlider("Height").AtValue(0.8, 0.1).AtColumn(2),
		NewSlider("Rounding").AtValue(0.6666, 0.0).WithZero(0.8 / 1.2),
	}
}

func renderShapesPolyFillRect(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	w := mapUnitF32(ctx.GetParam("Width").Current, 0, size.X*0.8)
	h := mapUnitF32(ctx.GetParam("Height").Current, 0, size.Y*0.8)
	r := mapUnitF32(ctx.GetParam("Rounding").Current, -size.Y*0.8, size.Y*0.4)
	applyColorSet(ctx)
	ctx.Renderer.FillRect(clip(target, ctx.Area), ctr.X-w/2, ctr.Y-h/2, w, h, r)
}

func paramsShapesPolyStrokeRect() []Parameter {
	return []Parameter{
		NewSlider("Width").AtValue(0.75, 0.0).AtColumn(1),
		NewSlider("Height").AtValue(0.7, 0.0).AtColumn(2),
		NewSlider("Out Thick").AtValue(0.4, 0.6).AtColumn(1),
		NewSlider("In Thick").AtValue(0.21, 0.0).AtColumn(2),
		NewSlider("Rounding").AtValue(0.75, 0.0).WithZero(0.8 / 1.2).AtColumn(1),
		paramOptionsFlags(intrinsicFlags, "BlendCopy").AtOptions("ColorIntrinsic").Exclusive("ColorIntrinsic", "AABB").AtColumn(2),
	}
}

func renderShapesPolyStrokeRect(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	w := mapUnitF32(ctx.GetParam("Width").Current, 0, size.X*0.8)
	h := mapUnitF32(ctx.GetParam("Height").Current, 0, size.Y*0.8)
	oth := mapUnitF32(ctx.GetParam("Out Thick").Current, 0, size.Y*0.1)
	ith := mapUnitF32(ctx.GetParam("In Thick").Current, 0, size.Y*0.4) // 1 fills the rect at full Height
	r := mapUnitF32(ctx.GetParam("Rounding").Current, -size.Y*0.8, size.Y*0.4)

	flags := applyFlags(ctx, intrinsicFlags)
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
	applyColorSet(ctx)
	ctx.Renderer.StrokeRect(clip(target, ctx.Area), ctr.X-w/2, ctr.Y-h/2, w, h, ith, oth, r, flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesPolyFillRect4R() []Parameter {
	return []Parameter{
		NewSlider("TL").AtValue(0.45, 0.3).WithZero(0.75).AtColumn(1),
		NewSlider("TR").AtValue(0.75, 0.0).WithZero(0.75).AtColumn(2),
		NewSlider("BL").AtValue(0.75, 0.0).WithZero(0.75).AtColumn(1),
		NewSlider("BR").AtValue(0.45, 0.3).WithZero(0.75).AtColumn(2),
		NewSlider("Width").AtValue(0.5, 0.0).AtColumn(1),
		NewSlider("Height").AtValue(0.75, 0.0).AtColumn(2),
	}
}

func renderShapesPolyFillRect4R(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	w := mapUnitF32(ctx.GetParam("Width").Current, 0, size.X*0.8)
	h := mapUnitF32(ctx.GetParam("Height").Current, 0, size.Y*0.8)

	// inwards to outwards relative to the effect area height, zero at 0.75
	minRadius, maxRadius := -size.Y*0.6, size.Y*0.2
	tl := mapUnitF32(ctx.GetParam("TL").Current, minRadius, maxRadius)
	tr := mapUnitF32(ctx.GetParam("TR").Current, minRadius, maxRadius)
	br := mapUnitF32(ctx.GetParam("BR").Current, minRadius, maxRadius)
	bl := mapUnitF32(ctx.GetParam("BL").Current, minRadius, maxRadius)

	applyColorSet(ctx)
	corners := shapes.Corners{TL: tl, TR: tr, BR: br, BL: bl}
	ctx.Renderer.FillRect4R(clip(target, ctx.Area), ctr.X-w/2, ctr.Y-h/2, w, h, corners)
}

func paramsShapesPolyStrokeRect4R() []Parameter {
	return []Parameter{
		NewSlider("TL").AtValue(0.45, 0.3).WithZero(0.75).AtColumn(1),
		NewSlider("TR").AtValue(0.75, 0.0).WithZero(0.75).AtColumn(2),
		NewSlider("BL").AtValue(0.75, 0.0).WithZero(0.75).AtColumn(1),
		NewSlider("BR").AtValue(0.45, 0.3).WithZero(0.75).AtColumn(2),
		NewSlider("Out Thick").AtValue(0.3, 0.0).AtColumn(1),
		NewSlider("In Thick").AtValue(0.25, 0.0).AtColumn(2),
		paramOptionsFlags(intrinsicFlags, "BlendCopy").AtOptions("ColorIntrinsic").Exclusive("ColorIntrinsic", "AABB"),
	}
}

func renderShapesPolyStrokeRect4R(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	w, h := size.X*0.6, size.Y*0.6
	oth := mapUnitF32(ctx.GetParam("Out Thick").Current, 0, size.Y*0.1)
	ith := mapUnitF32(ctx.GetParam("In Thick").Current, 0, size.Y*0.3) // 1 fills the rect

	// inwards to outwards relative to the effect area height, zero at 0.75
	minRadius, maxRadius := -size.Y*0.6, size.Y*0.2
	tl := mapUnitF32(ctx.GetParam("TL").Current, minRadius, maxRadius)
	tr := mapUnitF32(ctx.GetParam("TR").Current, minRadius, maxRadius)
	br := mapUnitF32(ctx.GetParam("BR").Current, minRadius, maxRadius)
	bl := mapUnitF32(ctx.GetParam("BL").Current, minRadius, maxRadius)

	flags := applyFlags(ctx, intrinsicFlags)
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
	applyColorSet(ctx)
	corners := shapes.Corners{TL: tl, TR: tr, BR: br, BL: bl}
	ctx.Renderer.StrokeRect4R(clip(target, ctx.Area), ctr.X-w/2, ctr.Y-h/2, w, h, ith, oth, corners, flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesPolyFillRectSoft() []Parameter {
	return []Parameter{
		NewSlider("Width").AtValue(0.7, 0.0).AtColumn(1),
		NewSlider("Height").AtValue(0.6, 0.0).AtColumn(2),
		NewSlider("Rounding").AtValue(0.75, 0.0).WithZero(0.8 / 1.2).AtColumn(1),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(2),
	}
}

func renderShapesPolyFillRectSoft(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	w := mapUnitF32(ctx.GetParam("Width").Current, 0, size.X*0.8)
	h := mapUnitF32(ctx.GetParam("Height").Current, 0, size.Y*0.8)
	r := mapUnitF32(ctx.GetParam("Rounding").Current, -size.Y*0.8, size.Y*0.4)
	maxSoft := size.Y * 0.15
	soft := mapUnitF32(ctx.GetParam("SoftEdge").Current, -maxSoft, maxSoft)
	applyColorSet(ctx)
	ctx.Renderer.FillRectSoft(clip(target, ctx.Area), ctr.X-w/2, ctr.Y-h/2, w, h, r, soft)
}

func pointsShapesPolyLine() []shapes.PointF32 {
	return []shapes.PointF32{{X: 0.2, Y: 0.7}, {X: 0.8, Y: 0.3}}
}

func paramsShapesPolyLine() []Parameter {
	return []Parameter{
		NewSlider("Thickness").AtValue(0.3, 0.4).AtColumn(1),
		paramOptionsHandles().AtColumn(2),
		paramOptionsFlags(aabbFlags, "BlendCopy"),
	}
}

func renderShapesPolyLine(target *ebiten.Image, ctx RenderContext) {
	size := areaSize(ctx.Area)
	thickness := mapUnitF32(ctx.GetParam("Thickness").Current, 0, size.Y*0.3)

	flags := applyFlags(ctx, aabbFlags)
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
	applyColorSet(ctx)
	ctx.Renderer.StrokeLine(clip(target, ctx.Area), ctx.Points[0], ctx.Points[1], thickness, flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	drawHandles(target, ctx)
}

func paramsShapesPolyLineSoft() []Parameter {
	return []Parameter{
		NewSlider("Thickness").AtValue(0.15, 0.0).AtColumn(1),
		paramOptionsHandles().AtColumn(2),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(1),
		paramOptionsFlags(aabbFlags, "BlendCopy").AtColumn(2),
	}
}

func renderShapesPolyLineSoft(target *ebiten.Image, ctx RenderContext) {
	height := areaSize(ctx.Area).Y
	thickness := mapUnitF32(ctx.GetParam("Thickness").Current, 0, height*0.3)
	softEdge := mapUnitF32(ctx.GetParam("SoftEdge").Current, -height*0.15, height*0.15)

	flags := applyFlags(ctx, aabbFlags)
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
	applyColorSet(ctx)
	ctx.Renderer.StrokeLineSoft(clip(target, ctx.Area), ctx.Points[0], ctx.Points[1], thickness, softEdge, flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	drawHandles(target, ctx)
}

// TL, TR, BR, BL, slightly irregular
func pointsShapesPolyQuad() []shapes.PointF32 {
	return []shapes.PointF32{{X: 0.2, Y: 0.2}, {X: 0.75, Y: 0.12}, {X: 0.85, Y: 0.8}, {X: 0.28, Y: 0.75}}
}

// rounding from inwards to outwards relative to the effect area height, zero at 2/3
func mapPolyRounding(ctx RenderContext) float32 {
	height := areaSize(ctx.Area).Y
	return mapUnitF32(ctx.GetParam("Rounding").Current, -height*0.2, height*0.1)
}

func quadPoints(ctx RenderContext) [4]shapes.PointF32 {
	return [4]shapes.PointF32{ctx.Points[0], ctx.Points[1], ctx.Points[2], ctx.Points[3]}
}

func paramsShapesPolyQuad() []Parameter {
	return []Parameter{
		NewSlider("Rounding").AtValue(2.0/3.0, 0.5).WithZero(2.0 / 3.0).AtColumn(1),
		paramOptionsHandles().AtColumn(2),
	}
}

func renderShapesPolyQuad(target *ebiten.Image, ctx RenderContext) {
	applyColorSet(ctx)
	ctx.Renderer.FillQuad(clip(target, ctx.Area), quadPoints(ctx), mapPolyRounding(ctx))
	drawHandles(target, ctx)
}

func paramsShapesPolyQuadSoft() []Parameter {
	return []Parameter{
		NewSlider("Rounding").AtValue(0.75, 0.0).WithZero(2.0 / 3.0).AtColumn(1),
		paramOptionsHandles().AtColumn(2),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5),
	}
}

func renderShapesPolyQuadSoft(target *ebiten.Image, ctx RenderContext) {
	height := areaSize(ctx.Area).Y
	softEdge := mapUnitF32(ctx.GetParam("SoftEdge").Current, -height*0.15, height*0.15)
	applyColorSet(ctx)
	SelfIntersectingQuad = false
	ctx.Renderer.FillQuadSoft(clip(target, ctx.Area), quadPoints(ctx), mapPolyRounding(ctx), softEdge)
	drawHandles(target, ctx)
	if SelfIntersectingQuad {
		ctx.Renderer.SetColorF32A(ColorWarning)
		opts := shapes.TextOpts(shapes.Font().ScaleOf(height*0.05), shapes.BottomCenter)
		ctx.Renderer.Text(target, "Self-intersecting quads are not supported in Soft mode", areaCenter(ctx.Area).X, ctx.Area[1].Y-4, opts)
	}
}

func pointsShapesPolyTriangle() []shapes.PointF32 {
	return []shapes.PointF32{{X: 0.5, Y: 0.12}, {X: 0.85, Y: 0.85}, {X: 0.15, Y: 0.75}}
}

func trianglePoints(ctx RenderContext) [3]shapes.PointF32 {
	return [3]shapes.PointF32{ctx.Points[0], ctx.Points[1], ctx.Points[2]}
}

func paramsShapesPolyTriangle() []Parameter {
	return []Parameter{
		NewSlider("Rounding").AtValue(2.0/3.0, 0.5).WithZero(2.0 / 3.0).AtColumn(1),
		paramOptionsHandles().AtColumn(2),
		paramOptionsFlags(aabbFlags, "BlendCopy"),
	}
}

func renderShapesPolyTriangle(target *ebiten.Image, ctx RenderContext) {
	flags := applyFlags(ctx, aabbFlags)
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
	applyColorSet(ctx)
	ctx.Renderer.FillTriangle(clip(target, ctx.Area), trianglePoints(ctx), mapPolyRounding(ctx), flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	drawHandles(target, ctx)
}

func paramsShapesPolyStrokeTriangle() []Parameter {
	return []Parameter{
		NewSlider("Thickness").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(1),
		paramOptionsHandles().AtColumn(2),
		NewSlider("Rounding").AtValue(0.75, 0.0).WithZero(2.0 / 3.0).AtColumn(1),
		paramOptionsFlags(aabbFlags, "BlendCopy").AtColumn(2),
	}
}

func renderShapesPolyStrokeTriangle(target *ebiten.Image, ctx RenderContext) {
	height := areaSize(ctx.Area).Y
	thickness := mapUnitF32(ctx.GetParam("Thickness").Current, -height*0.1, height*0.1)
	flags := applyFlags(ctx, aabbFlags)
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
	applyColorSet(ctx)
	ctx.Renderer.StrokeTriangle(clip(target, ctx.Area), trianglePoints(ctx), thickness, mapPolyRounding(ctx), flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	drawHandles(target, ctx)
}

func paramsShapesPolyHexagon() []Parameter {
	return []Parameter{
		NewSlider("Radius").AtValue(0.8, 0.0).AtColumn(1),
		NewSlider("Roundness").AtValue(0.2, 0.0).AtColumn(2),
		NewSlider("Angle").AtValue(0.5, 1.0/6.0),
	}
}

func renderShapesPolyHexagon(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	radius := mapUnitF32(ctx.GetParam("Radius").Current, 0, size.Y*0.5)
	roundness := mapUnitF32(ctx.GetParam("Roundness").Current, 0, radius) // 1 is a circle
	rads := mapUnitF32(ctx.GetParam("Angle").Current, 0, 2*math.Pi)
	applyColorSet(ctx)
	ctx.Renderer.FillHexagon(clip(target, ctx.Area), ctr.X, ctr.Y, radius, roundness, rads)
}
