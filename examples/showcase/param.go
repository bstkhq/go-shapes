package main

import (
	"math"
	"math/bits"
	"slices"

	"github.com/bstkhq/go-shapes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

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
