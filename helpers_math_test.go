package shapes

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

func TestFloorCeilF32(t *testing.T) {
	tests := []struct {
		value float32
		floor float32
		ceil  float32
	}{
		{-1.75, -2, -1},
		{-1, -1, -1},
		{-0.25, -1, 0},
		{0, 0, 0},
		{0.25, 0, 1},
		{1, 1, 1},
		{1.75, 1, 2},
	}

	for _, test := range tests {
		if got := floorF32(test.value); got != test.floor {
			t.Errorf("floorF32(%v): got %v, want %v", test.value, got, test.floor)
		}
		if got := ceilF32(test.value); got != test.ceil {
			t.Errorf("ceilF32(%v): got %v, want %v", test.value, got, test.ceil)
		}
	}
}

func TestGaussSolver8x8(t *testing.T) {
	const tolerance float32 = 1e-6

	var tests = []struct {
		system    [8][8]float32
		weights   [8]float32
		solutions [8]float32
	}{
		{
			system: [8][8]float32{
				{1, 0, 0, 0, 0, 0, 0, 0},
				{0, 1, 0, 0, 0, 0, 0, 0},
				{0, 0, 1, 0, 0, 0, 0, 0},
				{0, 0, 0, 1, 0, 0, 0, 0},
				{0, 0, 0, 0, 1, 0, 0, 0},
				{0, 0, 0, 0, 0, 1, 0, 0},
				{0, 0, 0, 0, 0, 0, 1, 0},
				{0, 0, 0, 0, 0, 0, 0, 1},
			},
			weights:   [8]float32{1, 2, 3, 4, 5, 6, 7, 8},
			solutions: [8]float32{1, 2, 3, 4, 5, 6, 7, 8},
		},

		{
			system: [8][8]float32{
				{1, 1, 0, 0, 0, 0, 0, 0},
				{1, -1, 0, 0, 0, 0, 0, 0},
				{0, 0, 1, 0, 0, 0, 0, 0},
				{0, 0, 0, 1, 0, 0, 0, 0},
				{0, 0, 0, 0, 1, 0, 0, 0},
				{0, 0, 0, 0, 0, 1, 0, 0},
				{0, 0, 0, 0, 0, 0, 1, 0},
				{0, 0, 0, 0, 0, 0, 0, 1},
			},
			weights:   [8]float32{3, 1, 5, 6, 7, 8, 9, 10},
			solutions: [8]float32{2, 1, 5, 6, 7, 8, 9, 10},
		},
	}

	for i, test := range tests {
		solutions := gaussSolver8x8(test.system, test.weights)
		if !similarSliceF32(solutions[:], test.solutions[:], tolerance) {
			t.Fatalf("test #%d, expected %v, got %v", i, test.solutions, solutions)
		}
	}
}

func similarSliceF32(a, b []float32, tolerance float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if abs(a[i]-b[i]) < tolerance {
			continue // positive logic for NaNs
		}
		return false
	}
	return true
}

func TestComputeHomography(t *testing.T) {
	const tolerance float32 = 0.001

	uvQuad := [4]PointF32{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}
	var tests = []struct {
		fromQuad  [4]PointF32
		outMatrix [9]float32
	}{
		{
			fromQuad: [4]PointF32{{0, 0}, {1, 0}, {1, 1}, {0, 1}},
			outMatrix: [9]float32{
				1, 0, 0,
				0, 1, 0,
				0, 0, 1,
			},
		},
		{ // scale
			fromQuad: [4]PointF32{{0, 0}, {2, 0}, {2, 2}, {0, 2}},
			outMatrix: [9]float32{
				0.5, 0, 0,
				0, 0.5, 0,
				0, 0, 1,
			},
		},
		{ // translate
			fromQuad: [4]PointF32{{1, 1}, {2, 1}, {2, 2}, {1, 2}},
			outMatrix: [9]float32{
				1, 0, -1,
				0, 1, -1,
				0, 0, 1,
			},
		},
		{ // scale and translate
			fromQuad: [4]PointF32{{1, 1}, {3, 1}, {3, 3}, {1, 3}},
			outMatrix: [9]float32{
				0.5, 0, -0.5,
				0, 0.5, -0.5,
				0, 0, 1,
			},
		},
		{ // 90 degs rotation
			fromQuad: [4]PointF32{{1, 0}, {1, 1}, {0, 1}, {0, 0}},
			outMatrix: [9]float32{
				0, 1, 0,
				-1, 0, 1,
				0, 0, 1,
			},
		},
		{ // perspective transform, wider bottom trapezoid
			fromQuad: [4]PointF32{{0, 0}, {1, 0}, {1.5, 1}, {-0.5, 1}},
			outMatrix: [9]float32{
				1, 0.5, 0,
				0, 2, 0,
				0, 1, 1,
			},
		},
		{ // arbitrary perspective transform
			fromQuad: [4]PointF32{{0, 0}, {1.5, 0.1}, {1.1, 1.2}, {-0.2, 0.9}},
			outMatrix: [9]float32{ // ~approx
				0.827844, 0.183965, 0,
				-0.06694, 1.004189, 0,
				0.176956, -0.052721, 1,
			},
		},
	}

	for i, test := range tests {
		matrix := computeHomography(test.fromQuad, uvQuad)
		if !similarSliceF32(test.outMatrix[:], matrix[:], tolerance) {
			t.Fatalf("test #%d, expected %v, got %v", i, test.outMatrix, matrix)
		}
	}
}

// appendArcVertices must return a strip that covers its whole ring sector, and
// endPad past each end, while its outer vertices stay within the tolerance
// given to arcSidesForTolerance. The sectors are random, and include full
// rings, inner radius 0, and radii small next to the tolerance, which only get
// 3 to 5 sides.
func TestAppendArcVertices(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := range 2000 {
		// random parameters. every 4th one has inner radius 0, every 8th is a
		// full ring, and every other one has 1px of end padding
		outRadius := 1 + rng.Float64()*200
		inRadius := rng.Float64() * outRadius
		if i%4 == 0 {
			inRadius = 0
		}
		startRads := (2*rng.Float64() - 1) * 2 * math.Pi
		rads := 0.01 + rng.Float64()*(2*math.Pi-0.01)
		if i%8 == 0 {
			rads = 2 * math.Pi
		}
		tolerance := 0.1 + rng.Float64()*10
		endPad := float64(i % 2)

		// compute vertices
		sides := arcSidesForTolerance(outRadius, tolerance)
		vertices := appendArcVertices(nil, inRadius, outRadius, startRads, rads, sides, endPad)
		indices := appendStripIndices(nil, len(vertices)/2)
		label := fmt.Sprintf("radii %.2f to %.2f, rads %.3f + %.3f, tolerance %.2f, endPad %v, sides %d",
			inRadius, outRadius, startRads, rads, tolerance, endPad, sides)

		// the padded vertices can also be endPad further
		for _, v := range vertices {
			if over := math.Hypot(float64(v.DstX), float64(v.DstY)) - outRadius; over > tolerance+endPad {
				t.Errorf("%s: a vertex is %.3f px past outRadius", label, over)
				break
			}
		}

		// covers returns whether (x, y) is in any of the strip's triangles
		covers := func(x, y float64) bool {
			for i := 0; i < len(indices); i += 3 {
				a, b, c := vertices[indices[i]], vertices[indices[i+1]], vertices[indices[i+2]]
				if triangleContains(x, y, a.DstX, a.DstY, b.DstX, b.DstY, c.DstX, c.DstY) {
					return true
				}
			}
			return false
		}
		// random points of the sector, at any radius and angle within it, must
		// all be covered. With padding, each radius is also tried at a random
		// distance up to endPad past the start and past the end
		missed := 0
		for range 200 {
			rho := inRadius + rng.Float64()*(outRadius-inRadius)
			sin, cos := math.Sincos(startRads + rng.Float64()*rads)
			if !covers(rho*cos, rho*sin) {
				missed++
			}
			if endPad > 0 && rads < 2*math.Pi {
				// up to endPad past the start, along the tangent
				pad := rng.Float64() * endPad * 0.99
				sin, cos := math.Sincos(startRads)
				if !covers(rho*cos+pad*sin, rho*sin-pad*cos) {
					missed++
				}
				// and past the end
				sin, cos = math.Sincos(startRads + rads)
				if !covers(rho*cos-pad*sin, rho*sin+pad*cos) {
					missed += 1
				}
			}
		}
		if missed > 0 {
			t.Errorf("%s: %d sampled points not covered", label, missed)
		}
	}
}

// triangleContains returns whether (x, y) is inside the triangle or on its
// edges, in either winding.
func triangleContains(x, y float64, ax, ay, bx, by, cx, cy float32) bool {
	side := func(px, py, qx, qy float64) float64 {
		return (qx-px)*(y-py) - (qy-py)*(x-px)
	}
	d1 := side(float64(ax), float64(ay), float64(bx), float64(by))
	d2 := side(float64(bx), float64(by), float64(cx), float64(cy))
	d3 := side(float64(cx), float64(cy), float64(ax), float64(ay))
	const Epsilon = 1e-9
	hasNeg := d1 < -Epsilon || d2 < -Epsilon || d3 < -Epsilon
	hasPos := d1 > Epsilon || d2 > Epsilon || d3 > Epsilon
	return !(hasNeg && hasPos)
}
