package shapes

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// quad must be given in clockwise order starting from top-left.
func (r *Renderer) mapQuad2(target, source *ebiten.Image, quad [4]PointF32) {
	for i, pt := range quad {
		r.vertices[i].DstX = pt.X
		r.vertices[i].DstY = pt.Y
	}

	minX, minY, srcWidth, srcHeight := rectOriginSizeF32(source.Bounds())
	r.setSrcRectCoords(minX, minY, minX+srcWidth, minY+srcHeight)
	r.setFlatCustomVA0(r.tint)
	r.opts.Images[0] = source
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderMapBilinear.Load(), &r.opts)
	r.opts.Images[0] = nil
}

// MapQuad4 draws the given source texture into the given quad using 4
// triangles. This produces noticeable texture projection distortions, but it's
// not as bad as using just two triangles and can work well enough in some
// cases. For higher quality projections, see [Renderer.MapQuad]().
//
// quad must be given in clockwise order starting from top-left.
//
// Supported flags: [DstSampling], adapting to the shape of the quad, and
// [Anisotropic].
//
// This operation is affected by [Renderer.Tint], but the renderer colors
// multiply the image colors instead of replacing them.
func (r *Renderer) MapQuad4(target, source *ebiten.Image, quad [4]PointF32, flags ...Flag) {
	if r.skipSource(source) {
		return
	}
	dstSampling, anisotropic := r.readOptInFlagPair(DstSampling, Anisotropic, flags...)
	for i, pt := range quad {
		r.vertices[i].DstX = pt.X
		r.vertices[i].DstY = pt.Y
	}
	ctr := quadCenter(quad)
	ctrVert := r.vertices[0]
	ctrVert.DstX = ctr.X
	ctrVert.DstY = ctr.Y

	minX, minY, srcWidth, srcHeight := rectOriginSizeF32(source.Bounds())
	ctrVert.SrcX = minX + srcWidth/2.0
	ctrVert.SrcY = minY + srcHeight/2.0
	r.vertices = append(r.vertices, ctrVert)

	r.setSrcRectCoords(minX, minY, minX+srcWidth, minY+srcHeight)
	r.setFlatCustomVA0(r.tint)
	r.opts.Images[0] = source

	r.indices = r.indices[:0]
	r.indices = slices.Grow(r.indices, 12)[:12]
	r.indices[0] = 0
	r.indices[1] = 1
	r.indices[2] = 4
	r.indices[3] = 1
	r.indices[4] = 2
	r.indices[5] = 4
	r.indices[6] = 2
	r.indices[7] = 3
	r.indices[8] = 4
	r.indices[9] = 3
	r.indices[10] = 0
	r.indices[11] = 4
	if dstSampling == DstSampling {
		r.opts.Uniforms["DstSampling"] = 1
	}
	shader := &shaderMapBilinear
	if anisotropic == Anisotropic {
		shader = &shaderMapAffineAnisotropic
	}
	target.DrawTrianglesShader32(r.vertices[:], r.indices, shader.Load(), &r.opts)
	r.restoreIndices()
	r.opts.Images[0] = nil
	r.vertices = r.vertices[:4]
	if dstSampling == DstSampling {
		delete(r.opts.Uniforms, "DstSampling")
	}
}

func quadCenter(quad [4]PointF32) PointF32 {
	sumX := quad[0].X + quad[1].X + quad[2].X + quad[3].X
	sumY := quad[0].Y + quad[1].Y + quad[2].Y + quad[3].Y
	return PointF32{X: sumX / 4.0, Y: sumY / 4.0}
}

// MapQuad draws the given source texture into the given quad.
//
// This function computes the homography between the quad and the texture space,
// which involves solving an 8x8 equation system. This can be somewhat CPU
// heavy, so avoid drawing more than ~100 elements with it if you are not
// targeting powerful devices.
//
// quad must be given in clockwise order starting from top-left.
//
// Quads are drawn using two triangles with vertices at the exact given quad
// coordinates. This means that some edges can be cut during the triangle
// rasterization process; to avoid jaggy edges, consider keeping one or two
// pixels of transparent padding in the source texture (the more extreme the
// quad projection, the more padding might be needed).
//
// Supported flags: [DstSampling], adapting to the shape of the quad, and
// [Anisotropic].
//
// This operation is affected by [Renderer.Tint], but the renderer colors
// multiply the image colors instead of replacing them.
func (r *Renderer) MapQuad(target, source *ebiten.Image, quad [4]PointF32, flags ...Flag) {
	if r.skipSource(source) {
		return
	}
	dstSampling, anisotropic := r.readOptInFlagPair(DstSampling, Anisotropic, flags...)
	uvQuad := [4]PointF32{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}
	tox, toy := rectOriginF32(target.Bounds())
	relQuad := quad // relative to the target origin, like the shader coordinates
	for i, pt := range quad {
		r.vertices[i].DstX = pt.X
		r.vertices[i].DstY = pt.Y
		relQuad[i] = pt.AddXY(-tox, -toy)
	}
	homography := computeHomography(relQuad, uvQuad)

	minX, minY, srcWidth, srcHeight := rectOriginSizeF32(source.Bounds())
	r.setSrcRectCoords(minX, minY, minX+srcWidth, minY+srcHeight)
	r.opts.Uniforms["Homography"] = [9]float32{ // use column-major order
		homography[0], homography[3], homography[6],
		homography[1], homography[4], homography[7],
		homography[2], homography[5], homography[8],
	}
	r.opts.Uniforms["DstSampling"] = mapBool(dstSampling == DstSampling, 0, 1)
	r.setFlatCustomVA0(r.tint)
	r.opts.Images[0] = source
	var shader *ebiten.Shader
	if anisotropic == Anisotropic {
		shader = shaderMapQuadAnisotropic.Load()
	} else {
		shader = shaderMapQuadBilinear.Load()
	}
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	r.opts.Images[0] = nil
	clear(r.opts.Uniforms)
}
