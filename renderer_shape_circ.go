package shapes

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// this file contains Fill* and Stroke* functions for circular shapes:
// circles, circular sectors and arcs, ellipses, etc. for rectangles and
// polygons, see renderer_shape_poly.go instead

// NewFilledCircle returns a new image with circle of the given radius, drawn
// with the renderer's current color.
func (r *Renderer) NewFilledCircle(radius float64) *ebiten.Image {
	side := float32(math.Ceil(radius * 2))
	img := ebiten.NewImage(int(side), int(side))
	r.FillCircle(img, side/2, side/2, float32(radius))
	return img
}

// FillCircle draws a filled circle. Radius can't be negative. See also
// [Renderer.StrokeCircle](), [Renderer.FillRadialSector]().
//
// Supported flags: [Hull], [ColorIntrinsic]. Using a hull reduces the
// ineffective pixels from ~20% to ~5%. ColorIntrinsic can only be used
// alongside Hull mode, setting color 0 at the center of the circle and 1 and
// 2 alternating at the outer cardinal and diagonal points, respectively.
func (r *Renderer) FillCircle(target *ebiten.Image, cx, cy, radius float32, flags ...Flag) {
	if radius == 0 {
		return
	}
	if radius < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, radius)
		return
	}

	bounding, colorMode := r.readOptInFlagPair(Hull, ColorIntrinsic, flags...)
	if bounding == Hull {
		// No padding needed: the analytical shader reaches zero at the boundary,
		// so every pixel center with non-zero output is inside it.
		memo := r.prepareCircleHull(cx, cy, radius, colorMode)
		r.setSrcOffsets(cx, cy)
		r.setFlatCustomVAs01(radius, 0)
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderCircle.Load(), &r.opts)
		r.vertices = r.vertices[:4]
		r.restoreColors(memo)
		r.restoreIndices()
	} else { // assume AABB
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		r.setDstRectCoords(cx-radius, cy-radius, cx+radius, cy+radius)
		r.setSrcOffsets(cx, cy)
		r.setFlatCustomVAs01(radius, 0)
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderCircle.Load(), &r.opts)
	}
}

// FillCircleSoft draws a filled circle like [Renderer.FillCircle](), but with
// a soft edge. When positive, the soft radius extends [-softEdge, +softEdge]
// around the boundary, approximating a gaussian blur. When negative, the
// softening extends inwards [-softEdge, 0].
//
// Supported flags: [Hull], [ColorIntrinsic]. Flags have the same behavior as
// with [Renderer.FillCircle]().
func (r *Renderer) FillCircleSoft(target *ebiten.Image, cx, cy, radius float32, softEdge float32, flags ...Flag) {
	if radius == 0 && softEdge <= 0 {
		return
	}
	if radius < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, radius)
		return
	}

	var inRadius, outRadius float32
	var shader *ebiten.Shader
	gain := float32(1.0)
	if softEdge < 0 {
		// NOTE: inRadius can be negative here; this is intended for proper
		// animation, and the shader must be able to handle it
		inRadius = radius + softEdge
		outRadius = radius
		shader = shaderCircleSoftIn.Load()
	} else {
		inRadius = radius
		outRadius = radius + softEdge
		shader = shaderCircleSoftBlur.Load()
		gain = softCircleGain(radius, softEdge)
	}

	// the soft shaders don't reach zero where they end, so the drawn area
	// gets an extra pixel of padding
	outRadius += 1

	bounding, colorMode := r.readOptInFlagPair(Hull, ColorIntrinsic, flags...)
	if bounding == Hull {
		memo := r.prepareCircleHull(cx, cy, outRadius, colorMode)
		r.ScaleAlphaBy(gain)
		r.setSrcOffsets(cx, cy)
		r.setFlatCustomVAs01(inRadius, abs(softEdge))
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
		r.vertices = r.vertices[:4]
		r.restoreColors(memo)
		r.restoreIndices()
	} else { // assume AABB
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		memo := r.memorizeColors()
		r.ScaleAlphaBy(gain)
		r.setDstRectCoords(cx-outRadius, cy-outRadius, cx+outRadius, cy+outRadius)
		r.setSrcOffsets(cx, cy)
		r.setFlatCustomVAs01(inRadius, abs(softEdge))
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
		r.restoreColors(memo)
	}
}

// softCircleGain returns a dampening factor for the center of soft circles.
// The soft blur shader overshoots brightness at small radiuses, so scaling
// the colors with a gain makes them fade out as the radius shrinks to zero.
func softCircleGain(radius, softEdge float32) float32 {
	sigma := float64(softEdge) / 3
	ratio := float64(radius) / sigma
	exactCenter := -math.Expm1(-ratio * ratio / 2)
	shaderCenter := 0.5 * (1 + math.Erf(ratio/math.Sqrt2))
	return float32(exactCenter / shaderCenter)
}

// prepareCircleHull is a helper function for FillCircle and FillCircleSoft
// that sets up vertices and indices for a circle of the given radius, and
// returns the memorized colors to be restored after operation
func (r *Renderer) prepareCircleHull(cx, cy float32, radius float32, colorMode Flag) [4][4]float32 {
	memo := r.memorizeColors()
	r.vertices = r.vertices[:0]
	r.vertices = appendCircOctagonVertices(r.vertices, cx, cy, radius)
	r.indices = r.indices[:0]
	r.indices = appendCircIndices(r.indices, 8)

	// simple case: no color interpolation
	if r.singleClr {
		r.applySingleColor(memo[0])
		return memo
	}

	// ColorIntrinsic case: center is color 0, then colors 1 and 2 alternate
	// on the outer perimeter
	if colorMode == ColorIntrinsic {
		setVertexColor(&r.vertices[0], memo[0])
		for i := 1; i < len(r.vertices); i += 2 {
			setVertexColor(&r.vertices[i], memo[1])
		}
		for i := 2; i < len(r.vertices); i += 2 {
			setVertexColor(&r.vertices[i], memo[2])
		}
		return memo
	}

	// assume ColorAABB
	minX, maxX := cx-radius, cx+radius
	minY, maxY := cy-radius, cy+radius
	r.applyTriQuadColors(minX, minY, maxX, maxY, memo)
	return memo
}

// StrokeCircle draws a circle outline or ring. If thickness > 0, the outline
// extends [-thickness/2, thickness/2] around the radius. If thickness < 0, the
// outline goes from [-thickness, 0].
//
// For arcs, see [Renderer.StrokeArc]().
//
// Supported flags: [AABB], [ColorIntrinsic]. ColorIntrinsic is incompatible
// with AABB and can only be used with the default hull bounding, which
// tessellates the circle into 8 segments, starting from the top and going
// clockwise. With ColorIntrinsic, colors 0 and 1 alternate on the outer
// vertices, while 3 and 2 alternate on the inner ones.
func (r *Renderer) StrokeCircle(target *ebiten.Image, cx, cy, radius, thickness float32, flags ...Flag) {
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	r.strokeCircle(target, shaderCircleStroke.Load(), cx, cy, radius, thickness, 0, 0, flags...)
}

// StrokeCircleSoft draws a ring like [Renderer.StrokeCircle](), but with a soft
// edge. When positive, the soft radius extends [-softEdge, +softEdge] around
// the boundary, approximating a gaussian blur. When negative, the softening
// extends inwards [-softEdge, 0].
//
// Supported flags: [AABB], [ColorIntrinsic]. Flags have the same behavior as
// with [Renderer.StrokeCircle]().
func (r *Renderer) StrokeCircleSoft(target *ebiten.Image, cx, cy, radius, thickness, softEdge float32, flags ...Flag) {
	var shader *ebiten.Shader
	if softEdge < 0 {
		shader = shaderCircleStrokeSoftIn.Load()
	} else {
		shader = shaderCircleStrokeSoftBlur.Load()
	}

	// the soft shaders don't reach zero where they end, so the drawn area
	// gets an extra pixel of padding
	r.strokeCircle(target, shader, cx, cy, radius, thickness, softEdge, 1.0, flags...)
}

// strokeCircle draws the ring for [Renderer.StrokeCircle]() and
// [Renderer.StrokeCircleSoft](), with softEdge 0 for StrokeCircle. A positive
// soft edge extends the ring by that much on both sides. Padding extends only
// the drawn area, not the color bounds.
func (r *Renderer) strokeCircle(target *ebiten.Image, shader *ebiten.Shader, cx, cy, radius, thickness, softEdge, padding float32, flags ...Flag) {
	if thickness == 0 {
		return // nothing to draw
	}
	radius, thickness = cleanStrokeRadiusThickness(radius, thickness)
	if radius+thickness <= 0 {
		return // nothing to draw
	}
	if thickness == 0 {
		radius, thickness = 0.0, radius*2.0
	}

	// the blurred ring is the outer disc minus the hole, each with its own
	// gain like in FillCircleSoft. The colors carry the outer gain, so the
	// shader only needs the hole's gain relative to it
	gain, holeGainRatio := float32(1.0), float32(0.0)
	if softEdge > 0 {
		gain = softCircleGain(radius+thickness/2, softEdge)
		if inRadius := radius - thickness/2; inRadius > 0 && gain > 0 {
			holeGainRatio = softCircleGain(inRadius, softEdge) / gain
		}
	}

	bounding, colorMode := r.readOptInFlagPair(AABB, ColorIntrinsic, flags...)
	margin := max(softEdge, 0)
	colorRadius := radius + thickness/2.0 + margin
	minX, minY := cx-colorRadius, cy-colorRadius
	maxX, maxY := cx+colorRadius, cy+colorRadius
	margin += padding
	outRadius := colorRadius + padding

	if bounding == AABB {
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		memo := r.memorizeColors()
		r.ScaleAlphaBy(gain)
		r.setDstRectCoords(cx-outRadius, cy-outRadius, cx+outRadius, cy+outRadius)
		r.setSrcOffsets(cx, cy)
		r.setFlatCustomVAs(radius, thickness, abs(softEdge), holeGainRatio)
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
		r.restoreColors(memo)
	} else { // assume Hull
		memo := r.memorizeColors()
		r.vertices = r.vertices[:0]
		r.indices = r.indices[:0]

		singleColor := r.singleClr || r.opts.Blend == ebiten.BlendClear
		if radius-thickness/2-margin <= 0 { // collapse into filled circle
			r.vertices = appendCircOctagonVertices(r.vertices, cx, cy, outRadius)
			r.indices = appendCircIndices(r.indices, 8)
			if singleColor {
				r.applySingleColor(memo[0])
			} else if colorMode == ColorIntrinsic {
				setVertexColor(&r.vertices[0], MixF32A(memo[2], memo[3], 0.5))
				r.applyOffsetColor(1, 2, memo[0])
				r.applyOffsetColor(2, 2, memo[1])
			} else { // assume ColorAABB
				r.applyTriQuadColors(minX, minY, maxX, maxY, memo)
			}
		} else {
			r.vertices = appendCircStrokeOctagonVertices(r.vertices, cx, cy, radius, thickness+margin*2)
			r.indices = appendCircStrokeIndices(r.indices, 8)
			if singleColor {
				r.applySingleColor(memo[0])
			} else if colorMode == ColorIntrinsic {
				r.applyOffsetColor(0, 4, memo[0])
				r.applyOffsetColor(1, 4, memo[3])
				r.applyOffsetColor(2, 4, memo[1])
				r.applyOffsetColor(3, 4, memo[2])
			} else { // assume ColorAABB
				r.applyTriQuadColors(minX, minY, maxX, maxY, memo)
			}
		}

		r.ScaleAlphaBy(gain)
		r.setSrcOffsets(cx, cy)
		r.setFlatCustomVAs(radius, thickness, abs(softEdge), holeGainRatio)
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
		r.vertices = r.vertices[:4]
		r.restoreIndices()
		r.restoreColors(memo)
	}
}

// cleanStrokeRadiusThickness converts negative thicknesses (inner) to positive
// (outer). Once the inner edge is past the center by aaMargin, the hole has
// faded out, so the stroke collapses into a single filled circle with zero
// thickness. Negative radiuses collapse too.
//
// notice than negative radiuses are not reported as a warning, because in the
// stroke case, unlike with fill, independent animation of thickness and radius
// can lead to visible results even with radius < 0, for smooth collapses
func cleanStrokeRadiusThickness(radius, thickness float32) (float32, float32) {
	if thickness < 0 {
		thickness = -thickness
		radius -= thickness / 2.0
	}
	if radius-thickness/2.0 <= -aaMargin || radius < 0 {
		radius = max(radius+thickness/2.0, 0)
		thickness = 0.0
	}
	return radius, thickness
}

// StrokeArc draws an arc of the given radius. If thickness > 0, the stroke
// extends [-thickness/2, thickness/2] around the radius. If thickness < 0, the
// stroke goes from [-thickness, 0], and stops at the center.
//
// For stroking full circles and rings, consider [Renderer.StrokeCircle]()
// instead.
//
// Supported flags: [Hull].
func (r *Renderer) StrokeArc(target *ebiten.Image, cx, cy, radius, startRads, endRads, thickness float64, flags ...Flag) {
	if thickness == 0 {
		return
	}

	if radius < 0 {
		r.Warnings.report(WarnNegativeValueZeroed, radius)
		if thickness > 0 {
			thickness += radius
		}
		radius = 0
	}
	if thickness < 0 {
		// the shader draws the stroke centered on the radius, so the radius
		// moves to the middle of the stroke. the inner edge can go past the
		// center by aaMargin, where the hole has faded out, but no further than
		// the radius, or the middle would be negative and break the arc
		inRadius := max(radius+thickness, -min(aaMargin, radius))
		radius, thickness = (inRadius+radius)/2, radius-inRadius
	}
	if thickness <= 0 {
		return
	}

	// normalize radians
	delta := uradsDeltaCW(startRads, endRads)
	if delta >= 2.0*math.Pi {
		startRads, endRads = 0.0, 2.0*math.Pi
		delta = 2.0 * math.Pi
	} else {
		startRads, endRads = normURads(startRads), normURads(endRads)
	}

	// bounds
	cx32, cy32, radius32, thick32 := float32(cx), float32(cy), float32(radius), float32(thickness)
	hthick32 := thick32 / 2.0
	minX, minY, maxX, maxY := radialSectorBounds(cx32, cy32, radius32, radius32, startRads, endRads)
	minX, minY = minX-hthick32-1.0, minY-hthick32-1.0
	maxX, maxY = maxX+hthick32+1.0, maxY+hthick32+1.0

	// geometry and colors
	var memo [4][4]float32
	bounding := r.readOptInFlag(Hull, flags...)
	if bounding == Hull {
		memo = r.memorizeColors()
		// the round caps reach asin(thickness/(2*radius)) past each end. if
		// they contain the center, the hull is the full turn
		start, span := startRads, 2*math.Pi
		if thickness/2 < radius {
			capRads := math.Asin(thickness / (2 * radius))
			start, span = startRads-capRads, min(delta+2*capRads, 2*math.Pi)
		}
		r.vertices = appendArcVertices(r.vertices[:0], max(radius-thickness/2, 0), radius+thickness/2, start, span, 8, 0)
		for i := range r.vertices {
			r.vertices[i].DstX += cx32
			r.vertices[i].DstY += cy32
		}
		r.indices = appendStripIndices(r.indices[:0], len(r.vertices)/2)
		if r.singleClr || r.opts.Blend == ebiten.BlendClear {
			r.applySingleColor(memo[0])
		} else {
			r.applyTriQuadColors(minX, minY, maxX, maxY, memo)
		}
	} else {
		r.setDstRectCoords(minX, minY, maxX, maxY)
	}

	// shader
	r.setSrcOffsetsRotated(cx32, cy32, -uradsAddCW(startRads, delta*0.5))
	s, c := math.Sincos(delta / 2.0)
	r.setFlatCustomVAs(float32(c), float32(s), radius32, thick32)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderArc.Load(), &r.opts)

	if bounding == Hull {
		r.vertices = r.vertices[:4]
		r.restoreIndices()
		r.restoreColors(memo)
	}
}

// RadialSectorOptions are used for [Renderer.FillRadialSector]().
// See [PieOpts]() and [RingOpts]() for common shape options.
type RadialSectorOptions struct {
	// Use InRadius = 0 for pie shapes (circular sectors), and InRadius > 0 for
	// rings (annular sectors).
	InRadius, OutRadius float32

	// Consider [RadsSpan]() if you need to derive StartRads and EndRads from a
	// central direction.
	//
	// See [RadsRight] constants for angle conventions and docs.
	StartRads, EndRads float64

	// SideInset moves the two straight sides of the sector inwards by the given
	// distance. It can't be negative, and it has no effect on full circles.
	SideInset float32

	// Rounding can be positive for outwards rounding, or negative for inwards
	// rounding. Notice that inwards rounding requires non-trivial CPU
	// precalculations and uses different shaders from outwards or no rounding.
	Rounding float32
}

// PieOpts creates [RadialSectorOptions] for a slice of a circle.
func PieOpts(radius float32, startRads, endRads float64) RadialSectorOptions {
	return RingOpts(0, radius, startRads, endRads)
}

// RingOpts creates [RadialSectorOptions] for a slice of a ring.
func RingOpts(inRadius, outRadius float32, startRads, endRads float64) RadialSectorOptions {
	return RadialSectorOptions{
		InRadius:  inRadius,
		OutRadius: outRadius,
		StartRads: startRads,
		EndRads:   endRads,
	}
}

// Rounded returns a copy of the options with the given Rounding.
func (opts RadialSectorOptions) Rounded(rounding float32) RadialSectorOptions {
	opts.Rounding = rounding
	return opts
}

// FillRadialSector draws a smooth slice of a circle or ring:
//
//	r.FillRadialSector(target, cx, cy, shapes.PieOpts(radius, startRads, endRads))
func (r *Renderer) FillRadialSector(target *ebiten.Image, cx, cy float32, opts RadialSectorOptions) {
	inRadius, outRadius := opts.InRadius, opts.OutRadius
	startRads, endRads, rounding := opts.StartRads, opts.EndRads, opts.Rounding
	if inRadius >= outRadius || outRadius < 0 || startRads == endRads {
		return // skip empty draws
	}
	inRadius = warnZeroNegativeValue(r, inRadius)
	outRadius = warnZeroNegativeValue(r, outRadius)
	sideInset := warnZeroNegativeValue(r, opts.SideInset)
	if inRadius == outRadius {
		return
	}

	if endRads >= startRads+2*math.Pi {
		var thickChange float32
		if rounding < 0 {
			deltaRadius := (outRadius - inRadius)
			thickChange = min(0, deltaRadius/2.0+rounding)
		} else {
			thickChange = rounding
		}

		thickness := thickChange*2.0 + (outRadius - inRadius)
		if thickness > 0 {
			r.StrokeCircle(target, cx, cy, (outRadius+inRadius)/2.0, thickness)
		}
		return
	}

	startRads, endRads = normURads(startRads), normURads(endRads)
	r.internalFillRadialSector(target, cx, cy, inRadius, outRadius, startRads, endRads, sideInset, rounding)
}

// sectorAngles is a helper for FillRadialSector and related operations. it
// computes the sines and cosines they need only once.
type sectorAngles struct {
	startRads, endRads              float64
	centerDir, centerSin, centerCos float64 // direction of the middle of the sector
	halfAperture, halfSin, halfCos  float64
}

func newSectorAngles(startRads, endRads float64) sectorAngles {
	halfAperture := uradsDeltaCW(startRads, endRads) * 0.5
	centerDir := uradsAddCW(startRads, halfAperture)
	angles := sectorAngles{startRads: startRads, endRads: endRads, centerDir: centerDir, halfAperture: halfAperture}
	angles.centerSin, angles.centerCos = math.Sincos(centerDir)
	angles.halfSin, angles.halfCos = math.Sincos(halfAperture)
	return angles
}

// precondition: angles are normalized to [0, 2*pi)
func (r *Renderer) internalFillRadialSector(target *ebiten.Image, cx, cy, inRadius, outRadius float32, startRads, endRads float64, sideInset, rounding float32) {
	angles := newSectorAngles(startRads, endRads)
	if sideInset > 0 && angles.halfAperture >= math.Pi/2 {
		// the sides end at the center, so past 180º their inset also leaves
		// a round hole around it
		inRadius = max(inRadius, sideInset)
		if inRadius >= outRadius {
			return
		}
	}

	if rounding < 0 {
		// the circular sector path assumes a convex center corner. wider pies
		// go through the annular path, which keeps their center sharp
		if inRadius == 0 && angles.halfAperture <= math.Pi/2 {
			r.innerRoundingFillCircularSector(target, cx, cy, float64(outRadius), angles, float64(sideInset), float64(-rounding))
		} else {
			r.innerRoundingFillAnnularSector(target, float64(cx), float64(cy), float64(inRadius), float64(outRadius), angles, float64(sideInset), float64(-rounding))
		}
		return
	}
	if sideInset > 0 {
		r.fillInsetRadialSector(target, float64(cx), float64(cy), float64(inRadius), float64(outRadius), angles, float64(sideInset), float64(rounding))
		return
	}

	pieMinX, pieMinY, pieMaxX, pieMaxY := radialSectorBounds(cx, cy, inRadius, outRadius, startRads, endRads)
	if rounding > 0 {
		pieMinX -= rounding
		pieMinY -= rounding
		pieMaxX += rounding
		pieMaxY += rounding
	}

	r.setDstRectCoords(float32(pieMinX), float32(pieMinY), float32(pieMaxX), float32(pieMaxY))
	r.opts.Uniforms["WedgeNormal"] = [2]float32{float32(angles.halfSin), float32(angles.halfCos)}
	r.opts.Uniforms["InRadius"] = inRadius
	r.opts.Uniforms["Rounding"] = rounding
	r.setSrcOffsetsRotated(cx, cy, -angles.centerDir)
	r.setFlatCustomVAs01(outRadius, 0)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderRadialSector.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// innerRoundingFillAnnularSector draws an annular sector with inner rounding.
// it finds the smaller sector that, rounded outwards by the rounding, gives the
// intended shape. its radii and straight sides are moved in by the rounding.
// that smaller sector is then drawn with outwards rounding.
//
// precondition: rounding must be > 0.
func (r *Renderer) innerRoundingFillAnnularSector(target *ebiten.Image, cx, cy, inRadius, outRadius float64, angles sectorAngles, sideInset, rounding float64) {
	if rounding <= 0 {
		panic("rounding <= 0")
	}

	// shrink radii for the smaller sector
	arcCollapse := -min((outRadius-inRadius)-rounding*2, 0)
	var shrunkIn, shrunkOut float64
	if arcCollapse == 0 {
		shrunkIn = inRadius + rounding
		shrunkOut = outRadius - rounding
	} else if arcCollapse >= rounding {
		return // nothing to draw, shape fully collapsed
	} else { // partial collapse, in/out radius become the same
		shrunkOut = inRadius + (outRadius-inRadius)/2.0
		shrunkIn = shrunkOut
		// effective rounding will become rounding - arcCollapse for the arc
	}

	// the shrinking above always leaves shrunkIn > 0 and rounding <= 2*shrunkIn
	if rounding > 2*shrunkIn || shrunkIn <= 0 {
		panic("unreachable")
	}

	// the straight sides move in by the rounding, like the radii. their limit
	// is set by the radii, though: past half the thickness, the shrunk arcs
	// meet and the arc only fades out. we stop the straight sides there.
	shrunkInset := sideInset + min(rounding, (outRadius-inRadius)/2)

	// below 180º, once the point where the smaller sector's sides meet passes
	// the shrunk inner arc, the arc no longer cuts it and we have a pie
	if shrunkInset/angles.halfSin >= shrunkIn && angles.halfAperture < math.Pi/2 {
		r.innerRoundingFillCircularSector(target, float32(cx), float32(cy), outRadius, angles, sideInset, rounding)
		return
	}
	r.fillInsetRadialSector(target, cx, cy, shrunkIn, shrunkOut, angles, shrunkInset, rounding-arcCollapse)
}

func (r *Renderer) innerRoundingFillCircularSector(target *ebiten.Image, cx, cy float32, radius float64, angles sectorAngles, sideInset, rounding float64) {
	if rounding <= 0 {
		panic("rounding <= 0")
	}

	nearCircDist := (sideInset + rounding) / angles.halfSin
	if nearCircDist+rounding >= radius {
		pointRadius := radius - nearCircDist // rounding - (nearCircDist + rounding - radius)
		if pointRadius > 0 {
			pointDist := radius - (rounding+pointRadius)*0.5
			pcx, pcy := angles.centerCos*pointDist, angles.centerSin*pointDist
			r.FillCircle(target, cx+float32(pcx), cy+float32(pcy), float32(pointRadius))
		}
		return
	}
	if sideInset > 0 {
		// same idea as in innerRoundingFillAnnularSector
		r.fillInsetRadialSector(target, float64(cx), float64(cy), 0, radius-rounding, angles, sideInset+rounding, rounding)
		return
	}

	distToFarCircTangent := math.Sqrt(radius*radius - 2*radius*rounding) // derived from d^2 + rounding^2 = (radius - rounding)^2
	farCenterX := distToFarCircTangent*angles.halfCos + rounding*angles.halfSin
	farCenterY := distToFarCircTangent*angles.halfSin - rounding*angles.halfCos

	nearDist := float32(math.Sqrt(nearCircDist*nearCircDist - rounding*rounding))
	r.opts.Uniforms["TangentDists"] = [2]float32{float32(nearDist), float32(distToFarCircTangent)}
	r.opts.Uniforms["NearCircDist"] = float32(nearCircDist)
	r.opts.Uniforms["OutRadius"] = float32(radius)
	r.opts.Uniforms["FarCircCenter"] = [2]float32{float32(farCenterX), float32(farCenterY)}

	minX, minY, maxX, maxY := circularSectorBounds(cx, cy, float32(radius), angles.startRads, angles.endRads)
	r.setDstRectCoords(minX, minY, maxX, maxY)
	r.setSrcOffsetsRotated(cx, cy, -math.Atan2(angles.centerSin, angles.centerCos))
	r.setFlatCustomVAs01(float32(angles.halfSin*(1.0/max(angles.halfCos, 0.0001))), float32(rounding))

	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderCircularSectorInner.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// fillInsetRadialSector draws a sector with its straight sides moved in by
// sideInset, and outwards rounding. past 180º, sideInset must be <= inRadius.
func (r *Renderer) fillInsetRadialSector(target *ebiten.Image, cx, cy, inRadius, outRadius float64, angles sectorAngles, sideInset, rounding float64) {
	// corner finds where a straight side meets the arc of the given radius. the
	// result is computed as if the sector were centered at (0, 0) and pointed
	// right, and fillRadialWedge moves and rotates it into place.
	corner := func(radius float64) (x, y float64) {
		// the perpendicular from the center to the side is sideInset long, so
		// the corner is sqrt(radius² - sideInset²) further along the side from
		// where the perpendicular meets it. max(0) absorbs float errors when
		// sideInset reaches the radius exactly
		along := math.Sqrt(max(0, radius*radius-sideInset*sideInset))
		x = sideInset*angles.halfSin + along*angles.halfCos
		y = along*angles.halfSin - sideInset*angles.halfCos
		return x, y
	}

	inX, inY := corner(inRadius)
	if angles.halfAperture < math.Pi/2 {
		sidesMeet := sideInset / angles.halfSin // distance from the center
		if sidesMeet >= outRadius {
			return // nothing left between the sides
		}
		if sidesMeet >= inRadius {
			inX, inY = sidesMeet, 0
		}
	}
	outX, outY := corner(outRadius)
	r.fillRadialWedge(target, cx, cy, inRadius, outRadius, angles, inX, inY, outX, outY, rounding)
}

// fillRadialWedge draws a sector with outwards rounding, given the inner and
// outer corners of one of its sides. the other side mirrors them. the corners
// are given as if the sector were centered at (0, 0) and pointed right.
func (r *Renderer) fillRadialWedge(target *ebiten.Image, cx, cy, inRadius, outRadius float64, angles sectorAngles, inX, inY, outX, outY, rounding float64) {
	minX, minY, maxX, maxY := radialWedgeBounds(cx, cy, outRadius, angles, inX, inY, outX, outY)
	margin := float32(rounding)
	minX -= margin
	maxX += margin
	minY -= margin
	maxY += margin

	r.setDstRectCoords(minX, minY, maxX, maxY)
	r.opts.Uniforms["Radiuses"] = [2]float32{float32(inRadius), float32(outRadius)}
	r.opts.Uniforms["InPoint"] = [2]float32{float32(inX), float32(inY)}
	r.opts.Uniforms["OutPoint"] = [2]float32{float32(outX), float32(outY)}

	r.setSrcOffsetsRotated(float32(cx), float32(cy), -angles.centerDir)
	r.setFlatCustomVAs01(float32(rounding), 0)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderRadialSectorSegment.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// FillEllipse draws a smooth filled ellipse.
//
// Notice: ellipses don't have a perfect SDF, so approximations can be very
// slightly bigger or smaller than the requested radiuses.
func (r *Renderer) FillEllipse(target *ebiten.Image, cx, cy, horzRadius, vertRadius float32, rads float64) {
	if r.skipEllipseRadii(horzRadius, vertRadius) {
		return
	}
	r.drawEllipse(target, shaderEllipse.Load(), cx, cy, horzRadius, vertRadius, 0, rads, 0, 0)
}

// FillEllipseSoft draws a filled ellipse like [Renderer.FillEllipse](), but
// with a soft edge. When positive, the soft radius extends [-softEdge,
// +softEdge] around the boundary, approximating a gaussian blur. When negative,
// the softening extends inwards [-softEdge, 0].
func (r *Renderer) FillEllipseSoft(target *ebiten.Image, cx, cy, horzRadius, vertRadius, softEdge float32, rads float64) {
	if r.skipEllipseRadii(horzRadius, vertRadius) {
		return
	}
	shader := shaderEllipseSoftBlur.Load()
	gain := float32(1.0)
	if softEdge < 0 {
		shader = shaderEllipseSoftIn.Load()
	} else {
		gain = softEllipseGain(horzRadius, vertRadius, softEdge)
	}
	// the soft shaders don't reach zero where they end, so the drawn area
	// gets an extra pixel of padding
	memo := r.memorizeColors()
	r.ScaleAlphaBy(gain)
	r.drawEllipse(target, shader, cx, cy, horzRadius, vertRadius, max(softEdge, 0)+1, rads, abs(softEdge), 0)
	r.restoreColors(memo)
}

// softEllipseGain is like [softCircleGain], for ellipses. The gaussian is the
// same in every direction, so the exact blur at the center is the average,
// over the directions, of the blur of the ellipse's radius in each one. A
// single factor is enough because it only matters for ellipses smaller than
// their blur, where the shader and a real blur both draw a similar blob that
// mostly differs in height. Separate gains for the sides and the tips were
// also tried, but they made more ellipses worse than better.
func softEllipseGain(horzRadius, vertRadius, softEdge float32) float32 {
	sigma := float64(softEdge) / 3
	minRadius := float64(min(horzRadius, vertRadius))
	if minRadius >= 4*sigma {
		return 1 // within 0.1/255 of the gain
	}

	// 8 directions over a quarter keep the average within 3/255
	const Directions = 8
	horz2, vert2 := float64(horzRadius*horzRadius), float64(vertRadius*vertRadius)
	exactCenter := 0.0
	for i := range Directions {
		sin, cos := math.Sincos((float64(i) + 0.5) / Directions * math.Pi / 2)
		radius2 := horz2 * vert2 / (vert2*cos*cos + horz2*sin*sin)
		exactCenter += -math.Expm1(-radius2/(2*sigma*sigma)) / Directions
	}
	shaderCenter := 0.5 * (1 + math.Erf(minRadius/sigma/math.Sqrt2))
	return float32(exactCenter / shaderCenter)
}

// StrokeEllipse draws an ellipse outline. If thickness > 0, the outline extends
// [-thickness/2, thickness/2] around the edge. If thickness < 0, the outline
// goes from [-thickness, 0].
func (r *Renderer) StrokeEllipse(target *ebiten.Image, cx, cy, horzRadius, vertRadius, thickness float32, rads float64) {
	r.strokeEllipse(target, shaderEllipseStroke.Load(), cx, cy, horzRadius, vertRadius, thickness, 0, rads)
}

// StrokeEllipseSoft draws an ellipse outline like [Renderer.StrokeEllipse](),
// but with a soft edge. When positive, the soft radius extends [-softEdge,
// +softEdge] around the boundary, approximating a gaussian blur. When negative,
// the softening extends inwards [-softEdge, 0].
func (r *Renderer) StrokeEllipseSoft(target *ebiten.Image, cx, cy, horzRadius, vertRadius, thickness, softEdge float32, rads float64) {
	shader := shaderEllipseStrokeSoftBlur.Load()
	if softEdge < 0 {
		shader = shaderEllipseStrokeSoftIn.Load()
	}

	// the blurred ring is the outer shape minus the hole, each with its own
	// gain like in FillEllipseSoft, measured as ellipses with the radii moved
	// to each edge. The colors carry the outer gain, so the shader only needs
	// the hole's gain relative to it
	gain := float32(1.0)
	if softEdge > 0 {
		inEdge, outEdge := ellipseStrokeEdges(thickness)
		gain = softEllipseGain(horzRadius+outEdge, vertRadius+outEdge, softEdge)
		holeGainRatio := float32(0.0)
		if min(horzRadius, vertRadius)+inEdge > 0 && gain > 0 {
			holeGainRatio = softEllipseGain(horzRadius+inEdge, vertRadius+inEdge, softEdge) / gain
		}
		r.opts.Uniforms["HoleGainRatio"] = holeGainRatio
	}

	// the soft shaders don't reach zero where they end, so the drawn area
	// gets an extra pixel of padding
	memo := r.memorizeColors()
	r.ScaleAlphaBy(gain)
	r.opts.Uniforms["BlurRadius"] = abs(softEdge)
	r.strokeEllipse(target, shader, cx, cy, horzRadius, vertRadius, thickness, max(softEdge, 0)+1, rads)
	r.restoreColors(memo)
	clear(r.opts.Uniforms)
}

// strokeEllipse draws the outline for [Renderer.StrokeEllipse]() and
// [Renderer.StrokeEllipseSoft](), with the draw area extended by margin.
func (r *Renderer) strokeEllipse(target *ebiten.Image, shader *ebiten.Shader, cx, cy, horzRadius, vertRadius, thickness, margin float32, rads float64) {
	if thickness == 0 || r.skipEllipseRadii(horzRadius, vertRadius) {
		return
	}
	inEdge, outEdge := ellipseStrokeEdges(thickness)
	r.drawEllipse(target, shader, cx, cy, horzRadius, vertRadius, outEdge+margin, rads, inEdge, outEdge)
}

// ellipseStrokeEdges returns the distances from the ellipse edge to the inner
// and outer edges of a stroke, as documented on [Renderer.StrokeEllipse]().
func ellipseStrokeEdges(thickness float32) (inEdge, outEdge float32) {
	if thickness < 0 {
		return thickness, 0
	}
	return -thickness / 2, thickness / 2
}

// skipEllipseRadii returns true if an ellipse with these radii can't be drawn.
// If a radius is negative, it also issues a warning.
func (r *Renderer) skipEllipseRadii(horzRadius, vertRadius float32) bool {
	if horzRadius < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, horzRadius)
	}
	if vertRadius < 0 {
		r.Warnings.report(WarnNegativeValueOpSkipped, vertRadius)
	}
	return horzRadius <= 0 || vertRadius <= 0
}

// internal rendering helper for Fill and Stroke Ellipse methods. customZ and
// customW go in the custom VAs after the radii.
func (r *Renderer) drawEllipse(target *ebiten.Image, shader *ebiten.Shader, cx, cy, horzRadius, vertRadius, margin float32, rads float64, customZ, customW float32) {
	// TODO: ColorIntrinsic could be supported later, both with rotated bounds
	// and with hulls, but it's not a priority
	if rads == 0 {
		r.setDstRectCoords(cx-horzRadius-margin, cy-vertRadius-margin, cx+horzRadius+margin, cy+vertRadius+margin)
		r.setSrcOffsets(cx, cy)
	} else {
		// growing the rotated bounds by margin on each side covers everything
		// up to margin outside the edge
		hRadiusF64, vRadiusF64 := float64(horzRadius), float64(vertRadius)
		rs, rc := math.Sincos(rads)
		halfWidth := float32(math.Hypot(hRadiusF64*rc, vRadiusF64*rs)) + margin
		halfHeight := float32(math.Hypot(hRadiusF64*rs, vRadiusF64*rc)) + margin
		r.setDstRectCoords(cx-halfWidth, cy-halfHeight, cx+halfWidth, cy+halfHeight)
		r.setSrcOffsetsRotated(cx, cy, rads)
	}
	r.setFlatCustomVAs(horzRadius, vertRadius, customZ, customW)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
}
