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
			func(p pixel, e ellipse) float64 {
				if softEdge < 0 {
					return refFadeAlpha(max(p.dist-softEdge, 0), -softEdge)
				}
				gain := softEllipseGain(float32(e.horzRadius), float32(e.vertRadius), float32(softEdge))
				return refErfSDF(p.dist, softEdge) * float64(gain)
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
				// the outer shape minus the hole, each with its own gain
				blur := stroke.softEdge
				outGain := float64(softEllipseGain(float32(e.horzRadius+outEdge), float32(e.vertRadius+outEdge), float32(blur)))
				holeGain := 0.0
				if min(e.horzRadius, e.vertRadius)+inEdge > 0 {
					holeGain = float64(softEllipseGain(float32(e.horzRadius+inEdge), float32(e.vertRadius+inEdge), float32(blur)))
				}
				return outGain * min(max(refErfSDF(p.dist-outEdge, blur)-holeGain/outGain*refErfSDF(p.dist-inEdge, blur), 0), 1)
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
					px, py = px*rc+py*rs, -px*rs+py*rc // undo the clockwise rotation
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

// With a single color, StrokeArc with Hull must draw the same pixels as with
// its default box, so the hull can't cut any part of the arc. The arcs include
// caps that meet past a full turn, strokes that reach or cross the center, and
// ends on the hull's fixed angles. The source positions come from different
// vertices, so they round slightly differently, which the gamma can turn into
// 2 levels near zero alpha.
func TestStrokeArcHullMatchesBox(t *testing.T) {
	arcs := []struct{ radius, startRads, endRads, thickness float64 }{
		{40, 0.2, 1.1, 10}, {40, 0.2, 5.9, 10}, {40, 0.3, 0.1, 10}, {40, 1, 1.2, 30},
		{40, 0.4, 3.5, -40}, {40, 0.4, 3.5, -41}, {20, 5, 1, 40}, {20, 5, 1, 50},
		{10, 2, 2.5, 19}, {0.5, 0, 1, 3}, {50, 0, math.Pi / 2, 4}, {50, RadsBottom, RadsLeft, -12},
		{30, 0, 2 * math.Pi, 8},
	}
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 2}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		for _, arc := range arcs {
			box := ebiten.NewImage(140, 140)
			r.StrokeArc(box, 70.3, 69.6, arc.radius, arc.startRads, arc.endRads, arc.thickness)
			hull := ebiten.NewImage(140, 140)
			r.StrokeArc(hull, 70.3, 69.6, arc.radius, arc.startRads, arc.endRads, arc.thickness, Hull)
			label := fmt.Sprintf("radius %v, rads %v to %v, thickness %v", arc.radius, arc.startRads, arc.endRads, arc.thickness)
			report.CompareRGBA(label, pixcheck.Read(hull), pixcheck.Read(box))
		}
	})
	report.Check(t)
}

// FillCircleSoft and FillEllipseSoft must look like a real gaussian blur of
// the hard shape, also for shapes that shrink to nothing. The soft blur treats
// the edge as straight, which leaves an error of up to ~16/255 on shapes about
// as big as their blur, so the tolerance is loose. Long ellipses are left out,
// because their tips stay too bright.
func TestFillSoftAgainstBlur(t *testing.T) {
	shapes := []struct{ horzRadius, vertRadius, rads, softEdge float64 }{
		{0, 0, 0, 12}, {0.5, 0.5, 0, 12}, {2, 2, 0, 12}, {6, 6, 0, 12}, {16, 16, 0, 12}, {3, 3, 0, 6}, {40, 40, 0, 24},
		{4, 1, 0.5, 12}, {8, 3, 0.3, 20}, {2, 0.5, 0, 6}, {6, 3, 1.1, 12},
	}
	const Size = 160
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 20}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		for _, shape := range shapes {
			cx, cy := Size/2+0.3, Size/2-0.4
			rs, rc := math.Sincos(shape.rads)
			want := refBlurredShape(Size, shape.softEdge/3, func(x, y float64) bool {
				x, y = x-cx, y-cy
				x, y = x*rc+y*rs, -x*rs+y*rc // undo the clockwise rotation
				x, y = x/shape.horzRadius, y/shape.vertRadius
				return x*x+y*y <= 1
			})
			label := fmt.Sprintf("radii %v %v, rads %v, softEdge %v", shape.horzRadius, shape.vertRadius, shape.rads, shape.softEdge)
			got := ebiten.NewImage(Size, Size)
			r.FillEllipseSoft(got, float32(cx), float32(cy), float32(shape.horzRadius), float32(shape.vertRadius), float32(shape.softEdge), shape.rads)
			report.CompareRGBA("ellipse, "+label, pixcheck.Read(got), want)
			if shape.horzRadius != shape.vertRadius {
				continue
			}
			for _, flags := range [][]Flag{nil, {Hull}} {
				got := ebiten.NewImage(Size, Size)
				r.FillCircleSoft(got, float32(cx), float32(cy), float32(shape.horzRadius), float32(shape.softEdge), flags...)
				report.CompareRGBA(fmt.Sprintf("circle, %s, flags %v", label, flags), pixcheck.Read(got), want)
			}
		}
	})
	report.Check(t)
}

// StrokeCircleSoft must look like a real gaussian blur of the hard ring. Like
// in TestFillSoftAgainstBlur, the tolerance is loose.
func TestStrokeCircleSoftAgainstBlur(t *testing.T) {
	strokes := []struct{ radius, thickness, softEdge float64 }{
		{40, 10, 12}, {30, 2, 12}, {10, 4, 12}, {20, -8, 12}, {3, 2, 12}, {16, 24, 6}, {6, 30, 10},
	}
	const Size = 160
	report := pixcheck.Report{Rule: pixcheck.Rule{MaxDelta: 20}}
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		for _, stroke := range strokes {
			cx, cy := Size/2+0.3, Size/2-0.4
			outRadius, inRadius := stroke.radius+stroke.thickness/2, stroke.radius-stroke.thickness/2
			if stroke.thickness < 0 {
				outRadius, inRadius = stroke.radius, stroke.radius+stroke.thickness
			}
			want := refBlurredShape(Size, stroke.softEdge/3, func(x, y float64) bool {
				d := math.Hypot(x-cx, y-cy)
				return d <= outRadius && d >= inRadius
			})
			for _, flags := range [][]Flag{nil, {AABB}} {
				got := ebiten.NewImage(Size, Size)
				r.StrokeCircleSoft(got, float32(cx), float32(cy), float32(stroke.radius), float32(stroke.thickness), float32(stroke.softEdge), flags...)
				label := fmt.Sprintf("radius %v, thickness %v, softEdge %v, flags %v", stroke.radius, stroke.thickness, stroke.softEdge, flags)
				report.CompareRGBA(label, pixcheck.Read(got), want)
			}
		}
	})
	report.Check(t)
}

// refBlurredShape returns a size x size image of a hard shape blurred with a
// gaussian. The shape's coverage is sampled 6x6 times per pixel, and the
// coverage is then blurred by rows and columns.
func refBlurredShape(size int, sigma float64, inside func(x, y float64) bool) *image.RGBA {
	const Samples = 6
	coverage := make([]float64, size*size)
	for y := range size {
		for x := range size {
			count := 0
			for sy := range Samples {
				for sx := range Samples {
					if inside(float64(x)+(float64(sx)+0.5)/Samples, float64(y)+(float64(sy)+0.5)/Samples) {
						count += 1
					}
				}
			}
			coverage[y*size+x] = float64(count) / (Samples * Samples)
		}
	}

	reach := int(math.Ceil(4 * sigma))
	kernel := make([]float64, 2*reach+1)
	kernelSum := 0.0
	for i := range kernel {
		d := float64(i - reach)
		kernel[i] = math.Exp(-d * d / (2 * sigma * sigma))
		kernelSum += kernel[i]
	}
	rows := make([]float64, size*size)
	for y := range size {
		for x := range size {
			for i, weight := range kernel {
				if sx := x + i - reach; sx >= 0 && sx < size {
					rows[y*size+x] += weight / kernelSum * coverage[y*size+sx]
				}
			}
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			value := 0.0
			for i, weight := range kernel {
				if sy := y + i - reach; sy >= 0 && sy < size {
					value += weight / kernelSum * rows[sy*size+x]
				}
			}
			img.SetRGBA(x, y, gray(value))
		}
	}
	return img
}

// Inner rounding only cuts corners away, so FillRadialSector with inner
// rounding must stay inside the sector drawn without rounding. It must also
// keep every pixel further than the rounding from the sector's edge, as a
// circle of that radius around it fits inside the sector. Both hold at any
// rounding, so the roundings go up to the thickness, where nothing is left.
func TestFillRadialSectorInnerRoundingStaysInside(t *testing.T) {
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		target := ebiten.NewImage(refSectorSize, refSectorSize)
		for _, sector := range refSectors {
			plain := sector.draw(r, target, 0)
			thickness := sector.outRadius - sector.inRadius
			for step := 1; step <= 16; step++ {
				rounding := thickness * float64(step) / 16
				img := sector.draw(r, target, rounding)
				outside, missing := 0, 0
				for i := 0; i < refSectorSize*refSectorSize; i++ {
					drawn := img.Pix[i*4+3] > 128
					if drawn && plain.Pix[i*4+3] == 0 {
						outside += 1
					}
					// one pixel of margin for the antialiased edge
					deep := sector.signedDist(i%refSectorSize, i/refSectorSize) < -(rounding + 1)
					if deep && !drawn {
						missing += 1
					}
				}
				if outside > 0 || missing > 0 {
					t.Errorf("%v, rounding %.1f: %d pixels outside the sector, %d deep pixels missing", sector, rounding, outside, missing)
				}
			}
		}
	})
}

// As inner rounding grows, FillRadialSector must shrink the sector smoothly
// until nothing is left. Past the collapse it fades out by convention, with no
// exact shape to compare with, so the test follows the drawn area as the
// rounding grows.
func TestFillRadialSectorRoundingFadesSmoothly(t *testing.T) {
	const MaxGrowth = 1.0 // area in px a step may gain, for antialiasing noise
	const MaxJump = 0.02  // drop after narrowing, of the area without rounding
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		target := ebiten.NewImage(refSectorSize, refSectorSize)
		area := func(sector refSector, rounding float64) float64 {
			img := sector.draw(r, target, rounding)
			sum := 0
			for i := 3; i < len(img.Pix); i += 4 {
				sum += int(img.Pix[i])
			}
			return float64(sum) / 255
		}

		for _, sector := range refSectors {
			fullArea := area(sector, 0)
			maxJump := MaxJump * fullArea
			thickness := sector.outRadius - sector.inRadius
			prevRounding, prevArea := 0.0, fullArea
			for rounding := 0.5; rounding <= thickness; rounding += 0.5 {
				nextArea := area(sector, rounding)
				if nextArea > prevArea+MaxGrowth {
					t.Errorf("%v: area grows from %.0f to %.0f at rounding %v", sector, prevArea, nextArea, rounding)
				} else if prevArea-nextArea > maxJump {
					// the exact shape drops steeply right before collapsing,
					// so narrow the drop down: a continuous drop shrinks along
					// the way, but a jump keeps its size
					a, b, areaA, areaB := prevRounding, rounding, prevArea, nextArea
					for b-a > 1.0/256 {
						mid := (a + b) / 2
						areaMid := area(sector, mid)
						if areaA-areaMid > areaMid-areaB {
							b, areaB = mid, areaMid
						} else {
							a, areaA = mid, areaMid
						}
					}
					if areaA-areaB > maxJump {
						t.Errorf("%v: area jumps from %.0f to %.0f at rounding %.3f", sector, areaA, areaB, b)
					}
				}
				prevRounding, prevArea = rounding, nextArea
			}
			if prevArea > 0 {
				t.Errorf("%v: area %.0f left at rounding %v", sector, prevArea, thickness)
			}
		}
	})
}

// Checks that SideInset moves the straight sides in by the right distance. We
// draw each sector with an inset, and use signedDist to calculate where its
// arcs and straight sides should be. Pixels inside the sector must be opaque,
// and pixels outside, empty.
func TestFillRadialSectorSideInset(t *testing.T) {
	pixcheck.Run(t, func() {
		r := NewRenderer()
		r.SetColor(color.RGBA{255, 255, 255, 255})
		target := ebiten.NewImage(refSectorSize, refSectorSize)
		for _, sector := range refSectors {
			for _, sideInset := range []float64{0.5, 3, 12, 40} {
				sector.sideInset = sideInset
				img := sector.draw(r, target, 0)
				outside, missing := 0, 0
				for i := 0; i < refSectorSize*refSectorSize; i++ {
					alpha := img.Pix[i*4+3]
					dist := sector.signedDist(i%refSectorSize, i/refSectorSize)
					// the antialiased edge goes 1.33 pixels inwards
					if dist < -1.5 && alpha < 255 {
						missing += 1
					} else if dist > 0.1 && alpha > 0 {
						outside += 1
					}
				}
				if outside > 0 || missing > 0 {
					t.Errorf("%v: %d pixels outside the sector, %d missing", sector, outside, missing)
				}
			}
		}
	})
}

// refSectors are the shapes for the FillRadialSector tests. They include pies
// narrower and wider than 180º, and annular sectors with thin and thick rings,
// small holes, narrow to wide apertures, and side insets.
var refSectors = []refSector{
	{0, 160, 90, 0}, {0, 160, 135, 0}, {0, 160, 200, 0}, {0, 160, 270, 0},
	{32, 160, 135, 0}, {64, 160, 90, 0}, {2, 160, 135, 0}, {8, 160, 90, 0},
	{100, 160, 45, 0}, {16, 160, 30, 0}, {8, 160, 270, 0}, {32, 160, 180, 0},
	{0, 160, 90, 10}, {0, 160, 180, 10}, {0, 160, 270, 10}, {64, 160, 90, 10},
	{16, 160, 60, 10}, {8, 160, 270, 20}, {64, 160, 350, 10}, {100, 160, 45, 20},
}

// refSector is a FillRadialSector shape for the tests, centered off the pixel
// grid on a refSectorSize canvas and pointing in a direction that isn't axis
// aligned. An inRadius of 0 makes a pie.
type refSector struct{ inRadius, outRadius, apertureDeg, sideInset float64 }

const refSectorSize = 400

var refSectorCenter = [2]float64{200.3, 199.6}

func (s refSector) String() string {
	return fmt.Sprintf("in %v, out %v, aperture %vº, side inset %v", s.inRadius, s.outRadius, s.apertureDeg, s.sideInset)
}

func (s refSector) rads() (startRads, endRads float64) {
	const CenterDir = 1.1
	half := s.apertureDeg * math.Pi / 360
	return normURads(CenterDir - half), normURads(CenterDir + half)
}

// draw renders the sector with the given inner rounding on a cleared target,
// and returns the target's pixels
func (s refSector) draw(r *Renderer, target *ebiten.Image, rounding float64) *image.RGBA {
	startRads, endRads := s.rads()
	opts := RingOpts(float32(s.inRadius), float32(s.outRadius), startRads, endRads)
	opts.SideInset = float32(s.sideInset)
	opts.Rounding = float32(-rounding)
	target.Clear()
	r.FillRadialSector(target, float32(refSectorCenter[0]), float32(refSectorCenter[1]), opts)
	return pixcheck.Read(target)
}

// signedDist returns the signed distance from the center of pixel (x, y) to the
// sector's outline, which includes both the arcs and the straight sides. It's
// negative inside the sector. Outside, the distance can be smaller than the
// real one
func (s refSector) signedDist(x, y int) float64 {
	startRads, _ := s.rads()
	aperture := s.apertureDeg * math.Pi / 180
	px := float64(x) + 0.5 - refSectorCenter[0]
	py := float64(y) + 0.5 - refSectorCenter[1]
	radius := math.Hypot(px, py)

	// arcs: positive past the outer radius or inside the hole
	arcDist := max(radius-s.outRadius, s.inRadius-radius)

	// straight sides: distance to the closest one before the inset, positive
	// outside the aperture. the sides go from the center to infinity
	sideDist := math.Inf(1)
	for _, rads := range []float64{startRads, startRads + aperture} {
		sin, cos := math.Sincos(rads)
		along := max(px*cos+py*sin, 0)
		sideDist = min(sideDist, math.Hypot(px-along*cos, py-along*sin))
	}
	if uradsDeltaCW(startRads, normURads(math.Atan2(py, px))) <= aperture {
		sideDist = -sideDist
	}
	sideDist += s.sideInset

	// a pixel is inside the sector only if both distances are negative
	return max(arcDist, sideDist)
}
