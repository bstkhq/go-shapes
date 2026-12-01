package main

// Based on the original implementation by mcuadros on 7bbef1b607a53790e6bf8b2b350f54de6a4e57db

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"slices"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const ScreenWidth, ScreenHeight = 1408, 896
const PanelGap = 0.03

const (
	InfoCenter         = "< Page %d/%d >"
	InfoLeftUnfocused  = "Use right/left arrows to navigate pages\nClick on panels to play with parameters"
	InfoLeftFocused    = "Click and drag to adjust parameters\nRight-click and drag to automate sliders\n\nPress [BACKSPACE] to go back"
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

func (s *Showcase) Update() error {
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

	hovering := false
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if p.HasFocusedPanel() {
		p.Panels[p.focus].Update(true)
		if back || (click && !p.Panels[p.focus].Hovered) {
			p.focus = -1
		}
	} else {
		for i := range p.Panels {
			p.Panels[i].Update(false)
			if p.Panels[i].Hovered {
				hovering = true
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

	if hovering {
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

type Panel struct {
	Title      string
	Renderer   func(*ebiten.Image, RenderContext)
	Parameters []Parameter

	liveParams []*Parameter
	foreground bool
	area       [2]shapes.PointF32 // origin, end

	Hovered bool
}

func (p *Panel) Reset() {
	p.foreground = false
	p.liveParams = p.liveParams[:0]
	for i := range p.Parameters {
		param := p.Parameters[i].Clone()
		p.liveParams = append(p.liveParams, &param)
	}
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
	p.Hovered = ptInArea(shapes.PtF32(x, y), p.area)
}

type RenderContext struct {
	Area       [2]shapes.PointF32 // origin, end
	Renderer   *shapes.Renderer
	Parameters []*Parameter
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
	const ParamsRatio = 0.4
	const ParamsInterspacing = 0.02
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
	paramsHeight := float32(len(p.Parameters))*(paramHeight+paramGap) - paramGap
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

	// effect
	ctx := RenderContext{
		Area:       effectArea,
		Renderer:   renderer,
		Parameters: p.liveParams,
	}
	p.Renderer(target, ctx)

	// title
	p.drawTitle(target, renderer, titleArea)

	// params
	if p.foreground {
		paramArea := paramsArea
		paramArea[1].Y = paramArea[0].Y + paramHeight
		for _, param := range p.liveParams {
			param.Draw(target, paramArea, renderer)
			paramArea[0].Y = paramArea[1].Y + paramGap
			paramArea[1].Y = paramArea[0].Y + paramHeight
		}
	}
}

func (p *Panel) drawTitle(target *ebiten.Image, renderer *shapes.Renderer, titleArea [2]shapes.PointF32) {
	renderer.SetColorF32A(ColorText)
	scale := shapes.Font().ScaleOf(areaSize(titleArea).Y * 1.15)
	opts := shapes.TextOpts(scale, shapes.CenterLeft)
	renderer.Text(target, p.Title, titleArea[0].X, titleArea[0].Y+areaSize(titleArea).Y/2, opts)
}

type Parameter struct {
	Name string
	Hint string

	Value   float64 // not including animation
	Current float64 // including animation
	Anim    float64
	Osc     float64 // 0...2*math.Pi

	Fmt func(float64) string
	Min float64
	Max float64

	OptionsOn []bool
	Options   []string
	MultiOpt  bool

	area    [2]shapes.PointF32
	hovered bool
}

func NewOptions(name, hint string, multi bool, opts ...string) Parameter {
	return Parameter{Name: name, Hint: hint, MultiOpt: multi, Options: opts, OptionsOn: make([]bool, len(opts))}
}

func NewSlider(name, hint string, min, max float64, fmt func(float64) string) Parameter {
	return Parameter{Name: name, Hint: hint, Min: min, Max: max, Fmt: fmt}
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

func (p *Parameter) CurrentRate() float64 {
	return (p.Current - p.Min) / (p.Max - p.Min)
}

func (p *Parameter) ValueRate() float64 {
	return (p.Value - p.Min) / (p.Max - p.Min)
}

func (p *Parameter) Update(foreground bool) {
	if p.Anim > 0 {
		p.Osc += 0.01
		p.Osc = math.Mod(p.Osc, 2*math.Pi)
		animRange := (p.Max - p.Min) * 0.5
		p.Current = p.Value + math.Sin(p.Osc)*p.Anim*animRange
		p.Current = min(max(p.Current, p.Min), p.Max)
	} else {
		p.Current = p.Value
	}

	if !foreground || p.area[0] == p.area[1] {
		return
	}

	x, y := ebiten.CursorPosition()
	cursor := shapes.PtF32(x, y)
	p.hovered = ptInArea(cursor, p.area)
	// ...
	coordsInArea(cursor, p.area)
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
	tw, _ := renderer.TextSize(p.Name, textOpts)

	textOpts.Scale *= 0.9
	x := p.area[0].X + max(tw+size.X*0.01, size.X*0.12)
	rounding := size.Y * 0.1
	for i, opt := range p.Options {
		if p.OptionsOn[i] {
			renderer.SetColorF32A(ColorOptionOn)
		} else {
			renderer.SetColorF32A(ColorOptionOff)
		}
		optWidth, _ := renderer.TextSize(opt, textOpts)
		optHalfPad := size.Y * 0.3
		optWidth += optHalfPad * 2.0
		renderer.FillRect(target, x, p.area[0].Y+rounding, optWidth, size.Y-rounding*2, -rounding)

		if p.OptionsOn[i] {
			renderer.SetColorF32A(ColorText)
		} else {
			renderer.SetColorF32A(ColorTextMuted)
		}
		renderer.Text(target, opt, x+optHalfPad, tcy, textOpts)
		x += optWidth + optHalfPad
	}

	if p.hovered {
		//renderer.Text(target, p.Hint, )
	}
}

func (p *Parameter) drawSlider(target *ebiten.Image, renderer *shapes.Renderer) {
	size := areaSize(p.area)
	renderer.SetColorF32A(ColorText)
	textOpts, tx, tcy := p.textOpts()
	renderer.Text(target, p.Name, tx, tcy, textOpts)

	renderer.SetColorF32A(ColorTextMuted)
	tw, _ := renderer.TextSize(p.Name, textOpts)
	lo, lf := p.area[0].AddXY(max(tw+size.X*0.01, size.X*0.12), size.Y*0.5), p.area[1].AddXY(-size.X*0.06, -size.Y*0.5)
	renderer.StrokeLine(target, lo, lf, size.Y*0.2)
	lrange := lf.X - lo.X

	if p.Anim > 0 {
		renderer.SetColorF32A(ColorOptionOn)
		renderer.ScaleAlphaBy(0.333)
		valueRate := p.ValueRate()
		animOX := lrange * float32(max(valueRate-p.Anim*0.5, 0))
		animFX := lrange * float32(min(valueRate+p.Anim*0.5, 1))
		renderer.StrokeLine(target, lo.AddXY(animOX, 0), lo.AddXY(animFX, 0), size.Y*0.2)
	}

	offX := lo.X + lrange*float32(p.CurrentRate())
	onX := lo.X + lrange*float32(p.ValueRate())
	renderer.SetColorF32(0, 0, 0, 1.0)
	renderer.FillCircleSoft(target, offX, lo.Y+size.Y*0.04, size.Y*0.18, size.Y*0.13)
	renderer.FillCircleSoft(target, onX, lo.Y+size.Y*0.05, size.Y*0.3, size.Y*0.25)
	renderer.SetColorF32A(ColorOptionOn)
	renderer.FillCircle(target, offX, lo.Y, size.Y*0.2)
	renderer.FillCircle(target, onX, lo.Y, size.Y*0.333)

	if p.hovered {
		//renderer.Text(target, p.Hint, )
	}
}

func (p *Parameter) textOpts() (opts shapes.TextOptions, left, yCenter float32) {
	size := areaSize(p.area)
	textOpts := shapes.TextOpts(max(shapes.Font().ScaleOf(size.Y*1.0), 0.25), shapes.CenterLeft)
	return textOpts, p.area[0].X, areaCenter(p.area).Y
}

func fmtParamPercent(v float64) string {
	return fmt.Sprintf("%.2f", v*100)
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
		NewOptions("Flags", "", true, shapes.ColorAABB.String()),
		NewSlider("Value", "", 0.0, 1.0, nil),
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
