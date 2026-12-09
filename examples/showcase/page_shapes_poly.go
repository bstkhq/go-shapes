package main

import (
	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
)

func pageShapesPoly() Page {
	return Page{
		Title: "Polygonal Shapes",
		Panels: []Panel{
			{Title: "StrokeLine", Renderer: renderShapesPolyLine, Parameters: paramsShapesPolyLine()},
			{Title: "StrokeLine2", Renderer: renderShapesPolyLine, Parameters: paramsShapesPolyLine()},
		},
	}
}

// ---- render functions ----

func paramsShapesPolyLine() []Parameter {
	return []Parameter{
		NewOptions("Flags", true, shapes.ColorAABB.String()),
		NewSlider("Value"),
	}
}

func renderShapesPolyLine(target *ebiten.Image, ctx RenderContext) {
	ctr, size := areaCenter(ctx.Area), areaSize(ctx.Area)
	th := size.Y * 0.1
	o := ctr.Sub(size.Scale(0.4))
	f := ctr.Add(size.Scale(0.4))
	ctx.Renderer.SetColorF32(1, 1, 1, 1)
	ctx.Renderer.StrokeLine(target, o, f, th)
}
