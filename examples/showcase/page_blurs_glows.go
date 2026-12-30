package main

import (
	"math"
	"slices"
	"time"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
)

func pageBlurAndGlows() Page {
	return Page{
		Title: "Blurs & Glows",
		Panels: []Panel{
			{Title: "Blur2", Renderer: renderBlur2, Parameters: paramsBlur2()},
			{Title: "BlurK", Renderer: renderBlurK, Parameters: paramsBlurK()},
			{Title: "Glow2", Renderer: renderGlow2, Parameters: paramsGlow2()},
			{Title: "GlowK", Renderer: renderGlowK, Parameters: paramsGlowK()},
			{Title: "GlowColor2", Renderer: renderGlowColor2, Parameters: paramsGlowColor2()},
			{Title: "GlowColorK", Renderer: renderGlowColorK, Parameters: paramsGlowColorK()},
			{Title: "GlowDark2", Renderer: renderGlowDark2, Parameters: paramsGlowDark2()},
			{Title: "GlowDarkK", Renderer: renderGlowDarkK, Parameters: paramsGlowDarkK()},
			{Title: "BlurVogel", Renderer: renderBlurVogel, Parameters: paramsBlurVogel()},
		},
	}
}

// ---- shared parameters ----

func paramsScene(source, animate string) []Parameter {
	names := make([]string, 0, len(Scenes))
	for i := range Scenes {
		names = append(names, Scenes[i].Name)
	}
	return []Parameter{
		NewOptions("Source", false, names...).AtOptions(source).AtColumn(1),
		NewOptions("Animate", false, "On", "Off").AtOptions(animate).AtColumn(2),
	}
}

func paramsRadiuses(value, anim float64) []Parameter {
	return []Parameter{
		NewSlider("Horz Radius").AtValue(value, anim).AtColumn(1),
		NewSlider("Vert Radius").AtValue(value, anim).AtColumn(2),
	}
}

func mapRadiuses(ctx RenderContext) (horzRadius, vertRadius float32) {
	const MaxRadius = 32 // library limit, so radiuses don't scale with the panel
	horzRadius = mapUnitF32(ctx.GetParam("Horz Radius").Current, 0, MaxRadius)
	vertRadius = mapUnitF32(ctx.GetParam("Vert Radius").Current, 0, MaxRadius)
	return horzRadius, vertRadius
}

// options must follow the order of the shapes.Downscaling values
func paramOptionsDownscaling() Parameter {
	return NewOptions("Downscaling", false, "None", "x2", "x4", "x8", "x16")
}

func paramOptionsScaling() Parameter {
	return NewOptions("Scaling", false, "Auto", "Bilinear", "Bicubic").AtOptions("Auto")
}

func mapDownscaling(ctx RenderContext) shapes.Downscaling {
	return shapes.Downscaling(slices.Index(ctx.GetParam("Downscaling").OptionsOn, true))
}

func paramsKernel(horz, vert float64, downscaling string) []Parameter {
	return []Parameter{
		NewSlider("Horz Kernel").AtValue(horz, 0).AtColumn(1),
		NewSlider("Vert Kernel").AtValue(vert, 0).AtColumn(2),
		paramOptionsDownscaling().AtOptions(downscaling).AtColumn(1),
		paramOptionsScaling().AtColumn(2),
	}
}

func mapKernelOptions(ctx RenderContext) shapes.KernelOptions {
	kernel := func(name string) shapes.GaussKernel {
		return shapes.GaussKernel(math.Round(mapUnit(ctx.GetParam(name).Current, float64(shapes.GaussK3), float64(shapes.GaussK31))))
	}
	opts := shapes.KernelOptions{
		Downscaling: mapDownscaling(ctx),
		HorzKernel:  kernel("Horz Kernel"),
		VertKernel:  kernel("Vert Kernel"),
	}
	switch scaling := ctx.GetParam("Scaling"); {
	case scaling.IsOn("Bilinear"):
		opts.Scaling = shapes.Bilinear
	case scaling.IsOn("Bicubic"):
		opts.Scaling = shapes.Bicubic
	}
	return opts
}

func paramsThresholds(start, end, anim float64) []Parameter {
	return []Parameter{
		NewSlider("ThreshStart").AtValue(start, anim).AtColumn(1),
		NewSlider("ThreshEnd").AtValue(end, anim).AtColumn(2),
	}
}

// glows are skipped if the end is below the start
func mapThresholds(ctx RenderContext) (start, end float32) {
	start = float32(ctx.GetParam("ThreshStart").Current)
	return start, max(start, float32(ctx.GetParam("ThreshEnd").Current))
}

// dark glows are skipped if the end is above the start
func mapDarkThresholds(ctx RenderContext) (start, end float32) {
	start = float32(ctx.GetParam("ThreshStart").Current)
	return start, min(start, float32(ctx.GetParam("ThreshEnd").Current))
}

// ---- shared rendering ----

func selectedScene(ctx RenderContext) *Scene {
	return &Scenes[slices.Index(ctx.GetParam("Source").OptionsOn, true)]
}

// drawSource draws the selected scene on an offscreen with the size of target,
// and returns it with the position of target.
func drawSource(target *ebiten.Image, ctx RenderContext, dark bool) (source *ebiten.Image, x, y float32) {
	const Offscreen = 2 // blurs and glows use #0 and #1

	scene, phase := selectedScene(ctx), 0.0
	if ctx.GetParam("Animate").IsOn("On") {
		phase = time.Since(SceneStart).Seconds() / scene.Seconds
	}
	clrs := scene.Colors
	if dark {
		clrs = scene.DarkColors
	}
	bounds := target.Bounds()
	source = ctx.Renderer.UnsafeTemp(Offscreen, bounds.Dx(), bounds.Dy(), true)
	scene.Draw(source, ctx.Renderer, clrs, phase)
	return source, float32(bounds.Min.X), float32(bounds.Min.Y)
}

const MaxGlowIntensity = 2 // dark glows stop at 1, more makes them lighter

// effectFunc calls a blur or glow with the parameters of its panel.
type effectFunc func(target, source *ebiten.Image, x, y float32)

// renderBlur has the steps shared by all blurs: source scene, colors and tint.
func renderBlur(target *ebiten.Image, ctx RenderContext, blur effectFunc) {
	target = clip(target, ctx.Area)
	source, x, y := drawSource(target, ctx, false)
	applyColorSet(ctx)
	ctx.Renderer.SetTint(float32(ctx.GetParam("Tint").Current))
	blur(target, source, x, y)
	ctx.Renderer.SetTint(0)
}

// renderGlow is like renderBlur, but glows are drawn on top of the source.
func renderGlow(target *ebiten.Image, ctx RenderContext, glow effectFunc) {
	target = clip(target, ctx.Area)
	source, x, y := drawSource(target, ctx, false)
	ctx.Renderer.SetColorF32(1, 1, 1, 1)
	ctx.Renderer.DrawAt(target, source, x, y, 1)

	if tint := ctx.GetParam("Tint"); tint != nil {
		applyColorSet(ctx)
		ctx.Renderer.SetTint(float32(tint.Current))
	}
	ctx.Renderer.ScaleAlphaBy(mapUnitF32(ctx.GetParam("Intensity").Current, 0, MaxGlowIntensity))
	glow(target, source, x, y)
	ctx.Renderer.SetTint(0)
}

// renderDarkGlow is like renderGlow, but dark glows need dark colors over a
// light background to be visible.
func renderDarkGlow(target *ebiten.Image, ctx RenderContext, glow effectFunc) {
	area := padArea(ctx.Area, shapes.PtF32(0, areaSize(ctx.Area).Y*0.03))
	size := areaSize(area)
	rounding := fluidScale(size.Y, 100, 5, 0.7) // same as panels
	ctx.Renderer.SetColorF32A(ColorLightPanel)
	ctx.Renderer.FillRect(target, area[0].X, area[0].Y, size.X, size.Y, -rounding)

	target = clip(target, area)
	source, x, y := drawSource(target, ctx, true)
	ctx.Renderer.SetColorF32(1, 1, 1, 1)
	ctx.Renderer.DrawAt(target, source, x, y, 1)
	ctx.Renderer.ScaleAlphaBy(float32(ctx.GetParam("Intensity").Current))
	glow(target, source, x, y)
}

// ---- blurs ----

func paramsBlur2() []Parameter {
	return slices.Concat(paramsScene("Shapes", "Off"), paramsRadiuses(0.25, 0.5), []Parameter{NewSlider("Tint").AtValue(1, 0).AtColumn(1)})
}

func renderBlur2(target *ebiten.Image, ctx RenderContext) {
	horzRadius, vertRadius := mapRadiuses(ctx)
	renderBlur(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.Blur2(target, source, x, y, horzRadius, vertRadius)
	})
}

func paramsBlurK() []Parameter {
	return slices.Concat(paramsScene("Flower", "On"), paramsKernel(0.215, 0.215, "x4"), []Parameter{NewSlider("Tint").AtColumn(1)})
}

func renderBlurK(target *ebiten.Image, ctx RenderContext) {
	renderBlur(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.BlurK(target, source, x, y, mapKernelOptions(ctx))
	})
}

func paramsBlurVogel() []Parameter {
	return append(paramsScene("Tiles", "On"), []Parameter{
		NewSlider("Radius").AtValue(0.35, 0.3).AtColumn(1),
		NewSlider("Samples").AtValue(0.35, 0).AtColumn(2),
		paramOptionsDownscaling().AtOptions("x2").AtColumn(1),
		paramOptionsScaling().AtColumn(2),
		NewSlider("Seed").AtColumn(1),
		NewSlider("Tint").AtColumn(2),
	}...)
}

func renderBlurVogel(target *ebiten.Image, ctx RenderContext) {
	downscaling := mapDownscaling(ctx)
	radius := mapUnitF32(ctx.GetParam("Radius").Current, 0, areaSize(ctx.Area).Y*0.15)
	radius /= float32(downscaling.Factor()) // applied to the downscaled image
	samples := int(math.Round(mapUnit(ctx.GetParam("Samples").Current, 1, 64)))
	seed := float32(ctx.GetParam("Seed").Current)

	var flags []shapes.Flag
	switch scaling := ctx.GetParam("Scaling"); {
	case scaling.IsOn("Bilinear"):
		flags = append(flags, shapes.Bilinear)
	case scaling.IsOn("Bicubic"):
		flags = append(flags, shapes.Bicubic)
	}
	renderBlur(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.BlurVogel(target, source, x, y, radius, samples, downscaling, seed, flags...)
	})
}

// ---- glows ----

func paramsGlowStrength(intensity, intensityAnim float64) []Parameter {
	return []Parameter{
		NewSlider("Intensity").AtValue(intensity/MaxGlowIntensity, intensityAnim).AtColumn(1),
		NewSlider("Tint").AtColumn(2),
	}
}

func paramsGlow2() []Parameter {
	return slices.Concat(paramsScene("Sun", "Off"), paramsRadiuses(0.5, 0), paramsThresholds(0.4, 0.7, 0), paramsGlowStrength(1, 1))
}

func renderGlow2(target *ebiten.Image, ctx RenderContext) {
	horzRadius, vertRadius := mapRadiuses(ctx)
	threshStart, threshEnd := mapThresholds(ctx)
	renderGlow(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.Glow2(target, source, x, y, horzRadius, vertRadius, threshStart, threshEnd)
	})
}

func paramsGlowK() []Parameter {
	return slices.Concat(paramsScene("Terrain", "On"), paramsKernel(0, 1, "x2"), paramsThresholds(0.5, 0.7, 0.5), paramsGlowStrength(1.25, 0))
}

func renderGlowK(target *ebiten.Image, ctx RenderContext) {
	threshStart, threshEnd := mapThresholds(ctx)
	renderGlow(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.GlowK(target, source, x, y, threshStart, threshEnd, mapKernelOptions(ctx))
	})
}

// ---- color glows ----

func paramsGlowColor(hue, hueAnim, intensity float64) []Parameter {
	return []Parameter{
		NewSlider("Hue").AtValue(hue, hueAnim).AtColumn(1),
		NewSlider("Intensity").AtValue(intensity/MaxGlowIntensity, 0).AtColumn(2),
	}
}

func mapGlowColor(ctx RenderContext) [3]float32 {
	clr := colorAt(sceneHues, ctx.GetParam("Hue").Current)
	return [3]float32{clr[0], clr[1], clr[2]}
}

func paramsGlowColor2() []Parameter {
	return slices.Concat(paramsScene("Terrain", "Off"), paramsRadiuses(0.5, 0), paramsThresholds(0.8, 0.95, 0), paramsGlowColor(0.5, 1, 1))
}

func renderGlowColor2(target *ebiten.Image, ctx RenderContext) {
	horzRadius, vertRadius := mapRadiuses(ctx)
	threshStart, threshEnd := mapThresholds(ctx)
	renderGlow(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.GlowColor2(target, source, x, y, horzRadius, vertRadius, mapGlowColor(ctx), threshStart, threshEnd)
	})
}

func paramsGlowColorK() []Parameter {
	return slices.Concat(paramsScene("Sun", "On"), paramsKernel(1, 1, "x4"), paramsThresholds(0.6, 0.9, 0), paramsGlowColor(0.6, 0.15, 2))
}

func renderGlowColorK(target *ebiten.Image, ctx RenderContext) {
	threshStart, threshEnd := mapThresholds(ctx)
	renderGlow(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.GlowColorK(target, source, x, y, mapGlowColor(ctx), threshStart, threshEnd, mapKernelOptions(ctx))
	})
}

// ---- dark glows ----

func paramsGlowDark2() []Parameter {
	return slices.Concat(
		paramsScene("Flower", "Off"),
		paramsRadiuses(0.5, 0),
		paramsThresholds(0.4, 0.2, 0),
		[]Parameter{NewSlider("Intensity").AtValue(1, 0).AtColumn(1)},
	)
}

func renderGlowDark2(target *ebiten.Image, ctx RenderContext) {
	horzRadius, vertRadius := mapRadiuses(ctx)
	threshStart, threshEnd := mapDarkThresholds(ctx)
	renderDarkGlow(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.GlowDark2(target, source, x, y, horzRadius, vertRadius, threshStart, threshEnd)
	})
}

func paramsGlowDarkK() []Parameter {
	return slices.Concat(
		paramsScene("Shapes", "On"),
		paramsKernel(0.75, 0.25, "x4"),
		paramsThresholds(0.4, 0.2, 0),
		[]Parameter{NewSlider("Intensity").AtValue(5.0/6.0, 1.0/3.0).AtColumn(1)}, // upper third
	)
}

func renderGlowDarkK(target *ebiten.Image, ctx RenderContext) {
	threshStart, threshEnd := mapDarkThresholds(ctx)
	renderDarkGlow(target, ctx, func(target, source *ebiten.Image, x, y float32) {
		ctx.Renderer.GlowDarkK(target, source, x, y, threshStart, threshEnd, mapKernelOptions(ctx))
	})
}
