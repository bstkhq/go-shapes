package main

// Based on the original implementation by mcuadros on 7bbef1b607a53790e6bf8b2b350f54de6a4e57db

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/bits"
	"slices"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const ScreenWidth, ScreenHeight = 1408, 896
const PanelGap = 0.03       // relative to the panels area height
const ParamColumnGap = 0.03 // relative to the parameter row width

const (
	InfoCenter         = "< Page %d/%d >"
	InfoLeftUnfocused  = "Use right/left arrows to navigate pages\nClick on panels to play with parameters"
	InfoLeftFocused    = "Click and drag to adjust parameters\nRight-click and drag to automate sliders\nMiddle-click to change slider automation speed\n\nPress [BACKSPACE] to go back"
	InfoRightUnfocused = "Fullscreen [F11]\nExit [ESC]\n"
	InfoRightFocused   = "Fullscreen [F11]\nClose Panel [ESC]"
)

var (
	ColorBackground = color.RGBA{0, 1, 4, 255}
	ColorPanel      = color.RGBA{30, 26, 52, 255}
	ColorText       = [4]float32{1.0, 1.0, 1.0, 1.0}
	ColorTextMuted  = [4]float32{0.6, 0.6, 0.6, 1.0}

	ColorHoverHalo   = [2][4]float32{{0.55, 0.3, 0.55, 0.55}, {0.45, 0.4, 0.45, 0.45}} // top, bottom
	ColorHoverBorder = [2][4]float32{{0.5, 0.5, 0.5, 0.5}, {0.5, 0.45, 0.5, 0.5}}      // top, bottom
	ColorOptionOff   = [4]float32{0.25, 0.15, 0.4, 1.0}
	ColorOptionOn    = [4]float32{0.5, 0.0, 0.8, 1.0}
)

func main() {
	ebiten.SetWindowTitle("go-shapes/examples/showcase")
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(120)
	if err := ebiten.RunGame(NewShowcase()); err != nil {
		log.Fatal(err)
	}
}

// ---- Showcase ----
// Showcase implements Game, and it's a collection of showcase pages.
// It draws and updates a header and the current page.

type Showcase struct {
	Pages    []Page
	Renderer *shapes.Renderer
	index    int
}

func NewShowcase() *Showcase {
	show := Showcase{
		Renderer: shapes.NewRenderer(),
		Pages: []Page{
			pageShapesPoly(),
			// pageShapesCirc(),
			// pageBlurAndGlows(),
			// pageColor(),
			// pageProjectAndWarp(),
			// pageTexturing(), // (Tiling, Noise, Masking, WaveLines)
			// pageMorphology(),
			// pageUtility(), // text, scale, draw shader
		},
	}
	show.Renderer.Warnings.SetHandler(shapes.NewWarningLogOnceHandler())
	show.Reset()
	return &show
}

func (s *Showcase) Layout(int, int) (int, int) {
	panic("using LayoutF")
}

func (s *Showcase) LayoutF(w, h float64) (float64, float64) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	return w * scale, h * scale
}

func (s *Showcase) Reset() {
	s.index = 0
	for i := range s.Pages {
		s.Pages[i].Reset()
	}
}

var Oscs [3]float64 // used by all params, 0...2*math.Pi

func (s *Showcase) Update() error {
	Oscs[0] += 0.010
	Oscs[1] += 0.040
	Oscs[2] += 0.003
	for i := range Oscs {
		Oscs[i] = math.Mod(Oscs[i], 2*math.Pi)
	}

	focused := s.Pages[s.index].HasFocusedPanel()
	switch {
	case !focused && inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		s.Pages[s.index].Reset()
		s.index = (s.index - 1)
		if s.index < 0 {
			s.index = len(s.Pages) - 1
		}
	case !focused && inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		s.Pages[s.index].Reset()
		s.index = (s.index + 1) % len(s.Pages)
	case inpututil.IsKeyJustPressed(ebiten.KeyF11):
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	if err := s.Pages[s.index].Update(); err != nil {
		return err
	}

	return nil
}

func (s *Showcase) Draw(canvas *ebiten.Image) {
	const TitlePanelsRatio = 0.1333
	subCanvas, region := s.getCanvasRegion(canvas)
	subCanvas.Fill(ColorBackground)

	headerRegion, panelsRegion := region, region
	height := region[1].Y - region[0].Y
	headerRegion[1].Y = headerRegion[0].Y + height*TitlePanelsRatio
	panelsRegion[0].Y = headerRegion[1].Y

	s.drawHeader(subCanvas, headerRegion, areaSize(panelsRegion).Y*PanelGap*0.5)
	s.Pages[s.index].DrawPanels(subCanvas, panelsRegion, s.Renderer)
}

func (s *Showcase) drawHeader(target *ebiten.Image, area [2]shapes.PointF32, yOffset float32) {
	const TitleScale = 0.333
	const TitleInterspacing = 0.05
	const InfoScale = 0.17
	const Margin = 0.1

	size := area[1].Sub(area[0])
	margin := size.Y * Margin

	infoRight, infoLeft := InfoRightUnfocused, InfoLeftUnfocused
	if s.Pages[s.index].HasFocusedPanel() {
		infoRight, infoLeft = InfoRightFocused, InfoLeftFocused
	}

	// left info
	s.Renderer.SetColorF32A(ColorTextMuted)
	txtOpts := shapes.TextOpts(shapes.Font().ScaleOf(size.Y*InfoScale), shapes.TopLeft)
	txtOpts.Align = shapes.TopLeft.Snap(shapes.CapLine)
	s.Renderer.Text(target, infoLeft, area[0].X+margin, area[0].Y+margin, txtOpts)

	// right info
	txtOpts.Align = shapes.TopRight.Snap(shapes.CapLine)
	s.Renderer.Text(target, infoRight, area[1].X-margin, area[0].Y+margin, txtOpts)

	// center title and info
	titleOpts := shapes.TextOpts(shapes.Font().ScaleOf(size.Y*TitleScale), shapes.TopCenter)
	title := s.Pages[s.index].Title
	_, titleHeight := s.Renderer.TextSize(title, titleOpts)
	_, subHeight := s.Renderer.TextSize(InfoCenter, txtOpts)
	comboHeight := titleHeight + subHeight + size.Y*TitleInterspacing

	ctr := area[0].Add(size.Scale(0.5))
	txtOpts.Align = shapes.BottomCenter
	s.Renderer.Text(target, fmt.Sprintf(InfoCenter, s.index+1, len(s.Pages)), ctr.X, ctr.Y+comboHeight/2.0+yOffset, txtOpts)

	s.Renderer.SetColorF32A(ColorText)
	s.Renderer.Text(target, title, ctr.X, ctr.Y-comboHeight/2.0+yOffset, titleOpts)
}

// getCanvasRegion returns a subregion of canvas that preserves the showcase
// intended aspect ratio. the returned points are the precise (min, max) area
func (s *Showcase) getCanvasRegion(canvas *ebiten.Image) (*ebiten.Image, [2]shapes.PointF32) {
	bounds := canvas.Bounds()
	cw, ch := bounds.Dx(), bounds.Dy()
	canvasSize := shapes.PtF32(cw, ch)
	aspectRatio := canvasSize.X / canvasSize.Y
	targetAspectRatio := float32(ScreenWidth) / float32(ScreenHeight)

	var offset shapes.PointF32
	if aspectRatio < targetAspectRatio {
		offset.Y = (canvasSize.Y - canvasSize.X/targetAspectRatio) / 2.0
	} else {
		offset.X = (canvasSize.X - canvasSize.Y*targetAspectRatio) / 2.0
	}

	area := padArea([2]shapes.PointF32{shapes.PtF32(0, 0), canvasSize}, offset)
	return clip(canvas, area), area
}

// ---- Page ----
// Pages are collections of panels, each displaying one effect or function.
// Actual page content is defined in individual page_*.go files.

type Page struct {
	Title  string
	Panels []Panel
	focus  int
}

func (p *Page) Reset() {
	p.focus = -1
	for i := range p.Panels {
		p.Panels[i].Reset()
	}
}

func (p *Page) HasFocusedPanel() bool {
	return p.focus >= 0
}

func (p *Page) Update() error {
	escape := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	back := escape || inpututil.IsKeyJustPressed(ebiten.KeyBackspace)

	showPointer := false
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if p.HasFocusedPanel() {
		focusPanel := &p.Panels[p.focus]
		focusPanel.Update(true)
		if back || (click && !focusPanel.Hovered) {
			p.focus = -1
		}
		showPointer = focusPanel.Pointing
		for i := range focusPanel.liveParams {
			if focusPanel.liveParams[i].Pointing {
				showPointer = true
			}
		}
	} else {
		for i := range p.Panels {
			p.Panels[i].Update(false)
			if p.Panels[i].Hovered {
				showPointer = true
				if click {
					p.focus = i
					p.Panels[i].Hovered = false
				}
			}
		}

		if escape {
			return ebiten.Termination
		}
	}

	if showPointer {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	} else {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	}

	return nil
}

func (p *Page) DrawPanels(target *ebiten.Image, area [2]shapes.PointF32, renderer *shapes.Renderer) {
	size := areaSize(area)
	itsp := size.Y * PanelGap

	offset := shapes.PtF32(itsp, itsp)
	if p.HasFocusedPanel() {
		p.Panels[p.focus].SetArea(padArea(area, offset))
		p.Panels[p.focus].Draw(target, renderer)
	} else {
		panelSize := shapes.PtF32((size.X-5.0*itsp)/4.0, (size.Y-4.0*itsp)/3.0)
		panelDelta := panelSize.Add(offset)
		baseCoords := area[0].Add(offset)
		for i := range p.Panels {
			cell := shapes.PtF32(i%4, i/4)
			coords := baseCoords.Add(panelDelta.Mul(cell))
			p.Panels[i].SetArea([2]shapes.PointF32{coords, coords.Add(panelSize)})
			p.Panels[i].Draw(target, renderer)
		}
	}
}

// ---- Panel ----
// Panel contains each effect being showcased. It has a title, a rendering
// function for the effect in display and interactive parameters.

type Panel struct {
	Title      string
	Renderer   func(*ebiten.Image, RenderContext)
	Parameters []Parameter
	Points     []shapes.PointF32 // initial draggable points, relative to the effect area

	liveParams       []*Parameter
	livePoints       []shapes.PointF32
	ctxPoints        []shapes.PointF32 // livePoints in absolute coordinates, for RenderContext
	numParamRows     int
	foreground       bool
	area             [2]shapes.PointF32 // origin, end
	effectArea       [2]shapes.PointF32
	isDraggingPoints bool // guards against false positives on panel open and slider adjustments

	Hovered  bool
	Pointing bool // whether the cursor was over draggable points on the last update
}

func (p *Panel) Reset() {
	p.foreground = false
	p.liveParams = p.liveParams[:0]
	p.numParamRows = 0
	for i := range p.Parameters {
		param := p.Parameters[i].Clone()
		if param.Column != 2 { // assume well structured params
			p.numParamRows += 1
		}
		param.row = p.numParamRows - 1
		p.liveParams = append(p.liveParams, &param)
	}
	p.livePoints = append(p.livePoints[:0], p.Points...)
	p.isDraggingPoints = false
}

func (p *Panel) SetArea(area [2]shapes.PointF32) {
	p.area = area // origin, end
}

func (p *Panel) Update(foreground bool) {
	p.foreground = foreground
	for _, param := range p.liveParams {
		param.Update(foreground)
	}

	x, y := ebiten.CursorPosition()
	cursor := shapes.PtF32(x, y)
	p.Hovered = ptInArea(cursor, p.area)

	p.Pointing = false
	if !foreground || len(p.livePoints) == 0 {
		p.isDraggingPoints = false
		return
	}

	// only presses that start over the effect area can drag points
	onEffect := ptInArea(cursor, p.effectArea)
	p.isDraggingPoints = (inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && onEffect) ||
		(p.isDraggingPoints && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
	p.Pointing = onEffect || p.isDraggingPoints
	if p.isDraggingPoints {
		p.snapClosestPoint(cursor)
	}
}

func (p *Panel) snapClosestPoint(cursor shapes.PointF32) {
	size := areaSize(p.effectArea)
	rel := cursor.Sub(p.effectArea[0]).Div(size)
	rel = shapes.PtF32(min(max(rel.X, 0), 1), min(max(rel.Y, 0), 1))
	closest, closestDist := 0, float32(math.MaxFloat32)
	for i, pt := range p.livePoints {
		dist := pt.Sub(rel).Mul(size).Length() // measured in pixels, not relative units
		if dist < closestDist {
			closest, closestDist = i, dist
		}
	}
	p.livePoints[closest] = rel
}

type RenderContext struct {
	Area       [2]shapes.PointF32 // origin, end
	Renderer   *shapes.Renderer
	Parameters []*Parameter
	Points     []shapes.PointF32 // panel points, in absolute coordinates
	Foreground bool              // whether the panel is open
}

func (ctx *RenderContext) GetParam(name string) *Parameter {
	for _, param := range ctx.Parameters {
		if param.Name == name {
			return param
		}
	}
	return nil
}

func (p *Panel) Draw(target *ebiten.Image, renderer *shapes.Renderer) {
	const HighlightRadius = 0.225

	// surface
	size := areaSize(p.area)
	rounding := fluidScale(size.Y, 75, 5, 0.75)
	if p.Hovered && !p.foreground {
		hBorder := size.Y * 0.015
		renderer.SetColorF32A(ColorHoverBorder[0], 0, 1)
		renderer.SetColorF32A(ColorHoverBorder[1], 2, 3)
		renderer.StrokeRect(target, p.area[0].X, p.area[0].Y, size.X, size.Y, 0.0, hBorder, -rounding)
		renderer.SetColorF32A(ColorHoverHalo[0], 0, 1)
		renderer.SetColorF32A(ColorHoverHalo[1], 2, 3)
		renderer.FillRectSoft(target, p.area[0].X, p.area[0].Y, size.X, size.Y, 0, size.Y*HighlightRadius)
	}
	renderer.SetColor(ColorPanel)
	renderer.FillRect(target, p.area[0].X, p.area[0].Y, size.X, size.Y, -rounding)

	// layout
	margin := fluidScale(size.Y, 100, 8, 0.5)
	effectArea := padArea(p.area, shapes.PtF32(margin, margin))
	paramHeight := size.Y * 0.04
	paramGap := paramHeight * 0.1
	paramsHeight := float32(p.numParamRows)*(paramHeight+paramGap) - paramGap
	if p.foreground {
		effectArea[1].Y -= paramsHeight
	}
	effectSize := areaSize(effectArea)
	paramsArea := effectArea
	paramsArea[0].Y = paramsArea[1].Y
	paramsArea[1].Y = paramsArea[0].Y + paramsHeight
	titleArea := effectArea
	titleArea[1].Y = effectArea[0].Y + fluidScale(effectSize.Y, 100, 16, 0.5)
	effectArea[0].Y = titleArea[1].Y
	p.effectArea = effectArea

	// effect
	p.ctxPoints = p.ctxPoints[:0]
	for _, pt := range p.livePoints {
		p.ctxPoints = append(p.ctxPoints, effectArea[0].Add(pt.Mul(areaSize(effectArea))))
	}
	ctx := RenderContext{
		Area:       effectArea,
		Renderer:   renderer,
		Parameters: p.liveParams,
		Points:     p.ctxPoints,
		Foreground: p.foreground,
	}
	p.Renderer(target, ctx)

	// title
	p.drawTitle(target, renderer, titleArea)

	// params
	if p.foreground {
		for _, param := range p.liveParams {
			rowArea := paramsArea
			rowArea[0].Y += float32(param.row) * (paramHeight + paramGap)
			rowArea[1].Y = rowArea[0].Y + paramHeight
			param.Draw(target, columnArea(rowArea, param.Column), renderer)
		}
	}
}

func columnArea(rowArea [2]shapes.PointF32, column int) [2]shapes.PointF32 {
	if column == 0 {
		return rowArea
	}
	colWidth := areaSize(rowArea).X * (1.0 - ParamColumnGap) / 2.0
	if column == 1 {
		rowArea[1].X = rowArea[0].X + colWidth // shift original end back
	} else {
		rowArea[0].X = rowArea[1].X - colWidth // shift original start forward
	}
	return rowArea
}

func (p *Panel) drawTitle(target *ebiten.Image, renderer *shapes.Renderer, titleArea [2]shapes.PointF32) {
	renderer.SetColorF32A(ColorText)
	scale := shapes.Font().ScaleOf(areaSize(titleArea).Y * 1.15)
	opts := shapes.TextOpts(scale, shapes.CenterLeft)
	renderer.Text(target, p.Title, titleArea[0].X, titleArea[0].Y+areaSize(titleArea).Y/2, opts)
}

// ---- Parameter ----
// Parameters are used to interactively adjust effects. We have sliders and
// option sets. Slider values can also be animated.

type Parameter struct {
	Name string

	Value   float64 // not including animation, in [0...1]
	Current float64 // including animation, in [0...1]
	Anim    float64
	Zero    float64 // sign change point in the slider, marked only if > 0

	OptionsOn []bool
	Options   []string
	MultiOpt  bool
	oscIndex  int

	optExclusions [8]uint8 // bitmask of options to turn off, per option

	Column int // 0 = full row, 1 = left half, 2 = right half (must follow column 1)
	row    int // set by Panel.Reset

	Pointing bool // whether the cursor was hovering an interactive element on the last update

	area         [2]shapes.PointF32
	ctrlTargets  [][2]float32 // each target has (center X, size). Value has radius, Options have width
	ctrlAreaX    float32      // control area X start, after Name + padding
	ctrlAreaSize shapes.PointF32
	hovered      bool
	dragOrig     shapes.PointF32
	dragType     int // 0 = none, 1 = Value, 2 = anim
}

func NewOptions(name string, multi bool, opts ...string) Parameter {
	if len(opts) > 8 {
		panic("parameter '" + name + "' has more than 8 options")
	}
	return Parameter{Name: name, MultiOpt: multi, Options: opts, OptionsOn: make([]bool, len(opts))}
}

func NewSlider(name string) Parameter {
	return Parameter{Name: name}
}

func (p Parameter) Clone() Parameter {
	o := p
	o.OptionsOn = slices.Clone(p.OptionsOn)
	o.Options = slices.Clone(p.Options)
	return o
}

func (p Parameter) AtValue(value, anim float64) Parameter {
	p.Value = value
	p.Anim = anim
	return p
}

func (p Parameter) WithZero(zero float64) Parameter {
	p.Zero = zero
	return p
}

func (p Parameter) AtColumn(column int) Parameter {
	p.Column = column
	return p
}

// make the given options mutually exclusive on a multi-option param
func (p Parameter) Exclusive(opts ...string) Parameter {
	var group uint8
	for _, opt := range opts {
		group |= 1 << slices.Index(p.Options, opt)
	}
	for _, opt := range opts {
		index := slices.Index(p.Options, opt)
		p.optExclusions[index] |= group &^ (1 << index)
	}
	return p
}

func (p Parameter) AtOptions(opts ...string) Parameter {
	on := make(map[string]struct{})
	for _, opt := range opts {
		on[opt] = struct{}{}
	}
	for i, opt := range p.Options {
		_, present := on[opt]
		p.OptionsOn[i] = present
	}
	return p
}

func (p *Parameter) IsOn(opt string) bool {
	return p.OptionsOn[slices.Index(p.Options, opt)]
}

func (p *Parameter) Update(foreground bool) {
	p.Pointing = false
	if p.Anim > 0 {
		p.Current = p.Value + math.Sin(Oscs[p.oscIndex])*p.Anim*0.5
		p.Current = min(max(p.Current, 0.0), 1.0)
	} else {
		p.Current = p.Value
	}

	if !foreground || p.area[0] == p.area[1] {
		p.dragType = 0
		return
	}

	x, y := ebiten.CursorPosition()
	cursor := shapes.PtF32(x, y)
	p.hovered = ptInArea(cursor, p.area)
	if len(p.Options) > 0 {
		p.updateOptions(cursor)
	} else {
		p.updateSlider(cursor)
	}
}

func (p *Parameter) updateOptions(cursor shapes.PointF32) {
	if !p.hovered {
		return
	}

	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	yOffset := (areaSize(p.area).Y - p.ctrlAreaSize.Y) / 2.0
	optOY := p.area[0].Y + yOffset
	for i, optTarget := range p.ctrlTargets {
		optOrig := shapes.PtF32(optTarget[0]-optTarget[1]/2.0, optOY)
		optArea := [2]shapes.PointF32{optOrig, optOrig.AddXY(optTarget[1], p.ctrlAreaSize.Y)}
		if !ptInArea(cursor, optArea) {
			continue
		}

		p.Pointing = true
		if click {
			if p.MultiOpt {
				p.OptionsOn[i] = !p.OptionsOn[i]
				if p.OptionsOn[i] {
					p.clearExclusions(i)
				}
			} else if !p.OptionsOn[i] {
				clear(p.OptionsOn)
				p.OptionsOn[i] = true
			}
		}
	}
}

func (p *Parameter) clearExclusions(index int) {
	mask := p.optExclusions[index]
	for mask != 0 {
		p.OptionsOn[bits.TrailingZeros8(mask)] = false
		mask &= mask - 1 // drop the lowest set bit
	}
}

func (p *Parameter) updateSlider(cursor shapes.PointF32) {
	if !p.hovered && p.dragType == 0 {
		return
	}

	// update osc
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle) {
		p.oscIndex = (p.oscIndex + 1) % len(Oscs)
	}

	// update pointer
	hoveringValue := func(cursor shapes.PointF32) bool {
		if len(p.ctrlTargets) == 0 {
			return false
		}
		radius := p.ctrlTargets[0][1]
		ctr := areaCenter(p.area)
		ctr.X = p.ctrlTargets[0][0]
		return cursor.Sub(ctr).Length() <= radius+1.0
	}
	p.Pointing = p.dragType != 0 || hoveringValue(cursor)

	// update slider drag
	switch p.dragType {
	case 0: // none
		switch {
		case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
			p.dragType = 1
		case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
			p.dragType = 2
		default:
			return
		}
		p.dragOrig = cursor
	case 1: // dragging value
		p.Value = min(max(float64((cursor.X-p.ctrlAreaX)/p.ctrlAreaSize.X), 0.0), 1.0)
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			p.dragType = 0
		}
	case 2: // dragging anim
		cursorDelta := cursor.Sub(p.dragOrig)
		increase := max(cursorDelta.X, -cursorDelta.Y)
		decrease := max(-cursorDelta.X, cursorDelta.Y)
		var change float32
		if increase >= decrease {
			change = +increase / p.ctrlAreaSize.X
		} else {
			change = -decrease / p.ctrlAreaSize.X
		}
		p.Anim = min(max(p.Anim+float64(change), 0.0), 1.0)
		p.dragOrig = cursor

		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
			p.dragType = 0
		}
	}
	if p.dragType > 0 {

	}
}

func (p *Parameter) Draw(target *ebiten.Image, area [2]shapes.PointF32, renderer *shapes.Renderer) {
	p.area = area
	switch {
	case len(p.Options) > 0:
		p.drawOptions(target, renderer)
	default:
		p.drawSlider(target, renderer)
	}
}

func (p *Parameter) drawOptions(target *ebiten.Image, renderer *shapes.Renderer) {
	size := areaSize(p.area)
	renderer.SetColorF32A(ColorText)
	textOpts, tx, tcy := p.textOpts()
	renderer.Text(target, p.Name, tx, tcy, textOpts)
	p.refreshOptionsLayout(renderer, textOpts)

	textOpts.Scale *= 0.9
	textOpts.Align = shapes.Center
	yOffset := (size.Y - p.ctrlAreaSize.Y) / 2.0
	optOY := p.area[0].Y + yOffset
	rounding := yOffset
	for i, opt := range p.Options {
		if p.OptionsOn[i] {
			renderer.SetColorF32A(ColorOptionOn)
		} else {
			renderer.SetColorF32A(ColorOptionOff)
		}
		optXW := p.ctrlTargets[i] // option (x, width)
		renderer.FillRect(target, optXW[0]-optXW[1]/2.0, optOY, optXW[1], p.ctrlAreaSize.Y, -rounding)

		if p.OptionsOn[i] {
			renderer.SetColorF32A(ColorText)
		} else {
			renderer.SetColorF32A(ColorTextMuted)
		}
		renderer.Text(target, opt, optXW[0], tcy, textOpts)
	}
}

// refresh ctrl* layout fields. renderer is only required to measure text
func (p *Parameter) refreshOptionsLayout(renderer *shapes.Renderer, textOpts shapes.TextOptions) {
	size := areaSize(p.area)
	rowWidth := p.rowWidth()

	nameWidth, _ := renderer.TextSize(p.Name, textOpts)
	p.ctrlAreaX = p.area[0].X + max(nameWidth+rowWidth*0.01, rowWidth*0.1)
	textOpts.Scale *= 0.9
	x := p.ctrlAreaX
	optHalfPad := size.Y * 0.3
	p.ctrlTargets = p.ctrlTargets[:0]
	for _, opt := range p.Options {
		optWidth, _ := renderer.TextSize(opt, textOpts)
		optWidth += optHalfPad * 2.0
		p.ctrlTargets = append(p.ctrlTargets, [2]float32{x + optWidth/2.0, optWidth})
		x += optWidth + optHalfPad
	}
	rounding := size.Y * 0.1
	p.ctrlAreaSize = shapes.PtF32((x-optHalfPad)-p.ctrlAreaX, size.Y-rounding*2.0)
}

func (p *Parameter) drawSlider(target *ebiten.Image, renderer *shapes.Renderer) {
	renderer.SetColorF32A(ColorText)
	textOpts, tx, tcy := p.textOpts()
	renderer.Text(target, p.Name, tx, tcy, textOpts)
	p.refreshSliderLayout(renderer, textOpts)

	renderer.SetColorF32A(ColorTextMuted)
	sliderThick := p.ctrlAreaSize.Y
	renderer.StrokeLine(target, shapes.PtF32(p.ctrlAreaX, tcy), shapes.PtF32(p.ctrlAreaX+p.ctrlAreaSize.X, tcy), sliderThick)

	if p.Anim > 0 {
		renderer.SetColorF32A(ColorOptionOn)
		renderer.ScaleAlphaBy(0.333)
		animOX := p.ctrlAreaX + p.ctrlAreaSize.X*float32(max(p.Value-p.Anim*0.5, 0))
		animFX := p.ctrlAreaX + p.ctrlAreaSize.X*float32(min(p.Value+p.Anim*0.5, 1))
		renderer.StrokeLine(target, shapes.PtF32(animOX, tcy), shapes.PtF32(animFX, tcy), sliderThick)
	}

	if p.Zero > 0 { // draw sign change mark for visual reference
		size := areaSize(p.area)
		zeroX := p.ctrlAreaX + p.ctrlAreaSize.X*float32(p.Zero)
		renderer.SetColorF32A(ColorTextMuted)
		renderer.StrokeLine(target, shapes.PtF32(zeroX, tcy-size.Y*0.3), shapes.PtF32(zeroX, tcy+size.Y*0.3), size.Y*0.1)

		signOpts := textOpts
		signOpts.Scale *= 0.7
		signOpts.Align = shapes.Center
		renderer.SetColorF32A(ColorText)
		renderer.Text(target, "-  +", zeroX, tcy-size.Y*0.4, signOpts)
	}

	offX := p.ctrlAreaX + p.ctrlAreaSize.X*float32(p.Current)
	renderer.SetColorF32(0, 0, 0, 1.0)
	valRadius, currRadius := p.ctrlTargets[0][1], p.ctrlTargets[0][1]*0.666
	shaValOffY, shaValRadius, shaValSoftEdge := valRadius*0.2, valRadius*0.9, valRadius*0.9
	shaCurrOffY, shaCurrRadius, shaCurrSoftEdge := currRadius*0.2, currRadius*0.9, currRadius*0.9
	renderer.FillCircleSoft(target, offX, tcy+shaCurrOffY, shaCurrRadius, shaCurrSoftEdge)
	renderer.FillCircleSoft(target, p.ctrlTargets[0][0], tcy+shaValOffY, shaValRadius, shaValSoftEdge)
	renderer.SetColorF32A(ColorOptionOn)
	renderer.FillCircle(target, offX, tcy, currRadius)
	renderer.FillCircle(target, p.ctrlTargets[0][0], tcy, valRadius)

	if p.hovered {
		//renderer.Text(target, p.Hint, )
	}
}

// refresh ctrl* layout fields. renderer is only required to measure text
func (p *Parameter) refreshSliderLayout(renderer *shapes.Renderer, textOpts shapes.TextOptions) {
	size := areaSize(p.area)
	rowWidth := p.rowWidth()

	nameWidth, _ := renderer.TextSize(p.Name, textOpts)
	p.ctrlAreaX = p.area[0].X + max(nameWidth+rowWidth*0.01, rowWidth*0.1)
	ctrlAreaFX := p.area[1].X - rowWidth*0.01
	p.ctrlAreaSize = shapes.PtF32(ctrlAreaFX-p.ctrlAreaX, size.Y*0.2)

	p.ctrlTargets = p.ctrlTargets[:0]
	valueX := p.ctrlAreaX + p.ctrlAreaSize.X*float32(p.Value)
	p.ctrlTargets = append(p.ctrlTargets, [2]float32{valueX, size.Y * 0.333})
}

func (p *Parameter) rowWidth() float32 {
	width := areaSize(p.area).X
	if p.Column != 0 {
		width = width * 2.0 / (1.0 - ParamColumnGap)
	}
	return width
}

func (p *Parameter) textOpts() (opts shapes.TextOptions, left, yCenter float32) {
	size := areaSize(p.area)
	textOpts := shapes.TextOpts(max(shapes.Font().ScaleOf(size.Y*1.0), 0.25), shapes.CenterLeft)
	return textOpts, p.area[0].X, areaCenter(p.area).Y
}

// ---- param helpers ----
// Creation of common parameters.

func paramOptionsHandles() Parameter {
	return NewOptions("Handles", false, "Show", "Hide").AtOptions("Show")
}

// draw translucent white rings on panel points if Handles param is active
func drawHandles(target *ebiten.Image, ctx RenderContext) {
	if !ctx.Foreground || !ctx.GetParam("Handles").IsOn("Show") {
		return
	}
	size := areaSize(ctx.Area)
	radius := min(size.X, size.Y) * 0.02
	ctx.Renderer.SetColorF32(0.6, 0.6, 0.6, 0.6) // semitransparent white
	for _, pt := range ctx.Points {
		ctx.Renderer.StrokeCircle(target, pt.X, pt.Y, radius, radius*0.5)
	}
}

// ---- pages ----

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

// ---- misc helpers ----
// PointF32 is used for element positions, areas and layouting. This section
// contains a few helpers for common operations.

func areaSize(area [2]shapes.PointF32) shapes.PointF32 {
	return area[1].Sub(area[0])
}

func areaCenter(area [2]shapes.PointF32) shapes.PointF32 {
	return area[0].Add(areaSize(area).Scale(0.5))
}

func ptInArea(pt shapes.PointF32, area [2]shapes.PointF32) bool {
	return (pt.X >= area[0].X && pt.X <= area[1].X) && (pt.Y >= area[0].Y && pt.Y <= area[1].Y)
}

func padArea(area [2]shapes.PointF32, pad shapes.PointF32) [2]shapes.PointF32 {
	area[0] = area[0].Add(pad)
	area[1] = area[1].Sub(pad)
	return area
}

func coordsInArea(pt shapes.PointF32, area [2]shapes.PointF32) shapes.PointF32 {
	return pt.Sub(area[0]).Div(area[1].Sub(area[0]))
}

func fluidScale(current, baseFrom, baseTo, growth float32) float32 {
	ratio := current / baseFrom
	exponent := math.Log2(float64((1 + growth)))
	multiplier := math.Pow(float64(ratio), exponent)
	return baseTo * float32(multiplier)
}

func clip(img *ebiten.Image, area [2]shapes.PointF32) *ebiten.Image {
	intCeil := func(v float32) int {
		return int(math.Ceil(float64(v)))
	}
	clipRect := image.Rect(int(area[0].X), int(area[0].Y), intCeil(area[1].X), intCeil(area[1].Y))
	return img.SubImage(clipRect).(*ebiten.Image)
}
