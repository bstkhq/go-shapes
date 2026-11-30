package shapes

import "math"

// this file contains helpers for shape_poly functions, currently only for
// rect SDF collapse calculations.

// rectSDFMargins returns the symmetrical margins for a rectangular SDF with
// inward rounding. support specifies how far the bounds might expand past the
// rounded outline, e.g. soft edges. Both inward rounding and support must be
// non-negative.
//
// Each margin is relative to the original rectangle. Positive values expand
// the bounds (only possible with positive support), and negative values pull
// them inward (inner rounding rect collapse).
//
// visible is false on complete inward rounding collapse.
func rectSDFMargins(w, h, inRounding, support float32) (horzMargin, vertMargin float32, visible bool) {
	halfW, halfH := w/2, h/2

	// compare max rounding before full collapse to given rounding
	collapseRounding := halfW + halfH + support + float32(math.Sqrt(float64(2*(halfW+support)*(halfH+support))))
	if inRounding >= collapseRounding {
		return -halfW, -halfH, false
	}

	horzMargin, vertMargin = support, support
	// when inRounding exceeds half the width or the height, the rounded arcs
	// intersect and make the shape collapse, leading to negative margins
	// unless support is also large enough to offset the collapse.
	if inRounding > halfH {
		radicand := 2*inRounding*(support+halfH) + support*support - halfH*halfH
		horzMargin = -inRounding + float32(math.Sqrt(float64(radicand)))
	}
	if inRounding > halfW {
		radicand := 2*inRounding*(support+halfW) + support*support - halfW*halfW
		vertMargin = -inRounding + float32(math.Sqrt(float64(radicand)))
	}
	return horzMargin, vertMargin, true
}

// rect4RSDFMargins is a more advanced version of [rectSDFMargins] where each
// corner's rounding can be specified separately. Inward roundings are given
// in clockwise order, starting at top-left.
func rect4RSDFMargins(w, h float32, inTL, inTR, inBR, inBL float32) (margins Margins, visible bool) {
	if w <= 0 || h <= 0 { // already empty bounds
		hw, hh := w/2.0, h/2.0 // half width/height
		return Margins{Left: -hw, Right: -hw, Top: -hh, Bottom: -hh}, false
	}

	// base case: rounding fits within the current bounds
	if inTL+inTR <= w && inBL+inBR <= w && inTL+inBL <= h && inTR+inBR <= h {
		return Margins{}, true // no collapse
	}

	// all roundings equal: handle through rectSDFMargins
	if inTL == inTR && inTL == inBR && inTL == inBL {
		horzMargin, vertMargin, visible := rectSDFMargins(w, h, inTL, 0)
		return NewMargins(horzMargin, vertMargin), visible
	}

	// compute how far one side moves inward. For the left side, the near
	// corners are top-left and bottom-left, and the far corners are top-right
	// and bottom-right. The other calls rotate this layout
	sideInset := func(maxInset, fitLength, nearUpper, nearLower, farUpper, farLower float64) float64 {
		// Start with the larger inset required by the two near corners individually.
		nearInset := roundedCornerYAtX(max(nearUpper, nearLower), fitLength)
		// Check the adjacent pair and then both diagonal pairs. Each check
		// starts at the minimum inset required by the preceding checks.
		adjacentInset := adjacentCornerInset(nearInset, maxInset, fitLength, nearUpper, nearLower)
		diagonalInset := diagonalCornerInset(adjacentInset, maxInset, fitLength, nearUpper, farLower)
		return diagonalCornerInset(diagonalInset, maxInset, fitLength, nearLower, farUpper)
	}

	// if left and right insets overlap, width collapses
	wF64, hF64 := float64(w), float64(h)
	tlF64, trF64, brF64, blF64 := float64(inTL), float64(inTR), float64(inBR), float64(inBL)
	margins.Left = -float32(sideInset(wF64, hF64, tlF64, blF64, trF64, brF64))
	margins.Right = -float32(sideInset(wF64, hF64, trF64, brF64, tlF64, blF64))
	if w+margins.Left+margins.Right <= 0 {
		return margins, false // horz collapse
	}

	// if top and bottom insets overlap, height collapses
	margins.Top = -float32(sideInset(hF64, wF64, tlF64, trF64, blF64, brF64))
	margins.Bottom = -float32(sideInset(hF64, wF64, blF64, brF64, tlF64, trF64))
	if h+margins.Top+margins.Bottom <= 0 {
		return margins, false // vert collapse
	}
	return margins, true
}

// adjacentCornerInset checks two corners on the side being fitted. Both arcs
// are sampled at minInset, which already accounts for the individual corners
// and any earlier pair checks.
func adjacentCornerInset(minInset, maxInset, fitLength, firstRadius, secondRadius float64) float64 {
	// A sharp corner was covered by the individual-corner check. If the
	// radii fit across the side, the arcs cannot require any extra inset.
	if minInset >= maxInset || firstRadius == 0 || secondRadius == 0 || firstRadius+secondRadius <= fitLength {
		return minInset
	}
	if roundedCornerYAtX(firstRadius, minInset)+roundedCornerYAtX(secondRadius, minInset) <= fitLength+1e-12*fitLength {
		return minInset
	}

	first := cornerQuarterArc{centerX: firstRadius, centerY: firstRadius, radius: firstRadius, xSign: -1, ySign: -1}
	second := cornerQuarterArc{centerX: secondRadius, centerY: fitLength - secondRadius, radius: secondRadius, xSign: -1, ySign: 1}
	return firstArcIntersectionX(first, second, minInset, maxInset)
}

// diagonalCornerInset checks a corner on the side being fitted against the
// diagonally opposite corner. Their sample positions are measured from
// opposite sides, so they add up to maxInset.
func diagonalCornerInset(minInset, maxInset, fitLength, nearRadius, farRadius float64) float64 {
	if minInset >= maxInset || nearRadius == 0 || farRadius == 0 || nearRadius+farRadius <= fitLength {
		return minInset
	}
	farX := maxInset - minInset
	if roundedCornerYAtX(nearRadius, minInset)+roundedCornerYAtX(farRadius, farX) <= fitLength+1e-12*fitLength {
		return minInset
	}

	near := cornerQuarterArc{centerX: nearRadius, centerY: nearRadius, radius: nearRadius, xSign: -1, ySign: -1}
	far := cornerQuarterArc{centerX: maxInset - farRadius, centerY: fitLength - farRadius, radius: farRadius, xSign: 1, ySign: 1}
	return firstArcIntersectionX(near, far, minInset, maxInset)
}

// xSign and ySign point from the circle center into the quarter containing
// the arc.
type cornerQuarterArc struct {
	centerX, centerY, radius float64
	xSign, ySign             float64
}

// firstArcIntersectionX returns the smallest intersection x within the given
// range on both quarter arcs. It returns maxX if no such intersection exists.
func firstArcIntersectionX(first, second cornerQuarterArc, minX, maxX float64) float64 {
	point1, point2, count := circIntersect(first.centerX, first.centerY, first.radius, second.centerX, second.centerY, second.radius)
	points := [2][2]float64{point1, point2}
	for _, point := range points[:count] {
		x, y := point[0], point[1]
		if x >= minX && x < maxX &&
			first.xSign*(x-first.centerX) >= 0 && first.ySign*(y-first.centerY) >= 0 &&
			second.xSign*(x-second.centerX) >= 0 && second.ySign*(y-second.centerY) >= 0 {
			maxX = x
		}
	}
	return maxX
}

// Given a radius, this function interprets it as a curve and returns the
// vertical distance to the curve at the given x. The curve starts at (0,
// radius), and falls along a quarter circle to (radius, 0).
func roundedCornerYAtX(radius, x float64) float64 {
	if x >= radius {
		return 0
	}
	// rewrite radius - sqrt(x*(2*radius-x)) to avoid subtracting nearly
	// equal values near the end of the arc.
	xToCenter := radius - x
	return xToCenter * xToCenter / (radius + math.Sqrt(x*(2*radius-x)))
}
