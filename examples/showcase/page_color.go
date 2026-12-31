package main

import (
	"math"
	"slices"
	"time"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
)

func pageColor() Page {
	return Page{
		Title: "Color",
		Panels: []Panel{
			{Title: "Gradient", Renderer: renderGradient, Parameters: paramsGradient()},
			{Title: "GradientRadial", Renderer: renderGradientRadial, Parameters: paramsGradientRadial()},
			{Title: "ColorizeByLightness", Renderer: renderColorize, Parameters: paramsColorize()},
			{Title: "OklabShift", Renderer: renderOklabShift, Parameters: paramsOklabShift()},
			{Title: "ColorMix", Renderer: renderColorMix, Parameters: paramsColorMix()},
			{Title: "DitherMat4", Renderer: renderDitherMat4, Parameters: paramsDitherMat4()},
		},
	}
}

// ---- scenes ----

// drawAnimatedScene draws a scene on offscreen #1, with the size of target.
func drawAnimatedScene(target *ebiten.Image, ctx RenderContext, name string) *ebiten.Image {
	scene := sceneByName(name)
	phase := time.Since(SceneStart).Seconds() / scene.Seconds
	return drawScene(target, ctx, 1, scene, scene.Colors, phase)
}

// drawScene draws a scene on the given offscreen, with the size of target.
func drawScene(target *ebiten.Image, ctx RenderContext, offscreen int, scene *Scene, clrs [][4]float32, phase float64) *ebiten.Image {
	size := target.Bounds().Size()
	source := ctx.Renderer.UnsafeTemp(offscreen, size.X, size.Y, true)
	scene.Draw(source, ctx.Renderer, clrs, phase)
	return source
}

func targetPosition(target *ebiten.Image) (x, y float32) {
	origin := target.Bounds().Min
	return float32(origin.X), float32(origin.Y)
}

// ---- gradient options ----

type colorPair struct {
	Name     string
	From, To [4]float32
}

var gradientPairs = []colorPair{
	{Name: "Global"}, // derived from the global color selector, see globalPair
	{Name: "Sunset", From: [4]float32{0.16, 0.05, 0.36, 1}, To: [4]float32{1.0, 0.70, 0.32, 1}},
	{Name: "Ocean", From: [4]float32{0.03, 0.10, 0.34, 1}, To: [4]float32{0.55, 0.96, 0.92, 1}},
	{Name: "Berry", From: [4]float32{0.30, 0.05, 0.38, 1}, To: [4]float32{1.0, 0.50, 0.60, 1}},
	{Name: "Night", From: [4]float32{0.118, 0.102, 0.204, 1}, To: [4]float32{0.235, 0.204, 0.408, 1}}, // from ColorPanel to twice as light
	{Name: "Fade", From: [4]float32{0.76, 0.52, 1.0, 1}, To: [4]float32{0, 0, 0, 0}},
}

// globalPair returns the first two different colors of the selected color set,
// or black and the color if it only has one.
func globalPair() colorPair {
	clrs := clrSet[slices.Index(ColorOptions.OptionsOn, true)]
	from := clrs[0]
	for _, clr := range clrs[1:] {
		if clr != from {
			return colorPair{From: from, To: clr}
		}
	}
	return colorPair{From: [4]float32{0, 0, 0, 1}, To: from}
}

const MaxGradientSteps = 16

func paramsGradientOptions(pair string, steps int) []Parameter {
	names := make([]string, 0, len(gradientPairs))
	for _, pair := range gradientPairs {
		names = append(names, pair.Name)
	}
	return []Parameter{
		NewOptions("Colors", false, names...).AtOptions(pair).AtColumn(1),
		NewOptions("Dither", false, "On", "Off").AtOptions("On").AtColumn(2),
		NewSlider("Steps").AtValue(float64(steps)/MaxGradientSteps, 0).AtColumn(1),
		NewSlider("Bias").AtValue(0.5, 0).WithZero(0.5).AtColumn(2),
	}
}

func mapGradientOptions(ctx RenderContext) shapes.GradientOptions {
	pair := gradientPairs[slices.Index(ctx.GetParam("Colors").OptionsOn, true)]
	if pair.Name == "Global" {
		pair = globalPair()
	}
	return shapes.GradientOptions{
		From:   clrToF64(pair.From),
		To:     clrToF64(pair.To),
		Steps:  int(math.Round(ctx.GetParam("Steps").Current * MaxGradientSteps)),
		Dither: ctx.GetParam("Dither").IsOn("On"),
		Bias:   mapUnitF32(ctx.GetParam("Bias").Current, -1, 1),
	}
}

func clrToF64(clr [4]float32) [4]float64 {
	return [4]float64{float64(clr[0]), float64(clr[1]), float64(clr[2]), float64(clr[3])}
}

// ---- gradients ----

func paramsGradient() []Parameter {
	return append(paramsGradientOptions("Global", 0), NewSlider("Angle").AtValue(0.125, 0.125))
}

func renderGradient(target *ebiten.Image, ctx RenderContext) {
	const Offscreen = 0

	area := padArea(ctx.Area, shapes.PtF32(0, areaSize(ctx.Area).Y*0.03))
	size := areaSize(area)
	rounding := fluidScale(size.Y, 100, 5, 0.7) // same as panels
	rads := ctx.GetParam("Angle").Current * 2 * math.Pi

	// draw a rounded rect, and replace its color with the gradient
	rect := ctx.Renderer.UnsafeTemp(Offscreen, int(size.X), int(size.Y), true)
	ctx.Renderer.SetColorF32(1, 1, 1, 1)
	ctx.Renderer.FillRect(rect, 0, 0, size.X, size.Y, -rounding)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceIn
	ctx.Renderer.Gradient(rect, mapGradientOptions(ctx), rads)
	ctx.Renderer.Options().Blend = ebiten.BlendSourceOver
	ctx.Renderer.DrawAt(target, rect, area[0].X, area[0].Y, 1)
}

func paramsGradientRadial() []Parameter {
	return append(paramsGradientOptions("Sunset", 6), []Parameter{
		NewSlider("From Radius").AtValue(0.1, 0).AtColumn(1),
		NewSlider("Trans Radius").AtValue(0.95, 0).AtColumn(2),
		NewSlider("To Radius").AtValue(0.95, 0).AtColumn(1),
	}...)
}

func renderGradientRadial(target *ebiten.Image, ctx RenderContext) {
	target = clip(target, ctx.Area)
	size := target.Bounds().Size()
	maxRadius := float32(size.Y) * 0.5
	radius := func(name string) float32 { return float32(ctx.GetParam(name).Current) * maxRadius }

	// keep the radiuses in order, otherwise the gradient is skipped
	from := radius("From Radius")
	trans := max(from, radius("Trans Radius"))
	to := max(trans, radius("To Radius"))
	ctx.Renderer.GradientRadial(target, mapGradientOptions(ctx), float32(size.X)/2, float32(size.Y)/2, from, trans, to)
}

// ---- color changes ----

func paramsColorize() []Parameter {
	return append(paramsGradientOptions("Ocean", 0), []Parameter{
		NewSlider("From Lightn.").AtValue(0.35, 0).AtColumn(1),
		NewSlider("To Lightn.").AtValue(0.9, 0).AtColumn(2),
	}...)
}

func renderColorize(target *ebiten.Image, ctx RenderContext) {
	target = clip(target, ctx.Area)
	tiles := sceneByName("Tiles")
	source := drawScene(target, ctx, 1, tiles, tiles.Colors, 0)
	x, y := targetPosition(target)
	from, to := float32(ctx.GetParam("From Lightn.").Current), float32(ctx.GetParam("To Lightn.").Current)
	ctx.Renderer.ColorizeByLightness(target, source, mapGradientOptions(ctx), x, y, from, to)
}

func paramsOklabShift() []Parameter {
	return []Parameter{
		NewSlider("Lightness").AtValue(0.5, 0).WithZero(0.5).AtColumn(1),
		NewSlider("Chroma").AtValue(0.5, 0).WithZero(0.5).AtColumn(2),
		NewSlider("Hue").AtValue(0.5, 1).AtColumn(1),
	}
}

func renderOklabShift(target *ebiten.Image, ctx RenderContext) {
	const MaxLightness, MaxChroma = 0.5, 0.2

	target = clip(target, ctx.Area)
	source := drawAnimatedScene(target, ctx, "Shapes")
	x, y := targetPosition(target)
	lightness := mapUnitF32(ctx.GetParam("Lightness").Current, -MaxLightness, MaxLightness)
	chroma := mapUnitF32(ctx.GetParam("Chroma").Current, -MaxChroma, MaxChroma)
	hue := mapUnitF32(ctx.GetParam("Hue").Current, 0, 2*math.Pi)
	ctx.Renderer.OklabShift(target, source, x, y, lightness, chroma, hue)
}

// ---- mix ----

func paramsColorMix() []Parameter {
	return []Parameter{
		NewSlider("Mix Level").AtValue(0.5, 1).AtColumn(1),
		NewSlider("Alpha").AtValue(1, 0).AtColumn(2),
	}
}

func renderColorMix(target *ebiten.Image, ctx RenderContext) {
	target = clip(target, ctx.Area)

	// use the same terrain for both images, but in opposite positions and with
	// different colors, so changes to the mix level are easy to see
	const Phase = 0.17
	altColors := [][4]float32{
		{1.0, 0.36, 0.42, 1}, {1.0, 0.62, 0.34, 1}, {1.0, 0.86, 0.50, 1}, {1.0, 0.62, 0.34, 1},
	}
	terrain := sceneByName("Terrain")
	base := drawScene(target, ctx, 0, terrain, terrain.Colors, Phase)
	over := drawScene(target, ctx, 1, terrain, altColors, Phase+0.5)

	x, y := targetPosition(target)
	alpha, mixLevel := float32(ctx.GetParam("Alpha").Current), float32(ctx.GetParam("Mix Level").Current)
	ctx.Renderer.ColorMix(target, base, over, x, y, alpha, mixLevel)
}

// ---- dither ----

var ditherPalettes = []struct {
	Name   string
	Colors []float32
}{
	{"BW", shapes.PaletteBW},
	{"BW4", shapes.PaletteBW4},
	{"Alpha8", shapes.PaletteAlpha8},
	{"BRG", shapes.PaletteBRG},
}

var ditherMatrices = []struct {
	Name   string
	Matrix [16]float32
}{
	{"Bayes", shapes.DitherBayes},
	{"Dots", shapes.DitherDots},
	{"Serp", shapes.DitherSerp},
	{"Glitch", shapes.DitherGlitch},
	{"Crumbs", shapes.DitherCrumbs},
}

func paramsDitherMat4() []Parameter {
	var palettes, matrices []string
	for _, palette := range ditherPalettes {
		palettes = append(palettes, palette.Name)
	}
	for _, matrix := range ditherMatrices {
		matrices = append(matrices, matrix.Name)
	}
	return []Parameter{
		NewOptions("Palette", false, palettes...).AtOptions("BW4").AtColumn(1),
		NewOptions("Matrix", false, matrices...).AtOptions("Bayes").AtColumn(2),
		NewSlider("Tint").AtValue(1, 0).AtColumn(1),
		NewSlider("Mask Mix").AtValue(0, 0).AtColumn(2),
		NewSlider("Pixel Size").AtValue(0.5, 0).AtColumn(1),
	}
}

func renderDitherMat4(target *ebiten.Image, ctx RenderContext) {
	const Offscreen = 0 // the scene is on #1

	// DitherMat4 has no parameter for the pixel size. To get bigger pixels, draw
	// at a smaller size and enlarge the result at the end
	target = clip(target, ctx.Area)
	size := target.Bounds().Size()
	maxPixelSize := max(float32(size.Y)*0.0125, 1)
	pixelSize := int(math.Round(float64(mapUnitF32(ctx.GetParam("Pixel Size").Current, 1, maxPixelSize))))
	w, h := (size.X+pixelSize-1)/pixelSize, (size.Y+pixelSize-1)/pixelSize
	dithered := ctx.Renderer.UnsafeTemp(Offscreen, w, h, true)
	source := drawAnimatedScene(dithered, ctx, "Flower")

	palette := ditherPalettes[slices.Index(ctx.GetParam("Palette").OptionsOn, true)].Colors
	matrix := ditherMatrices[slices.Index(ctx.GetParam("Matrix").OptionsOn, true)].Matrix
	maskMix := float32(ctx.GetParam("Mask Mix").Current)
	applyColorSet(ctx)
	ctx.Renderer.SetTint(float32(ctx.GetParam("Tint").Current))
	ctx.Renderer.DitherMat4(dithered, source, 0, 0, 0, 0, palette, matrix, maskMix)
	ctx.Renderer.SetTint(0)

	var opts ebiten.DrawImageOptions
	opts.GeoM.Scale(float64(pixelSize), float64(pixelSize))
	x, y := targetPosition(target)
	opts.GeoM.Translate(float64(x), float64(y))
	target.DrawImage(dithered, &opts)
}
