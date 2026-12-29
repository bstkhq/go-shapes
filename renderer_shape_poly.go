package shapes

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// this file contains Fill* and Stroke* functions for basic polygons:
// rectangles, triangles, quads, hexagons, ... for circular shapes,
// see renderer_shape_circ.go instead

// NewFilledRect returns a new image filled with the renderer's current color.
func (r *Renderer) NewFilledRect(width, height int) *ebiten.Image {
	img := ebiten.NewImage(width, height)
	r.internalFillIntRect(img, 0, 0, width, height)
	return img
}

// FillIntRect is the [image.Rectangle]-compatible equivalent of
// [Renderer.FillRect]().
//
// For rectangle creation, consider [image.Rect]() and [RectWithSize]().
func (r *Renderer) FillIntRect(target *ebiten.Image, rect image.Rectangle, rounding float32) {
	if rounding == 0 {
		r.internalFillIntRect(target, rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy())
	} else {
		r.FillRect(target, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), rounding)
	}
}

func (r *Renderer) internalFillIntRect(target *ebiten.Image, ox, oy, w, h int) {
	if w == 0 || h == 0 {
		return
	}
	ox, oy, w, h = normalizeRect(ox, oy, w, h)
	r.setDstRectCoords(float32(ox), float32(oy), float32(ox+w), float32(oy+h))
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderDefault.Load(), &r.opts)
}

// FillRect draws a filled rectangle with the given properties. Rounding can be
// zero, positive for outwards rounding, or negative for inwards rounding.
//
// If you need shadows for rects or capsules drawn with this method, consider
// [Renderer.FillRectSoft]().
func (r *Renderer) FillRect(target *ebiten.Image, ox, oy, w, h, rounding float32) {
	ox, oy, w, h = normalizeRect(ox, oy, w, h)
	hmargin, vmargin := float32(0.0), float32(0.0)
	if rounding > 0 {
		hmargin = rounding
		vmargin = hmargin
	} else if rounding < 0 {
		var visible bool
		hmargin, vmargin, visible = rectSDFMargins(w, h, -rounding, 0)
		if !visible {
			return
		}
	}

	r.setFlatCustomVAs01(w, h)
	r.opts.Uniforms["Rounding"] = rounding
	margins := MarginsHV(hmargin, vmargin)
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	r.DrawRectShader(target, ox, oy, w, h, margins, RegionExact, shaderRect.Load())
	clear(r.opts.Uniforms)
}

// FillRect4R is like [Renderer.FillRect](), but allows setting the rounding of
// each corner individually.
//
// The largest positive rounding expands all four sides by that amount.
func (r *Renderer) FillRect4R(target *ebiten.Image, ox, oy, w, h float32, corners Corners) {
	ox, oy, w, h = normalizeRect(ox, oy, w, h)

	outset := max(0, corners.TL, corners.TR, corners.BR, corners.BL)
	ox, oy = ox-outset, oy-outset
	w, h = w+2*outset, h+2*outset

	inTL, inTR, inBR, inBL := abs(corners.TL), abs(corners.TR), abs(corners.BR), abs(corners.BL)
	margins, visible := rect4RSDFMargins(w, h, inTL, inTR, inBR, inBL)
	if !visible {
		return
	}
	r.setFlatCustomVAs01(w, h)
	r.opts.Uniforms["Roundings"] = [4]float32{inTL, inTR, inBR, inBL}
	r.DrawRectShader(target, ox, oy, w, h, margins, RegionExact, shaderRect4R.Load())
	clear(r.opts.Uniforms)
}

// FillRectSoft draws a rect like [Renderer.FillRect]() but with a soft edge.
// This is ideal for rect shadows in UIs and avoiding the more expensive
// raster-based blurs.
//
// Rounding can be zero, positive for outwards rounding, or negative for inwards
// rounding. When positive, the soft radius extends [-softEdge, +softEdge]
// around the boundary, closely approximating a gaussian blur. When negative,
// the softening extends inwards [-softEdge, 0].
func (r *Renderer) FillRectSoft(target *ebiten.Image, ox, oy, w, h, rounding, softEdge float32) {
	ox, oy, w, h = normalizeRect(ox, oy, w, h)

	// always make rounding negative (inwards)
	if rounding > 0 {
		r2 := rounding + rounding
		w, h = w+r2, h+r2
		ox -= rounding
		oy -= rounding
		rounding = -rounding
	}

	support := max(softEdge, 0)
	var shader *ebiten.Shader
	regionMode := RegionExact
	if softEdge > 0 {
		// A distance-based blur needs extra corner rounding to approximate the
		// two-dimensional gaussian convolution. A sharp corner needs about 5/8
		// of the soft edge; the adjustment decays as existing rounding increases.
		inRounding := -rounding
		denom := float32(math.Hypot(float64(softEdge), float64(inRounding*4)))
		rounding -= 0.625 * softEdge * softEdge / denom
		shader = shaderRectSoftBlur.Load()
		regionMode = RegionExpanded
	} else {
		softEdge = -softEdge
		shader = shaderRectSoftIn.Load()
	}
	hmargin, vmargin, visible := rectSDFMargins(w, h, -rounding, support)
	if !visible {
		return
	}

	r.setFlatCustomVAs01(w, h)
	r.opts.Uniforms["InRounding"] = -rounding
	r.opts.Uniforms["BlurRadius"] = softEdge
	r.DrawRectShader(target, ox, oy, w, h, MarginsHV(hmargin, vmargin), regionMode, shader)
	clear(r.opts.Uniforms)
}

// StrokeLine draws a smooth line between the given two points, with rounded
// ends.
//
// Supported flags: [AABB], [ColorAABB].
func (r *Renderer) StrokeLine(target *ebiten.Image, origin, end PointF32, thickness float32, flags ...Flag) {
	if thickness == 0 {
		return
	}
	if thickness < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, thickness)
		return
	}

	bounding, colorMode := r.readOptInFlagPair(AABB, ColorAABB, flags...)
	if bounding == AABB {
		r.strokeAABBLine(target, shaderLine.Load(), origin, end, thickness, 0)
	} else {
		r.strokeHullLine(target, shaderLine.Load(), origin, end, thickness, 0, colorMode)
	}
}

// StrokeLineSoft draws a line like [Renderer.StrokeLine]() but with a soft
// edge.
//
// When positive, the soft radius extends [-softEdge, +softEdge] around the
// boundary, approximating a gaussian blur. When negative, the softening extends
// inwards [-softEdge, 0].
//
// Supported flags: [AABB], [ColorAABB].
func (r *Renderer) StrokeLineSoft(target *ebiten.Image, origin, end PointF32, thickness float32, softEdge float32, flags ...Flag) {
	if thickness == 0 {
		return
	}
	if thickness < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, thickness)
		return
	}

	var shader *ebiten.Shader
	if softEdge < 0 {
		shader = shaderLineSoftIn.Load()
	} else {
		shader = shaderLineSoftBlur.Load()
	}

	bounding, colorMode := r.readOptInFlagPair(AABB, ColorAABB, flags...)
	if bounding == AABB {
		r.strokeAABBLine(target, shader, origin, end, thickness, softEdge)
	} else {
		r.strokeHullLine(target, shader, origin, end, thickness, softEdge, colorMode)
	}
}

func (r *Renderer) strokeAABBLine(target *ebiten.Image, shader *ebiten.Shader, origin, end PointF32, thickness, softEdge float32) {
	halfThick := thickness / 2.0
	margin := halfThick + max(0, softEdge)
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	minX, maxX := min(origin.X, end.X)-margin, max(origin.X, end.X)+margin
	minY, maxY := min(origin.Y, end.Y)-margin, max(origin.Y, end.Y)+margin
	if softEdge > 0 {
		minX, maxX = floorF32(minX), ceilF32(maxX)
		minY, maxY = floorF32(minY), ceilF32(maxY)
	}
	r.setDstRectCoords(minX, minY, maxX, maxY)
	r.setSrcOffsets(origin.X, origin.Y)
	r.setFlatCustomVAs(end.X-origin.X, end.Y-origin.Y, thickness, abs(softEdge))
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
}

func (r *Renderer) strokeHullLine(target *ebiten.Image, shader *ebiten.Shader, origin, end PointF32, thickness float32, softEdge float32, colorMode Flag) {
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	quad := lineToQuad(origin, end, thickness+max(0, softEdge*2.0))
	r.vertices[0].DstX, r.vertices[0].DstY = quad[0].X, quad[0].Y
	r.vertices[1].DstX, r.vertices[1].DstY = quad[1].X, quad[1].Y
	r.vertices[2].DstX, r.vertices[2].DstY = quad[2].X, quad[2].Y
	r.vertices[3].DstX, r.vertices[3].DstY = quad[3].X, quad[3].Y

	// apply ColorAABB if requested
	var memo [4][4]float32
	hasMemo := false
	if colorMode == ColorAABB && !r.singleClr {
		memo = r.memorizeColors()
		hasMemo = true
		halfThick := thickness / 2.0
		margin := halfThick + max(0, softEdge)
		minX, maxX := min(origin.X, end.X)-margin, max(origin.X, end.X)+margin
		minY, maxY := min(origin.Y, end.Y)-margin, max(origin.Y, end.Y)+margin
		r.applyTriQuadColors(minX, minY, maxX, maxY, memo)
	}

	// render
	r.setSrcOffsets(origin.X, origin.Y)
	r.setFlatCustomVAs(end.X-origin.X, end.Y-origin.Y, thickness, abs(softEdge))
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)

	if hasMemo {
		r.restoreColors(memo)
	}
}

var rectStrokeIndices = []uint32{
	0, 1, 4,
	4, 1, 5,
	5, 1, 2,
	5, 2, 6,
	6, 2, 3,
	6, 3, 7,
	7, 3, 0,
	0, 4, 7,
}

// StrokeIntRect is the [image.Rectangle]-compatible equivalent of
// [Renderer.StrokeRect]().
//
// For rectangle creation, consider [image.Rect]() and [RectWithSize]().
//
// Supported flags: [ColorIntrinsic] (colors "twist" around the border along
// the direction of the underlying triangles).
func (r *Renderer) StrokeIntRect(target *ebiten.Image, rect image.Rectangle, inThickness, outThickness int, flags ...Flag) {
	ox, oy := rect.Min.X, rect.Min.Y
	w, h := rect.Dx(), rect.Dy()
	ox, oy, w, h = normalizeRect(ox, oy, w, h)

	colorMode := r.readOptInFlag(ColorIntrinsic, flags...)
	if colorMode == noFlag {
		colorMode = ColorAABB
	}
	outThickness = warnZeroNegativeValue(r, outThickness)
	inThickness = warnZeroNegativeValue(r, inThickness)
	if outThickness+inThickness == 0 {
		return
	}

	if outThickness > 0 {
		ox -= outThickness
		oy -= outThickness
		w += outThickness * 2
		h += outThickness * 2
		inThickness += outThickness
	}
	r.strokeIntInnerRect(target, ox, oy, w, h, inThickness, colorMode)
}

func (r *Renderer) strokeIntInnerRect(target *ebiten.Image, ox, oy, w, h, thickness int, colorMode Flag) {
	oox, ooy := float32(ox), float32(oy)
	ofx, ofy := float32(ox+w), float32(oy+h)
	r.setDstRectCoords(oox, ooy, ofx, ofy)

	// add inner points. thick strokes collapse the inner rect into a line or a
	// point at the center, so the triangles never fold over each other
	tx := min(float32(thickness), float32(w)/2)
	ty := min(float32(thickness), float32(h)/2)
	iox, ioy := oox+tx, ooy+ty
	ifx, ify := ofx-tx, ofy-ty
	r.vertices = append(r.vertices,
		ebiten.Vertex{DstX: iox, DstY: ioy},
		ebiten.Vertex{DstX: ifx, DstY: ioy},
		ebiten.Vertex{DstX: ifx, DstY: ify},
		ebiten.Vertex{DstX: iox, DstY: ify},
	)
	if r.singleClr || r.opts.Blend == ebiten.BlendClear {
		for i := range 4 {
			r.vertices[4+i].ColorR = r.vertices[i].ColorR
			r.vertices[4+i].ColorG = r.vertices[i].ColorG
			r.vertices[4+i].ColorB = r.vertices[i].ColorB
			r.vertices[4+i].ColorA = r.vertices[i].ColorA
		}
	} else {
		tl, tr, br, bl := r.vertexColors(0), r.vertexColors(1), r.vertexColors(2), r.vertexColors(3)
		origin, size := PtF32(oox, ooy), PtF32(w, h)
		indexOffset := 0
		if colorMode == ColorIntrinsic {
			indexOffset = 3 // "twist" colors following triangle directions
		}
		for i := range 4 {
			clr := interpTriQuadColor(tl, tr, br, bl, origin, size, PtF32(r.vertices[4+i].DstX, r.vertices[4+i].DstY))
			ci := 4 + (i+indexOffset)%4
			setVertexColor(&r.vertices[ci], clr)
		}
	}

	target.DrawTrianglesShader32(r.vertices[:], rectStrokeIndices[:], shaderDefault.Load(), &r.opts)
	r.vertices = r.vertices[:4]
}

// StrokeRect draws an outline on the given area's boundary, with explicit
// controls for in/out border thickness. Rounding controls the outer edge
// rounding radius (inner radius if negative).
//
// If you have an [image.Rectangle] for the rect, consider
// [Renderer.StrokeIntRect]() instead, or if you need rounding convert with
// [RectPointsF32]().
//
// Supported flags: [AABB], [ColorIntrinsic]. ColorIntrinsic is incompatible
// with AABB, and makes colors "twist" around the border along the direction
// of the underlying triangles.
func (r *Renderer) StrokeRect(target *ebiten.Image, ox, oy, w, h, inThickness, outThickness, rounding float32, flags ...Flag) {
	ox, oy, w, h = normalizeRect(ox, oy, w, h)

	boundingMode, colorMode := r.readOptInFlagPair(AABB, ColorIntrinsic, flags...)
	if boundingMode == noFlag {
		boundingMode = Hull
	}
	outThickness = warnZeroNegativeValue(r, outThickness)
	inThickness = warnZeroNegativeValue(r, inThickness)
	if outThickness+inThickness == 0 {
		return
	}

	if outThickness > 0 {
		ox -= outThickness
		oy -= outThickness
		w += outThickness * 2
		h += outThickness * 2
		inThickness += outThickness
	}
	r.strokeInnerRect(target, ox, oy, w, h, inThickness, rounding, boundingMode, colorMode)
}

func (r *Renderer) strokeInnerRect(target *ebiten.Image, ox, oy, w, h, inThickness, rounding float32, boundingMode, colorMode Flag) {
	if rounding < 0 { // translate from inner stroke radius to outer radius
		rounding = -(rounding - inThickness)
	}

	// rounding is unlimited, so big roundings shrink the shape until it
	// disappears. draw area and corner colors follow this shape too
	hmargin, vmargin, visible := rectSDFMargins(w, h, rounding, 0)
	if !visible {
		return
	}
	r.opts.Uniforms["InnerThickness"] = inThickness
	r.opts.Uniforms["Rounding"] = rounding

	var hole RectF32
	if boundingMode == Hull {
		// approximate an inner hole rect to improve the hull
		holeHalfW, holeHalfH := strokeRectHoleHalfSize(w, h, inThickness, rounding)
		cx, cy := ox+w/2, oy+h/2
		hole = RectF32{Min: PtF32(cx-holeHalfW, cy-holeHalfH), Max: PtF32(cx+holeHalfW, cy+holeHalfH)}
	}
	margins := MarginsHV(hmargin, vmargin)
	r.drawStrokeRect(target, shaderStrokeRect.Load(), ox, oy, w, h, margins, hole, boundingMode, colorMode)
}

// StrokeRect4R is like [Renderer.StrokeRect](), but allows setting the
// rounding of each corner individually.
//
// Supported flags: [AABB], [ColorIntrinsic]. Flags have the same behavior as
// with [Renderer.StrokeRect]().
func (r *Renderer) StrokeRect4R(target *ebiten.Image, ox, oy, w, h, inThickness, outThickness float32, corners Corners, flags ...Flag) {
	ox, oy, w, h = normalizeRect(ox, oy, w, h)

	boundingMode, colorMode := r.readOptInFlagPair(AABB, ColorIntrinsic, flags...)
	if boundingMode == noFlag {
		boundingMode = Hull
	}
	outThickness = warnZeroNegativeValue(r, outThickness)
	inThickness = warnZeroNegativeValue(r, inThickness)
	if outThickness+inThickness == 0 {
		return
	}

	if outThickness > 0 {
		ox -= outThickness
		oy -= outThickness
		w += outThickness * 2
		h += outThickness * 2
		inThickness += outThickness
	}
	roundings := [4]float32{corners.TL, corners.TR, corners.BR, corners.BL}
	r.strokeInnerRect4R(target, ox, oy, w, h, inThickness, roundings, boundingMode, colorMode)
}

func (r *Renderer) strokeInnerRect4R(target *ebiten.Image, ox, oy, w, h, inThickness float32, roundings [4]float32, boundingMode, colorMode Flag) {
	for i, rounding := range roundings {
		if rounding < 0 { // translate from inner stroke radius to outer radius
			roundings[i] = -(rounding - inThickness)
		}
	}

	// like in strokeInnerRect, rounding can make the shape shrink or collapse.
	// this is only the outer hull; later we also cut the inner hole
	margins, visible := rect4RSDFMargins(w, h, roundings[0], roundings[1], roundings[2], roundings[3])
	if !visible {
		return
	}
	r.opts.Uniforms["InnerThickness"] = inThickness
	r.opts.Uniforms["Roundings"] = roundings

	hole := RectF32{}
	if boundingMode == Hull {
		// approximate an inner hole rect to improve the hull
		hole = strokeRect4RHole(w, h, inThickness, roundings, margins).ShiftXY(ox+w/2, oy+h/2)
	}
	r.drawStrokeRect(target, shaderStrokeRect4R.Load(), ox, oy, w, h, margins, hole, boundingMode, colorMode)
}

// drawStrokeRect draws the outline for [Renderer.StrokeRect]() and
// [Renderer.StrokeRect4R](), once the shader uniforms are set.
func (r *Renderer) drawStrokeRect(target *ebiten.Image, shader *ebiten.Shader, ox, oy, w, h float32, margins Margins, hole RectF32, boundingMode, colorMode Flag) {
	// Notes on bounding, measured on a desktop GPU (RTX 4060 Ti):
	//  - The hull skips the empty center, but needs more vertices than AABB.
	//    For small and medium rects, that extra cost outweighs the skipped
	//    pixels: AABB was faster up to around 300x250 (~75k pixels per rect).
	//    Above that the hull wins by a lot (up to 6x for large rects), which
	//    is why it's the default. Weaker GPUs should move that point down.
	//  - Cutting the corners of the hole (an octagon instead of a rectangle)
	//    was also tested. It processes 10-33% fewer pixels, but the extra
	//    vertices made it slower except for many big, very rounded rects.
	if boundingMode == Hull {
		vx, vy := ox-margins.Left, oy-margins.Top
		vw, vh := w+margins.Left+margins.Right, h+margins.Top+margins.Bottom
		r.setDstRectCoords(vx, vy, vx+vw, vy+vh)
		r.vertices = append(r.vertices,
			ebiten.Vertex{DstX: hole.Min.X, DstY: hole.Min.Y},
			ebiten.Vertex{DstX: hole.Max.X, DstY: hole.Min.Y},
			ebiten.Vertex{DstX: hole.Max.X, DstY: hole.Max.Y},
			ebiten.Vertex{DstX: hole.Min.X, DstY: hole.Max.Y},
		)

		if r.singleClr || r.opts.Blend == ebiten.BlendClear {
			r.applySingleColor(r.vertexColors(0))
		} else {
			indexOffset := 0
			if colorMode == ColorIntrinsic {
				indexOffset = 3 // "twist" colors following triangle directions
			}
			tl, tr, br, bl := r.vertexColors(0), r.vertexColors(1), r.vertexColors(2), r.vertexColors(3)
			origin, size := PtF32(vx, vy), PtF32(vw, vh)
			for i := range 4 {
				clr := interpTriQuadColor(tl, tr, br, bl, origin, size, PtF32(r.vertices[4+i].DstX, r.vertices[4+i].DstY))
				setVertexColor(&r.vertices[4+(i+indexOffset)%4], clr)
			}
		}

		r.setSrcOffsets(ox, oy)
		r.setFlatCustomVAs01(w, h)
		target.DrawTrianglesShader32(r.vertices[:], rectStrokeIndices[:], shader, &r.opts)
		r.vertices = r.vertices[:4]
	} else { // assume AABB
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		r.setFlatCustomVAs01(w, h)
		// No ceil needed: the analytical shader reaches zero at the boundary, so
		// every pixel center with non-zero output is inside it.
		r.DrawRectShader(target, ox, oy, w, h, margins, RegionExact, shader)
	}
	clear(r.opts.Uniforms)
}

// strokeRectHoleHalfSize returns the half width and half height of the
// rectangle at the center of a stroked rect that can be skipped when drawing,
// as the stroke leaves it empty. It returns zero if there's nothing to skip.
//
// Finding the biggest hole is expensive, so we use a cheap approximation that
// can be slightly smaller (see TestStrokeRectHoleHalfSize for the error). It
// changes smoothly with the inputs, which avoids color jumps on animations.
func strokeRectHoleHalfSize(w, h, inThickness, outRadius float32) (halfW, halfH float32) {
	if 2*inThickness >= min(w, h) {
		return 0, 0 // the stroke fills the whole rect
	}

	x, y := strokeRectHoleCorner(w, h, inThickness, outRadius)
	return max(x, 0), max(y, 0)
}

// strokeRectHoleCorner is a helper for strokeRect* functions that computes
// the half width and half height of a hole for a rect with the given size and
// outRadius on all corners. The half sizes can be negative when the corner
// curves overlap.
func strokeRectHoleCorner(w, h, inThickness, outRadius float32) (holeHalfWidth, holeHalfHeight float32) {
	// radius and center of the corner curves, relative to the rect center.
	// outRadius is unlimited, so the curves can overlap and collapse the shape
	radius := max(outRadius-inThickness, 0)
	curveX := w/2.0 - inThickness - radius
	curveY := h/2.0 - inThickness - radius
	if radius == 0 {
		return curveX, curveY // sharp corners, the empty area is a rectangle
	}

	// direction from the curve center to the point the hole will touch
	dirX, dirY := curveY+math.Sqrt2*radius, curveX+math.Sqrt2*radius
	scale := radius / float32(math.Sqrt(float64(dirX*dirX+dirY*dirY)))
	return curveX + dirX*scale, curveY + dirY*scale
}

// strokeRect4RHole computes the rectangular area inside a stroked rect with
// independent roundings that we can skip when drawing. This is the multiple
// roundings version of [strokeRectHoleHalfSize], and unlike there, the hole is
// not necessarily centered on the original rectangle. The result is relative to
// the rect center.
//
// If the hole edges end up crossing, both collapse to their midpoint. If the
// stroke covers the whole rect, the hole collapses to the center of the visible
// area given by margins.
func strokeRect4RHole(w, h, inThickness float32, roundings [4]float32, margins Margins) RectF32 {
	visible := RectF32{
		Min: PtF32(-w/2-margins.Left, -h/2-margins.Top),
		Max: PtF32(w/2+margins.Right, h/2+margins.Bottom),
	}
	if 2*inThickness >= min(w, h) {
		center := visible.Center()
		return RectF32{Min: center, Max: center} // the stroke fills the whole rect
	}

	tlX, tlY := strokeRectHoleCorner(w, h, inThickness, roundings[0])
	trX, trY := strokeRectHoleCorner(w, h, inThickness, roundings[1])
	brX, brY := strokeRectHoleCorner(w, h, inThickness, roundings[2])
	blX, blY := strokeRectHoleCorner(w, h, inThickness, roundings[3])
	hole := RectF32{Min: PtF32(-min(tlX, blX), -min(tlY, trY)), Max: PtF32(min(trX, brX), min(blY, brY))}

	// sanitize edges if they cross each other (fall back to the midpoint)
	if hole.Min.X > hole.Max.X {
		hole.Min.X = (hole.Min.X + hole.Max.X) / 2
		hole.Max.X = hole.Min.X
	}
	if hole.Min.Y > hole.Max.Y {
		hole.Min.Y = (hole.Min.Y + hole.Max.Y) / 2
		hole.Max.Y = hole.Min.Y
	}
	// big roundings can shrink the visible area more than strokeRectHoleCorner
	// accounts for. keep the hole inside it, or the triangles would overlap
	hole.Min.X, hole.Max.X = clamp(hole.Min.X, visible.Min.X, visible.Max.X), clamp(hole.Max.X, visible.Min.X, visible.Max.X)
	hole.Min.Y, hole.Max.Y = clamp(hole.Min.Y, visible.Min.Y, visible.Max.Y), clamp(hole.Max.Y, visible.Min.Y, visible.Max.Y)
	return hole
}

// FillTriangle draws a smooth filled triangle using the given vertices and an
// optional rounding factor.
//
// Rounding can be positive for outwards rounding, or negative for inwards
// rounding. Notice that inwards rounding requires non-trivial CPU
// precalculations.
//
// Supported flags: [AABB], [ColorAABB]. AABB always uses ColorAABB. For the
// default hull bounds, ColorAABB can't match rect colors very well and should
// only be used for artistic purposes, not expecting behavior parity with AABB.
func (r *Renderer) FillTriangle(target *ebiten.Image, points [3]PointF32, rounding float32, flags ...Flag) {
	bounding, colorMode := r.readOptInFlagPair(AABB, ColorAABB, flags...)
	r.drawTriangle(target, points, 0.0, rounding, bounding, colorMode)
}

// StrokeTriangle draws an unfilled triangle. If thickness > 0, the outline
// extends [-thickness/2, +thickness/2] around the given points. If thickness
// < 0, the outline goes from [-thickness, 0].
//
// Supported flags: [AABB], [ColorAABB].
//
// For more details on rounding and flags, see [Renderer.FillTriangle]().
func (r *Renderer) StrokeTriangle(target *ebiten.Image, points [3]PointF32, thickness, rounding float32, flags ...Flag) {
	if thickness == 0 {
		return
	}
	bounding, colorMode := r.readOptInFlagPair(AABB, ColorAABB, flags...)
	r.drawTriangle(target, points, thickness, rounding, bounding, colorMode)
}

// TODO: there are still a few potential improvements:
//   - strokes could apply a tighter inner hull (but it would affect coloring)
//   - during rounding, both inner and outer, bounds could be tighter (but that
//     would also affect coloring)
func (r *Renderer) drawTriangle(target *ebiten.Image, points [3]PointF32, thickness, rounding float32, bounding, colorMode Flag) {
	// same clockwise order as preprocessTriangle, so the hull's vertex
	// colors land on the same corners
	if triangleSignedArea(points[0], points[1], points[2]) < 0 {
		points[1], points[2] = points[2], points[1]
	}
	margin := max(thickness/2.0, 0) + max(rounding, 0)
	isPoint := points[0] == points[1] && points[0] == points[2]

	// shrunk has the inner rounding applied, and rounding becomes the outer
	// rounding left to draw around it (careful: it can be negative)
	shrunk, shape, rounding := preprocessTriangle(points, rounding)
	if shape == shapePoint {
		shrunk[1], shrunk[2] = shrunk[0], shrunk[0]
		rounding, thickness = cleanStrokeRadiusThickness(rounding, thickness)
		if rounding+thickness <= 0 {
			return
		}
	}

	// box around the drawn shape, for AABB bounds and ColorAABB colors
	boxMargin := max(thickness/2.0, 0) + max(rounding, 0) // rounding depends on preprocessTriangle
	minX := min(shrunk[0].X, shrunk[1].X, shrunk[2].X) - boxMargin
	maxX := max(shrunk[0].X, shrunk[1].X, shrunk[2].X) + boxMargin
	minY := min(shrunk[0].Y, shrunk[1].Y, shrunk[2].Y) - boxMargin
	maxY := max(shrunk[0].Y, shrunk[1].Y, shrunk[2].Y) + boxMargin

	if bounding == AABB || isPoint { // points have no hull
		r.setDstRectCoords(minX, minY, maxX, maxY)
		r.finishDrawTriangle(target, shrunk, rounding, thickness)
	} else { // assume Hull
		memo := r.memorizeColors()
		r.applyTriangleHull(points, margin, memo)

		if colorMode == ColorAABB && !r.singleClr {
			r.applyQuadColors(minX, minY, maxX, maxY, memo)
		}
		r.finishDrawTriangle(target, shrunk, rounding, thickness)
		r.vertices = r.vertices[:4]
		r.restoreIndices()
		r.restoreColors(memo)
	}
}

// precondition: rounding >= 0, vertices and indices are set
func (r *Renderer) finishDrawTriangle(target *ebiten.Image, points [3]PointF32, rounding float32, thickness float32) {
	r.setSrcOffsets(points[0].X, points[0].Y)
	r.opts.Uniforms["P1"] = [2]float32{points[1].X - points[0].X, points[1].Y - points[0].Y}
	r.opts.Uniforms["P2"] = [2]float32{points[2].X - points[0].X, points[2].Y - points[0].Y}

	var shader *ebiten.Shader
	if thickness == 0 {
		shader = shaderTriangle.Load()
		r.setFlatCustomVA0(abs(rounding))
	} else {
		shader = shaderTriangleStroke.Load()
		var thickOffset float32
		if thickness < 0 {
			thickOffset = thickness
			thickness = -thickness
		} else {
			thickOffset = -thickness / 2.0
		}
		r.setFlatCustomVAs(abs(rounding), thickness, thickOffset, 0.0)
	}

	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	clear(r.opts.Uniforms)
}

// applyTriangleHull computes a hull for the given triangle and configures
// the renderer vertices right away, applying mitering and respecting current
// colors in case of vertex splitting.
//
// precondition: the triangle must be canonicalized in CW order
//
// IMPORTANT: the vertex and index count will be changed after the end of the
// function, make sure to restore after rendering
func (r *Renderer) applyTriangleHull(triangle [3]PointF32, rounding float32, memo [4][4]float32) {
	const Offset = 1.0
	const MiterRadius = 5.0
	const MiterRadiusSq = MiterRadius * MiterRadius

	r.vertices = r.vertices[:0]
	r.indices = r.indices[:0]

	triangle = raiseFlatTriangle(triangle)
	edge01 := triangle[1].Sub(triangle[0]).Normalize()
	edge12 := triangle[2].Sub(triangle[1]).Normalize()
	edge20 := triangle[0].Sub(triangle[2]).Normalize()

	if rounding > 0 {
		triangle[0] = bisectorSlide(triangle[0], edge20, edge01, rounding)
		triangle[1] = bisectorSlide(triangle[1], edge01, edge12, rounding)
		triangle[2] = bisectorSlide(triangle[2], edge12, edge20, rounding)
	}

	p0 := bisectorSlide(triangle[0], edge20, edge01, Offset)
	p1 := bisectorSlide(triangle[1], edge01, edge12, Offset)
	p2 := bisectorSlide(triangle[2], edge12, edge20, Offset)

	// simple mitering: offset along edge and edge normal.
	// this is safe as long as MiterRadius > Offset*sqrt(2)
	miter := func(vert, edgeIn, edgeOut PointF32) (PointF32, PointF32) {
		sei, seo := edgeIn.Scale(Offset), edgeOut.Scale(Offset) // scaled edge in/out
		return vert.Add(sei.yDownNormal()).Add(sei), vert.Add(seo.yDownNormal()).Sub(seo)
	}

	if p0.Sub(triangle[0]).lengthSq() > MiterRadiusSq {
		p0i, p0o := miter(triangle[0], edge20, edge01)
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p0i.X, DstY: p0i.Y})
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p0o.X, DstY: p0o.Y})
		setVertexColor(&r.vertices[len(r.vertices)-2], memo[0])
	} else {
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p0.X, DstY: p0.Y})
	}
	setVertexColor(&r.vertices[len(r.vertices)-1], memo[0])

	if p1.Sub(triangle[1]).lengthSq() > MiterRadiusSq {
		p1i, p1o := miter(triangle[1], edge01, edge12)
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p1i.X, DstY: p1i.Y})
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p1o.X, DstY: p1o.Y})
		setVertexColor(&r.vertices[len(r.vertices)-2], memo[1])
	} else {
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p1.X, DstY: p1.Y})
	}
	setVertexColor(&r.vertices[len(r.vertices)-1], memo[1])

	if p2.Sub(triangle[2]).lengthSq() > MiterRadiusSq {
		p2i, p2o := miter(triangle[2], edge12, edge20)
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p2i.X, DstY: p2i.Y})
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p2o.X, DstY: p2o.Y})
		setVertexColor(&r.vertices[len(r.vertices)-2], memo[2])
	} else {
		r.vertices = append(r.vertices, ebiten.Vertex{DstX: p2.X, DstY: p2.Y})
	}
	setVertexColor(&r.vertices[len(r.vertices)-1], memo[2])

	// fan indices
	for i := uint32(1); i < uint32(max(len(r.vertices)-1, 0)); i++ {
		r.indices = append(r.indices, 0, i, i+1)
	}
}

// raiseFlatTriangle gives flat (or almost flat) triangles a tiny height, only
// to build their hull. the hull is made by sliding the corners along their
// bisectors, which doesn't work if the triangle is flat.
//
// flat triangles could have their own hull, but this version is more stable
// for vertex colors
//
// precondition: the triangle must be in CW order
func raiseFlatTriangle(triangle [3]PointF32) [3]PointF32 {
	var longest int
	var length float32
	for i := range 3 {
		if l := triangle[(i+1)%3].Sub(triangle[i]).Length(); l > length {
			longest, length = i, l
		}
	}
	if length == 0 {
		return triangle // all points are equal
	}

	a, b, opposite := triangle[longest], triangle[(longest+1)%3], (longest+2)%3
	height := 2 * triangleArea(a, b, triangle[opposite]) / length
	minHeight := max(0.01, length*1e-3)
	if height < minHeight {
		outwards := b.Sub(a).yDownNormal().Scale(1 / length)
		triangle[opposite] = triangle[opposite].Sub(outwards.Scale(minHeight - height))
	}
	return triangle
}

// preprocessTriangle handles inner rounding, shrinking the geometry and
// converting to outer rounding while also handling collapse cases. notice
// that outer rounding can still be negative, as thickness might have to
// be applied on top.
//
// when normalizing as CW, the point 0 is always preserved, and the other
// 2 are swapped
func preprocessTriangle(points [3]PointF32, rounding float32) ([3]PointF32, shapeType, float32) {
	area := triangleSignedArea(points[0], points[1], points[2])
	if area < 0 { // normalize as CW
		points[1], points[2] = points[2], points[1]
		area = -area
	}
	if rounding >= 0 {
		return points, shapeTriangle, rounding
	}

	var shape shapeType
	var offsetReached float32
	points[0], points[1], points[2], shape, offsetReached = shrinkTriangle(points[0], points[1], points[2], area, -rounding)
	if shape == shapePoint {
		return points, shapePoint, offsetReached*2 + rounding // notice: rounding result can be negative
	}
	return points, shapeTriangle, -rounding
}

// Sqrt3Div2 is commonly used to derive a hexagon's apothem from its radius, or
// viceversa (apothem = radius*Sqrt3Div2).
const Sqrt3Div2 = 0.86602540378443864676372317075293618347140262690519031402790348 // https://oeis.org/A010527

// FillHexagon renders an hexagon that can be fully contained within the given
// radius.
//
// Roundness must be non-negative. When > 0, the sides of the hexagon will
// expand while the radius of the shape is maintained, effectively rounding the
// vertices. Roundness >= radius will turn the hexagon into a perfect circle and
// start increasing the effective radius. For inwards/outwards rounding, see
// [Renderer.FillHexagonApothem]() instead.
//
// Rads can be used to rotate the hexagon. See [RadsRight] constants for angle
// conventions and docs.
func (r *Renderer) FillHexagon(target *ebiten.Image, cx, cy, radius, roundness, rads float32) {
	roundness = warnZeroNegativeValue(r, roundness)
	if radius == 0 {
		return
	}
	if radius < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, radius)
		return
	}

	if roundness >= radius {
		r.FillCircle(target, cx, cy, roundness)
		return
	}

	// TODO: ColorIntrinsic could be supported later, here and in
	// FillHexagonApothem, both with rotated bounds and with hulls, but it's
	// not a priority
	r.setDstRectCoords(cx-radius, cy-radius, cx+radius, cy+radius)
	apothem := (radius - roundness) * Sqrt3Div2
	r.setSrcOffsetsRotated(cx, cy, float64(rads))
	r.setFlatCustomVAs01(apothem, roundness)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderHexagon.Load(), &r.opts)
}

// FillHexagonApothem is an alternative form to [Renderer.FillHexagon]() that
// defines the apothem of the hexagon instead of its radius.
//
// Rounding values above 0 will increase the effective apothem by that amount
// while rounding corners outwards. Values between 0 and -apothem will preserve
// the apothem while rounding corners inwards. Values below -apothem collapse
// the shape into a circle.
func (r *Renderer) FillHexagonApothem(target *ebiten.Image, ox, oy, apothem, rounding, rads float32) {
	if apothem == 0 {
		return
	}
	if apothem < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, apothem)
		return
	}
	inset := -(apothem + rounding)
	if inset >= 0 {
		r.FillCircle(target, ox, oy, apothem-inset)
		return
	}
	boundingApothem := apothem + max(rounding, 0)
	radius := boundingApothem / Sqrt3Div2
	r.setDstRectCoords(ox-radius, oy-radius, ox+radius, oy+radius)
	r.setSrcOffsetsRotated(ox, oy, float64(rads))
	r.setFlatCustomVAs01(apothem, rounding)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderHexagon.Load(), &r.opts)
}

// FillQuad renders a quadrilateral with the current renderer colors.
//
// Rounding can be zero, positive for outwards rounding, or negative for
// inwards rounding. Notice that non-zero rounding or self-intersecting quads
// trigger additional precomputations, which can be particularly complex for
// inner rounding.
func (r *Renderer) FillQuad(target *ebiten.Image, quad [4]PointF32, rounding float32) {
	var simple bool
	quad, simple = canonicalizeQuadCW(quad)
	if !simple {
		r.fillSelfIntersectingQuad(target, quad, rounding)
		return
	}

	if rounding < 0 {
		var nonEmpty bool
		quad, rounding, nonEmpty = innerRoundQuad(quad, rounding)
		if !nonEmpty {
			return
		}
	}

	// if opts.include(Hull) {
	//     r.hullBuff = quadHull(r.hullBuff, quad, rounding)
	// }
	r.internalFillQuad(target, quad, shaderQuad.Load(), rounding, 0.0)
}

// the returned bool indicates whether the result is non-empty
func innerRoundQuad(quad [4]PointF32, rounding float32) ([4]PointF32, float32, bool) {
	if rounding < 0 {
		var shape shapeType
		var offsetReached float32
		quad, shape, offsetReached = offsetQuad(quad, rounding)
		switch shape {
		case shapePoint:
			radius := rounding - offsetReached*2
			quad[1], quad[2], quad[3] = quad[0], quad[0], quad[0]
			rounding = radius
			if radius <= 0 {
				return quad, 0.0, false
			}
		case shapeLine:
			radius := rounding - offsetReached*2
			quad[2], quad[3] = quad[1], quad[0]
			rounding = radius
			if radius <= 0 {
				return quad, 0.0, false
			}
		case shapeTriangle:
			quad[3] = quad[2] // repeat one of the points
			rounding = -rounding
		case shapeQuad:
			rounding = -rounding
		default:
			panic(shape) // broken code
		}
	}
	return quad, rounding, true
}

// precondition: rounding >= 0. softEdge is only passed to adjust bounds, but
// has no other effect
func (r *Renderer) internalFillQuad(target *ebiten.Image, quad [4]PointF32, shader *ebiten.Shader, rounding, softEdge float32) {
	margin := rounding + max(softEdge, 0)
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	minX, maxX := min(quad[0].X, quad[1].X, quad[2].X, quad[3].X)-margin, max(quad[0].X, quad[1].X, quad[2].X, quad[3].X)+margin
	minY, maxY := min(quad[0].Y, quad[1].Y, quad[2].Y, quad[3].Y)-margin, max(quad[0].Y, quad[1].Y, quad[2].Y, quad[3].Y)+margin
	if softEdge > 0 {
		minX, maxX = floorF32(minX), ceilF32(maxX)
		minY, maxY = floorF32(minY), ceilF32(maxY)
	}
	r.setDstRectCoords(minX, minY, maxX, maxY)

	ox, oy := quad[0].X, quad[0].Y
	r.setSrcOffsets(ox, oy)
	r.setFlatCustomVAs01(rounding, abs(softEdge))
	r.opts.Uniforms["Quad"] = [8]float32{
		0, 0, quad[1].X - ox, quad[1].Y - oy,
		quad[2].X - ox, quad[2].Y - oy, quad[3].X - ox, quad[3].Y - oy,
	}
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	clear(r.opts.Uniforms)
}

// precondition: quad must be self-intersecting
func (r *Renderer) fillSelfIntersectingQuad(target *ebiten.Image, quad [4]PointF32, rounding float32) {
	inter, ok := findSelfIntersection(quad)
	if !ok { // collinear or almost collinear
		if rounding > 0 {
			r.internalFillQuad(target, quad, shaderQuad.Load(), rounding, 0)
		}
		return
	}

	triA := [3]PointF32{inter.A[0], inter.A[1], inter.Intersection}
	triB := [3]PointF32{inter.B[0], inter.B[1], inter.Intersection}
	var roundingA, roundingB float32

	if rounding < 0 {
		// treat as two triangles, but avoid FillTriangle directly to stay on
		// the same shader and improve multi-vertex color interpolation
		var shapeA, shapeB shapeType
		triA, shapeA, roundingA = preprocessTriangle([3]PointF32{inter.A[0], inter.A[1], inter.Intersection}, rounding)
		if shapeA == shapePoint {
			triA[1], triA[2] = triA[0], triA[0]
		}
		triB, shapeB, roundingB = preprocessTriangle([3]PointF32{inter.B[0], inter.B[1], inter.Intersection}, rounding)
		if shapeB == shapePoint {
			triB[1], triB[2] = triB[0], triB[0]
		}

		if roundingA <= 0 {
			if roundingB <= 0 {
				return // nothing visible
			}
		}
		roundingA = max(roundingA, 0)
		roundingB = max(roundingB, 0)
	} else {
		// ensure A and B form clockwise triangles with CW ordering
		if triangleSignedArea(triA[0], triA[1], triA[2]) < 0 {
			triA[0], triA[1] = triA[1], triA[0]
		}
		if triangleSignedArea(triB[0], triB[1], triB[2]) < 0 {
			triB[0], triB[1] = triB[1], triB[0]
		}
		roundingA, roundingB = rounding, rounding
	}

	minAX, minBX := min(triA[0].X, triA[1].X, triA[2].X)-roundingA, min(triB[0].X, triB[1].X, triB[2].X)-roundingB
	minAY, minBY := min(triA[0].Y, triA[1].Y, triA[2].Y)-roundingA, min(triB[0].Y, triB[1].Y, triB[2].Y)-roundingB
	maxAX, maxBX := max(triA[0].X, triA[1].X, triA[2].X)+roundingA, max(triB[0].X, triB[1].X, triB[2].X)+roundingB
	maxAY, maxBY := max(triA[0].Y, triA[1].Y, triA[2].Y)+roundingA, max(triB[0].Y, triB[1].Y, triB[2].Y)+roundingB
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	minX, maxX := min(minAX, minBX), max(maxAX, maxBX)
	minY, maxY := min(minAY, minBY), max(maxAY, maxBY)
	r.setDstRectCoords(minX, minY, maxX, maxY)
	r.setFlatCustomVAs01(roundingA, roundingB)
	ox, oy := quad[0].X, quad[0].Y
	r.setSrcOffsets(ox, oy)
	r.opts.Uniforms["TriangleA"] = [6]float32{triA[0].X - ox, triA[0].Y - oy, triA[1].X - ox, triA[1].Y - oy, triA[2].X - ox, triA[2].Y - oy}
	r.opts.Uniforms["TriangleB"] = [6]float32{triB[0].X - ox, triB[0].Y - oy, triB[1].X - ox, triB[1].Y - oy, triB[2].X - ox, triB[2].Y - oy}
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderQuadSelfIntersect.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// FillQuadSoft draws a quad like [Renderer.FillQuad]() but with a soft edge.
//
// Rounding can be zero, positive for outwards rounding, or negative for inwards
// rounding. When positive, the soft radius extends [-softEdge, +softEdge]
// around the boundary, approximating a gaussian blur. When negative, the
// softening extends inwards [-softEdge, 0].
//
// Limitations: self-intersecting quads are not supported, and geometric
// fidelity is lower than the FillRectSoft approximation, as general quads
// have far more complex geometric shapes.
func (r *Renderer) FillQuadSoft(target *ebiten.Image, quad [4]PointF32, rounding, softEdge float32) {
	var simple bool
	quad, simple = canonicalizeQuadCW(quad)
	if !simple {
		r.Warnings.report(WarnSelfIntersectingQuad, quad)
	}

	var shader *ebiten.Shader
	if softEdge > 0 {
		// note: the empirical rounding correction applied to soft rects can't
		// be applied here (rounding -= softEdge / 1.65), as concave shapes
		// would be eroded way too fast (this is why the docs mention "lower
		// geometric fidelity"; the blur rounding is not approximated here)
		shader = shaderQuadSoftBlur.Load()
	} else {
		shader = shaderQuadSoftIn.Load()
	}

	if rounding < 0 {
		var nonEmpty bool
		quad, rounding, nonEmpty = innerRoundQuad(quad, rounding)
		if !nonEmpty {
			return
		}
	}

	r.internalFillQuad(target, quad, shader, rounding, softEdge)
}
