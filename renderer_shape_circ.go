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
// [Renderer.StrokeCircle](), [Renderer.FillCircSector]().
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
		// No ceil needed: the analytical shader reaches zero at the boundary, so
		// every pixel center with non-zero output is inside it.
		memo := r.prepareCircleHull(cx, cy, radius, colorMode, false)
		tox, toy := rectOriginF32(target.Bounds())
		r.setFlatCustomVAs(cx-tox, cy-toy, radius, 0.0)
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderCircle.Load(), &r.opts)
		r.vertices = r.vertices[:4]
		r.restoreColors(memo)
		r.restoreIndices()
	} else { // assume AABB
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		r.setDstRectCoords(cx-radius, cy-radius, cx+radius, cy+radius)
		tox, toy := rectOriginF32(target.Bounds())
		r.setFlatCustomVAs(cx-tox, cy-toy, radius, 0.0)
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
	}

	bounding, colorMode := r.readOptInFlagPair(Hull, ColorIntrinsic, flags...)
	if bounding == Hull {
		memo := r.prepareCircleHull(cx, cy, outRadius, colorMode, true)
		tox, toy := rectOriginF32(target.Bounds())
		r.setFlatCustomVAs(cx-tox, cy-toy, inRadius, abs(softEdge))
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
		r.vertices = r.vertices[:4]
		r.restoreColors(memo)
		r.restoreIndices()
	} else { // assume AABB
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		r.setDstRectCoords(cx-outRadius, cy-outRadius, cx+outRadius, cy+outRadius)
		tox, toy := rectOriginF32(target.Bounds())
		r.setFlatCustomVAs(cx-tox, cy-toy, inRadius, abs(softEdge))
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	}
}

// prepareCircleHull is a helper function for FillCircle and FillCircleSoft
// that sets up vertices and indices for a circle of the given radius, and
// returns the memorized colors to be restored after operation
func (r *Renderer) prepareCircleHull(cx, cy float32, radius float32, colorMode Flag, expandHull bool) [4][4]float32 {
	memo := r.memorizeColors()
	r.vertices = r.vertices[:0]
	r.vertices = appendCircOctagonVertices(r.vertices, cx, cy, radius, expandHull)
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
	r.opts.Uniforms["BlurRadius"] = abs(softEdge)
	r.strokeCircle(target, shader, cx, cy, radius, thickness, max(softEdge, 0), 1.0, flags...)
	clear(r.opts.Uniforms)
}

// strokeCircle draws the ring for [Renderer.StrokeCircle]() and
// [Renderer.StrokeCircleSoft](), extended by margin on both sides. Padding
// extends only the drawn area, not the color bounds.
func (r *Renderer) strokeCircle(target *ebiten.Image, shader *ebiten.Shader, cx, cy, radius, thickness, margin, padding float32, flags ...Flag) {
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

	bounding, colorMode := r.readOptInFlagPair(AABB, ColorIntrinsic, flags...)
	colorRadius := radius + thickness/2.0 + margin
	minX, minY := cx-colorRadius, cy-colorRadius
	maxX, maxY := cx+colorRadius, cy+colorRadius
	margin += padding
	outRadius := colorRadius + padding

	if bounding == AABB {
		if colorMode == ColorIntrinsic {
			r.Warnings.report(WarnIncompatibleFlag, colorMode)
		}
		r.setDstRectCoords(cx-outRadius, cy-outRadius, cx+outRadius, cy+outRadius)
		tox, toy := rectOriginF32(target.Bounds())
		r.setFlatCustomVAs(cx-tox, cy-toy, radius, thickness)
		target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	} else { // assume Hull
		memo := r.memorizeColors()
		r.vertices = r.vertices[:0]
		r.indices = r.indices[:0]

		singleColor := r.singleClr || r.opts.Blend == ebiten.BlendClear
		if radius-thickness/2-margin <= 0 { // collapse into filled circle
			r.vertices = appendCircOctagonVertices(r.vertices, cx, cy, outRadius, false)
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

		tox, toy := rectOriginF32(target.Bounds())
		r.setFlatCustomVAs(cx-tox, cy-toy, radius, thickness)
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
func (r *Renderer) StrokeArc(target *ebiten.Image, cx, cy, radius, startRads, endRads, thickness float64) {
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

	// shader
	r.setDstRectCoords(minX, minY, maxX, maxY)
	s, c := math.Sincos(delta / 2.0)
	r.setFlatCustomVAs(float32(c), float32(s), radius32, thick32)
	tox, toy := rectOriginF32(target.Bounds())
	r.opts.Uniforms["Center"] = [2]float32{cx32 - tox, cy32 - toy}
	s, c = math.Sincos(uradsAddCW(startRads, delta*0.5))
	r.opts.Uniforms["Rotation"] = [2]float32{float32(c), float32(s)}
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderArc.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

func (r *Renderer) fillCircularSector(target *ebiten.Image, cx, cy float32, radius, startRads, endRads, rounding float64) {
	if rounding >= 0 {
		panic("unimplemented")
	}
	centralAngle := uradsDeltaCW(startRads, endRads)
	halfCtrAngle := centralAngle * 0.5
	centerDir := uradsAddCW(startRads, halfCtrAngle)
	halfCtrAngleSin, halfCtrAngleCos := math.Sincos(halfCtrAngle)
	centerDirSin, centerDirCos := math.Sincos(centerDir)

	r.innerRoundingFillCircularSector(target, cx, cy, startRads, endRads, radius, centerDirSin, centerDirCos, halfCtrAngleSin, halfCtrAngleCos, -rounding)
}

func (r *Renderer) innerRoundingFillCircularSector(target *ebiten.Image, cx, cy float32, startRads, endRads, radius, centerDirSin, centerDirCos, halfCtrAngleSin, halfCtrAngleCos, rounding float64) {
	if rounding <= 0 {
		panic("rounding <= 0")
	}

	nearCircDist := rounding / halfCtrAngleSin
	if nearCircDist+rounding >= radius {
		pointRadius := radius - nearCircDist // rounding - (nearCircDist + rounding - radius)
		if pointRadius > 0 {
			pointDist := radius - (rounding+pointRadius)*0.5
			pcx, pcy := centerDirCos*pointDist, centerDirSin*pointDist
			r.FillCircle(target, cx+float32(pcx), cy+float32(pcy), float32(pointRadius))
		}
		return
	}

	distToFarCircTangent := math.Sqrt(radius*radius - 2*radius*rounding) // derived from d^2 + rounding^2 = (radius - rounding)^2
	farCenterX := distToFarCircTangent*halfCtrAngleCos + rounding*halfCtrAngleSin
	farCenterY := distToFarCircTangent*halfCtrAngleSin - rounding*halfCtrAngleCos

	nearDist := float32(math.Sqrt(nearCircDist*nearCircDist - rounding*rounding))
	r.opts.Uniforms["TangentDists"] = [2]float32{float32(nearDist), float32(distToFarCircTangent)}
	r.opts.Uniforms["NearCircDist"] = float32(nearCircDist)
	r.opts.Uniforms["OutRadius"] = float32(radius)
	r.opts.Uniforms["FarCircCenter"] = [2]float32{float32(farCenterX), float32(farCenterY)}
	r.opts.Uniforms["Rotation"] = [2]float32{float32(centerDirCos), float32(centerDirSin)}

	r.setFlatCustomVAs(cx, cy, float32(halfCtrAngleSin*(1.0/max(halfCtrAngleCos, 0.0001))), float32(rounding))
	minX, minY, maxX, maxY := circularSectorBounds(cx, cy, float32(radius), startRads, endRads)
	r.setDstRectCoords(minX, minY, maxX, maxY)

	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderCircularSectorInner.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// fillRadialWedge draws a circular sector/annulus with the contact points at the inner
// and outer radius being controlled by inAperture and outAperture, which must be in
// [0..2*Pi]. inner rounding is not implemented because of analytical geometry skill
// issue with the many edge cases.
func (r *Renderer) fillRadialWedge(target *ebiten.Image, cx, cy, inRadius, outRadius, centerDir, inAperture, outAperture, rounding float64) {
	inRadius = warnZeroNegativeValue(r, inRadius)
	outRadius = warnZeroNegativeValue(r, outRadius)
	if inRadius == outRadius && rounding <= 0 {
		return
	}
	if inRadius > outRadius {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float64{inRadius, outRadius})
		return
	}
	if inAperture > 2*math.Pi || inAperture < 0.0 {
		r.Warnings.report(WarnInvalidApertureClamped, inAperture)
		inAperture = clamp(inAperture, 0.0, 2.0*math.Pi)
	}
	if outAperture > 2*math.Pi || outAperture < 0.0 {
		r.Warnings.report(WarnInvalidRateClamped, outAperture)
		outAperture = clamp(outAperture, 0.0, 2.0*math.Pi)
	}

	// compute in and out radius points relative to centerDir = 0 (right)
	inSin, inCos := math.Sincos(inAperture / 2.0)
	outSin, outCos := math.Sincos(outAperture / 2.0)
	inX, inY := inCos*inRadius, inSin*inRadius
	outX, outY := outCos*outRadius, outSin*outRadius

	// perform line-circle intersection to clamp the in point to the
	// nearest side of the outer point (within the in circle)
	inX, inY = lineCircIntersect(inRadius, inX, inY, outX, outY)

	centerDirSin, centerDirCos := math.Sincos(centerDir)
	r.innerFillRadialWedge(target, cx, cy, inRadius, outRadius, centerDir, centerDirSin, centerDirCos, inX, inY, outX, outY, rounding)
}

// precondition: inX, inY, outX and outY given relative to centerDir = 0 (right), distances match inRadius and outRadius
func (r *Renderer) innerFillRadialWedge(target *ebiten.Image, cx, cy, inRadius, outRadius, centerDir, centerDirSin, centerDirCos, inX, inY, outX, outY, rounding float64) {
	minX, minY, maxX, maxY := radialWedgeBounds(cx, cy, outRadius, inX, inY, outX, outY, centerDir, centerDirSin, centerDirCos)
	margin := float32(rounding)
	minX -= margin
	maxX += margin
	minY -= margin
	maxY += margin

	r.setDstRectCoords(float32(minX), float32(minY), float32(maxX), float32(maxY))
	r.opts.Uniforms["Radiuses"] = [2]float32{float32(inRadius), float32(outRadius)}
	r.opts.Uniforms["InPoint"] = [2]float32{float32(inX), float32(inY)}
	r.opts.Uniforms["OutPoint"] = [2]float32{float32(outX), float32(outY)}
	r.opts.Uniforms["Rotation"] = [2]float32{float32(centerDirCos), float32(centerDirSin)}

	tox, toy := rectOriginF32(target.Bounds())
	r.setFlatCustomVAs(float32(cx)-tox, float32(cy)-toy, float32(rounding), 0)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderRadialSectorSegment.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// FillRadialSector draws a smooth radial sector.
//   - Use inRadius = 0 for pie shapes (circular sectors).
//   - Use inRadius > 0 for rings (annular sectors).
//
// Rounding can be positive for outwards rounding, or negative for inwards
// rounding. Notice that inwards rounding requires non-trivial CPU
// precalculations and different shaders from outwards or no rounding.
//
// Consider [RadsSpan]() if you need to derive (startRads, endRads) from a
// central direction.
//
// See [RadsRight] constants for angle conventions and docs.
func (r *Renderer) FillRadialSector(target *ebiten.Image, cx, cy, inRadius, outRadius float32, startRads, endRads float64, rounding float32) {
	if inRadius >= outRadius || outRadius < 0 || startRads == endRads {
		return // skip empty draws
	}
	inRadius = warnZeroNegativeValue(r, inRadius)
	outRadius = warnZeroNegativeValue(r, outRadius)
	if inRadius == outRadius {
		return
	}
	if inRadius > outRadius {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{inRadius, outRadius})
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
	r.internalFillRadialSector(target, cx, cy, inRadius, outRadius, startRads, endRads, rounding)
}

// precondition: angles are normalized to [0, 2*pi)
func (r *Renderer) internalFillRadialSector(target *ebiten.Image, cx, cy, inRadius, outRadius float32, startRads, endRads float64, rounding float32) {
	if rounding < 0 {
		if inRadius == 0 {
			r.fillCircularSector(target, cx, cy, float64(outRadius), startRads, endRads, float64(rounding))
		} else {
			r.innerRoundingFillAnnularSector(target, float64(cx), float64(cy), float64(inRadius), float64(outRadius), startRads, endRads, float64(-rounding))
		}
		return
	}

	centralAngle := uradsDeltaCW(startRads, endRads)
	halfCtrAngle := centralAngle * 0.5
	centerDir := uradsAddCW(startRads, halfCtrAngle)
	halfCtrAngleSin, halfCtrAngleCos := math.Sincos(halfCtrAngle)

	pieMinX, pieMinY, pieMaxX, pieMaxY := radialSectorBounds(cx, cy, inRadius, outRadius, startRads, endRads)
	if rounding > 0 {
		pieMinX -= rounding
		pieMinY -= rounding
		pieMaxX += rounding
		pieMaxY += rounding
	}

	r.setDstRectCoords(float32(pieMinX), float32(pieMinY), float32(pieMaxX), float32(pieMaxY))
	r.opts.Uniforms["WedgeNormal"] = [2]float32{float32(halfCtrAngleSin), float32(halfCtrAngleCos)}
	r.opts.Uniforms["InRadius"] = inRadius
	r.opts.Uniforms["Rounding"] = rounding
	tox, toy := rectOriginF32(target.Bounds())
	r.setFlatCustomVAs(cx-tox, cy-toy, float32(centerDir), outRadius)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderRadialSector.Load(), &r.opts)
	clear(r.opts.Uniforms)
}

// precondition: rounding must be > 0. ws, wc are sin and cos of halfDelta
func (r *Renderer) innerRoundingFillAnnularSector(target *ebiten.Image, cx, cy, inRadius, outRadius, startRads, endRads, rounding float64) {
	if rounding <= 0 {
		panic("rounding <= 0")
	}

	// shrink radiuses
	arcCollapse := -min((outRadius-inRadius)-rounding*2, 0)
	if arcCollapse == 0 {
		inRadius += rounding
		outRadius -= rounding
	} else if arcCollapse >= rounding {
		return // nothing to draw, shape fully collapsed
	} else { // partial collapse, in/out radius become the same and expansion starts to shrink
		outRadius = inRadius + (outRadius-inRadius)/2.0
		inRadius = outRadius
		// effective rounding will become rounding - arcCollapse for the arc,
		// but full rounding still has to be applied to the cut itself
	}

	if rounding > 2*inRadius || inRadius <= 0 {
		panic("unreachable")
	}

	// compute cut sector origin, which is displaced alongside centerDir
	centralAngle := uradsDeltaCW(startRads, endRads)
	halfCtrAngle := centralAngle * 0.5
	centerDir := uradsAddCW(startRads, halfCtrAngle)
	halfCtrAngleSin, halfCtrAngleCos := math.Sincos(halfCtrAngle)
	dirOffset := rounding / halfCtrAngleSin
	cds, cdc := math.Sincos(centerDir)

	// handle shape collapses
	if dirOffset >= inRadius && halfCtrAngle < math.Pi/2 {
		// note: when aperture is very large, point and circular sector collapse can't
		// happen. we check delta < math.Pi as a broad estimate, but I'm not sure this is
		// always correct / sufficient.
		outRadius += rounding
		r.innerRoundingFillCircularSector(target, float32(cx), float32(cy), startRads, endRads, outRadius, cds, cdc, halfCtrAngleSin, halfCtrAngleCos, rounding)
		return
	}

	var relInCut, relOutCut [2]float64
	if inRadius > 0 {
		relInCut, _, _ = circIntersect(0, 0, inRadius, halfCtrAngleCos*inRadius, halfCtrAngleSin*inRadius, rounding)
	} else { // inRadius <= 0, treat separately as a collapsed pie
		relInCut[0], relInCut[1] = dirOffset, 0
	}

	relOutCut, _, _ = circIntersect(0, 0, outRadius, halfCtrAngleCos*outRadius, halfCtrAngleSin*outRadius, rounding)
	r.innerFillRadialWedge(target, cx, cy, inRadius, outRadius, centerDir, cds, cdc, relInCut[0], relInCut[1], relOutCut[0], relOutCut[1], rounding-arcCollapse)
}

// FillEllipse draws a smooth filled ellipse.
//
// Notice: ellipses don't have a perfect SDF, so approximations can be very
// slightly bigger or smaller than the requested radiuses.
func (r *Renderer) FillEllipse(target *ebiten.Image, cx, cy, horzRadius, vertRadius float32, rads float64) {
	if r.skipEllipseRadii(horzRadius, vertRadius) {
		return
	}
	r.drawEllipse(target, shaderEllipse.Load(), cx, cy, horzRadius, vertRadius, 0, rads)
	clear(r.opts.Uniforms)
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
	if softEdge < 0 {
		shader = shaderEllipseSoftIn.Load()
	}
	// the soft shaders don't reach zero where they end, so the drawn area
	// gets an extra pixel of padding
	r.opts.Uniforms["BlurRadius"] = abs(softEdge)
	r.drawEllipse(target, shader, cx, cy, horzRadius, vertRadius, max(softEdge, 0)+1, rads)
	clear(r.opts.Uniforms)
}

// StrokeEllipse draws an ellipse outline. If thickness > 0, the outline extends
// [-thickness/2, thickness/2] around the edge. If thickness < 0, the outline
// goes from [-thickness, 0].
func (r *Renderer) StrokeEllipse(target *ebiten.Image, cx, cy, horzRadius, vertRadius, thickness float32, rads float64) {
	r.strokeEllipse(target, shaderEllipseStroke.Load(), cx, cy, horzRadius, vertRadius, thickness, 0, rads)
	clear(r.opts.Uniforms)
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

	// the soft shaders don't reach zero where they end, so the drawn area
	// gets an extra pixel of padding
	r.opts.Uniforms["BlurRadius"] = abs(softEdge)
	r.strokeEllipse(target, shader, cx, cy, horzRadius, vertRadius, thickness, max(softEdge, 0)+1, rads)
	clear(r.opts.Uniforms)
}

// strokeEllipse draws the outline for [Renderer.StrokeEllipse]() and
// [Renderer.StrokeEllipseSoft](), with the draw area extended by margin.
func (r *Renderer) strokeEllipse(target *ebiten.Image, shader *ebiten.Shader, cx, cy, horzRadius, vertRadius, thickness, margin float32, rads float64) {
	if thickness == 0 || r.skipEllipseRadii(horzRadius, vertRadius) {
		return
	}
	inEdge, outEdge := -thickness/2, thickness/2
	if thickness < 0 {
		inEdge, outEdge = thickness, 0
	}
	r.opts.Uniforms["InEdge"] = inEdge
	r.opts.Uniforms["OutEdge"] = outEdge
	r.drawEllipse(target, shader, cx, cy, horzRadius, vertRadius, outEdge+margin, rads)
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

// internal rendering helper for Fill and Stroke Ellipse methods
func (r *Renderer) drawEllipse(target *ebiten.Image, shader *ebiten.Shader, cx, cy, horzRadius, vertRadius, margin float32, rads float64) {
	if rads == 0 {
		r.setDstRectCoords(cx-horzRadius-margin, cy-vertRadius-margin, cx+horzRadius+margin, cy+vertRadius+margin)
		r.opts.Uniforms["Radians"] = 0
	} else {
		// growing the rotated bounds by margin on each side covers everything
		// up to margin outside the edge
		hRadiusF64, vRadiusF64 := float64(horzRadius), float64(vertRadius)
		rs, rc := math.Sincos(rads)
		halfWidth := float32(math.Hypot(hRadiusF64*rc, vRadiusF64*rs)) + margin
		halfHeight := float32(math.Hypot(hRadiusF64*rs, vRadiusF64*rc)) + margin
		r.setDstRectCoords(cx-halfWidth, cy-halfHeight, cx+halfWidth, cy+halfHeight)
		r.opts.Uniforms["Radians"] = rads
	}
	tox, toy := rectOriginF32(target.Bounds())
	r.setFlatCustomVAs(cx-tox, cy-toy, horzRadius, vertRadius)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
}
