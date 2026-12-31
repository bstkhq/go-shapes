package main

import (
	"math"
	"slices"
	"time"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
)

// ---- Scenes ----
// Scenes are the images that effects are applied to. They are drawn with
// go-shapes, animated, and have a transparent background.

type Scene struct {
	Name       string
	Colors     [][4]float32 // for dark backgrounds, all opaque
	DarkColors [][4]float32 // for light backgrounds, all opaque
	Seconds    float64      // duration of the animation
	draw       func(pen scenePen, clrs [][4]float32, phase float64)
}

var SceneStart = time.Now() // reference for animations

var Scenes = []Scene{
	{Name: "Shapes", Seconds: 5.2, draw: drawSceneShapes, Colors: [][4]float32{
		{0.93, 0.91, 0.97, 1}, {0.47, 0.41, 0.70, 1}, {0.98, 0.45, 0.38, 1}, // text, first pair, second pair
	}, DarkColors: [][4]float32{
		{0.10, 0.08, 0.20, 1}, {0.34, 0.28, 0.60, 1}, {0.70, 0.24, 0.22, 1},
	}},
	{Name: "Tiles", Seconds: 8, draw: drawSceneTiles, Colors: [][4]float32{
		{0.15, 0.27, 0.33, 1}, {0.16, 0.55, 0.52, 1}, {0.91, 0.77, 0.42, 1}, {0.95, 0.60, 0.36, 1}, {0.90, 0.40, 0.31, 1},
		{0.98, 0.94, 0.85, 1}, // dots
	}, DarkColors: [][4]float32{
		{0.07, 0.12, 0.17, 1}, {0.06, 0.30, 0.30, 1}, {0.62, 0.45, 0.14, 1}, {0.64, 0.31, 0.12, 1}, {0.52, 0.14, 0.12, 1},
		{0.06, 0.05, 0.09, 1},
	}},
	{Name: "Flower", Seconds: 5.2, draw: drawSceneFlower, Colors: [][4]float32{
		{0.27, 0.22, 0.72, 1}, {0.56, 0.27, 0.86, 1}, {0.95, 0.33, 0.62, 1}, {1.0, 0.54, 0.38, 1}, {1.0, 0.84, 0.45, 1}, // outside to center
		{1.0, 0.96, 0.9, 1}, // central dot
	}, DarkColors: [][4]float32{
		{0.10, 0.07, 0.34, 1}, {0.26, 0.08, 0.43, 1}, {0.50, 0.10, 0.33, 1}, {0.64, 0.22, 0.16, 1}, {0.74, 0.45, 0.12, 1},
		{0.10, 0.05, 0.12, 1},
	}},
	{Name: "Sun", Seconds: 5.2, draw: drawSceneSun, Colors: append([][4]float32{
		{1.0, 0.96, 0.9, 1},                                                // central ring
		{1.0, 0.84, 0.45, 1}, {0.96, 0.37, 0.57, 1}, {0.39, 0.24, 0.78, 1}, // arcs
	}, sceneHues...), DarkColors: append([][4]float32{
		{0.08, 0.05, 0.16, 1},
		{0.62, 0.38, 0.06, 1}, {0.50, 0.09, 0.25, 1}, {0.15, 0.08, 0.40, 1},
	}, sceneDarkHues...)},
	{Name: "Terrain", Seconds: 12, draw: drawSceneTerrain, Colors: sceneHues, DarkColors: sceneDarkHues},
}

// color wheel, from red to pink
var sceneHues = [][4]float32{
	{1.0, 0.30, 0.36, 1}, {1.0, 0.56, 0.25, 1}, {1.0, 0.85, 0.33, 1},
	{0.50, 0.90, 0.40, 1}, {0.18, 0.88, 0.72, 1}, {0.22, 0.72, 1.0, 1},
	{0.40, 0.45, 1.0, 1}, {0.70, 0.36, 1.0, 1}, {1.0, 0.34, 0.80, 1},
}

var sceneDarkHues = [][4]float32{
	{0.52, 0.09, 0.13, 1}, {0.56, 0.24, 0.06, 1}, {0.52, 0.38, 0.05, 1},
	{0.16, 0.38, 0.10, 1}, {0.03, 0.36, 0.30, 1}, {0.05, 0.27, 0.48, 1},
	{0.11, 0.13, 0.50, 1}, {0.28, 0.10, 0.50, 1}, {0.48, 0.09, 0.36, 1},
}

func sceneByName(name string) *Scene {
	return &Scenes[slices.IndexFunc(Scenes, func(scene Scene) bool { return scene.Name == name })]
}

// Draw draws the scene at the center of target. Use one of its color sets, or
// another one with the same number of colors. The animation repeats each time
// phase advances by 1.
//
// Renderer colors are modified and the blend is reset to source over.
func (scene *Scene) Draw(target *ebiten.Image, renderer *shapes.Renderer, clrs [][4]float32, phase float64) {
	const AspectRatio = 1.75 // similar to unfocused panels

	bounds := target.Bounds()
	w, h := float32(bounds.Dx()), float32(bounds.Dy())
	pen := scenePen{
		renderer: renderer,
		target:   target,
		center:   shapes.PtF32(float32(bounds.Min.X)+w/2, float32(bounds.Min.Y)+h/2),
		unit:     min(h, w/AspectRatio),
	}
	renderer.Options().Blend = ebiten.BlendSourceOver
	scene.draw(pen, clrs, phase-math.Floor(phase))
	renderer.Options().Blend = ebiten.BlendSourceOver
}

// ---- shapes ----
// A 3x2 grid with text on two of the cells.

const sceneShapesCell = 0.38 // cell size

func drawSceneShapes(pen scenePen, clrs [][4]float32, phase float64) {
	const Cell, Pitch, TextSize = sceneShapesCell, sceneShapesCell + 0.04, 0.24
	const Left, Middle, Right, Top, Bottom = -Pitch, 0, Pitch, -Pitch / 2, Pitch / 2

	pen.setColor(clrs[0])
	pen.rect(Left, Top, Cell, Cell)
	pen.cut(func() { pen.text("SHA", Left, Top, TextSize) })
	pen.text("PES", Right, Bottom, TextSize)

	turns := sceneQuarterTurns(phase)
	pen.setColor(clrs[1])
	pen.triangle(Middle-Cell/2, Top+Cell/2, Middle, Top-Cell/2, Middle+Cell/2, Top+Cell/2)
	sceneShapesCircle(pen, Left, Bottom, turns)

	pen.setColor(clrs[2])
	sceneShapesSquare(pen, Right, Top, turns)
	sceneShapesQuarters(pen, Middle, Bottom)
}

// sceneQuarterTurns goes from 0 to 4 during the animation, resting for a moment
// at each whole number.
func sceneQuarterTurns(phase float64) float64 {
	turn, progress := math.Modf(phase * 4)
	return turn + easeInOut(min(max((progress-0.2)/0.6, 0), 1))
}

// circle with one quarter made of rings
func sceneShapesCircle(pen scenePen, x, y, turns float64) {
	const Radius, Rings, Gap = sceneShapesCell / 2, 4, 0.016
	const RingPitch = Radius / Rings

	startRads := turns * math.Pi / 2
	ringsRads, endRads := startRads+3*math.Pi/2, startRads+2*math.Pi
	pen.sector(x, y, shapes.PieOpts(Radius, startRads, ringsRads))
	for i := range Rings {
		outRadius := Radius - float32(i)*RingPitch
		ring := shapes.RingOpts(outRadius-RingPitch*0.55, outRadius, ringsRads, endRads)
		ring.SideInset = Gap
		pen.sector(x, y, ring)
	}
}

// square with a hole that moves between corners
func sceneShapesSquare(pen scenePen, x, y, turns float64) {
	const Cell, HoleSize, HoleOffset = sceneShapesCell, sceneShapesCell * 0.28, sceneShapesCell * 0.20
	corners := [4][2]float64{{1, -1}, {1, 1}, {-1, 1}, {-1, -1}}

	corner, progress := math.Modf(turns)
	from, to := corners[int(corner)%4], corners[(int(corner)+1)%4]
	holeX := x + HoleOffset*(from[0]+(to[0]-from[0])*progress)
	holeY := y + HoleOffset*(from[1]+(to[1]-from[1])*progress)
	pen.rect(x, y, Cell, Cell)
	pen.cut(func() { pen.rect(holeX, holeY, HoleSize, HoleSize) })
}

// four quarter circles, all facing the same way
func sceneShapesQuarters(pen scenePen, x, y float64) {
	const Gap = 0.02
	const Radius = (sceneShapesCell - Gap) / 2
	for i := range 4 {
		col, row := float64(i%2), float64(i/2)
		sectorX := x - sceneShapesCell/2 + col*(Radius+Gap)
		sectorY := y - sceneShapesCell/2 + row*(Radius+Gap) + Radius
		pen.sector(sectorX, sectorY, shapes.PieOpts(Radius, 3*math.Pi/2, 2*math.Pi))
	}
}

// ---- tiles ----
// A 5x3 wall of tiles. Rows slide into a staircase and back, then columns do.

var sceneTiles = [15]struct {
	shape      rune    // Quarter, Half, Rings, Dot, Triangle or Gradient
	turns      float64 // clockwise quarter turns
	back, fore int     // color indices
}{
	{'Q', 0, 0, 3}, {'D', 0, 2, 4}, {'H', 1, 1, 2}, {'T', 3, 4, 0}, {'R', 2, 0, 2},
	{'T', 2, 3, 0}, {'Q', 2, 1, 4}, {'R', 0, 0, 3}, {'G', 0, 0, 2}, {'D', 0, 1, 3},
	{'R', 3, 1, 4}, {'H', 3, 0, 2}, {'Q', 1, 4, 2}, {'T', 3, 1, 3}, {'Q', 3, 3, 0},
}

func drawSceneTiles(pen scenePen, clrs [][4]float32, phase float64) {
	const Pitch, Size, Half = 0.247, 0.235, 0.235 / 2
	// shapes go a bit past the tile, so the back color doesn't show on its edges
	const Extra = (Pitch - Size) / 2

	// offsets between neighbors, resting for a moment on both ends
	_, progress := math.Modf(phase * 2)
	slide := easeInOutBack(min(max((0.87-math.Abs(progress*2-1))/0.8, 0), 1))
	rowOffset, columnOffset := 0.080*slide, 0.0
	if phase >= 0.5 {
		rowOffset, columnOffset = 0, 0.034*slide
	}

	for i, tile := range sceneTiles {
		column, row := float64(i%5-2), float64(i/5-1)
		x, y := column*Pitch+row*rowOffset, row*Pitch+column*columnOffset
		pen.renderer.Options().Blend = ebiten.BlendSourceOver
		pen.setColor(clrs[tile.back])
		pen.rect(x, y, Size, Size)

		// draw the shape only inside the tile
		pen.renderer.Options().Blend = ebiten.BlendSourceAtop
		pen.setColor(clrs[tile.fore])
		rads := tile.turns * math.Pi / 2
		sin, cos := math.Sincos(rads)
		cornerX, cornerY := x-(Half+Extra)*(cos-sin), y-(Half+Extra)*(sin+cos) // top left without turns
		switch tile.shape {
		case 'Q':
			pen.sector(cornerX, cornerY, shapes.PieOpts(Size+Extra, rads, rads+math.Pi/2))
		case 'H':
			pen.sector(x, y, shapes.PieOpts(Half, rads, rads+math.Pi))
		case 'R':
			pen.sector(cornerX, cornerY, shapes.RingOpts(Size*0.68+Extra, Size+Extra, rads, rads+math.Pi/2))
			pen.sector(cornerX, cornerY, shapes.PieOpts(Size*0.36+Extra, rads, rads+math.Pi/2))
		case 'D':
			pen.setGradient(clrs[5], clrs[0])
			pen.circle(x, y, Size*0.36)
		case 'G':
			pen.setGradient(clrs[tile.fore], clrs[tile.back])
			pen.rect(x, y, Size+Extra*2, Size+Extra*2)
		case 'T':
			nextX, nextY := x+(Half+Extra)*(cos+sin), y+(Half+Extra)*(sin-cos)
			pen.triangle(cornerX, cornerY, nextX, nextY, 2*x-nextX, 2*y-nextY)
		}
	}
}

// ---- flower ----
// Three layers of petals that turn in alternating directions.

func drawSceneFlower(pen scenePen, clrs [][4]float32, phase float64) {
	const InnerTop, InnerBottom = 0.85, 0.65 // color positions
	petalClrs, dotClr := clrs[:5], clrs[5]
	ramp := func(t float64) [4]float32 { return colorAt(petalClrs, t*4/5) }

	petals := func(offset, distance, length, width, topClr, bottomClr, direction float64) {
		const Count = 12
		for i := range Count {
			rads := (float64(i) + offset + phase*direction) * 2 * math.Pi / Count
			sin, cos := math.Sincos(rads)
			pen.setColor(ramp(bottomClr + (topClr-bottomClr)*(1-sin)/2))
			pen.renderer.ScaleAlphaBy(0.88)
			pen.ellipse(cos*distance, sin*distance, length, width, rads)
		}
	}
	petals(0.5, 0.27, 0.160, 0.062, 0.3, 0, +1)
	petals(0.0, 0.21, 0.145, 0.052, 0.6, 0.35, -1)
	petals(0.5, 0.14, 0.100, 0.036, InnerTop, InnerBottom, +1)

	// center
	pen.renderer.SetColorF32A(ramp(InnerTop), 0, 1)
	pen.renderer.SetColorF32A(ramp(InnerBottom), 2, 3)
	pen.circle(0, 0, 0.062)
	pen.setColor(ramp(1))
	pen.ring(0, 0, 0.065, 0.019)
	pen.setColor(dotClr)
	pen.circle(0, 0, 0.0415)
}

// ---- sun ----
// Lines and arcs of different thicknesses, with a wave that changes the length
// of the rays.

func drawSceneSun(pen scenePen, clrs [][4]float32, phase float64) {
	const Rays, Arcs, ArcGap = 24, 3, 0.32
	ringClr, arcClrs, rayClrs := clrs[0], clrs[1:1+Arcs], clrs[1+Arcs:]

	pen.setColor(ringClr)
	pen.ring(0, 0, 0.085, 0.026)
	for i, clr := range arcClrs {
		const ArcRads = 2 * math.Pi / Arcs
		start := float64(i)*ArcRads - math.Pi/2 - phase*2*math.Pi
		pen.setColor(clr)
		pen.arc(0, 0, 0.165, start+ArcGap/2, start+ArcRads-ArcGap/2, 0.018)
	}

	for i := range Rays {
		start, end, wave, thickness := 0.235, 0.405, 0.034, 0.024
		if i%2 == 1 {
			start, end, wave, thickness = 0.260, 0.343, 0.024, 0.010
		}
		turn := (float64(i) + phase*2) / Rays // 0 at the top
		sin, cos := math.Sincos(turn*2*math.Pi - math.Pi/2)
		end += wave * math.Cos((turn*3+phase)*2*math.Pi)
		pen.setColor(colorAt(rayClrs, turn+0.92))
		pen.line(cos*start, sin*start, cos*end, sin*end, thickness)
	}
}

// ---- terrain ----
// A wavy surface made of circles, larger where the surface is higher or closer.

func drawSceneTerrain(pen scenePen, clrs [][4]float32, phase float64) {
	const Rows, Columns = 15, 29
	wave := phase * 2 * math.Pi
	for row := range Rows {
		near := float64(row) / (Rows - 1) // 0 at the back, 1 at the front
		for column := range Columns {
			side := float64(column)/(Columns-1)*2 - 1 // -1 at the left, 1 at the right
			height := (math.Sin(side*4.2+near*3.0-wave) + math.Cos(near*5.2-side*2.2+wave)) / 2

			hue := 0.60 + side*0.36 - near*0.10 + height*0.07
			clr := colorAt(clrs, hue)
			pen.setColor(shapes.MixF32A([4]float32{0, 0, 0, 1}, clr, float32(0.80+0.20*height)))

			x := side * 0.79 * (0.72 + 0.28*near)
			y := near*0.60 - 0.27 - height*0.085
			pen.circle(x, y, (0.0163+0.0088*height)*(0.55+0.60*near))
		}
	}
}

// ---- scene pen ----
// All scenes draw through scenePen, with (0, 0) at the center of the scene. All
// coordinates and sizes are relative to the scene height.

type scenePen struct {
	renderer *shapes.Renderer
	target   *ebiten.Image
	center   shapes.PointF32
	unit     float32 // scene height in pixels
}

func (pen scenePen) setColor(clr [4]float32) { pen.renderer.SetColorF32A(clr) }

func (pen scenePen) setGradient(top, bottom [4]float32) {
	pen.renderer.SetColorF32A(top, 0, 1)
	pen.renderer.SetColorF32A(bottom, 2, 3)
}

func (pen scenePen) at(x, y float64) shapes.PointF32 {
	return shapes.PtF32(pen.center.X+float32(x)*pen.unit, pen.center.Y+float32(y)*pen.unit)
}

// cut erases the shapes drawn by the given function from the scene.
func (pen scenePen) cut(draw func()) {
	pen.renderer.Options().Blend = ebiten.BlendDestinationOut
	draw()
	pen.renderer.Options().Blend = ebiten.BlendSourceOver
}

func (pen scenePen) circle(x, y, radius float64) {
	pt := pen.at(x, y)
	pen.renderer.FillCircle(pen.target, pt.X, pt.Y, float32(radius)*pen.unit)
}

func (pen scenePen) ring(x, y, radius, thickness float64) {
	pt := pen.at(x, y)
	pen.renderer.StrokeCircle(pen.target, pt.X, pt.Y, float32(radius)*pen.unit, float32(thickness)*pen.unit)
}

func (pen scenePen) ellipse(x, y, horzRadius, vertRadius, rads float64) {
	pt := pen.at(x, y)
	pen.renderer.FillEllipse(pen.target, pt.X, pt.Y, float32(horzRadius)*pen.unit, float32(vertRadius)*pen.unit, rads)
}

func (pen scenePen) arc(x, y, radius, startRads, endRads, thickness float64) {
	pt, unit := pen.at(x, y), float64(pen.unit)
	pen.renderer.StrokeArc(pen.target, float64(pt.X), float64(pt.Y), radius*unit, startRads, endRads, thickness*unit)
}

func (pen scenePen) sector(x, y float64, opts shapes.RadialSectorOptions) {
	opts.InRadius *= pen.unit
	opts.OutRadius *= pen.unit
	opts.SideInset *= pen.unit
	opts.Rounding *= pen.unit
	pt := pen.at(x, y)
	pen.renderer.FillRadialSector(pen.target, pt.X, pt.Y, opts)
}

func (pen scenePen) line(startX, startY, endX, endY, thickness float64) {
	pen.renderer.StrokeLine(pen.target, pen.at(startX, startY), pen.at(endX, endY), float32(thickness)*pen.unit)
}

func (pen scenePen) triangle(x0, y0, x1, y1, x2, y2 float64) {
	pen.renderer.FillTriangle(pen.target, [3]shapes.PointF32{pen.at(x0, y0), pen.at(x1, y1), pen.at(x2, y2)}, 0)
}

// x and y are the center of the rect
func (pen scenePen) rect(x, y, w, h float64) {
	pt := pen.at(x-w/2, y-h/2)
	pen.renderer.FillRect(pen.target, pt.X, pt.Y, float32(w)*pen.unit, float32(h)*pen.unit, 0)
}

func (pen scenePen) text(str string, x, y, size float64) {
	pt := pen.at(x, y)
	opts := shapes.TextOpts(shapes.Font().ScaleOf(float32(size)*pen.unit), shapes.Center)
	pen.renderer.Text(pen.target, str, pt.X, pt.Y, opts)
}

// ---- scene helpers ----

// colorAt treats clrs as a color wheel and returns the color at the given
// turns, mixing the two closest ones. Turns can't be negative.
func colorAt(clrs [][4]float32, turns float64) [4]float32 {
	whole, mix := math.Modf(turns * float64(len(clrs)))
	index := int(whole)
	return shapes.MixF32A(clrs[index%len(clrs)], clrs[(index+1)%len(clrs)], float32(mix))
}

// easeInOut maps [0, 1] to [0, 1] with a slow start and end.
func easeInOut(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - 4*(1-t)*(1-t)*(1-t)
}

// easeInOutBack is like easeInOut, but goes slightly past both ends.
func easeInOutBack(t float64) float64 {
	const Overshoot = 1
	if t <= 0.5 {
		return 2 * t * t * ((Overshoot+1)*2*t - Overshoot)
	}
	return 1 - easeInOutBack(1-t)
}
