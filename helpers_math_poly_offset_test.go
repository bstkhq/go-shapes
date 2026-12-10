package shapes

import (
	"math"
	"math/rand/v2"
	"testing"
)

// TestOffsetQuad checks insets against hand-computed results, including
// collapses into triangles, lines and points
func TestOffsetQuad(t *testing.T) {
	square := [4]PointF32{{0, 0}, {10, 0}, {10, 10}, {0, 10}}
	rect := [4]PointF32{{0, 0}, {20, 0}, {20, 10}, {0, 10}}
	parallelogram := [4]PointF32{{0, 0}, {20, 0}, {24, 8}, {4, 8}}
	// isosceles triangle with base 12 and height 8 (inradius 3, incenter at
	// (6, 5)), with the apex cut off at y = 1
	trapezoid := [4]PointF32{{5.25, 1}, {6.75, 1}, {12, 8}, {0, 8}}
	// once the edge from the reflex vertex to (0, 30) collapses, only the
	// edges of the 12-9-15 right triangle remain (inradius 3, incenter at
	// (3, 3))
	concave := [4]PointF32{{0, 0}, {12, 0}, {4, 6}, {0, 30}}
	concaveMirrored := [4]PointF32{{0, 0}, {30, 0}, {6, 4}, {0, 12}}
	sqrt5 := float32(math.Sqrt(5))

	tests := []struct {
		name    string
		quad    [4]PointF32
		inset   float32
		shape   shapeType
		reached float32
		points  []PointF32 // in any order
	}{
		{"square", square, 2, shapeQuad, 2, []PointF32{{2, 2}, {8, 2}, {8, 8}, {2, 8}}},
		{"square collapsed", square, 7, shapeLine, 5, []PointF32{{5, 5}, {5, 5}}},
		{"rect", rect, 3, shapeQuad, 3, []PointF32{{3, 3}, {17, 3}, {17, 7}, {3, 7}}},
		{"rect collapsed", rect, 6, shapeLine, 5, []PointF32{{5, 5}, {15, 5}}},
		{"parallelogram collapsed", parallelogram, 5, shapeLine, 4, []PointF32{{2 + 2*sqrt5, 4}, {22 - 2*sqrt5, 4}}},
		{"trapezoid", trapezoid, 2.5, shapeTriangle, 2.5, []PointF32{{6, 25.0 / 6}, {5, 5.5}, {7, 5.5}}},
		{"trapezoid collapsed", trapezoid, 4, shapePoint, 3, []PointF32{{6, 5}}},
		{"concave", concave, 2.75, shapeTriangle, 2.75, []PointF32{{2.75, 2.75}, {3.75, 2.75}, {2.75, 3.5}}},
		{"concave collapsed", concave, 4, shapePoint, 3, []PointF32{{3, 3}}},
		{"concave mirrored", concaveMirrored, 2.75, shapeTriangle, 2.75, []PointF32{{2.75, 2.75}, {2.75, 3.75}, {3.5, 2.75}}},
		{"concave mirrored collapsed", concaveMirrored, 4, shapePoint, 3, []PointF32{{3, 3}}},
		{"point", [4]PointF32{{5, 5}, {5, 5}, {5, 5}, {5, 5}}, 1, shapePoint, 0, []PointF32{{5, 5}}},
		{"segment", [4]PointF32{{0, 5}, {10, 5}, {10, 5}, {0, 5}}, 1, shapeLine, 0, []PointF32{{0, 5}, {10, 5}}},
	}

	for _, test := range tests {
		quad, _ := canonicalizeQuadCW(test.quad)
		out, shape, reached := offsetQuad(quad, -test.inset)
		if shape != test.shape || abs(-reached-test.reached) > 1e-3 || !sameQuadPoints(out[:shape.NumPoints()], test.points) {
			t.Errorf("%s: expected %v %v reaching %v, got %v %v reaching %v", test.name, test.shape, test.points, test.reached, shape, out[:shape.NumPoints()], -reached)
		}
	}
}

// TestOffsetQuadRandom checks random quads on a small integer grid, which
// often gives axis-aligned, parallel and symmetric edges. every result vertex
// must be at the reached inset from the quad's boundary, and the quad mirrored
// on its diagonal must reach the same inset.
func TestOffsetQuadRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		var quad, mirrored [4]PointF32
		for i := range quad {
			quad[i] = PtF32(float32(rng.IntN(17)), float32(rng.IntN(17)))
			mirrored[i] = PtF32(quad[i].Y, quad[i].X)
		}
		quad, simple := canonicalizeQuadCW(quad)
		if !simple || hasCollinearCorner(quad) {
			continue // self-intersecting quads are handled elsewhere, collinear ones not yet
		}
		mirrored, _ = canonicalizeQuadCW(mirrored)
		inset := float32(rng.IntN(80)) / 8

		out, shape, reached := offsetQuad(quad, -inset)
		_, _, mirroredReached := offsetQuad(mirrored, -inset)
		if abs(reached-mirroredReached) > 1e-3 {
			t.Fatalf("%v inset by %v: reached %v, but %v mirrored", quad, inset, -reached, -mirroredReached)
		}

		concave := quadNormalizedEdges(quad)[1].cross(quadNormalizedEdges(quad)[2]) < 0
		for i, p := range out[:shape.NumPoints()] {
			if shape == shapeQuad && i == 2 && concave {
				continue // the reflex vertex is further away from the boundary
			}
			if dist := quadBoundaryDist(p, quad); abs(dist+reached) > 1e-3 {
				t.Fatalf("%v inset by %v: %v point %v is %v away from the boundary, expected %v", quad, inset, shape, p, dist, -reached)
			}
		}
	}
}

// sameQuadPoints reports whether got and want have the same points, in any
// order
func sameQuadPoints(got, want []PointF32) bool {
	if len(got) != len(want) {
		return false
	}
	used := make([]bool, len(want))
	for _, g := range got {
		found := false
		for i, w := range want {
			if !used[i] && g.Sub(w).Length() < 1e-3 {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func hasCollinearCorner(quad [4]PointF32) bool {
	for i := range 4 {
		prev, next := quad[(i+3)&3], quad[(i+1)&3]
		if quad[i].Sub(prev).cross(next.Sub(quad[i])) == 0 {
			return true
		}
	}
	return false
}

func quadBoundaryDist(p PointF32, quad [4]PointF32) float32 {
	dist := Float32Inf()
	for i := range 4 {
		a, b := quad[i], quad[(i+1)&3]
		ab := b.Sub(a)
		t := max(0, min(1, p.Sub(a).Dot(ab)/ab.Dot(ab)))
		dist = min(dist, p.Sub(a.Add(ab.Scale(t))).Length())
	}
	return dist
}

func TestShrinkLine(t *testing.T) {
	tests := []struct {
		in1           PointF32
		in2           PointF32
		offset        float32
		out1          PointF32
		out2          PointF32
		offsetReached float32
		shape         shapeType
	}{
		// zero offset
		{in1: PtF32(-1, 0), in2: PtF32(1, 0), offset: 0.0, out1: PtF32(-1, 0), out2: PtF32(1, 0), offsetReached: 0.0, shape: shapeLine},

		// basic cases
		{in1: PtF32(-1, 0), in2: PtF32(1, 0), offset: 0.5, out1: PtF32(-0.5, 0), out2: PtF32(0.5, 0), offsetReached: 0.5, shape: shapeLine},
		{in1: PtF32(-1, 0), in2: PtF32(1, 0), offset: 1.0, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 1.0, shape: shapePoint},
		{in1: PtF32(-1, 0), in2: PtF32(1, 0), offset: 1.5, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 1.0, shape: shapePoint},
		{in1: PtF32(-1, 0), in2: PtF32(1, 0), offset: 50.0, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 1.0, shape: shapePoint},
		{in1: PtF32(0, -2), in2: PtF32(0, 2), offset: 0.5, out1: PtF32(0, -1.5), out2: PtF32(0, 1.5), offsetReached: 0.5, shape: shapeLine},
		{in1: PtF32(0, -2), in2: PtF32(0, 2), offset: 2.0, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 2.0, shape: shapePoint},
		{in1: PtF32(0, -2), in2: PtF32(0, 2), offset: 2.5, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 2.0, shape: shapePoint},

		// point inputs
		{in1: PtF32(0, 0), in2: PtF32(0, 0), offset: 0.0, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 0.0, shape: shapePoint},
		{in1: PtF32(0, 0), in2: PtF32(0, 0), offset: 1.0, out1: PtF32(0, 0), out2: PtF32(0, 0), offsetReached: 0.0, shape: shapePoint},
		{in1: PtF32(10, 20), in2: PtF32(10, 20), offset: 5.0, out1: PtF32(10, 20), out2: PtF32(0, 0), offsetReached: 0.0, shape: shapePoint},
	}

	for i, test := range tests {
		out1, out2, shape, offsetReached := shrinkLine(test.in1, test.in2, test.offset)
		if out1 != test.out1 || out2 != test.out2 || shape != test.shape || offsetReached != test.offsetReached {
			t.Errorf("test #%d: expected %v, %v, %s, %v, got %v, %v, %s, %v", i, test.out1, test.out2, test.shape.String(), test.offsetReached, out1, out2, shape.String(), offsetReached)
		}
	}
}

func TestCanonicalizeQuadCW(t *testing.T) {
	tests := []struct {
		in               [4]PointF32
		out              [4]PointF32
		selfIntersecting bool
	}{
		{ // convex CW
			in:  [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(1, 1), PtF32(0, 1)},
			out: [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(1, 1), PtF32(0, 1)},
		},
		{ // convex CCW
			in:  [4]PointF32{PtF32(0, 0), PtF32(0, 1), PtF32(1, 1), PtF32(1, 0)},
			out: [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(1, 1), PtF32(0, 1)},
		},
		{ // concave CW
			in:  [4]PointF32{PtF32(0, 0), PtF32(3, 0), PtF32(1, 1), PtF32(0, 3)},
			out: [4]PointF32{PtF32(0, 0), PtF32(3, 0), PtF32(1, 1), PtF32(0, 3)},
		},
		{ // concave CW (shifted)
			in:  [4]PointF32{PtF32(3, 0), PtF32(1, 1), PtF32(0, 3), PtF32(0, 0)},
			out: [4]PointF32{PtF32(0, 0), PtF32(3, 0), PtF32(1, 1), PtF32(0, 3)},
		},
		{ // concave CCW
			in:  [4]PointF32{PtF32(0, 0), PtF32(0, 3), PtF32(1, 1), PtF32(3, 0)},
			out: [4]PointF32{PtF32(0, 0), PtF32(3, 0), PtF32(1, 1), PtF32(0, 3)},
		},
		{ // bow-tie
			in:               [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(0, 1), PtF32(1, 1)},
			selfIntersecting: true,
		},
		{ // degenerate triangle
			in:  [4]PointF32{PtF32(0, 0), PtF32(0, 1), PtF32(1, 0), PtF32(1, 0)},
			out: [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(1, 0), PtF32(0, 1)},
		},
		{ // collinear
			in:  [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(2, 0), PtF32(3, 0)},
			out: [4]PointF32{PtF32(0, 0), PtF32(1, 0), PtF32(2, 0), PtF32(3, 0)},
		},
	}

	for i, test := range tests {
		out, ok := canonicalizeQuadCW(test.in)
		selfIntersecting := !ok
		if selfIntersecting != test.selfIntersecting {
			t.Fatalf("test#%d: expected selfIntersecting=%t, got %t", i, test.selfIntersecting, selfIntersecting)
		}
		if test.selfIntersecting {
			continue
		}

		for pi, p := range test.out {
			if out[pi] != p {
				t.Fatalf("test#%d: expected %v, got %v", i, test.out, out)
				continue
			}
		}
	}
}
