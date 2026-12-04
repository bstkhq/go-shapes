package shapes

import (
	"image"
	"strconv"
)

// Margins are used in basic shader operations like [Renderer.DrawRectShader]
// and [Renderer.DrawImgShader]().
type Margins struct {
	Left   float32
	Right  float32
	Top    float32
	Bottom float32
}

var NoMargins = Margins{}

// NewMargins returns symmetrical margins with Left=horz, Right=horz,
// Top=vert, Bottom=vert.
func NewMargins(horz, vert float32) Margins {
	return Margins{
		Left:   horz,
		Right:  horz,
		Top:    vert,
		Bottom: vert,
	}
}

// Corners is a helper struct for operations that need specific values per
// corner, like rounding in [Renderer.FillRect4R]().
type Corners struct {
	TL, TR, BR, BL float32
}

func CornersTB(top, bottom float32) Corners {
	return Corners{TL: top, TR: top, BR: bottom, BL: bottom}
}

func CornersLR(left, right float32) Corners {
	return Corners{TL: left, TR: right, BR: right, BL: left}
}

// ShaderRegionMode controls how rectangular shader geometry is submitted to
// the GPU. See [RegionExact] and [RegionExpanded] for the available policies
// and their safety implications.
type ShaderRegionMode uint8

const (
	_ ShaderRegionMode = iota

	// RegionExact uses the requested destination region without changes.
	//
	// At the low-level GPU triangle rasterization stage, triangles only
	// produce fragments for pixel centers covered by their geometry.
	// Consequently, a fractional edge (e.g. drawing at fractional positions,
	// using fractional margins, or both) can exclude a boundary pixel even
	// when the shader would have produced a visible contribution there. Use
	// RegionExact when the requested region is a strict geometric boundary,
	// drawing beyond it would be incorrect, or the shader is not prepared to
	// evaluate coordinates past it.
	RegionExact

	// RegionExpanded grows each destination edge outward to an integer
	// coordinate before submitting the triangles. This makes the geometry
	// cover every boundary pixel whose center might be relevant to a shader
	// effect, if it supports fractional draw coordinates or uses fractional
	// margins.
	//
	// Source coordinates are extrapolated using the same source-to-destination
	// scale. Unlike destination edges, they can move by more than one pixel
	// when the source is being downscaled.
	//
	// Shaders used with RegionExpanded must use safe sampling, clamp
	// coordinates to the relevant image bounds, or otherwise handle the
	// extended area deliberately. Analytic shaders must likewise return the
	// intended result outside their logical boundary. The active blend must
	// also tolerate drawing the extended area: a transparent shader result can
	// still modify the target with operations such as copy or clear.
	//
	// Use RegionExpanded for effects whose visible support reaches a
	// fractional boundary, such as filtering or outward soft edges. Do not
	// use it merely to round placement: choose RegionExact when the original
	// region is a required clip or when evaluating the shader outside it is
	// unsafe.
	RegionExpanded
)

// Downscaling is a common technique used in graphics where an effect is not
// applied at full resolution, but on a smaller offscreen. This is done to
// reduce the amount of pixels to process, but it has some downsides:
//   - Non-trivial overhead due to the extra steps (downscale + effect + upscale
//     back), which can be worse than paying for a full resolution operation if
//     processing many small images.
//   - The upscaled effects can look blocky. Different effects respond
//     differently to downscaling, so each case needs to be assessed
//     independently.
type Downscaling uint8

const (
	DownscaleNone Downscaling = iota
	DownscaleX2
	DownscaleX4
	DownscaleX8
	DownscaleX16
)

func (d Downscaling) valid() bool {
	return d >= DownscaleNone && d <= DownscaleX16
}

// Factor returns 1 for [DownscaleNone], 2 for [DownscaleX2], 4 for
// [DownscaleX4], etc.
func (d Downscaling) Factor() int {
	return int(1 << d)
}

type Bounded interface {
	Bounds() image.Rectangle
}

// Origin is a helper type for adjusting draw coordinates based on a
// source image origin anchor. See [Origin.Adjust] for more details.
type Origin PointF32

// Predefined origin variables. See [Origin.Adjust]() for usage examples.
var (
	TL  = Origin{X: 0, Y: 0}     // top-left
	TC  = Origin{X: 0.5, Y: 0}   // top-center
	TR  = Origin{X: 1, Y: 0}     // top-right
	CL  = Origin{X: 0, Y: 0.5}   // center-left
	CTR = Origin{X: 0.5, Y: 0.5} // center
	CR  = Origin{X: 1, Y: 0.5}   // center-right
	BL  = Origin{X: 0, Y: 1}     // bottom-left
	BC  = Origin{X: 0.5, Y: 1}   // bottom-center
	BR  = Origin{X: 1, Y: 1}     // bottom-right
)

// Adjust translates the given reference position from TL (top-left) origin to
// o. Common argument types are [*ebiten.Image], [image.Rectangle] and
// [image.Image].
//
// For example, if we want to draw the bottom-right corner of an image at X=60,
// Y=40, we adjust the coordinates like this:
//
//	x, y := shapes.BR.Adjust(src, shapes.PtF32(60, 40))
//
// See also [TC], [TR], [CTR] and others for more predefined constants.
func (o Origin) Adjust(bounded Bounded, xy PointF32) PointF32 {
	return o.AdjustXY(bounded, xy.X, xy.Y)
}

// AdjustXY is an alternative form of [Origin.Adjust]() that accepts individual
// coordinates instead of a [PointF32].
func (o Origin) AdjustXY(bounded Bounded, x, y float32) PointF32 {
	if bounded == nil {
		return PointF32{}
	}
	w, h := rectSizeF32(bounded.Bounds())
	return PtF32(x-w*o.X, y-h*o.Y)
}

// Flags for operations like [Renderer.DrawAt](). See [Bilinear], [Dithered],
// etc.
type Flag int

// Operation flags, read the descriptions for details.
//
// Notice that most operations support no flags or only a small subset of them.
const (
	// noFlag is ignored by any function accepting flags.
	noFlag Flag = iota

	// Use bilinear instead of nearest filtering.
	//
	// Bilinear filtering is required when rendering images and effects at
	// non-integer coordinates. This is particularly visible when attempting
	// to smoothly animate image coordinates.
	//
	// Bilinear filtering is expensive, typically requiring at least 4 samples
	// per fragment instead of 1.
	Bilinear

	// Apply dithering.
	//
	// Dithering is critical in slow alpha and color transitions, where large
	// areas of the output share the same color and even small changes become
	// distinguishable color jumps (banding).
	//
	// Dithering in this package is often implemented with blue noise textures.
	Dithered

	// Clamps sample requests outside bounds to the source's border.
	Clamp

	// Use axis-aligned bounding box geometry.
	//
	// The are three main use-cases to choose AABB when the default is already
	// Hull bounding:
	//  - Affect the entire shape area with blending modes like BlendCopy.
	//  - Making color mapping match standard AABB shapes exactly (Hull
	//    bounds can lead to less accurate color interpolation).
	//  - Skipping hull computations for small shapes.
	AABB

	// Use hull bounding geometry.
	//
	// In general, shapes where Hull bounding is fast to compute, effective
	// at trimming unused pixels and has no downsides for color interpolation,
	// Hull bounding is already the default mode.
	Hull

	// Maps the vertex colors to the corners of the shape's bounding box.
	//
	// Notice that when Hull bounding is used, this might be an inexact
	// approximation (depends a lot on the shape).
	ColorAABB

	// Map the vertex colors to the shape's hull.
	//
	// The exact interpretation depends on the primitive.
	ColorIntrinsic

	// Interpolates samples in destination rather than source space.
	// Minification is capped to 1.0 scale, same as regular filtering.
	//
	// This kind of interpolation is similar to Ebitengine's FilterPixelated,
	// which keeps source pixels sharper when magnified.
	DstSampling

	// Use bicubic filtering, which can be smoother than bilinear, but is also
	// significantly more expensive.
	Bicubic

	// Reduce artifacts when textures are drawn in perspective or warped, by
	// taking extra samples along the direction where they are most compressed.
	Anisotropic

	// sentinel
	numFlags
)

func (f Flag) String() string {
	switch f {
	case Bilinear:
		return "Bilinear"
	case Dithered:
		return "Dithered"
	case Clamp:
		return "Clamp"
	case AABB:
		return "AABB"
	case Hull:
		return "Hull"
	case ColorAABB:
		return "ColorAABB"
	case ColorIntrinsic:
		return "ColorIntrinsic"
	case DstSampling:
		return "DstSampling"
	case Bicubic:
		return "Bicubic"
	case Anisotropic:
		return "Anisotropic"
	default:
		return "Flag#" + strconv.Itoa(int(f))
	}
}

func mapBool[T any](b bool, falseValue, trueValue T) T {
	if b {
		return trueValue
	}
	return falseValue
}
