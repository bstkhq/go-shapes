package shapes

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// helper for glow effects.
// this operation is affected by [Renderer.Tint].
func (r *Renderer) glowDir(shader *ebiten.Shader, target *ebiten.Image, mask *ebiten.Image, ox, oy, radius, threshStart, threshEnd float32, dir [2]float32, neutralIntensity bool, blend ebiten.Blend) {
	sox, soy, sw, sh := rectOriginSizeF32(mask.Bounds())
	ceilRadius := ceilF32(radius)
	marginX, marginY := ceilRadius*dir[0], ceilRadius*dir[1]
	r.setDstRectCoords(ox-marginX, oy-marginY, ox+sw+marginX, oy+sh+marginY)
	r.setSrcRectCoords(sox-marginX, soy-marginY, sox+sw+marginX, soy+sh+marginY)
	r.setFlatCustomVAs(radius, threshStart, threshEnd, r.tint)

	preBlend := r.opts.Blend
	r.opts.Blend = blend
	r.opts.Images[0] = mask
	r.opts.Uniforms["Dir"] = dir
	r.opts.Uniforms["NeutralIntensity"] = neutralIntensity
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader, &r.opts)
	r.opts.Images[0] = nil
	delete(r.opts.Uniforms, "Dir")
	delete(r.opts.Uniforms, "NeutralIntensity")
	r.opts.Blend = preBlend
}

// Glow2 draws a separable two-pass glow effect. Radiuses can't exceed 32.
//
// threshStart and threshEnd indicate the start luminosity threshold at which
// the glow effect kicks in and the point at which it's fully active.
// threshStart must be <= threshEnd, and the values must be in [0, 1] range. For
// reference, 0.4 to 0.7 is typically a good starting range.
//
// Unlike blurs, glows require you to draw the original image first, and then
// apply the glow effect on top. Glow is always applied with
// [ebiten.BlendLighter], ignoring the renderer's blend.
//
// This operation is affected by [Renderer.Tint], but the renderer's current
// alpha is always applied as an effect intensity factor even if the tint is 0.
//
// This function uses internal offscreen #0. Target and mask can be on the same
// image.
//
// See also [Renderer.GlowK]() if fixed radiuses are acceptable.
func (r *Renderer) Glow2(target *ebiten.Image, mask *ebiten.Image, ox, oy, horzRadius, vertRadius, threshStart, threshEnd float32) {
	if r.skipSource(mask) {
		return
	}
	if threshStart > threshEnd {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{threshStart, threshEnd})
		return
	}

	horzRadius = r.warnClampNonNegArgF32(horzRadius, 32, WarnRadiusClamped)
	vertRadius = r.warnClampNonNegArgF32(vertRadius, 32, WarnRadiusClamped)
	if horzRadius == 0 {
		r.glowDir(shaderGlowDir.Load(), target, mask, ox, oy, vertRadius, threshStart, threshEnd, dirVert, false, ebiten.BlendLighter)
		return
	} else if vertRadius == 0 {
		r.glowDir(shaderGlowDir.Load(), target, mask, ox, oy, horzRadius, threshStart, threshEnd, dirHorz, false, ebiten.BlendLighter)
		return
	}

	ceilVertRadius := ceilF32(vertRadius)
	w32, h32 := rectSizeF32(mask.Bounds())
	h32 += 2.0 * ceilVertRadius
	tmp, _ := r.getTemp(0, int(w32), int(h32), false)

	// first pass, neutral
	memo := r.tint
	r.tint = 0.0
	r.glowDir(shaderGlowDir.Load(), tmp, mask, 0, ceilVertRadius, vertRadius, threshStart, threshEnd, dirVert, true, ebiten.BlendCopy)
	r.tint = memo

	// second pass, applying the color
	preBlend := r.opts.Blend
	r.opts.Blend = ebiten.BlendLighter
	r.blurDir(target, tmp, ox, oy-ceilVertRadius, horzRadius, dirHorz, false)
	r.opts.Blend = preBlend
}

// GlowK is the fixed kernel version of [Renderer.Glow2](). See [KernelOptions]
// for more details.
//
// This operation is affected by [Renderer.Tint], but the renderer's current
// alpha is always applied as an effect intensity factor even if the tint is 0.
//
// This function uses internal offscreen #0, plus #1 with downscaling. Target
// and mask can be on the same image.
func (r *Renderer) GlowK(target *ebiten.Image, mask *ebiten.Image, ox, oy float32, threshStart, threshEnd float32, opts KernelOptions) {
	if threshStart > threshEnd {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{threshStart, threshEnd})
		return
	}

	r.applyKernel(target, mask, ox, oy, opts, kernelEffect{
		firstPassHorz:    &shaderGlowHorzKern,
		firstPassHalving: &shaderGlowThresholdDownscaleBox,
		setFirstPassParams: func() {
			r.setFlatCustomVAs01(threshStart, threshEnd)
			r.opts.Uniforms["Kind"] = glowLight
		},
		blend:            &ebiten.BlendLighter,
		alphaAsIntensity: true,
	})
}

// GlowDark2 is the "negative" version of [Renderer.Glow2](). Instead of using
// additive blending around high luminosity areas, it uses multiplicative
// blending around dark areas. Unlike regular glow effects, dark glows expects
// threshStart >= threshEnd. Radiuses can't exceed 32.
//
// This operation is affected by [Renderer.Tint], but the renderer's current
// alpha is always applied as an effect intensity factor even if the tint is 0.
// The effect is always applied with [BlendMultiply], ignoring the renderer's
// blend.
//
// This function uses internal offscreen #0. Target and mask can be on the same
// image.
//
// See also [Renderer.GlowDarkK]() if fixed radiuses are acceptable.
func (r *Renderer) GlowDark2(target *ebiten.Image, mask *ebiten.Image, ox, oy float32, horzRadius, vertRadius, threshStart, threshEnd float32) {
	if r.skipSource(mask) {
		return
	}
	if threshStart < threshEnd {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{threshStart, threshEnd})
		return
	}
	horzRadius = r.warnClampNonNegArgF32(horzRadius, 32, WarnRadiusClamped)
	vertRadius = r.warnClampNonNegArgF32(vertRadius, 32, WarnRadiusClamped)
	if horzRadius == 0 {
		r.glowDir(shaderGlowDarkDir.Load(), target, mask, ox, oy, vertRadius, threshStart, threshEnd, dirVert, false, BlendMultiply)
		return
	} else if vertRadius == 0 {
		r.glowDir(shaderGlowDarkDir.Load(), target, mask, ox, oy, horzRadius, threshStart, threshEnd, dirHorz, false, BlendMultiply)
		return
	}

	ceilVertRadius := ceilF32(vertRadius)
	w32, h32 := rectSizeF32(mask.Bounds())
	h32 += 2.0 * ceilVertRadius
	tmp, _ := r.getTemp(0, int(w32), int(h32), false)

	// first pass, neutral
	memo := r.tint
	r.tint = 0.0
	r.glowDir(shaderGlowDarkDir.Load(), tmp, mask, 0, ceilVertRadius, vertRadius, threshStart, threshEnd, dirVert, true, ebiten.BlendCopy)
	r.tint = memo

	// second pass, applying the color
	preBlend := r.opts.Blend
	r.opts.Blend = BlendMultiply
	r.blurDir(target, tmp, ox, oy-ceilVertRadius, horzRadius, dirHorz, false)
	r.opts.Blend = preBlend
}

// GlowDarkK is the fixed kernel version of [Renderer.GlowDark2](). See
// [KernelOptions] for more details.
//
// This operation is affected by [Renderer.Tint], but the renderer's current
// alpha is always applied as an effect intensity factor even if the tint is 0.
//
// This function uses internal offscreen #0, plus #1 with downscaling. Target
// and mask can be on the same image.
func (r *Renderer) GlowDarkK(target *ebiten.Image, mask *ebiten.Image, ox, oy, threshStart, threshEnd float32, opts KernelOptions) {
	if threshStart < threshEnd {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{threshStart, threshEnd})
		return
	}

	r.applyKernel(target, mask, ox, oy, opts, kernelEffect{
		firstPassHorz:    &shaderGlowDarkHorzKern,
		firstPassHalving: &shaderGlowThresholdDownscaleBox,
		setFirstPassParams: func() {
			r.setFlatCustomVAs01(threshStart, threshEnd)
			r.opts.Uniforms["Kind"] = glowDark
		},
		blend:            &BlendMultiply,
		alphaAsIntensity: true,
	})
}

// GlowColor2 is the color-similarity version of [Renderer.Glow2](). Instead of
// applying glow to high luminosity areas, it applies the glow wherever the
// colors are close to the given one.
//
// This operation is affected by [Renderer.Tint], but the renderer's current
// alpha is always applied as an effect intensity factor even if the tint is 0.
// The effect is always applied with [ebiten.BlendLighter], ignoring the
// renderer's blend.
//
// This function uses internal offscreen #0. Target and mask can be on the same
// image.
//
// See also [Renderer.GlowColorK]() if fixed radiuses are acceptable.
func (r *Renderer) GlowColor2(target *ebiten.Image, mask *ebiten.Image, ox, oy float32, horzRadius, vertRadius float32, rgb [3]float32, threshStart, threshEnd float32) {
	if r.skipSource(mask) {
		return
	}
	if threshStart > threshEnd {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{threshStart, threshEnd})
		return
	}
	horzRadius = r.warnClampNonNegArgF32(horzRadius, 32, WarnRadiusClamped)
	vertRadius = r.warnClampNonNegArgF32(vertRadius, 32, WarnRadiusClamped)

	r.opts.Uniforms["RGB"] = rgb
	if horzRadius == 0 {
		r.glowDir(shaderGlowColorDir.Load(), target, mask, ox, oy, vertRadius, threshStart, threshEnd, dirVert, false, ebiten.BlendLighter)
		clear(r.opts.Uniforms)
		return
	} else if vertRadius == 0 {
		r.glowDir(shaderGlowColorDir.Load(), target, mask, ox, oy, horzRadius, threshStart, threshEnd, dirHorz, false, ebiten.BlendLighter)
		clear(r.opts.Uniforms)
		return
	}

	ceilVertRadius := ceilF32(vertRadius)
	w32, h32 := rectSizeF32(mask.Bounds())
	h32 += 2.0 * ceilVertRadius
	tmp, _ := r.getTemp(0, int(w32), int(h32), false)

	// first pass, neutral
	memo := r.tint
	r.tint = 0.0
	r.glowDir(shaderGlowColorDir.Load(), tmp, mask, 0, ceilVertRadius, vertRadius, threshStart, threshEnd, dirVert, true, ebiten.BlendCopy)
	r.tint = memo
	clear(r.opts.Uniforms)

	// second pass, applying the color
	preBlend := r.opts.Blend
	r.opts.Blend = ebiten.BlendLighter
	r.blurDir(target, tmp, ox, oy-ceilVertRadius, horzRadius, dirHorz, false)
	r.opts.Blend = preBlend
}

// GlowColorK is the fixed kernel version of [Renderer.GlowColor2](). See
// [KernelOptions] for more details.
//
// This operation is affected by [Renderer.Tint], but the renderer's current
// alpha is always applied as an effect intensity factor even if the tint is 0.
//
// This function uses internal offscreen #0, plus #1 with downscaling. Target
// and mask can be on the same image.
func (r *Renderer) GlowColorK(target *ebiten.Image, mask *ebiten.Image, ox, oy float32, rgb [3]float32, threshStart, threshEnd float32, opts KernelOptions) {
	if threshStart > threshEnd {
		r.Warnings.report(WarnInconsistentRangeOpSkipped, [2]float32{threshStart, threshEnd})
		return
	}

	r.applyKernel(target, mask, ox, oy, opts, kernelEffect{
		firstPassHorz:    &shaderGlowColorHorzKern,
		firstPassHalving: &shaderGlowThresholdDownscaleBox,
		setFirstPassParams: func() {
			r.setFlatCustomVAs01(threshStart, threshEnd)
			r.opts.Uniforms["Kind"] = glowColor
			r.opts.Uniforms["RGB"] = rgb
		},
		blend:            &ebiten.BlendLighter,
		alphaAsIntensity: true,
	})
}

// same values as in shaders/glow/threshold_downscale_box.kage
const (
	glowLight = iota
	glowDark
	glowColor
)
