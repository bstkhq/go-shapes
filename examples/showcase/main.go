package main

// Based on the original implementation by mcuadros on 7bbef1b607a53790e6bf8b2b350f54de6a4e57db

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const ScreenWidth, ScreenHeight = 1408, 896
const PanelGap = 0.03       // relative to the panels area height
const ParamColumnGap = 0.03 // relative to the parameter row width

const (
	InfoCenter         = "< Page %d/%d >"
	InfoLeftUnfocused  = "Click on panels to play with parameters"
	InfoLeftFocused    = "Click and drag to adjust parameters\nRight-click and drag to automate sliders\nMiddle-click to change slider automation speed"
	InfoRightUnfocused = "Exit [ESC]\nFullscreen [F11]"
	InfoRightFocused   = "Back [ESC]\nFullscreen [F11]"
)

var (
	ColorBackground = color.RGBA{0, 1, 4, 255}
	ColorPanel      = color.RGBA{30, 26, 52, 255}
	ColorLightPanel = [4]float32{0.86, 0.83, 0.92, 1.0} // background for dark effects
	ColorText       = [4]float32{1.0, 1.0, 1.0, 1.0}

	ColorHoverHalo   = [2][4]float32{{0.55, 0.3, 0.55, 0.55}, {0.45, 0.4, 0.45, 0.45}} // top, bottom
	ColorHoverBorder = [2][4]float32{{0.5, 0.5, 0.5, 0.5}, {0.5, 0.45, 0.5, 0.5}}      // top, bottom
	ColorMuted       = [4]float32{0.333, 0.333, 0.333, 0.333}                          // translucent white
	ColorMutedText   = [4]float32{0.5, 0.5, 0.5, 0.5}                                  // translucent white
	ColorWarning     = [4]float32{1.0, 0.25, 0.25, 1.0}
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

	footerColorsArea [2]shapes.PointF32 // container of the color selector
	footerNavArea    [2]shapes.PointF32 // container of the navigation buttons
	nav              Parameter          // navigation buttons, rebuilt by refreshNav when the view changes
	navForPanel      bool               // whether nav has the buttons for an open panel
}

func NewShowcase() *Showcase {
	show := Showcase{
		Renderer: shapes.NewRenderer(),
		Pages: []Page{
			pageShapesPoly(),
			pageShapesCirc(),
			pageBlurAndGlows(),
			// pageColor(),
			// pageProjectAndWarp(),
			// pageTexturing(), // (Tiling, Noise, Masking, WaveLines)
			// pageMorphology(),
			// pageUtility(), // text, scale, draw shader
		},
	}
	show.nav = newNav(false)
	logOnce := shapes.NewWarningLogOnceHandler()
	show.Renderer.Warnings.SetHandler(func(warning shapes.Warning, value any, alreadySeen bool) {
		if warning == shapes.WarnSelfIntersectingQuad {
			SelfIntersectingQuad = true
		}
		logOnce(warning, value, alreadySeen)
	})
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

// helper for FillQuadSoft and the custom warning handle
var SelfIntersectingQuad bool

var Oscs [3]float64 // used by all params, 0...2*math.Pi
var ColorOptions = NewOptions("", false, "Theme", "White", "Alpha", "Pastel", "Vivid", "Fresh", "Dusk").AtOptions("Theme")

func (s *Showcase) Update() error {
	Oscs[0] += 0.010
	Oscs[1] += 0.040
	Oscs[2] += 0.003
	for i := range Oscs {
		Oscs[i] = math.Mod(Oscs[i], 2*math.Pi)
	}

	page := &s.Pages[s.index]
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	step := 0 // panel/page change
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft), inpututil.IsKeyJustPressed(ebiten.KeyPageUp):
		step = -1
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight), inpututil.IsKeyJustPressed(ebiten.KeyPageDown):
		step = +1
	}

	// footer
	ColorOptions.Update(true)
	s.nav.Update(true)
	if s.nav.Clicked >= 0 {
		switch s.nav.Options[s.nav.Clicked] {
		case NavPrev:
			step = -1
		case NavNext:
			step = +1
		case NavReset:
			page.Panels[page.focus].Reset()
		case NavBack:
			page.Unfocus()
		}
	}
	if step != 0 {
		if page.HasFocusedPanel() {
			page.changePanel(step)
		} else {
			s.changePage(step)
		}
	}

	// unfocus panel if clicking on the background
	x, y := ebiten.CursorPosition()
	cursor := shapes.PtF32(x, y)
	onFooter := ptInArea(cursor, s.footerColorsArea) || ptInArea(cursor, s.footerNavArea)
	if page.HasFocusedPanel() && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !onFooter &&
		!ptInArea(cursor, page.Panels[page.focus].area) {
		page.Unfocus()
	}
	if err := s.Pages[s.index].Update(); err != nil {
		return err
	}

	// update cursor shape
	if s.Pages[s.index].Pointing || ColorOptions.Pointing || s.nav.Pointing {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	} else {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	}

	s.refreshNav() // after any focus change, so the next draw matches
	return nil
}

// navigation button labels
const (
	NavPrev  = "  Prev  "
	NavNext  = "  Next  "
	NavReset = "Reset"
	NavBack  = "Back"
)

func (s *Showcase) changePage(delta int) {
	s.Pages[s.index].Reset()
	s.index = wrapIndex(s.index+delta, len(s.Pages))
}

// refreshNav rebuilds the navigation buttons if a panel was opened or closed
func (s *Showcase) refreshNav() {
	focused := s.Pages[s.index].HasFocusedPanel()
	if focused != s.navForPanel {
		s.nav, s.navForPanel = newNav(focused), focused
	}
}

func newNav(forPanel bool) Parameter {
	nav := NewOptions("", false, NavPrev, NavNext)
	if forPanel {
		nav = NewOptions("", false, NavReset, NavBack, NavPrev, NavNext)
	}
	nav.Momentary, nav.AlignRight = true, true
	return nav
}

func (s *Showcase) Draw(canvas *ebiten.Image) {
	const TitlePanelsRatio = 0.115
	const FooterRatio = 0.077
	subCanvas, region := s.getCanvasRegion(canvas)
	subCanvas.Fill(ColorBackground)

	headerRegion, panelsRegion, footerRegion := region, region, region
	height := region[1].Y - region[0].Y
	headerRegion[1].Y = headerRegion[0].Y + height*TitlePanelsRatio
	footerRegion[0].Y = footerRegion[1].Y - height*FooterRatio
	panelsRegion[0].Y = headerRegion[1].Y
	panelsRegion[1].Y = footerRegion[0].Y

	s.drawHeader(subCanvas, headerRegion, height, areaSize(panelsRegion).Y*PanelGap*0.5)
	s.Pages[s.index].DrawPanels(subCanvas, panelsRegion, s.Renderer)
	s.drawFooter(subCanvas, footerRegion, panelsRegion)
}

// draws the color selector and the nav buttons
func (s *Showcase) drawFooter(target *ebiten.Image, area, panelsArea [2]shapes.PointF32) {
	gap, panelSize := panelGrid(panelsArea)
	s.footerColorsArea[0] = shapes.PtF32(area[0].X+gap, area[0].Y+gap/2)
	s.footerColorsArea[1] = shapes.PtF32(s.footerColorsArea[0].X+panelSize.X*2+gap, area[1].Y-gap)
	s.footerNavArea[0] = shapes.PtF32(s.footerColorsArea[1].X+gap, s.footerColorsArea[0].Y)
	s.footerNavArea[1] = shapes.PtF32(s.footerNavArea[0].X+panelSize.X*2+gap, s.footerColorsArea[1].Y)
	s.drawFooterBox(target, s.footerColorsArea, panelSize, &ColorOptions)
	s.drawFooterBox(target, s.footerNavArea, panelSize, &s.nav)
}

func (s *Showcase) drawFooterBox(target *ebiten.Image, box [2]shapes.PointF32, panelSize shapes.PointF32, param *Parameter) {
	const RowHeight = 0.72 // relative to the container height

	boxSize := areaSize(box)
	s.Renderer.SetColor(ColorPanel)
	rounding := fluidScale(panelSize.Y, 75, 5, 0.75) // same as panels
	s.Renderer.FillRect(target, box[0].X, box[0].Y, boxSize.X, boxSize.Y, -rounding)

	margin := fluidScale(panelSize.Y, 100, 8, 0.5) // same as panels
	rowHeight := boxSize.Y * RowHeight
	rowY := box[0].Y + (boxSize.Y-rowHeight)/2
	rowArea := [2]shapes.PointF32{
		shapes.PtF32(box[0].X+margin, rowY),
		shapes.PtF32(box[1].X-margin, rowY+rowHeight),
	}
	param.Draw(target, rowArea, s.Renderer)
}

// text sizes are relative to the screen height
func (s *Showcase) drawHeader(target *ebiten.Image, area [2]shapes.PointF32, screenHeight, yOffset float32) {
	const TitleScale = 0.0444
	const TitleInterspacing = 0.0067
	const InfoScale = 0.0227
	const Margin = 0.0133

	size := area[1].Sub(area[0])
	margin := screenHeight * Margin

	infoRight, infoLeft := InfoRightUnfocused, InfoLeftUnfocused
	if s.Pages[s.index].HasFocusedPanel() {
		infoRight, infoLeft = InfoRightFocused, InfoLeftFocused
	}

	// left info
	s.Renderer.SetColorF32A(ColorMutedText)
	txtOpts := shapes.TextOpts(shapes.Font().ScaleOf(screenHeight*InfoScale), shapes.TopLeft)
	txtOpts.Align = shapes.TopLeft.Snap(shapes.CapLine)
	s.Renderer.Text(target, infoLeft, area[0].X+margin, area[0].Y+margin, txtOpts)

	// right info
	txtOpts.Align = shapes.TopRight.Snap(shapes.CapLine)
	s.Renderer.Text(target, infoRight, area[1].X-margin, area[0].Y+margin, txtOpts)

	// center title and info
	titleOpts := shapes.TextOpts(shapes.Font().ScaleOf(screenHeight*TitleScale), shapes.TopCenter)
	title := s.Pages[s.index].Title
	_, titleHeight := s.Renderer.TextSize(title, titleOpts)
	_, subHeight := s.Renderer.TextSize(InfoCenter, txtOpts)
	comboHeight := titleHeight + subHeight + screenHeight*TitleInterspacing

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

	Pointing bool // whether the cursor was over something clickable on the last update
}

func (p *Page) Reset() {
	p.focus = -1
	for i := range p.Panels {
		p.Panels[i].Reset()
	}
}

func (p *Page) HasFocusedPanel() bool { return p.focus >= 0 }
func (p *Page) Unfocus()              { p.focus = -1 }

func (p *Page) changePanel(delta int) {
	p.focus = wrapIndex(p.focus+delta, len(p.Panels))
}

func (p *Page) Update() error {
	escape := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	back := escape || inpututil.IsKeyJustPressed(ebiten.KeyBackspace)

	showPointer := false
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if p.HasFocusedPanel() {
		focusPanel := &p.Panels[p.focus]
		focusPanel.Update(true)
		if back {
			p.Unfocus()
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

	p.Pointing = showPointer
	return nil
}

// panelGrid returns the gap between panels and the size of each panel in the
// 4x3 grid that fills the given area. The footer goes right below the grid, so
// the area has no gap at the bottom.
func panelGrid(area [2]shapes.PointF32) (gap float32, panelSize shapes.PointF32) {
	size := areaSize(area)
	gap = size.Y * PanelGap
	return gap, shapes.PtF32((size.X-5.0*gap)/4.0, (size.Y-3.0*gap)/3.0)
}

func (p *Page) DrawPanels(target *ebiten.Image, area [2]shapes.PointF32, renderer *shapes.Renderer) {
	itsp, panelSize := panelGrid(area)
	offset := shapes.PtF32(itsp, itsp)
	if p.HasFocusedPanel() {
		p.Panels[p.focus].SetArea([2]shapes.PointF32{area[0].Add(offset), area[1].AddXY(-itsp, 0)})
		p.Panels[p.focus].Draw(target, renderer, true)
	} else {
		panelDelta := panelSize.Add(offset)
		baseCoords := area[0].Add(offset)
		for i := range p.Panels {
			cell := shapes.PtF32(i%4, i/4)
			coords := baseCoords.Add(panelDelta.Mul(cell))
			p.Panels[i].SetArea([2]shapes.PointF32{coords, coords.Add(panelSize)})
			p.Panels[i].Draw(target, renderer, false)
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

	liveParams   []*Parameter
	livePoints   []shapes.PointF32
	ctxPoints    []shapes.PointF32 // livePoints in absolute coordinates, for RenderContext
	numParamRows int
	area         [2]shapes.PointF32 // origin, end
	effectArea   [2]shapes.PointF32
	draggedPoint int // index of the point being dragged, or -1

	Hovered  bool
	Pointing bool // whether the cursor was over draggable points on the last update
}

func (p *Panel) Reset() {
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
	p.draggedPoint = -1
}

func (p *Panel) SetArea(area [2]shapes.PointF32) {
	p.area = area // origin, end
}

func (p *Panel) Update(foreground bool) {
	for _, param := range p.liveParams {
		param.Update(foreground)
	}

	x, y := ebiten.CursorPosition()
	cursor := shapes.PtF32(x, y)
	p.Hovered = ptInArea(cursor, p.area)

	p.Pointing = false
	if !foreground || len(p.livePoints) == 0 {
		p.draggedPoint = -1
		return
	}

	closest, closestDist := p.closestPoint(cursor)
	switch {
	case !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft):
		p.draggedPoint = -1
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && ptInArea(cursor, p.effectArea):
		// only presses that start over the effect area can drag points
		p.draggedPoint = closest
	}
	p.Pointing = closestDist <= handleRadius(p.effectArea)*1.666 || p.draggedPoint >= 0
	if p.draggedPoint >= 0 {
		rel := cursor.Sub(p.effectArea[0]).Div(areaSize(p.effectArea))
		p.livePoints[p.draggedPoint] = shapes.PtF32(min(max(rel.X, 0), 1), min(max(rel.Y, 0), 1))
	}
}

func (p *Panel) closestPoint(pt shapes.PointF32) (closestIndex int, pixelsDist float32) {
	size := areaSize(p.effectArea)
	closest, closestDist := 0, float32(math.MaxFloat32)
	for i, rel := range p.livePoints {
		dist := p.effectArea[0].Add(rel.Mul(size)).Sub(pt).Length()
		if dist < closestDist {
			closest, closestDist = i, dist
		}
	}
	return closest, closestDist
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

func (p *Panel) Draw(target *ebiten.Image, renderer *shapes.Renderer, foreground bool) {
	const HighlightRadius = 0.225

	// surface
	size := areaSize(p.area)
	rounding := fluidScale(size.Y, 100, 5, 0.7)
	if p.Hovered && !foreground {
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
	if foreground {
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
		Foreground: foreground,
	}
	p.Renderer(target, ctx)

	// title
	p.drawTitle(target, renderer, titleArea)

	// params
	if foreground {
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

// ---- render helpers ----
// Colors and handles shared by the render functions.

var clrSet = [][4][4]float32{
	{{0.85, 0.6, 1.0, 1.0}, {0.955, 0.88, 1.0, 1.0}, {1.0, 1.0, 1.0, 1.0}, {0.895, 0.72, 1.0, 1.0}},  // Theme
	{{1.0, 1.0, 1.0, 1.0}, {1.0, 1.0, 1.0, 1.0}, {1.0, 1.0, 1.0, 1.0}, {1.0, 1.0, 1.0, 1.0}},         // White
	{{0.15, 0.15, 0.15, 0.15}, {1.0, 1.0, 1.0, 1.0}, {1.0, 1.0, 1.0, 1.0}, {0.15, 0.15, 0.15, 0.15}}, // Alpha
	{{1.0, 0.83, 0.5, 1.0}, {0.5, 1.0, 1.0, 1.0}, {0.45, 0.68, 0.9, 1.0}, {1.0, 0.7, 0.95, 1.0}},     // Pastel
	{{1.0, 0.0, 1.0, 1.0}, {0.25, 0.75, 0.75, 1.0}, {0.25, 1.0, 0.0, 1.0}, {1.0, 0.25, 0.25, 1.0}},   // Vivid
	{{0.2, 0.72, 0.68, 1.0}, {0.78, 0.9, 0.38, 1.0}, {0.2, 0.72, 0.68, 1.0}, {0.78, 0.9, 0.38, 1.0}}, // Fresh
	{{1.0, 0.45, 0.35, 1.0}, {1.0, 0.82, 0.3, 1.0}, {0.12, 0.18, 0.5, 1.0}, {0.12, 0.18, 0.5, 1.0}},  // Dusk
}

// applyColorSet sets the vertex colors selected on ColorOptions
func applyColorSet(ctx RenderContext) {
	for index, on := range ColorOptions.OptionsOn {
		if on && index < len(clrSet) {
			setVertexColors(ctx.Renderer, clrSet[index])
			return
		}
	}
	ctx.Renderer.SetColorF32A([4]float32{1, 1, 1, 1})
}

func setVertexColors(renderer *shapes.Renderer, clrs [4][4]float32) {
	for v, clr := range clrs {
		renderer.SetColorF32A(clr, v)
	}
}

func handleRadius(effectArea [2]shapes.PointF32) float32 {
	return areaSize(effectArea).Y * 0.02
}

// draw translucent white rings on panel points if Handles param is active
func drawHandles(target *ebiten.Image, ctx RenderContext) {
	if !ctx.Foreground || !ctx.GetParam("Handles").IsOn("Show") {
		return
	}
	radius := handleRadius(ctx.Area)
	ctx.Renderer.SetColor(ColorPanel)
	ctx.Renderer.ScaleAlphaBy(0.5)
	for _, pt := range ctx.Points { // contrast blur
		ctx.Renderer.StrokeCircleSoft(target, pt.X, pt.Y, radius, radius*0.5, radius)
	}
	ctx.Renderer.SetColorF32(0.7, 0.7, 0.7, 0.7) // semitransparent white
	for _, pt := range ctx.Points {
		ctx.Renderer.StrokeCircle(target, pt.X, pt.Y, radius, radius*0.5)
	}
}

// ---- misc helpers ----
// PointF32 is used for element positions, areas and layouting. This section
// contains a few helpers for common operations.

// wrapIndex brings index back into [0, n), wrapping around at both ends
func wrapIndex(index, n int) int {
	return ((index % n) + n) % n
}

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
