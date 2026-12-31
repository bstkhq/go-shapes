package shapes

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// GaussKernel is a precomputed gaussian kernel used in certain blur and glow
// operations. Kernels are unidimensional and always used in two passes.
// Multi-pass shaders are often used to avoid quadratic sampling, but they also
// have more overhead due to breaking batching, changing shaders, depending on
// previous results and so on.
type GaussKernel uint8

const (
	GaussK3 GaussKernel = iota
	GaussK5
	GaussK7
	GaussK9
	GaussK11
	GaussK13
	GaussK15
	GaussK17
	GaussK19
	GaussK21
	GaussK23
	GaussK25
	GaussK27
	GaussK29
	GaussK31
)

// Radius returns the kernel radius. For example, GaussK3 has radius 1,
// Gauss15 has radius 7, etc.
func (k GaussKernel) Radius() int {
	return (k.Size() - 1) >> 1
}

// Size returns the size of the kernel. For example, GaussK3 has size 3,
// GaussK15 has size 15, etc.
func (k GaussKernel) Size() int {
	ik := int(k)
	return 3 + ik + ik
}

func (k GaussKernel) valid() bool {
	return k >= GaussK3 && k <= GaussK31
}

// gaussian kernels are encoded as one-dimension separable filters, with the values
// for the center and a single side (both sides have to be applied in the shader)
// see internal/gen/gauss_kernels.go for generation

var gaussSig3Kernels = [][16]float32{ // sigma = radius/3.0
	{0.97826492, 0.01086754, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 3x3
	{0.59825683, 0.19422555, 0.00664603, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 5x5
	{0.39905028, 0.24203623, 0.05400558, 0.00443305, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 7x7
	{0.29937241, 0.22597815, 0.09719199, 0.02381792, 0.00332573, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 9x9
	{0.23955941, 0.20009684, 0.11660608, 0.04740850, 0.01344761, 0.00266126, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 11x11
	{0.19967563, 0.17621312, 0.12110939, 0.06482519, 0.02702316, 0.00877313, 0.00221820, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 13x13
	{0.17118068, 0.15616027, 0.11855449, 0.07490263, 0.03938291, 0.01723257, 0.00627515, 0.00190165, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 15x15
	{0.14980486, 0.13963348, 0.11307864, 0.07956076, 0.04863452, 0.02582960, 0.01191840, 0.00477799, 0.00166418, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 17x17
	{0.13317600, 0.12597909, 0.10663900, 0.08077532, 0.05475029, 0.03320773, 0.01802341, 0.00875346, 0.00380424, 0.00147945, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 19x19
	{0.11987063, 0.11459602, 0.10012436, 0.07995093, 0.05834730, 0.03891629, 0.02372224, 0.01321580, 0.00672891, 0.00313119, 0.00133164, 0.00000000, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 21x21
	{0.10898277, 0.10500414, 0.09391870, 0.07798208, 0.06010833, 0.04301022, 0.02856970, 0.01761720, 0.01008475, 0.00535908, 0.00264371, 0.00121069, 0.00000000, 0.00000000, 0.00000000, 0.00000000}, // 23x23
	{0.09990836, 0.09683450, 0.08816882, 0.07541479, 0.06059748, 0.04574138, 0.03243549, 0.02160670, 0.01352113, 0.00794866, 0.00438967, 0.00227733, 0.00110988, 0.00000000, 0.00000000, 0.00000000}, // 25x25
	{0.09222910, 0.08980571, 0.08291093, 0.07257574, 0.06023420, 0.04739872, 0.03536405, 0.02501666, 0.01677909, 0.01067037, 0.00643373, 0.00367805, 0.00199363, 0.00102457, 0.00000000, 0.00000000}, // 27x27
	{0.08564620, 0.08370223, 0.07813109, 0.06965762, 0.05931593, 0.04824273, 0.03747576, 0.02780525, 0.01970430, 0.01333685, 0.00862191, 0.00532367, 0.00313962, 0.00176848, 0.00095144, 0.00000000}, // 29x29
	{0.07994048, 0.07835755, 0.07379436, 0.06677190, 0.05804870, 0.04848635, 0.03891121, 0.03000255, 0.02222644, 0.01582012, 0.01081877, 0.00710844, 0.00448744, 0.00272177, 0.00158611, 0.00088806}, // 31x31
}

var gaussKernels = gaussSig3Kernels

// KernelOptions are used in kernel-based blurs and glows. These are multi-pass
// operations with fixed radiuses and configurable [Downscaling].
type KernelOptions struct {
	Downscaling Downscaling
	HorzKernel  GaussKernel
	VertKernel  GaussKernel

	// Scaling selects the filter for the final upscaling. It can only be set to
	// [Bilinear] or [Bicubic]. If unset, it's automatically chosen based on
	// Downscaling: Bicubic at [DownscaleX8] and above, Bilinear otherwise.
	//
	// For [DownscaleX4], the decision depends a lot on the effect, performance
	// constraints and the user's desired quality.
	Scaling Flag
}

// KernelOpts creates KernelOptions with the same kernel for both axes.
func KernelOpts(downscaling Downscaling, kernel GaussKernel) KernelOptions {
	return KernelOptions{
		Downscaling: downscaling,
		HorzKernel:  kernel,
		VertKernel:  kernel,
	}
}

// TODO: consider samplePosMultiplier float32 for KernelOptions
// func KernelOptsAuto(downscaling Downscaling, radius float32) KernelOptions {}

// scaling returns the scaling flag, chosen automatically if unset or invalid,
// and also warning in that latter case if warnings is given
func (opts KernelOptions) scaling(warnings *Warnings) Flag {
	// explicit cases
	if opts.Scaling == Bilinear || opts.Scaling == Bicubic {
		return opts.Scaling
	}

	// automatic and invalid cases
	if opts.Scaling != noFlag && warnings != nil {
		warnings.report(WarnInvalidFlag, opts.Scaling)
	}

	return mapBool(opts.Downscaling.Factor() >= 8, Bilinear, Bicubic)
}

// kernelEffect is a helper for applyKernel, containing shaders and parameters
// for the different steps of the process. See [Renderer.applyKernel]() for more
// details.
type kernelEffect struct {
	// Shaders for the first pass. Only one is used, depending on downscaling:
	//   - Without downscaling: firstPassHorz is used. It must apply the effect
	//     and the horizontal blur.
	//   - With downscaling: firstPassHalving is used. It must apply the effect
	//     and halve the size. applyKernel does the horizontal blur later.
	//
	// Renderer colors are not the responsibility of the first pass. The
	// vertical blur applies them automatically, based on the tint and
	// alphaAsIntensity.
	firstPassHorz    *shaderRef
	firstPassHalving *shaderRef // can be nil for default halving

	// sets custom VAs and uniforms for both shaders, except for Radius and
	// Kernel, which are always set on horizontal blurs
	setFirstPassParams func()

	blend *ebiten.Blend // nil to use the current one

	// use the renderer's alpha as the effect intensity, even if the tint is 0
	alphaAsIntensity bool
}

// Internal function used by BlurK, GlowK, GlowDarkK and GlowColorK. The passes
// are:
//   - Without downscaling: horizontal blur, vertical blur.
//   - With downscaling: halve the size one or more times, horizontal blur,
//     vertical blur, upscale.
//
// The effect is applied during the first pass. Renderer colors are applied
// during the vertical blur.
//
// This function uses internal offscreen #0, plus #1 with downscaling. Target
// and mask can be on the same image.
func (r *Renderer) applyKernel(target, mask *ebiten.Image, ox, oy float32, opts KernelOptions, effect kernelEffect) {
	if !opts.Downscaling.valid() {
		panic("invalid downscaling value")
	}
	if !opts.HorzKernel.valid() || !opts.VertKernel.valid() {
		panic("invalid GaussKernel value")
	}
	if r.skipSource(mask) {
		return
	}

	preBlend := r.opts.Blend
	targetBlend := preBlend
	if effect.blend != nil {
		targetBlend = *effect.blend
	}
	horzRadius, vertRadius := opts.HorzKernel.Radius(), opts.VertKernel.Radius()

	r.opts.Blend = ebiten.BlendCopy
	effect.setFirstPassParams()
	if opts.Downscaling == DownscaleNone {
		w, h := rectSize(mask.Bounds())
		horz, _ := r.getTemp(0, w+horzRadius*2, h, false)
		r.drawHorzKernel(horz, mask, opts.HorzKernel, effect.firstPassHorz)

		r.opts.Blend = targetBlend
		r.drawVertKernel(target, horz, ox-float32(horzRadius), oy-float32(vertRadius), opts.VertKernel, effect.alphaAsIntensity)
	} else {
		down := r.downscaleToTemp(mask, opts.Downscaling, effect.firstPassHalving)
		w, h := rectSize(down.Bounds())
		horz, _ := r.getTemp(1, w+horzRadius*2, h, false)
		r.setHorzBlurParams()
		r.drawHorzKernel(horz, down, opts.HorzKernel, &shaderBlurDirKern)
		// offscreen #0 can be reused, since down has already been drawn to horz
		vert, _ := r.getTemp(0, w+horzRadius*2, h+vertRadius*2, false)
		r.drawVertKernel(vert, horz, 0, 0, opts.VertKernel, effect.alphaAsIntensity)

		r.opts.Blend = targetBlend
		df := opts.Downscaling.Factor()
		padX, padY := (horzRadius+1)*df, (vertRadius+1)*df // +1 for the margin of downscaleToTemp
		r.Scale(target, vert, ox-float32(padX), oy-float32(padY), float32(df), opts.scaling(&r.Warnings))
	}
	r.opts.Blend = preBlend
	clear(r.opts.Uniforms)
}

// downscaleToTemp draws a smaller version of the mask on offscreen #0 and
// returns it. The result has a 1px margin on each side, because the tent filter
// used for downscaling can spread the mask by 1 pixel.
//
// Downscaling is a multi-step process, halving the size on each step. This is
// required to avoid flickering and preserve lightness levels.
//
// This function is mainly used by [Renderer.applyKernel]() for the halvings.
// firstPassHalving is the shader from [kernelEffect], and setFirstPassParams
// must be called before this function. If firstPassHalving is nil, the default
// halving is bilinear. BlurVogel also uses this function, always with nil.
//
// This function uses internal offscreen #0, plus #1 above [DownscaleX2]. The
// offscreens can be dirty, since each step overwrites the whole area it uses.
func (r *Renderer) downscaleToTemp(mask *ebiten.Image, downscaling Downscaling, firstPassHalving *shaderRef) *ebiten.Image {
	preBlend := r.opts.Blend
	r.opts.Blend = ebiten.BlendCopy

	w, h := rectSize(mask.Bounds()) // from here on, without margins
	source, sourceMargin, shader := mask, 0, firstPassHalving
	if shader == nil {
		shader = &shaderBilinear
		r.setFlatCustomVAs(1, 1, 0, 0) // same as Scale at 0.5
	}
	for stepsLeft := int(downscaling); stepsLeft > 0; stepsLeft -= 1 {
		// the tent filter reads 1 pixel beyond each 2x2 block, so the edges of
		// the mask can spread by 1 pixel. the 1px margin prevents cutting them
		w, h = (w+1)/2, (h+1)/2
		halfW, halfH := w+2, h+2
		half, _ := r.getTemp((stepsLeft-1)%2, halfW, halfH, false)

		// the mask starts at sourceMargin in the source. half starts with its
		// margin, which corresponds to the 2 source pixels before the mask
		sx, sy := rectOriginF32(source.Bounds())
		sx, sy = sx+float32(sourceMargin-2), sy+float32(sourceMargin-2)
		r.setDstRectCoords(0, 0, float32(halfW), float32(halfH))
		r.setSrcRectCoords(sx, sy, sx+float32(halfW*2), sy+float32(halfH*2))
		r.opts.Images[0] = source
		half.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader.Load(), &r.opts)

		source, sourceMargin, shader = half, 1, &shaderDownscaleTent
	}
	r.opts.Images[0] = nil
	r.opts.Blend = preBlend
	return source
}

// setHorzBlurParams sets the parameters of shaderBlurDirKern for a horizontal
// blur that doesn't apply the renderer colors.
func (r *Renderer) setHorzBlurParams() {
	r.setFlatCustomVA0(0) // no tint
	r.opts.Uniforms["Dir"] = dirHorz
	r.opts.Uniforms["NeutralIntensity"] = true
}

// drawHorzKernel draws the source with a horizontal blur. The target must have
// the size of the source plus the kernel radius on the left and right. Other
// than Radius and Kernel, the shader parameters must be already set.
func (r *Renderer) drawHorzKernel(target, source *ebiten.Image, kernel GaussKernel, shader *shaderRef) {
	w, h := rectSizeF32(target.Bounds())
	sx, sy := rectOriginF32(source.Bounds())
	sx -= float32(kernel.Radius())
	r.setDstRectCoords(0, 0, w, h)
	r.setSrcRectCoords(sx, sy, sx+w, sy+h)
	r.opts.Images[0] = source
	r.opts.Uniforms["Radius"] = kernel.Radius()
	r.opts.Uniforms["Kernel"] = gaussKernels[kernel]
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shader.Load(), &r.opts)
	r.opts.Images[0] = nil
}

// drawVertKernel draws the source with a vertical blur, applying the renderer
// colors.
//
// The blur extends the source by the kernel radius above and below, so the
// target should have enough space for the extended area. Otherwise, the result
// will be cut. (ox, oy) is the top left corner of the extended area.
func (r *Renderer) drawVertKernel(target, source *ebiten.Image, ox, oy float32, kernel GaussKernel, alphaAsIntensity bool) {
	radius := float32(kernel.Radius())
	sx, sy, w, h := rectOriginSizeF32(source.Bounds())
	r.setDstRectCoords(ox, oy, ox+w, oy+h+radius*2)
	r.setSrcRectCoords(sx, sy-radius, sx+w, sy+h+radius)
	r.setFlatCustomVA0(r.tint)
	r.opts.Images[0] = source
	r.opts.Uniforms["Radius"] = kernel.Radius()
	r.opts.Uniforms["Kernel"] = gaussKernels[kernel]
	r.opts.Uniforms["Dir"] = dirVert
	r.opts.Uniforms["NeutralIntensity"] = !alphaAsIntensity
	target.DrawTrianglesShader32(r.vertices[:], r.indices[:], shaderBlurDirKern.Load(), &r.opts)
	r.opts.Images[0] = nil
}
