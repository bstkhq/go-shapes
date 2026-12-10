package shapes

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// DrawAt draws a source image with the given parameters. Supported flags:
// [Bilinear], [Dithered].
//
// This operation is affected by [Renderer.Tint].
//
// At first glance DrawAt might seem redundant with [ebiten.DrawImageOptions],
// but there are three differential features:
//   - Preserving subpixel positions for smoother motion. Ebitengine's DrawImage
//     quantizes destination vertex positions to roughly one-third-pixel
//     increments, while DrawAt leaves the supplied positions unquantized.
//   - Applying dithering during composition, which can be especially critical
//     at low alphas and visibility transitions when image and background
//     colors are similar.
//   - Painting or interpolating an image with the renderer colors, which can
//     be set per vertex. This is color mixing, as opposed to
//     [ebiten.ColorScale]'s multiplication.
//
// Usage example:
//
//	r.SetTint(1.0) // use only renderer colors
//	r.SetColorF32(1.0, 0.0, 0.0, 1.0, 0, 1) // make top vertices red
//	r.SetColorF32(1.0, 0.0, 1.0, 1.0, 2, 3) // make bottom vertices magenta
//	x, y = shapes.CTR.Adjust(src, x, y) // adjust coordinates to CTR (center)
//	r.DrawAt(target, source, x, y, alpha, shapes.Dithered) // draw with dithering
func (r *Renderer) DrawAt(target *ebiten.Image, source *ebiten.Image, x, y float32, alpha float32, flags ...Flag) {
	if r.skipSource(source) {
		return
	}
	if alpha < 0.0 || alpha > 1.0 {
		r.Warnings.report(WarnInvalidAlphaClamped, alpha)
		alpha = clamp(alpha, 0, 1)
	}
	if alpha == 0 && r.blendSafeToCrop() {
		return
	}

	bilinear, dither := r.readRenderFlags(flags...)
	if dither {
		r.opts.Uniforms["Dither"] = 1
		r.loadBlueNoise64RGBAt(1)
	}

	var shader *ebiten.Shader
	regionMode := RegionExact
	if bilinear {
		shader = shaderDrawTintBilinear.Load()
		regionMode = RegionExpanded // preserve boundary filter taps
	} else {
		shader = shaderDrawTintNearest.Load()
	}

	r.setFlatCustomVAs01(r.tint, alpha)
	r.DrawImgShader(target, source, x, y, NoMargins, regionMode, shader)

	if dither {
		clear(r.opts.Uniforms)
		r.opts.Images[1] = nil
	}
}

// DrawImgShader calls DrawTrianglesShader using the renderer's options and
// passing the given source image as imageSrc0.
//
// Margins adjust both destination and source regions.
//
// regionMode determines whether destination and source coordinates are used
// exactly ([RegionExact]) or extended to cover boundary pixels
// ([RegionExpanded]).
//
// Notice that the target origin matters; to align the shader to the top left
// corner, (ox, oy) must match target.Bounds().Min.
//
// This is a low level method mostly used by other higher level renderer calls.
func (r *Renderer) DrawImgShader(target, source *ebiten.Image, ox, oy float32, margins Margins, regionMode ShaderRegionMode, shader *ebiten.Shader) {
	if r.skipSource(source) {
		return
	}
	srcOX, srcOY, srcWidth, srcHeight := rectOriginSizeF32(source.Bounds())
	dstRegionOX, dstRegionOY := ox-margins.Left, oy-margins.Top
	dstRegionFX, dstRegionFY := ox+srcWidth+margins.Right, oy+srcHeight+margins.Bottom
	srcRegionOX, srcRegionOY := srcOX-margins.Left, srcOY-margins.Top
	srcRegionFX, srcRegionFY := srcOX+srcWidth+margins.Right, srcOY+srcHeight+margins.Bottom
	r.setShaderRegion(dstRegionOX, dstRegionOY, dstRegionFX, dstRegionFY, srcRegionOX, srcRegionOY, srcRegionFX, srcRegionFY, regionMode)

	r.opts.Images[0] = source
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	r.opts.Images[0] = nil
}

// DrawRectShader calls target.DrawTrianglesShader using the renderer's options.
//
// regionMode determines whether destination and source coordinates are used
// exactly ([RegionExact]) or extended to cover boundary pixels
// ([RegionExpanded]).
//
// Notice that the target origin matters; to align the shader to the top left
// corner, (ox, oy) must match target.Bounds().Min.
//
// This is a low level method mostly used by other higher level renderer calls.
func (r *Renderer) DrawRectShader(target *ebiten.Image, ox, oy, w, h float32, margins Margins, regionMode ShaderRegionMode, shader *ebiten.Shader) {
	dstRegionOX, dstRegionOY := ox-margins.Left, oy-margins.Top
	dstRegionFX, dstRegionFY := ox+w+margins.Right, oy+h+margins.Bottom
	srcRegionOX, srcRegionOY := -margins.Left, -margins.Top
	srcRegionFX, srcRegionFY := w+margins.Right, h+margins.Bottom
	r.setShaderRegion(dstRegionOX, dstRegionOY, dstRegionFX, dstRegionFY, srcRegionOX, srcRegionOY, srcRegionFX, srcRegionFY, regionMode)
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
}

func (r *Renderer) setShaderRegion(dstOX, dstOY, dstFX, dstFY, srcOX, srcOY, srcFX, srcFY float32, regionMode ShaderRegionMode) {
	switch regionMode {
	case RegionExact:
		// use the requested coordinates as-is
	case RegionExpanded:
		// This slightly shifts vertex-color interpolation, but recomputing the
		// colors for a subpixel geometry adjustment is not worth the complexity.
		dstOX, dstFX, srcOX, srcFX = expandShaderAxis(dstOX, dstFX, srcOX, srcFX)
		dstOY, dstFY, srcOY, srcFY = expandShaderAxis(dstOY, dstFY, srcOY, srcFY)
	default:
		panic("invalid ShaderRegionMode value")
	}
	r.setDstRectCoords(dstOX, dstOY, dstFX, dstFY)
	r.setSrcRectCoords(srcOX, srcOY, srcFX, srcFY)
}

func expandShaderAxis(dstO, dstF, srcO, srcF float32) (float32, float32, float32, float32) {
	if dstO == dstF {
		return dstO, dstF, srcO, srcF
	}
	expandedO, expandedF := floorF32(dstO), ceilF32(dstF)
	scale := (srcF - srcO) / (dstF - dstO)
	expandedSrcO := srcO + (expandedO-dstO)*scale
	expandedSrcF := srcF + (expandedF-dstF)*scale
	return expandedO, expandedF, expandedSrcO, expandedSrcF
}

// CircShaderOptions are used for [Renderer.DrawCircShader]().
type CircShaderOptions struct {
	// Radius defines the radius of the circular region.
	Radius float32

	// Thickness defines the width of the circular outline:
	//  - If thickness > 0, outline extends [-thickness/2, thickness/2]
	//    around the radius.
	//  - If thickness < 0, the outline goes from [-thickness, 0].
	Thickness float32

	// See [RadsRight] constants for angle conventions and docs.
	StartAngle float32

	// See [RadsRight] constants for angle conventions and docs.
	EndAngle float32

	// Tolerance sets the maximum allowed tessellation overshoot
	// in pixels.
	//
	// If zero, a default coarse tolerance of 7.5 is used.
	// The minimum non-zero value is 0.1.
	Tolerance float32

	// EndPadding extends the region by the given length before StartAngle
	// and after EndAngle, along the tangent at each end. It must be
	// non-negative.
	//
	// The padding can overlap other parts of the region.
	EndPadding float32
}

// CircShaderOpts creates a full circle [CircShaderOptions] with the given
// radius and thickness.
func CircShaderOpts(radius, thickness float32) CircShaderOptions {
	return CircShaderOptions{
		Radius:     radius,
		Thickness:  thickness,
		StartAngle: 0.0,
		EndAngle:   2 * math.Pi,
	}
}

// DrawCircShader draws a shader within a circular triangle strip. This is
// particularly useful when the bounding rectangle of a circle is much bigger
// than the actual area that we need to render. In the shader, the source
// position is each pixel's offset from (cx, cy): (0, 0) at the center,
// negative towards the left/top, positive otherwise.
//
// Due to the dynamically adjusted number of segments and rendering area, notice
// that:
//   - You can't use per-vertex colors, only the first vertex color will be
//     used.
//   - You shouldn't rely on blends like BlendSourceIn or BlendClear that aren't
//     "safe to crop".
func (r *Renderer) DrawCircShader(target *ebiten.Image, cx, cy float32, opts CircShaderOptions, shader *ebiten.Shader) {
	if opts.Thickness == 0 {
		return // ignore blends, this is already a crop operation
	}
	if opts.Tolerance == 0.0 {
		opts.Tolerance = 7.5 // default tolerance, update opts.Tolerance docs if changed
	}
	if opts.Radius < 0.0 {
		r.Warnings.report(WarnRadiusClamped, opts.Radius)
		opts.Radius = 0.0
	}
	if opts.Tolerance < 0.1 {
		r.Warnings.report(WarnLowToleranceRaised, opts.Tolerance)
		opts.Tolerance = 0.1
	}
	if opts.EndPadding < 0 {
		r.Warnings.report(WarnNegativeValueZeroed, opts.EndPadding)
		opts.EndPadding = 0
	}
	if opts.StartAngle == opts.EndAngle {
		return
	}

	// prepare vertices and indices
	memo := r.memorizeColors()
	r.vertices = r.vertices[:0]
	rads := uradsDeltaCW(opts.StartAngle, opts.EndAngle)
	radius, thickness := float64(opts.Radius), float64(opts.Thickness)
	inRadius, outRadius := radius-thickness/2, radius+thickness/2
	if thickness < 0 {
		inRadius, outRadius = radius+thickness, radius
	}
	sides := arcSidesForTolerance(outRadius, float64(opts.Tolerance))
	r.vertices = appendArcVertices(r.vertices, max(inRadius, 0), outRadius, float64(opts.StartAngle), float64(rads), sides, float64(opts.EndPadding))

	// appendArcVertices places the vertices around (0, 0), so their positions
	// are already the offsets from the center that the shader receives
	for i := range r.vertices {
		r.vertices[i].SrcX, r.vertices[i].SrcY = r.vertices[i].DstX, r.vertices[i].DstY
	}

	// move the vertices to the center and give them the first color
	for i := range r.vertices {
		r.vertices[i].DstX += cx
		r.vertices[i].DstY += cy
		setVertexColor(&r.vertices[i], memo[0])
	}

	r.indices = appendStripIndices(r.indices[:0], len(r.vertices)/2)

	// draw and restore state
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)

	r.vertices = r.vertices[:4]
	r.restoreIndices()
	r.restoreColors(memo)
}
