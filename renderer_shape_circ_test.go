package shapes

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bstkhq/go-shapes/internal/pixcheck"
)

// Each ellipse function must match its shader's formula computed with the exact
// distance to the ellipse, give or take a small error in that distance. The
// shapes include thin, near circular and tiny ellipses, and some centered on a
// pixel, so that pixels fall exactly on the axes and the center. The cases
// reach well inside and outside the edge.
func TestEllipsesAgainstReference(t *testing.T) {
	type ellipse struct {
		horzRadius, vertRadius float64
		rads                   float64
		onPixelCenter          bool
	}
	ellipses := []ellipse{
		{100, 60, 0.3, false}, {100, 20, 0.5, false}, {150, 4, 1.1, false},
		{60, 59.9, 0.2, false}, {40, 40, 0.7, false}, {8, 3, 0.4, false},
		{20, 90, 0, false}, {40, 40, 0, true}, {100, 20, 0, true},
	}

	// a pixel of the reference, relative to the ellipse and unrotated
	type pixel struct {
		x, y, dist float64
	}
	type drawCase struct {
		name  string
		draw  func(r *Renderer, target *ebiten.Image, cx, cy float32, e ellipse)
		alpha func(p pixel, e ellipse) float64
	}
	var cases []drawCase
	cases = append(cases, drawCase{"fill",
		func(r *Renderer, target *ebiten.Image, cx, cy float32, e ellipse) {
			r.FillEllipse(target, cx, cy, float32(e.horzRadius), float32(e.vertRadius), e.rads)
		},
		func(p pixel, _ ellipse) float64 { return refSolidAlpha(p.dist) },
	})
	for _, softEdge := range []float64{6, -6, 20} {
		cases = append(cases, drawCase{fmt.Sprintf("fill soft %v", softEdge),
			func(r *Renderer, target *ebiten.Image, cx, cy float32, e ellipse) {
				r.FillEllipseSoft(target, cx, cy, float32(e.horzRadius), float32(e.vertRadius), float32(softEdge), e.rads)
			},
			func(p pixel, _ ellipse) float64 {
				if softEdge < 0 {
					return refFadeAlpha(max(p.dist-softEdge, 0), -softEdge)
				}
				return refErfSDF(p.dist, softEdge)
			},
		})
	}
	for _, thickness := range []float64{16, -16, 2, 60} {
		cases = append(cases, drawCase{fmt.Sprintf("stroke %v", thickness),
			func(r *Renderer, target *ebiten.Image, cx, cy float32, e ellipse) {
				r.StrokeEllipse(target, cx, cy, float32(e.horzRadius), float32(e.vertRadius), float32(thickness), e.rads)
			},
			func(p pixel, e ellipse) float64 {
				inEdge, outEdge := refStrokeEdges(thickness)
				return refSolidAlpha(max(p.dist-outEdge, inEdge-p.dist))
			},
		})
	}
	for _, stroke := range []struct{ thickness, softEdge float64 }{{16, 6}, {16, -6}, {-16, 6}, {60, 6}, {60, -6}} {
		cases = append(cases, drawCase{fmt.Sprintf("stroke soft %v %v", stroke.thickness, stroke.softEdge),
			func(r *Renderer, target *ebiten.Image, cx, cy float32, e ellipse) {
				r.StrokeEllipseSoft(target, cx, cy, float32(e.horzRadius), float32(e.vertRadius), float32(stroke.thickness), float32(stroke.softEdge), e.rads)
			},
			func(p pixel, e ellipse) float64 {
				inEdge, outEdge := refStrokeEdges(stroke.thickness)
				if stroke.softEdge < 0 {
					ringDist := max(p.dist-outEdge, inEdge-p.dist)
					return refFadeAlpha(max(ringDist-stroke.softEdge, 0), -stroke.softEdge)
				}
				blur := stroke.softEdge

				// same estimate of the hole's far side as
				// ellipse_stroke_soft_blur.kage
				holeX, holeY := max(e.horzRadius+inEdge, 1e-4), max(e.vertRadius+inEdge, 1e-4)
				qx, qy := max(math.Abs(p.x), 1e-4), max(math.Abs(p.y), 1e-4)
				holeWidth := 2 * math.Hypot(qx, qy) / math.Hypot(qx/holeX, qy/holeY)
				hole := refErfSDF(p.dist-inEdge, blur) - refErfSDF(p.dist-inEdge+holeWidth, blur)
				return min(max(refErfSDF(p.dist-outEdge, blur)-hole, 0), 1)
			},
		})
	}

	// how far from the exact distance the shaders may be, in px. It's measured
	// as alpha, where the gamma near 0 alpha amplifies small distance errors
	const DistTolerance = 0.1
	report := pixcheck.Report{Rule: pixcheck.Rule{Metric: pixcheck.Shortfall, MaxDelta: 1}}
	excess := pixcheck.Report{Rule: pixcheck.Rule{Metric: pixcheck.Excess, MaxDelta: 1}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		for _, e := range ellipses {
			// room for the rotated ellipse plus the widest stroke and blur
			rs, rc := math.Sincos(e.rads)
			halfWidth := math.Hypot(e.horzRadius*rc, e.vertRadius*rs) + 50
			halfHeight := math.Hypot(e.horzRadius*rs, e.vertRadius*rc) + 50
			width, height := int(2*math.Ceil(halfWidth)), int(2*math.Ceil(halfHeight))
			cx, cy := float64(width/2)+0.3, float64(height/2)+0.6
			if e.onPixelCenter {
				cx, cy = float64(width/2)+0.5, float64(height/2)+0.5
			}

			pixels := make([]pixel, width*height)
			for y := range height {
				for x := range width {
					px, py := float64(x)+0.5-cx, float64(y)+0.5-cy
					px, py = px*rc-py*rs, px*rs+py*rc // same rotation as the shaders
					pixels[y*width+x] = pixel{px, py, refEllipseBruteForceDistance(px, py, e.horzRadius, e.vertRadius)}
				}
			}

			for _, test := range cases {
				got := ebiten.NewImage(width, height)
				test.draw(r, got, float32(cx), float32(cy), e)
				lowest := image.NewRGBA(image.Rect(0, 0, width, height))
				highest := image.NewRGBA(image.Rect(0, 0, width, height))
				for i, p := range pixels {
					low, high := 1.0, 0.0
					for _, shift := range []float64{-DistTolerance, 0, DistTolerance} {
						shifted := p
						shifted.dist += shift
						alpha := test.alpha(shifted, e)
						low, high = min(low, alpha), max(high, alpha)
					}
					lowest.SetRGBA(i%width, i/width, gray(low))
					highest.SetRGBA(i%width, i/width, gray(high))
				}
				label := fmt.Sprintf("%vx%v, %s", e.horzRadius, e.vertRadius, test.name)
				gotRGBA := pixcheck.Read(got)
				report.CompareRGBA(label, gotRGBA, lowest)
				excess.CompareRGBA(label, gotRGBA, highest)
			}
		}
	})
	report.Check(t)
	excess.Check(t)
}

// gray returns white with the given alpha, premultiplied like the drawn pixels.
func gray(alpha float64) color.RGBA {
	value := uint8(math.Round(alpha * 255))
	return color.RGBA{value, value, value, value}
}

// refStrokeEdges returns the distances from the ellipse edge to the inner and
// outer edges of a stroke with the given thickness, as documented on
// [Renderer.StrokeEllipse]().
func refStrokeEdges(thickness float64) (inEdge, outEdge float64) {
	if thickness < 0 {
		return thickness, 0
	}
	return -thickness / 2, thickness / 2
}

// refEllipseBruteForceDistance returns the signed distance from (x, y) to the
// edge of an ellipse centered at the origin. It's a brute force search for the
// closest point, different from the shaders' method, so the test checks that
// two independent methods agree.
func refEllipseBruteForceDistance(x, y, horzRadius, vertRadius float64) float64 {
	x, y = math.Abs(x), math.Abs(y)
	best, bestDist2 := 0, math.Inf(1)
	for i, angle := range refQuarterAngles {
		dx, dy := horzRadius*angle[0]-x, vertRadius*angle[1]-y
		if dist2 := dx*dx + dy*dy; dist2 < bestDist2 {
			best, bestDist2 = i, dist2
		}
	}
	distTo := func(angle float64) float64 {
		return math.Hypot(horzRadius*math.Cos(angle)-x, vertRadius*math.Sin(angle)-y)
	}
	step := math.Pi / 2 / float64(len(refQuarterAngles)-1)
	lo, hi := float64(best-1)*step, float64(best+1)*step
	for range 40 {
		a, b := lo+(hi-lo)/3, hi-(hi-lo)/3
		if distTo(a) < distTo(b) {
			hi = b
		} else {
			lo = a
		}
	}
	dist := distTo(lo)
	if (x/horzRadius)*(x/horzRadius)+(y/vertRadius)*(y/vertRadius) < 1 {
		return -dist
	}
	return dist
}

// refQuarterAngles holds the cosine and sine of evenly spaced angles from 0 to
// pi/2, for the dense search in refEllipseBruteForceDistance.
var refQuarterAngles = func() [][2]float64 {
	const Samples = 1024
	angles := make([][2]float64, Samples+1)
	for i := range angles {
		sin, cos := math.Sincos(float64(i) * math.Pi / 2 / Samples)
		angles[i] = [2]float64{cos, sin}
	}
	return angles
}()

// refSolidAlpha is the antialiased edge of ellipse.kage and
// ellipse_stroke.kage.
func refSolidAlpha(dist float64) float64 {
	t := min(max((dist+1.333)/1.333, 0), 1)
	return math.Pow(1-t*t*(3-2*t), 1/2.2)
}

// refFadeAlpha is the inwards softening of the soft_in shaders.
func refFadeAlpha(fadeDist, blurRadius float64) float64 {
	sigma := blurRadius / 3
	sigma2 := max(2*sigma*sigma, 0.001)
	return min(max(math.Exp(-(fadeDist*fadeDist)/sigma2), 0), 1)
}

// refErfSDF is erfApproxSDF from the soft_blur shaders, with the exact erf.
func refErfSDF(sdf, radius float64) float64 {
	sigma := max(radius/3, 0.001)
	return 0.5 * (1 - math.Erf(sdf/(sigma*math.Sqrt2)))
}

// A full turn of StrokeArc must draw the same ring as StrokeCircle, which
// handles negative thickness and strokes past the center with its own code.
// The arc's positions are rotated, so they round slightly differently, which
// the gamma can turn into 2 levels near zero alpha.
func TestStrokeArcFullTurnMatchesCircle(t *testing.T) {
	strokes := []struct{ radius, thickness float64 }{
		{40, 10}, {40, -10}, {40, -40}, {40, -41}, {40, -60}, {10, -2}, {0.5, -3},
		{10, 20}, {10, 21}, {10, 24}, {0, 2},
	}
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 2}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		for _, stroke := range strokes {
			arc := ebiten.NewImage(120, 120)
			r.StrokeArc(arc, 60.3, 59.6, stroke.radius, 0, 2*math.Pi, stroke.thickness)
			circle := ebiten.NewImage(120, 120)
			r.StrokeCircle(circle, 60.3, 59.6, float32(stroke.radius), float32(stroke.thickness))
			label := fmt.Sprintf("radius %v, thickness %v", stroke.radius, stroke.thickness)
			report.CompareRGBA(label, pixcheck.Read(arc), pixcheck.Read(circle))
		}
	})
	report.Check(t)
}
