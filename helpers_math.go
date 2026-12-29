package shapes

import (
	"cmp"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var roFloat32Inf = float32(math.Inf(1))

func Float32Inf() float32 {
	return roFloat32Inf
}

// GoldenRatioGen generates a low-discrepancy sequence of values in [0...1).
// In visual applications, this kind of noise is often more adequate than
// others like white noise, since it has an even distribution that avoids
// the typical clumping of high-entropy sequences.
type GoldenRatioGen struct {
	n float64
}

// Reset restarts the sequence.
func (gen *GoldenRatioGen) Reset() {
	gen.n = 0
}

// Float64 returns the next [0...1) value in the sequence.
func (gen *GoldenRatioGen) Float64() float64 {
	const phi = 1.618033988749895 // golden ratio
	gen.n += 1.0
	if gen.n == 514230.0 {
		gen.n = 1.0
	}
	v := math.Mod(gen.n/phi, 1.0)
	return v
}

// RadsSpan returns the start and end angles (in radians) centered
// around centerDir. fillRate must be in [0...1].
//
// This is a helper function often used with [Renderer.FillCircSector]()
// and similar functions.
//
// See [RadsRight] constants for angle conventions and docs.
func RadsSpan[Float ~float64 | ~float32](centerDir Float, fillRate Float) (start, end Float) {
	if fillRate <= 0 {
		return centerDir, centerDir
	}
	if fillRate >= 1.0 {
		start := uradsAddCW(centerDir, math.Pi)
		return start, start + 2*Float(math.Pi)
	}

	centerDir = normURads(centerDir)
	ratePi := fillRate * math.Pi
	return uradsAddCW(centerDir, -ratePi), uradsAddCW(centerDir, ratePi)
}

func floorF32(x float32) float32 {
	i := float32(int(x))
	if i > x {
		return i - 1
	}
	return i
}

func ceilF32(x float32) float32 {
	i := float32(int(x))
	if i < x {
		return i + 1
	}
	return i
}

func roundF32ToInt(x float32) int {
	if x < 0 {
		return int(x - 0.5)
	}
	return int(x + 0.5)
}

func clamp[T cmp.Ordered](v, minValue, maxValue T) T {
	return min(max(v, minValue), maxValue)
}

func abs[Float float32 | float64](a Float) Float {
	if a < 0 {
		return -a
	}
	return a
}

func lerp[Float float32 | float64](a, b, t Float) Float {
	return a + t*(b-a)
}

func rotate[Float float32 | float64](x, y, sin, cos Float) (Float, Float) {
	return x*cos - y*sin, x*sin + y*cos
}

func maxMagnitude[Float float32 | float64](v, absMagnitude Float) Float {
	if v < 0 {
		if v > -absMagnitude {
			return -absMagnitude
		}
	} else if v < absMagnitude {
		return absMagnitude
	}
	return v
}

// umod returns the non-negative remainder of x mod m, similar
// to rust's [rem_euclid]. This is often used in the package for
// normalizing angles.
//
// [rem_euclid]: https://doc.rust-lang.org/std/primitive.f64.html#method.rem_euclid
func umod(x, m float64) float64 {
	r := math.Mod(x, m)
	if r < 0 {
		r += m
	}
	return r
}

// normURads calls [umod](r, 2*math.Pi) to normalize r to [0, 2*pi) range.
func normURads[Float ~float64 | ~float32](r Float) Float {
	if r >= 0 && r <= 2*math.Pi {
		return r
	}
	return Float(umod(float64(r), 2*math.Pi))
}

// Notice: geometry code is derived from etxt@v0.0.8 emask/helper_funcs.go

// Given two points of a line, it returns its A, B and C
// coefficients from the form "Ax + By + C = 0".
func toLinearFormABC[Float ~float32 | ~float64](ox, oy, fx, fy Float) (Float, Float, Float) {
	a, b, c := fy-oy, -(fx - ox), (fx-ox)*oy-(fy-oy)*ox
	return a, b, c
}

// If we had two line equations like this:
// >> a1*x + b1*y = c1
// >> a2*x + b2*y = c2
// We would apply cramer's rule to solve the system:
// >> x = (b2*c1 - b1*c2)/(b2*a1 - b1*a2)
// This function solves this system, but assuming c1 and c2 have
// a negative sign (ax + by + c = 0). It returns false if the lines
// are parallel.
func shortCramer[Float ~float32 | ~float64](a1, b1, c1, a2, b2, c2 Float) (Float, Float, bool) {
	xdiv := b2*a1 - b1*a2
	if xdiv == 0 {
		return 0, 0, false
	}

	// actual application of cramer's rule
	x := (b2*-c1 - b1*-c2) / xdiv
	y := (a2*c1 - a1*c2) / xdiv
	return x, y, true
}

// given a line equation in the form Ax + By + C = 0, it returns
// C1 and C2 such that two new line equations can be created that
// are parallel to the original line, but at distance 'dist' from it.
// It also returns hypot(a, b), which is the length of the line and
// can be useful in some contexts.
func parallelsAtDist[Float ~float32 | ~float64](a, b, c, dist Float) (Float, Float, Float) {
	norm := Float(math.Hypot(float64(a), float64(b)))
	if norm == 0 {
		return c, c, norm // degenerate case
	}
	shift := dist * norm
	return c - shift, c + shift, norm
}

func distToLineF32(coords, start, end PointF32) float32 {
	if start.X == end.X {
		return abs(coords.X - end.X)
	}
	if start.Y == end.Y {
		return abs(coords.Y - end.Y)
	}

	// given ax + by + c = 0, and point (x1, y1):
	// >> d = |ax1 + by1 + c|/sqrt(a² + b²)
	a, b, c := toLinearFormABC(start.X, start.Y, end.X, end.Y)
	return abs(a*coords.X+b*coords.Y+c) / float32(math.Sqrt(float64(a*a+b*b)))
}

func distToArcF32(coords, start, end PointF32, radius float32) float32 {
	panic("unimplemented")
}

func distToQuadF32(coords, start, end PointF32, cx, cy float32) float32 {
	panic("unimplemented")
}

func distToCubeF32(coords, start, end PointF32, cax, cay, cbx, cby float32) float32 {
	panic("unimplemented")
}

func snapEdges[Float ~float32 | ~float64](value, min, max, tolerance Float) Float {
	switch {
	case value+tolerance > max:
		return max
	case value-tolerance < min:
		return min
	default:
		return value
	}
}

// given an (origin, end) line and a thickness, it expands it into 4 points
func lineToQuad(origin, end PointF32, thickness float32) [4]PointF32 {
	var out [4]PointF32

	vd := end.Sub(origin)    // non-normalized direction vector
	vp := PtF32(vd.Y, -vd.X) // perpendicular vector
	length := vd.Length()
	if length < 1e-6 { // treat as point
		midpoint := origin.Add(end).Scale(0.5)
		shift := thickness / 2
		out[0] = midpoint.Add(PtF32(-shift, -shift)) // TL
		out[1] = midpoint.Add(PtF32(+shift, -shift)) // TR
		out[2] = midpoint.Add(PtF32(+shift, +shift)) // BR
		out[3] = midpoint.Add(PtF32(-shift, +shift)) // BL
		return out
	}

	// scale for vector normalization
	scale := thickness / (2 * length)

	// adjust bounding ends to include thickness rounding
	vds, vps := vd.Scale(scale), vp.Scale(scale)
	bo, bf := origin.Sub(vds), end.Add(vds)

	// compute bounding vertices applying the perpendicular offset
	out[0] = bo.Add(vps)
	out[1] = bf.Add(vps)
	out[2] = bf.Sub(vps)
	out[3] = bo.Sub(vps)
	return out
}

// gaussian elimination 8x8 homogeneous linear system solver
func gaussSolver8x8(sys [8][8]float32, weights [8]float32) [8]float32 {
	var x [8]float32
	for i := range 8 {
		// find pivot
		maxRow := i
		for k := i + 1; k < 8; k++ {
			if abs(sys[k][i]) > abs(sys[maxRow][i]) {
				maxRow = k
			}
		}

		// swap rows
		sys[i], sys[maxRow] = sys[maxRow], sys[i]
		weights[i], weights[maxRow] = weights[maxRow], weights[i]

		// eliminate
		for k := i + 1; k < 8; k++ {
			f := sys[k][i] / sys[i][i]
			for j := i; j < 8; j++ {
				sys[k][j] -= f * sys[i][j]
			}
			weights[k] -= f * weights[i]
		}
	}

	// substitution
	for i := 7; i >= 0; i-- {
		sum := float32(0)
		for j := i + 1; j < 8; j++ {
			sum += sys[i][j] * x[j]
		}
		x[i] = (weights[i] - sum) / sys[i][i]
	}

	return x
}

// points are given in clockwise order, from top-left.
// returned matrix is row-major order
func computeHomography(fromQuad, toQuad [4]PointF32) [9]float32 {
	var system [8][8]float32
	var weights [8]float32

	var i int
	for j, pt := range fromQuad {
		u, v := toQuad[j].X, toQuad[j].Y
		system[i+0] = [8]float32{pt.X, pt.Y, 1, 0, 0, 0, -u * pt.X, -u * pt.Y}
		system[i+1] = [8]float32{0, 0, 0, pt.X, pt.Y, 1, -v * pt.X, -v * pt.Y}
		weights[i+0] = u
		weights[i+1] = v
		i += 2
	}

	solutions := gaussSolver8x8(system, weights)
	var homography [9]float32
	_ = copy(homography[:], solutions[:])
	homography[8] = 1.0
	return homography
}

const apothemToCircumradius = 1.08239220029239396879944641073277884012214412675603088936259419 // https://oeis.org/A388455
const cos45 = 0.70710678118654752440084436210484903928483593768847403658833986                 // https://oeis.org/A010503

// appendCircOctagonVertices appends 9 vertices that can contain a circle of
// the given radius. The vertex order is: central vertex, then all outer
// vertices clockwise starting at the top. This is a 45º rotated octagon, which
// aligns triangles for coloring in a compatible manner with a
// top-left/bottom-right quad.
//
// the indices can be obtained with appendCircIndices(indices, 8)
func appendCircOctagonVertices(vertices []ebiten.Vertex, cx, cy float32, radius float32) []ebiten.Vertex {
	// unrolled calculations, this is a fairly common case
	axialDist := radius * apothemToCircumradius
	diagDist := axialDist * cos45
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy})                       // center
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy - axialDist})           // top
	vertices = append(vertices, ebiten.Vertex{DstX: cx + diagDist, DstY: cy - diagDist}) // top-right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + axialDist, DstY: cy})           // right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + diagDist, DstY: cy + diagDist}) // bottom-right
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy + axialDist})           // bottom
	vertices = append(vertices, ebiten.Vertex{DstX: cx - diagDist, DstY: cy + diagDist}) // bottom-left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - axialDist, DstY: cy})           // left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - diagDist, DstY: cy - diagDist}) // top-left
	return vertices
}

// appends the indices for a tessellated circle, assumming 0 is the center, and 1...N is
// the number of sides.
func appendCircIndices(indices []uint32, sides uint32) []uint32 {
	if sides <= 2 {
		panic("circle tessellation must have at least 3 sides")
	}
	for i := range uint32(sides) - 1 {
		indices = append(indices, 0, i+1, i+2)
	}
	indices = append(indices, 0, uint32(sides), 1)
	return indices
}

func appendCircStrokeOctagonVertices(vertices []ebiten.Vertex, cx, cy float32, radius float32, thickness float32) []ebiten.Vertex {
	// unrolled calculations, this is a fairly common case
	outRadius := (radius + thickness/2.0) * apothemToCircumradius
	inRadius := max(radius-thickness/2.0, 0.0)
	// No ceil needed: the analytical shader reaches zero at the boundary, so
	// every pixel center with non-zero output is inside it.
	inAxialDist, outAxialDist := inRadius, outRadius
	inDiagDist, outDiagDist := inRadius*cos45, outRadius*cos45
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy - outAxialDist})              // outer top
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy - inAxialDist})               // inner top
	vertices = append(vertices, ebiten.Vertex{DstX: cx + outDiagDist, DstY: cy - outDiagDist}) // outer top-right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + inDiagDist, DstY: cy - inDiagDist})   // inner top-right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + outAxialDist, DstY: cy})              // outer right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + inAxialDist, DstY: cy})               // inner right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + outDiagDist, DstY: cy + outDiagDist}) // outer bottom-right
	vertices = append(vertices, ebiten.Vertex{DstX: cx + inDiagDist, DstY: cy + inDiagDist})   // inner bottom-right
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy + outAxialDist})              // outer bottom
	vertices = append(vertices, ebiten.Vertex{DstX: cx, DstY: cy + inAxialDist})               // inner bottom
	vertices = append(vertices, ebiten.Vertex{DstX: cx - outDiagDist, DstY: cy + outDiagDist}) // outer bottom-left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - inDiagDist, DstY: cy + inDiagDist})   // inner bottom-left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - outAxialDist, DstY: cy})              // outer left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - inAxialDist, DstY: cy})               // inner left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - outDiagDist, DstY: cy - outDiagDist}) // outer top-left
	vertices = append(vertices, ebiten.Vertex{DstX: cx - inDiagDist, DstY: cy - inDiagDist})   // inner top-left
	return vertices
}

// appends the indices for a tessellated circle stroke, assumming that vertices
// are in outer, inner pairs, starting from top and going clockwise
func appendCircStrokeIndices(indices []uint32, sides uint32) []uint32 {
	if sides <= 2 {
		panic("circle stroke tessellation must have at least 3 sides")
	}
	for i := range uint32(sides) - 1 {
		s := i * 2
		indices = append(indices, s+0, s+2, s+1)
		indices = append(indices, s+1, s+2, s+3)
	}
	e := (uint32(sides) - 1) * 2
	indices = append(indices, e+0, 0, e+1)
	indices = append(indices, e+1, 0, 1)
	return indices
}

// precondition: angles must be normalized by normURads, outRadius >= inRadius
func radialSectorBounds(cx, cy float32, inRadius, outRadius float32, startRads, endRads float64) (minX, minY, maxX, maxY float32) {
	ss, sc := math.Sincos(startRads)
	es, ec := math.Sincos(endRads)
	ss32, sc32, es32, ec32 := float32(ss), float32(sc), float32(es), float32(ec)
	pi1x, pi1y := cx+inRadius*sc32, cy+inRadius*ss32
	po1x, po1y := cx+outRadius*sc32, cy+outRadius*ss32
	pi2x, pi2y := cx+inRadius*ec32, cy+inRadius*es32
	po2x, po2y := cx+outRadius*ec32, cy+outRadius*es32
	minX, minY = min(pi1x, po1x, pi2x, po2x), min(pi1y, po1y, pi2y, po2y)
	maxX, maxY = max(pi1x, po1x, pi2x, po2x), max(pi1y, po1y, pi2y, po2y)

	if uradsWithinCW(RadsRight, startRads, endRads) {
		maxX = cx + outRadius
	}
	if uradsWithinCW(RadsBottom, startRads, endRads) {
		maxY = cy + outRadius
	}
	if uradsWithinCW(RadsLeft, startRads, endRads) {
		minX = cx - outRadius
	}
	if uradsWithinCW(RadsTop, startRads, endRads) {
		minY = cy - outRadius
	}
	return minX, minY, maxX, maxY
}

// inX, inY, outX, outY are relative to centerDir = 0 (right).
func radialWedgeBounds(cx, cy, outRadius, inX, inY, outX, outY, dir, dirSin, dirCos float64) (minX, minY, maxX, maxY float32) {
	ri1x, ri1y := rotate(inX, inY, dirSin, dirCos)
	ri2x, ri2y := rotate(inX, -inY, dirSin, dirCos)
	ro1x, ro1y := rotate(outX, outY, dirSin, dirCos)
	ro2x, ro2y := rotate(outX, -outY, dirSin, dirCos)

	minX64, minY64 := min(ri1x, ri2x, ro1x, ro2x), min(ri1y, ri2y, ro1y, ro2y)
	maxX64, maxY64 := max(ri1x, ri2x, ro1x, ro2x), max(ri1y, ri2y, ro1y, ro2y)

	deltaRads := math.Atan2(outY, outX)
	startRads := uradsAddCW(dir, -deltaRads)
	outRads := uradsAddCW(dir, deltaRads)
	if uradsWithinCW(RadsRight, startRads, outRads) {
		maxX64 = outRadius
	}
	if uradsWithinCW(RadsBottom, startRads, outRads) {
		maxY64 = outRadius
	}
	if uradsWithinCW(RadsLeft, startRads, outRads) {
		minX64 = -outRadius
	}
	if uradsWithinCW(RadsTop, startRads, outRads) {
		minY64 = -outRadius
	}

	return float32(cx + minX64), float32(cy + minY64), float32(cx + maxX64), float32(cy + maxY64)
}

func circularSectorBounds(cx, cy, radius float32, startRads, endRads float64) (minX, minY, maxX, maxY float32) {
	expand := func(min, max, v float32) (float32, float32) {
		if v < min {
			return v, max
		}
		if v > max {
			return min, v
		}
		return min, max
	}

	ss, sc := math.Sincos(startRads)
	es, ec := math.Sincos(endRads)
	sx, ex := cx+radius*float32(sc), cx+radius*float32(ec)
	minX, maxX = min(sx, ex), max(sx, ex)
	sy, ey := cy+radius*float32(ss), cy+radius*float32(es)
	minY, maxY = min(sy, ey), max(sy, ey)
	minX, maxX = expand(minX, maxX, cx)
	minY, maxY = expand(minY, maxY, cy)

	if uradsWithinCW(RadsRight, startRads, endRads) {
		maxX = cx + radius
	}
	if uradsWithinCW(RadsBottom, startRads, endRads) {
		maxY = cy + radius
	}
	if uradsWithinCW(RadsLeft, startRads, endRads) {
		minX = cx - radius
	}
	if uradsWithinCW(RadsTop, startRads, endRads) {
		minY = cy - radius
	}
	return minX, minY, maxX, maxY
}

// uradsWithinCW returns whether 'rads' is within the clockwise segment [start, end],
// assumming that all angles are normalized in the [0, 2*pi) range (e.g. normURads)
func uradsWithinCW[Float ~float64 | ~float32](rads, start, end Float) bool {
	if start < end {
		return rads >= start && rads <= end
	}
	return rads >= start || rads <= end
}

func uradsDeltaCW[Float ~float64 | ~float32](start, end Float) Float {
	if end >= start {
		return end - start
	}
	return 2*math.Pi - start + end
}

// precondition: start is in [0, 2*pi) range, delta is in (-2*pi, 2*pi) range
func uradsAddCW[Float ~float64 | ~float32](start, delta Float) Float {
	total := start + delta
	if total > 2*math.Pi {
		total -= 2 * math.Pi
	} else if total < 0 {
		total += 2 * math.Pi
	}
	return total
}

// appendArcVertices appends the vertices of a strip of quads that contains
// the ring sector between inRadius and outRadius, from startRads clockwise by
// rads, centered at (0, 0). The vertices come in (inner, outer) pairs, to be
// indexed with appendStripIndices.
//
// Between the two ends, the pairs sit on fixed angles: with 8 sides, one
// every 45º, at 0º, 45º, 90º and so on. Only the end pairs follow the arc's
// angles, so moving the ends doesn't shift the others. More sides fit the arc
// more closely: see arcSidesForTolerance.
//
// endPad extends both ends outwards along the tangent, in pixels. When rads
// is 2*pi, the strip closes into a full ring that starts at angle 0, without
// padding.
//
// precondition: sides >= 3, 0 <= inRadius <= outRadius, rads in (0, 2*pi]
func appendArcVertices(vertices []ebiten.Vertex, inRadius, outRadius, startRads, rads float64, sides int, endPad float64) []ebiten.Vertex {
	step := 2 * math.Pi / float64(sides)
	outRadius /= math.Cos(step / 2)
	fullTurn := rads >= 2*math.Pi-1e-6
	if fullTurn {
		startRads, rads, endPad = 0, 2*math.Pi, 0
	}

	appendPair := func(rads, pad float64) {
		sin, cos := math.Sincos(rads)
		padX, padY := -pad*sin, pad*cos // clockwise tangent
		vertices = append(vertices,
			ebiten.Vertex{DstX: float32(inRadius*cos + padX), DstY: float32(inRadius*sin + padY)},
			ebiten.Vertex{DstX: float32(outRadius*cos + padX), DstY: float32(outRadius*sin + padY)},
		)
	}
	// the padding gets its own quad at each end, so that the end pairs stay on
	// the circles and the inner chords stay inside the inner edge
	first := len(vertices)
	if endPad > 0 {
		appendPair(startRads, -endPad)
	}
	appendPair(startRads, 0)
	for k := math.Floor(startRads/step) + 1; k*step < startRads+rads; k++ {
		appendPair(k*step, 0)
	}
	if fullTurn {
		vertices = append(vertices, vertices[first], vertices[first+1]) // exact wrap
		return vertices
	}
	appendPair(startRads+rads, 0)
	if endPad > 0 {
		appendPair(startRads+rads, endPad)
	}
	return vertices
}

// arcSidesForTolerance is a helper for appendArcVertices to bound the maximum
// distance from an arc's radius to the strip's outer vertices. It returns the
// sides needed to keep that distance within tolerance (and at least 3).
func arcSidesForTolerance(radius, tolerance float64) int {
	maxStep := 2 * math.Acos(radius/(radius+tolerance))
	return max(int(math.Ceil(2*math.Pi/maxStep)), 3)
}

// appendStripIndices appends the indices for a strip of quads, assuming that
// vertices are in pairs, like the ones from appendArcVertices.
func appendStripIndices(indices []uint32, numPairs int) []uint32 {
	for q := range uint32(numPairs - 1) {
		v := q * 2
		indices = append(indices, v+0, v+1, v+2, v+2, v+1, v+3)
	}
	return indices
}

func segmentIntersect(segA, segB segmentF32) (PointF32, bool) {
	segDirA, segDirB := segA.Dir(), segB.Dir()
	denom := segDirA.cross(segDirB)
	if abs(denom) < 1e-6 {
		return PointF32{}, false
	}

	originDir := segB.Origin.Sub(segA.Origin)
	tA := originDir.cross(segDirB) / denom
	tB := originDir.cross(segDirA) / denom
	if tA < 0 || tA > 1 || tB < 0 || tB > 1 {
		return PointF32{}, false
	}

	return segA.Origin.Add(segDirA.Scale(tA)), true
}

func lineSegmentIntersect(line lineF32, segment segmentF32) (PointF32, bool) {
	segDir := segment.Dir()
	denom := line.Dir.cross(segDir)
	if abs(denom) < 1e-6 {
		return PointF32{}, false
	}

	originDir := segment.Origin.Sub(line.Origin)
	tLine := originDir.cross(segDir) / denom
	tSeg := originDir.cross(line.Dir) / denom
	if tSeg < 0 || tSeg > 1 {
		return PointF32{}, false
	}

	return line.Origin.Add(line.Dir.Scale(tLine)), true
}

// (cx, cy) is a point on circle, (ox, oy) is an outside point.
// Circle center is assumed to be (0,0). this function will return
// (cx, cy) unless the line from c to o crosses another point
// in the circle first.
func lineCircIntersect(radius, cx, cy, ox, oy float64) (float64, float64) {
	dx, dy := ox-cx, oy-cy
	dd := dx*dx + dy*dy
	if dd == 0 {
		return cx, cy
	}

	// direct second root (t=0 is not relevant)
	t := -2.0 * (cx*dx + cy*dy) / dd

	// forward check
	if t > 0 {
		return cx + t*dx, cy + t*dy
	}

	return cx, cy
}

// circIntersect returns up to two intersection points between two circles.
// it returns two points as (x, y) pairs and the number of solutions (0, 1, or 2).
func circIntersect(acx, acy, aRadius, bcx, bcy, bRadius float64) ([2]float64, [2]float64, int) {
	dx, dy := bcx-acx, bcy-acy
	dc := math.Sqrt(dx*dx + dy*dy)

	// return 0 solutions if circles concentric or inside each other
	if dc == 0 || dc > aRadius+bRadius || dc < math.Abs(aRadius-bRadius) {
		return [2]float64{}, [2]float64{}, 0
	}

	// apothemA = distance from (acx, acy) to middle of the chord created
	// by the intersection line. we use the pythagorean theorem to write
	// two equations:
	//  > apothemA^2 + halfChord^2 = aRadius^2
	//  > (dc - apothemA)^2 + halfChord^2 = bRadius^2
	// we can cancel halfChord to find apothemA:
	//  > (dc - apothemA)^2 - bRadius^2 = apothemA^2 - aRadius^2
	//  > (dc - apothemA)^2 - apothemA^2 = bRadius^2 - aRadius^2
	//  => apply binomial theorem (a - b)^2 = a^2 - 2ab + b^2
	//  > dc^2 - 2*dc*apothemA + apothemA^2 - apothemA^2 = bRadius^2 - aRadius^2
	//  > -2*dc*apothemA = bRadius^2 - aRadius^2 - dc^2
	aRadiusSq, bRadiusSq := aRadius*aRadius, bRadius*bRadius
	apothemA := (aRadiusSq - bRadiusSq + dc*dc) / (2 * dc)
	halfChord := math.Sqrt(max(0, aRadiusSq-(apothemA*apothemA))) // trivial derivation

	// find chord midpoint through line intersection
	chordMidX := acx + apothemA*(dx/dc)
	chordMidY := acy + apothemA*(dy/dc)

	// tangent case
	if halfChord == 0 {
		return [2]float64{chordMidX, chordMidY}, [2]float64{chordMidX, chordMidY}, 1
	}

	// general case, offset chord midpoint to get the ends
	m := halfChord / dc
	xOffset, yOffset := -dy*m, dx*m
	chordO := [2]float64{chordMidX - xOffset, chordMidY - yOffset}
	chordF := [2]float64{chordMidX + xOffset, chordMidY + yOffset}
	return chordO, chordF, 2
}
