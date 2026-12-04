package shapes

import "fmt"

// RectF32 is the float32 version of [image.Rectangle].
//
// See [PointF32.Grow]() and [PointF32.Join]() for handy creator methods.
type RectF32 struct {
	Min PointF32 // origin
	Max PointF32
}

func rectF32(ox, oy, fx, fy float32) RectF32 {
	if fx < ox {
		ox, fx = fx, ox
	}
	if fy < oy {
		oy, fy = fy, oy
	}
	return RectF32{Min: PtF32(ox, oy), Max: PtF32(fx, fy)}
}

// Shift returns the rectangle translated by the given offset.
func (r RectF32) Shift(offset PointF32) RectF32 {
	return RectF32{Min: r.Min.Add(offset), Max: r.Max.Add(offset)}
}

// ShiftXY returns the rectangle translated by the given offset.
func (r RectF32) ShiftXY(x, y float32) RectF32 {
	return RectF32{Min: r.Min.AddXY(x, y), Max: r.Max.AddXY(x, y)}
}

// Empty returns whether the area of the rectangle is empty.
func (r RectF32) Empty() bool {
	return r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y
}

// Eq returns whether the rectangles are equal. Empty rectangles are considered
// equal regardless of their origin.
func (r RectF32) Eq(o RectF32) bool {
	return r == o || r.Empty() && o.Empty()
}

// Size returns the width and height of the rectangle.
func (r RectF32) Size() PointF32 {
	return r.Max.Sub(r.Min)
}

// Width returns the width of the rectangle's area.
func (r RectF32) Width() float32 {
	return r.Max.X - r.Min.X
}

// Height returns the height of the rectangle's area.
func (r RectF32) Height() float32 {
	return r.Max.Y - r.Min.Y
}

// Center returns the center point of the rectangle.
func (r RectF32) Center() PointF32 {
	return PtF32((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

// CenterAt returns the rectangle translated so its center is at the given
// point.
func (r RectF32) CenterAt(center PointF32) RectF32 {
	return r.Shift(center.Sub(r.Center()))
}

// Intersect returns the largest rect contained by both rectangles. If they
// don't overlap, it returns the zero rect.
func (r RectF32) Intersect(o RectF32) RectF32 {
	r.Min.X = max(r.Min.X, o.Min.X)
	r.Min.Y = max(r.Min.Y, o.Min.Y)
	r.Max.X = min(r.Max.X, o.Max.X)
	r.Max.Y = min(r.Max.Y, o.Max.Y)
	if r.Empty() {
		return RectF32{}
	}
	return r
}

// String returns a representation of the rectangle in the form "(3,4)-(8,9)".
func (r RectF32) String() string {
	return fmt.Sprintf("(%v,%v)-(%v,%v)", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
}
