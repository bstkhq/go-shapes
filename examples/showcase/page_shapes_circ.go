package main

import (
	"math"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
)

func pageShapesCirc() Page {
	return Page{
		Title: "Circular Shapes",
		Panels: []Panel{
			// circles
			{Title: "FillCircle", Renderer: renderShapesCircFill, Parameters: paramsShapesCircFill()},
			{Title: "StrokeCircle", Renderer: renderShapesCircStroke, Parameters: paramsShapesCircStroke()},
			{Title: "FillCircleSoft", Renderer: renderShapesCircFillSoft, Parameters: paramsShapesCircFillSoft()},
			{Title: "StrokeCircleSoft", Renderer: renderShapesCircStrokeSoft, Parameters: paramsShapesCircStrokeSoft()},

			// ellipses
			{Title: "FillEllipse", Renderer: renderShapesCircEllipse, Parameters: paramsShapesCircEllipse()},
			{Title: "StrokeEllipse", Renderer: renderShapesCircStrokeEllipse, Parameters: paramsShapesCircStrokeEllipse()},
			{Title: "FillEllipseSoft", Renderer: renderShapesCircEllipseSoft, Parameters: paramsShapesCircEllipseSoft()},
			{Title: "StrokeEllipseSoft", Renderer: renderShapesCircStrokeEllipseSoft, Parameters: paramsShapesCircStrokeEllipseSoft()},

			// arcs and sectors
			{Title: "StrokeArc", Renderer: renderShapesCircArc, Parameters: paramsShapesCircArc()},
			{Title: "FillRadialSector", Renderer: renderShapesCircSector, Parameters: paramsShapesCircSector()},
		},
	}
}

func paramOptionsHullFlags() Parameter {
	return paramOptionsFlags(hullFlags, "BlendCopy").Requires("ColorIntrinsic", "Hull").AtOptions("Hull")
}

func paramOptionsIntrinsicFlags() Parameter {
	return paramOptionsFlags(intrinsicFlags, "BlendCopy").Exclusive("ColorIntrinsic", "AABB")
}

func mapCircRadius(ctx RenderContext) float32 {
	return mapUnitF32(ctx.GetParam("Radius").Current, 0, areaSize(ctx.Area).Y*0.45)
}

// thickness from inwards only to centered on the radius, zero at 0.5
func mapCircThickness(ctx RenderContext) float32 {
	height := areaSize(ctx.Area).Y
	return mapUnitF32(ctx.GetParam("Thickness").Current, -height*0.1, height*0.1)
}

// soft edge from inwards only to around the boundary, zero at 0.5
func mapCircSoftEdge(ctx RenderContext) float32 {
	height := areaSize(ctx.Area).Y
	return mapUnitF32(ctx.GetParam("SoftEdge").Current, -height*0.15, height*0.15)
}

func applyBlendCopy(ctx RenderContext) {
	if ctx.GetParam("Flags").IsOn("BlendCopy") {
		ctx.Renderer.Options().Blend = ebiten.BlendCopy
	}
}

func paramsShapesCircFill() []Parameter {
	return []Parameter{
		NewSlider("Radius").AtValue(0.75, 0.3).AtColumn(1),
		paramOptionsHullFlags().AtColumn(2),
	}
}

func renderShapesCircFill(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	flags := applyFlags(ctx, hullFlags)
	applyBlendCopy(ctx)
	applyColorSet(ctx)
	ctx.Renderer.FillCircle(clip(target, ctx.Area), ctr.X, ctr.Y, mapCircRadius(ctx), flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesCircStroke() []Parameter {
	return []Parameter{
		NewSlider("Radius").AtValue(0.75, 0.0).AtColumn(1),
		NewSlider("Thickness").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(2),
		paramOptionsIntrinsicFlags().AtOptions("ColorIntrinsic"),
	}
}

func renderShapesCircStroke(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	flags := applyFlags(ctx, intrinsicFlags)
	applyBlendCopy(ctx)
	applyColorSet(ctx)
	ctx.Renderer.StrokeCircle(clip(target, ctx.Area), ctr.X, ctr.Y, mapCircRadius(ctx), mapCircThickness(ctx), flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesCircFillSoft() []Parameter {
	return []Parameter{
		NewSlider("Radius").AtValue(0.6, 0.0).AtColumn(1),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(2),
		paramOptionsHullFlags(),
	}
}

func renderShapesCircFillSoft(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	flags := applyFlags(ctx, hullFlags)
	applyBlendCopy(ctx)
	applyColorSet(ctx)
	ctx.Renderer.FillCircleSoft(clip(target, ctx.Area), ctr.X, ctr.Y, mapCircRadius(ctx), mapCircSoftEdge(ctx), flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesCircStrokeSoft() []Parameter {
	return []Parameter{
		NewSlider("Radius").AtValue(0.6, 0.0).AtColumn(1),
		NewSlider("Thickness").AtValue(0.65, 0.0).WithZero(0.5).AtColumn(2),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(1),
		paramOptionsIntrinsicFlags().AtColumn(2),
	}
}

func renderShapesCircStrokeSoft(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	flags := applyFlags(ctx, intrinsicFlags)
	applyBlendCopy(ctx)
	applyColorSet(ctx)
	ctx.Renderer.StrokeCircleSoft(clip(target, ctx.Area), ctr.X, ctr.Y, mapCircRadius(ctx), mapCircThickness(ctx), mapCircSoftEdge(ctx), flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesCircEllipse() []Parameter {
	return []Parameter{
		NewSlider("HorzRadius").AtValue(0.9, 0.0).AtColumn(1),
		NewSlider("VertRadius").AtValue(0.5, 0.0).AtColumn(2),
		NewSlider("Angle").AtValue(0.5, 1.0/6.0),
	}
}

// both radiuses follow the height, so any rotation stays inside the area
func mapEllipseRadiuses(ctx RenderContext) (horzRadius, vertRadius float32) {
	height := areaSize(ctx.Area).Y
	horzRadius = mapUnitF32(ctx.GetParam("HorzRadius").Current, 0, height*0.45)
	vertRadius = mapUnitF32(ctx.GetParam("VertRadius").Current, 0, height*0.45)
	return horzRadius, vertRadius
}

func mapEllipseAngle(ctx RenderContext) float64 {
	return mapUnit(ctx.GetParam("Angle").Current, 0, 2*math.Pi)
}

func renderShapesCircEllipse(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	horzRadius, vertRadius := mapEllipseRadiuses(ctx)
	applyColorSet(ctx)
	ctx.Renderer.FillEllipse(clip(target, ctx.Area), ctr.X, ctr.Y, horzRadius, vertRadius, mapEllipseAngle(ctx))
}

func paramsShapesCircStrokeEllipse() []Parameter {
	return []Parameter{
		NewSlider("HorzRadius").AtValue(0.9, 0.0).AtColumn(1),
		NewSlider("VertRadius").AtValue(0.5, 0.0).AtColumn(2),
		NewSlider("Angle").AtValue(0.5, 0.0).AtColumn(1),
		NewSlider("Thickness").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(2),
	}
}

func renderShapesCircStrokeEllipse(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	horzRadius, vertRadius := mapEllipseRadiuses(ctx)
	applyColorSet(ctx)
	ctx.Renderer.StrokeEllipse(clip(target, ctx.Area), ctr.X, ctr.Y, horzRadius, vertRadius, mapCircThickness(ctx), mapEllipseAngle(ctx))
}

func paramsShapesCircEllipseSoft() []Parameter {
	return []Parameter{
		NewSlider("HorzRadius").AtValue(0.8, 0.0).AtColumn(1),
		NewSlider("VertRadius").AtValue(0.45, 0.0).AtColumn(2),
		NewSlider("Angle").AtValue(0.5, 0.0).AtColumn(1),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5).AtColumn(2),
	}
}

func renderShapesCircEllipseSoft(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	horzRadius, vertRadius := mapEllipseRadiuses(ctx)
	applyColorSet(ctx)
	ctx.Renderer.FillEllipseSoft(clip(target, ctx.Area), ctr.X, ctr.Y, horzRadius, vertRadius, mapCircSoftEdge(ctx), mapEllipseAngle(ctx))
}

func paramsShapesCircStrokeEllipseSoft() []Parameter {
	return []Parameter{
		NewSlider("HorzRadius").AtValue(0.8, 0.0).AtColumn(1),
		NewSlider("VertRadius").AtValue(0.45, 0.0).AtColumn(2),
		NewSlider("Angle").AtValue(0.5, 0.0).AtColumn(1),
		NewSlider("Thickness").AtValue(0.65, 0.0).WithZero(0.5).AtColumn(2),
		NewSlider("SoftEdge").AtValue(0.75, 0.4).WithZero(0.5),
	}
}

func renderShapesCircStrokeEllipseSoft(target *ebiten.Image, ctx RenderContext) {
	ctr := areaCenter(ctx.Area)
	horzRadius, vertRadius := mapEllipseRadiuses(ctx)
	applyColorSet(ctx)
	ctx.Renderer.StrokeEllipseSoft(clip(target, ctx.Area), ctr.X, ctr.Y, horzRadius, vertRadius, mapCircThickness(ctx), mapCircSoftEdge(ctx), mapEllipseAngle(ctx))
}

var arcFlags = []shapes.Flag{shapes.Hull}

func paramsShapesCircArc() []Parameter {
	return []Parameter{
		NewSlider("Radius").AtValue(0.75, 0.0).AtColumn(1),
		NewSlider("Thickness").AtValue(0.7, 0.0).WithZero(0.5).AtColumn(2),
		NewSlider("Start").AtValue(0.75, 0.0).AtColumn(1), // top
		NewSlider("End").AtValue(0.45, 0.4).AtColumn(2),
		paramOptionsFlags(arcFlags, "BlendCopy").AtOptions("Hull"),
	}
}

func renderShapesCircArc(target *ebiten.Image, ctx RenderContext) {
	ctr, height := areaCenter(ctx.Area), float64(areaSize(ctx.Area).Y)
	radius := mapUnit(ctx.GetParam("Radius").Current, 0, height*0.4)
	// inwards only to centered on the radius, zero at 0.5
	thickness := mapUnit(ctx.GetParam("Thickness").Current, -height*0.2, height*0.2)
	startRads := mapUnit(ctx.GetParam("Start").Current, 0, 2*math.Pi)
	endRads := mapUnit(ctx.GetParam("End").Current, 0, 2*math.Pi)
	flags := applyFlags(ctx, arcFlags)
	applyBlendCopy(ctx)
	applyColorSet(ctx)
	ctx.Renderer.StrokeArc(clip(target, ctx.Area), float64(ctr.X), float64(ctr.Y), radius, startRads, endRads, thickness, flags...)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
}

func paramsShapesCircSector() []Parameter {
	return []Parameter{
		NewSlider("InRadius").AtValue(0.36, 0.0).AtColumn(1),
		NewSlider("OutRadius").AtValue(0.9, 0.0).AtColumn(2),
		NewSlider("Start").AtValue(0.75, 0.0).AtColumn(1), // top
		NewSlider("End").AtValue(0.45, 0.4).AtColumn(2),
		NewSlider("Rounding").AtValue(0.75, 0.0).WithZero(2.0 / 3.0).AtColumn(1),
		NewSlider("SideInset").AtColumn(2),
	}
}

func renderShapesCircSector(target *ebiten.Image, ctx RenderContext) {
	ctr, height := areaCenter(ctx.Area), areaSize(ctx.Area).Y
	outRadius := mapUnitF32(ctx.GetParam("OutRadius").Current, 0, height*0.45)
	inRadius := mapUnitF32(ctx.GetParam("InRadius").Current, 0, height*0.45) // 0 makes a pie
	startRads := mapUnit(ctx.GetParam("Start").Current, 0, 2*math.Pi)
	endRads := mapUnit(ctx.GetParam("End").Current, 0, 2*math.Pi)
	opts := shapes.RingOpts(inRadius, outRadius, startRads, endRads)
	opts.Rounding = mapUnitF32(ctx.GetParam("Rounding").Current, -height*0.1, height*0.05)
	opts.SideInset = mapUnitF32(ctx.GetParam("SideInset").Current, 0, height*0.1)
	applyColorSet(ctx)
	ctx.Renderer.FillRadialSector(clip(target, ctx.Area), ctr.X, ctr.Y, opts)
}
