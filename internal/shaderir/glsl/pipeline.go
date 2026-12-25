package glsl

import (
	"fmt"
	"go/constant"
	"maps"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// UniformBlockSlot records the GLSL uniform block name and flattened binding
// slot for a @group(G) @binding(B) uniform buffer.
type UniformBlockSlot struct {
	Group     uint32
	Binding   uint32
	BlockName string
	Slot      uint32
}

// SamplerPair records one synthesized GLSL combined sampler uniform for a
// static (texture, sampler) binding pair referenced by sampling calls.
type SamplerPair struct {
	Name           string
	Unit           uint32
	TextureGroup   uint32
	TextureBinding uint32
	SamplerGroup   uint32
	SamplerBinding uint32
	HasSampler     bool
	TextureType    shaderir.BasicType
	Comparison     bool
}

// StorageBufferSlot records the GLSL SSBO block name and binding slot for a @group(G) @binding(B) storage buffer.
type StorageBufferSlot struct {
	Group     uint32
	Binding   uint32
	BlockName string
	Slot      uint32
	ReadOnly  bool
}

// StorageImageSlot records the GLSL image uniform name, binding slot, and access mode for a @group(G) @binding(B) storage texture.
type StorageImageSlot struct {
	Group   uint32
	Binding uint32
	Name    string
	Slot    uint32
	Access  shaderir.StorageAccess
}

// PipelineSource holds GLSL 3.30 / 4.30 or GLSL ES 3.00 / 3.10 vertex, fragment, and/or compute shader sources plus resource binding tables.
type PipelineSource struct {
	VertexSource   string
	FragmentSource string
	ComputeSource  string
	WorkgroupSize  [3]uint32
	UniformBlocks  []UniformBlockSlot
	StorageBuffers []StorageBufferSlot
	StorageImages  []StorageImageSlot
	SamplerPairs   []SamplerPair
}

// RowsUniform names the int uniform a render pipeline's stages read to give every target WebGPU's orientation, the top row first, though OpenGL's window y counts up. A backend sets it whenever it makes the program current:
//
//   - -1 in a pass that draws into a texture: the vertex stage mirrors y, so the first row OpenGL writes is the top one and a drawn texture holds its rows as an uploaded one does. Mirroring reverses the winding, so the backend sets the opposite front face, which also corrects front_facing; its viewports, scissors, copies and readbacks count from the top as WebGPU's do.
//   - the target's height in a pass that draws into the window's framebuffer, whose rows go up, so its viewports and scissors are measured from the bottom.
//
// It is 0, drawing rows that go up at window coordinates that do too, in a program whose backend sets nothing.
const RowsUniform = "nsgo_rows"

// drawBaseBlock names the uniform block of shaderir.DrawBaseGroup, a uvec2: the base vertex gl_VertexID leaves out and the first instance gl_InstanceID does.
const drawBaseBlock = "nsgo_DrawBase"

// PipelineOptions configures GLSL pipeline compilation.
type PipelineOptions struct {
	// PreciseMath disables FMA contraction and enforces IEEE-754 evaluation order
	// via the GLSL 4.00+ precise qualifier when targeting GLSLVersion430.
	PreciseMath bool
}

// CompilePipeline emits GLSL 3.30/4.30 Core or GLSL ES 3.00/3.10 vertex, fragment, and/or compute shaders for a 3D GPU pipeline program. Vertex shaders automatically remap canonical WebGPU [0, 1] clip-space depth to OpenGL [-1, 1] before exit, and mirror y as RowsUniform tells. Compute shaders and read/write storage buffers require GLSLVersion430 or GLSLVersionES310.
func CompilePipeline(p *shaderir.Program, version GLSLVersion) (PipelineSource, error) {
	return CompilePipelineWithOptions(p, version, PipelineOptions{})
}

// CompilePipelineWithOptions emits GLSL vertex, fragment, and/or compute shaders with opts.
func CompilePipelineWithOptions(p *shaderir.Program, version GLSLVersion, opts PipelineOptions) (PipelineSource, error) {
	if p == nil {
		return PipelineSource{}, fmt.Errorf("glsl: nil program")
	}
	if p.UsesRayQuery() {
		return PipelineSource{}, fmt.Errorf("glsl: ray queries are not supported on OpenGL, OpenGL ES or WebGL")
	}
	supportsCompute := version == GLSLVersion430 || version == GLSLVersionES310
	if (p.ComputeFunc.Block != nil || len(p.Workgroups) > 0) && !supportsCompute {
		return PipelineSource{}, fmt.Errorf("glsl: compute shaders require GLSL 4.30 or GLSL ES 3.10 (unsupported on GLSL 3.30 / ES 3.00 / WebGL 2)")
	}
	w := &pipeWriter{
		p:                 p,
		version:           version,
		precise:           opts.PreciseMath && version == GLSLVersion430,
		computeIntImmZero: version == GLSLVersion430 && p.ComputeFunc.Block != nil && len(p.Funcs) > 0,
		structNames:       map[string]string{},
		pairByKey:         map[[2]int]string{},
		bindingSlot:       make([]uint32, len(p.Bindings)),
		specNames:         map[string]bool{},
		funcsByIndex:      make(map[int]*shaderir.Func, len(p.Funcs)),
	}
	for i := range p.Funcs {
		w.funcsByIndex[p.Funcs[i].Index] = &p.Funcs[i]
	}
	var uboSlot, ssboSlot, imgSlot uint32
	for i, b := range p.Bindings {
		w.registerStructs(b.Type)
		switch b.Kind {
		case shaderir.BindingUniformBuffer:
			w.bindingSlot[i] = uboSlot
			w.uniformBlocks = append(w.uniformBlocks, UniformBlockSlot{
				Group:     b.Group,
				Binding:   b.Binding,
				BlockName: fmt.Sprintf("UB%d", i),
				Slot:      uboSlot,
			})
			uboSlot++
		case shaderir.BindingStorageBufferRead, shaderir.BindingStorageBufferReadWrite:
			if !supportsCompute {
				return PipelineSource{}, fmt.Errorf("glsl: storage buffers require GLSL 4.30 or GLSL ES 3.10 (unsupported on GLSL 3.30 / ES 3.00 / WebGL 2)")
			}
			w.bindingSlot[i] = ssboSlot
			w.storageBuffers = append(w.storageBuffers, StorageBufferSlot{
				Group:     b.Group,
				Binding:   b.Binding,
				BlockName: fmt.Sprintf("SB%d", i),
				Slot:      ssboSlot,
				ReadOnly:  b.Kind == shaderir.BindingStorageBufferRead,
			})
			ssboSlot++
		case shaderir.BindingStorageTexture:
			if !supportsCompute {
				return PipelineSource{}, fmt.Errorf("glsl: storage textures require GLSL 4.30 or GLSL ES 3.10 (unsupported on GLSL 3.30 / ES 3.00 / WebGL 2)")
			}
			w.bindingSlot[i] = imgSlot
			w.storageImages = append(w.storageImages, StorageImageSlot{
				Group:   b.Group,
				Binding: b.Binding,
				Name:    fmt.Sprintf("B%d", i),
				Slot:    imgSlot,
				Access:  b.StorageAccess,
			})
			imgSlot++
		}
	}
	for _, wt := range p.Workgroups {
		w.registerStructs(wt)
	}
	for _, pv := range p.Privates {
		w.registerStructs(pv)
	}

	if err := w.prepareDefs(); err != nil {
		return PipelineSource{}, err
	}
	wgHelpers := computeWorkgroupHelpers(p)
	var helperLines, nonComputeHelpers []string
	for _, spec := range w.defs {
		fl := w.emitFuncSpec(spec)
		helperLines = append(helperLines, fl...)
		if !wgHelpers[spec.fn.Index] {
			nonComputeHelpers = append(nonComputeHelpers, fl...)
		}
	}

	var vsBody, fsBody, csBody []string
	if p.VertexFunc.Block != nil {
		vsBody = w.emitVertex()
	}
	if p.FragmentFunc.Block != nil {
		fsBody = w.emitFragment()
	}
	if p.ComputeFunc.Block != nil {
		csBody = w.emitCompute()
	}

	drawBaseSlot := uboSlot
	if w.usesDrawBase {
		w.uniformBlocks = append(w.uniformBlocks, UniformBlockSlot{Group: shaderir.DrawBaseGroup, BlockName: drawBaseBlock, Slot: drawBaseSlot})
	}

	buildStage := func(stage string, body []string) string {
		if len(body) == 0 {
			return ""
		}
		var lines []string
		has2D := false
		hasCube := false
		hasShadow := false
		hasArray := false
		has3D := false
		hasMS := false
		for _, sp := range w.samplerPairs {
			if sp.Comparison {
				hasShadow = true
			} else if sp.TextureType == shaderir.Texture2D {
				has2D = true
			}
			if sp.TextureType == shaderir.TextureCube {
				hasCube = true
			}
			if sp.TextureType == shaderir.Texture2DArray {
				hasArray = true
			}
			if sp.TextureType == shaderir.Texture3D {
				has3D = true
			}
			if sp.TextureType == shaderir.TextureMultisampled2D {
				hasMS = true
			}
		}
		images := map[string]bool{}
		for _, b := range p.Bindings {
			if b.Kind == shaderir.BindingStorageTexture {
				images[glslImageType(b)] = true
			}
		}
		switch version {
		case GLSLVersionES300, GLSLVersionES310:
			if version == GLSLVersionES310 {
				lines = append(lines, "#version 310 es")
			} else {
				lines = append(lines, "#version 300 es")
			}
			lines = append(lines, "precision highp float;", "precision highp int;")
			// These two default to lowp, which cuts a 32-bit float texel down to 16 bits.
			if has2D {
				lines = append(lines, "precision highp sampler2D;")
			}
			if hasCube {
				lines = append(lines, "precision highp samplerCube;")
			}
			if hasShadow {
				lines = append(lines, "precision highp sampler2DShadow;")
			}
			if hasArray {
				lines = append(lines, "precision highp sampler2DArray;")
			}
			if has3D {
				lines = append(lines, "precision highp sampler3D;")
			}
			if hasMS {
				lines = append(lines, "precision highp sampler2DMS;")
			}
			for _, img := range []string{"image2D", "uimage2D", "iimage2D", "image3D", "uimage3D", "iimage3D"} {
				if images[img] {
					lines = append(lines, fmt.Sprintf("precision highp %s;", img))
				}
			}
			lines = append(lines, "")
		case GLSLVersion430:
			lines = append(lines, "#version 430 core", "")
		default:
			lines = append(lines, "#version 330 core", "")
		}
		for i, st := range w.structTypes {
			lines = append(lines, fmt.Sprintf("struct S%d {", i))
			for j, m := range st.Sub {
				lines = append(lines, fmt.Sprintf("\t%s;", w.declVar(m, fmt.Sprintf("M%d", j))))
			}
			lines = append(lines, "};", "")
		}
		for i, b := range p.Bindings {
			slot := w.bindingSlot[i]
			switch b.Kind {
			case shaderir.BindingUniformBuffer:
				if supportsCompute {
					lines = append(lines, fmt.Sprintf("layout(std140, binding = %d) uniform UB%d {", slot, i))
				} else {
					lines = append(lines, fmt.Sprintf("layout(std140) uniform UB%d {", i))
				}
				lines = append(lines, fmt.Sprintf("\t%s;", w.declVar(b.Type, fmt.Sprintf("B%d", i))))
				lines = append(lines, "};")
			case shaderir.BindingStorageBufferRead:
				lines = append(lines, fmt.Sprintf("layout(std430, binding = %d) readonly buffer SB%d {", slot, i))
				lines = append(lines, fmt.Sprintf("\t%s;", w.declVar(b.Type, fmt.Sprintf("B%d", i))))
				lines = append(lines, "};")
			case shaderir.BindingStorageBufferReadWrite:
				lines = append(lines, fmt.Sprintf("layout(std430, binding = %d) buffer SB%d {", slot, i))
				lines = append(lines, fmt.Sprintf("\t%s;", w.declVar(b.Type, fmt.Sprintf("B%d", i))))
				lines = append(lines, "};")
			case shaderir.BindingStorageTexture:
				qual := glslImageAccess(b.StorageAccess)
				imgTyp := glslImageType(b)
				lines = append(lines, fmt.Sprintf("layout(%s, binding = %d) %suniform %s B%d;", b.StorageFormat.GLSLName(), slot, qual, imgTyp, i))
			}
		}
		for _, sp := range w.samplerPairs {
			glslType := "sampler2D"
			switch {
			case sp.Comparison:
				glslType = "sampler2DShadow"
			case sp.TextureType == shaderir.Texture3D:
				glslType = "sampler3D"
			case sp.TextureType == shaderir.TextureCube:
				glslType = "samplerCube"
			case sp.TextureType == shaderir.Texture2DArray:
				glslType = "sampler2DArray"
			case sp.TextureType == shaderir.TextureMultisampled2D:
				glslType = "sampler2DMS"
			}
			lines = append(lines, fmt.Sprintf("uniform %s %s;", glslType, sp.Name))
		}
		for i, pv := range p.Privates {
			lines = append(lines, fmt.Sprintf("%s%s;", w.precisePrefix(pv), w.declVar(pv, fmt.Sprintf("P%d", i))))
		}
		if w.computeIntImmZero {
			lines = append(lines, "uint nsgo_zu = 0u;")
		}
		if stage != "compute" {
			lines = append(lines, "uniform int "+RowsUniform+";")
		}
		if stage == "vertex" && w.usesDrawBase {
			layout := "layout(std140)"
			if supportsCompute {
				layout = fmt.Sprintf("layout(std140, binding = %d)", drawBaseSlot)
			}
			lines = append(lines, layout+" uniform "+drawBaseBlock+" {", "\tuvec2 nsgo_base;", "};")
		}
		lines = append(lines, "")
		switch stage {
		case "vertex":
			for i, a := range p.Attributes {
				loc := uint32(i)
				if i < len(p.AttributeMeta) {
					loc = p.AttributeMeta[i].Location
				}
				lines = append(lines, fmt.Sprintf("layout(location = %d) in %s;", loc, w.declVar(a, fmt.Sprintf("a%d", i))))
			}
			for i, v := range p.Varyings {
				qual := ""
				if i < len(p.VaryingMeta) && p.VaryingMeta[i].Interpolation == shaderir.InterpFlat {
					qual = "flat "
				}
				lines = append(lines, fmt.Sprintf("%sout %s;", qual, w.declVar(v, fmt.Sprintf("v%d", i))))
			}
		case "fragment":
			for i, v := range p.Varyings {
				qual := ""
				if i < len(p.VaryingMeta) && p.VaryingMeta[i].Interpolation == shaderir.InterpFlat {
					qual = "flat "
				}
				lines = append(lines, fmt.Sprintf("%sin %s;", qual, w.declVar(v, fmt.Sprintf("v%d", i))))
			}
			if !p.FragmentVoid {
				if len(p.FragmentOutputs) > 0 {
					for i, ot := range p.FragmentOutputs {
						if i == p.FragDepthOutput() {
							// The depth is GLSL's own gl_FragDepth, declared by the language.
							continue
						}
						loc := uint32(i)
						if i < len(p.FragmentOutputMeta) {
							loc = p.FragmentOutputMeta[i].Location
						}
						lines = append(lines, fmt.Sprintf("layout(location = %d) %sout %s;", loc, w.precisePrefix(ot), w.declVar(ot, fmt.Sprintf("fragColor%d", i))))
					}
				} else {
					lines = append(lines, fmt.Sprintf("layout(location = 0) %sout vec4 fragColor;", w.precisePrefix(shaderir.Type{Main: shaderir.Vec4})))
				}
			}
		case "compute":
			ws := p.ComputeFunc.WorkgroupSize
			if ws[0] == 0 {
				ws[0] = 1
			}
			if ws[1] == 0 {
				ws[1] = 1
			}
			if ws[2] == 0 {
				ws[2] = 1
			}
			lines = append(lines, fmt.Sprintf("layout(local_size_x = %d, local_size_y = %d, local_size_z = %d) in;", ws[0], ws[1], ws[2]))
			for i, wt := range p.Workgroups {
				lines = append(lines, fmt.Sprintf("shared %s;", w.declVar(wt, fmt.Sprintf("W%d", i))))
			}
		}
		lines = append(lines, "")
		if stage == "compute" {
			lines = append(lines, helperLines...)
		} else {
			lines = append(lines, nonComputeHelpers...)
		}
		lines = append(lines, body...)
		return strings.TrimSpace(strings.Join(lines, "\n")) + "\n"
	}

	return PipelineSource{
		VertexSource:   buildStage("vertex", vsBody),
		FragmentSource: buildStage("fragment", fsBody),
		ComputeSource:  buildStage("compute", csBody),
		WorkgroupSize:  p.ComputeFunc.WorkgroupSize,
		UniformBlocks:  w.uniformBlocks,
		StorageBuffers: w.storageBuffers,
		StorageImages:  w.storageImages,
		SamplerPairs:   w.samplerPairs,
	}, nil
}

func computeWorkgroupHelpers(p *shaderir.Program) map[int]bool {
	if len(p.Workgroups) == 0 || len(p.Funcs) == 0 {
		return nil
	}
	usesWG := map[int]bool{}
	callees := map[int][]int{}
	var walkExpr func(fnIdx int, e shaderir.Expr)
	walkExpr = func(fnIdx int, e shaderir.Expr) {
		switch e.Type {
		case shaderir.WorkgroupVariable:
			usesWG[fnIdx] = true
		case shaderir.FunctionExpr:
			callees[fnIdx] = append(callees[fnIdx], e.Index)
		}
		for _, sub := range e.Exprs {
			walkExpr(fnIdx, sub)
		}
	}
	var walkBlock func(fnIdx int, b *shaderir.Block)
	walkBlock = func(fnIdx int, b *shaderir.Block) {
		if b == nil {
			return
		}
		for _, s := range b.Stmts {
			for _, e := range s.Exprs {
				walkExpr(fnIdx, e)
			}
			for _, sub := range s.Blocks {
				walkBlock(fnIdx, sub)
			}
		}
	}
	for _, f := range p.Funcs {
		walkBlock(f.Index, f.Block)
	}
	changed := true
	for changed {
		changed = false
		for fnIdx, list := range callees {
			if usesWG[fnIdx] {
				continue
			}
			for _, c := range list {
				if usesWG[c] {
					usesWG[fnIdx] = true
					changed = true
					break
				}
			}
		}
	}
	return usesWG
}

func glslImageAccess(a shaderir.StorageAccess) string {
	switch a {
	case shaderir.StorageAccessRead:
		return "readonly "
	case shaderir.StorageAccessWrite:
		return "writeonly "
	default:
		return ""
	}
}

// glslImageType is the GLSL image type of the storage texture binding b.
func glslImageType(b shaderir.Binding) string {
	dim := "2D"
	if b.Type.Main == shaderir.TextureStorage3D {
		dim = "3D"
	}
	switch b.StorageFormat {
	case shaderir.StorageFormatR32Uint:
		return "uimage" + dim
	case shaderir.StorageFormatR32Sint:
		return "iimage" + dim
	default:
		return "image" + dim
	}
}

// storageCoordType is the integer vector type of the coordinates of the storage texture binding texIdx.
func (w *pipeWriter) storageCoordType(texIdx int) string {
	if texIdx >= 0 && texIdx < len(w.p.Bindings) && w.p.Bindings[texIdx].Type.Main == shaderir.TextureStorage3D {
		return "ivec3"
	}
	return "ivec2"
}

type pipeWriter struct {
	p                 *shaderir.Program
	version           GLSLVersion
	precise           bool
	computeIntImmZero bool
	usesDrawBase      bool
	structNames       map[string]string
	structTypes       []shaderir.Type
	bindingSlot       []uint32
	uniformBlocks     []UniformBlockSlot
	storageBuffers    []StorageBufferSlot
	storageImages     []StorageImageSlot
	samplerPairs      []SamplerPair
	pairByKey         map[[2]int]string

	funcsByIndex map[int]*shaderir.Func
	defs         []fnSpec
	specNames    map[string]bool

	// opaqueLocals maps each local variable or parameter of the function
	// currently emitted that holds a texture or sampler to its binding index.
	opaqueLocals map[int]int
	// The entry points' opaque local variables, gathered before emission.
	vertexOpaque   map[int]int
	fragmentOpaque map[int]int
	computeOpaque  map[int]int
}

// fnSpec is one GLSL function to emit: an ordinary shaderir function, or a
// helper specialized with the concrete texture and sampler bindings one call
// passes, because GLSL functions cannot take opaque handle parameters.
type fnSpec struct {
	fn           shaderir.Func
	name         string
	opaqueLocals map[int]int
}

func isHandleType(t shaderir.Type) bool {
	return t.IsTexture() || t.IsSampler()
}

func (w *pipeWriter) funcByIndex(idx int) *shaderir.Func {
	return w.funcsByIndex[idx]
}

func (w *pipeWriter) funcHasHandleParams(f *shaderir.Func) bool {
	return slices.ContainsFunc(f.InParams, isHandleType)
}

func specializedFuncName(fnIndex int, bindings []int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "F%d", fnIndex)
	for _, bound := range bindings {
		fmt.Fprintf(&b, "_%d", bound)
	}
	return b.String()
}

func resolveHandleBinding(e *shaderir.Expr, opaque map[int]int) (int, bool) {
	switch e.Type {
	case shaderir.BindingVariable:
		if e.Index >= 0 {
			return e.Index, true
		}
	case shaderir.LocalVariable:
		if b, ok := opaque[e.Index]; ok {
			return b, true
		}
	}
	return 0, false
}

func (w *pipeWriter) handleBinding(e shaderir.Expr) (int, bool) {
	return resolveHandleBinding(&e, w.opaqueLocals)
}

func (w *pipeWriter) handleIndex(e shaderir.Expr) int {
	if b, ok := w.handleBinding(e); ok {
		return b
	}
	return e.Index
}

// prepareDefs gathers every GLSL helper to emit, specializing helpers that
// take textures or samplers for each concrete set of bindings a call passes.
func (w *pipeWriter) prepareDefs() error {
	for _, f := range w.p.FuncsInCallOrder() {
		if w.funcHasHandleParams(&f) {
			// A function taking a texture or sampler has no single GLSL form;
			// its calls emit specialized copies through ensureSpec.
			continue
		}
		fn := f
		opaque := w.buildOpaqueLocals(fn.Block, fn.Block, "helper", &fn, nil)
		if err := w.scanBlock(fn.Block, fn.Block, "helper", &fn, opaque); err != nil {
			return err
		}
		w.defs = append(w.defs, fnSpec{
			fn:           fn,
			name:         fmt.Sprintf("F%d", fn.Index),
			opaqueLocals: opaque,
		})
	}
	if w.p.VertexFunc.Block != nil {
		w.vertexOpaque = w.buildOpaqueLocals(w.p.VertexFunc.Block, w.p.VertexFunc.Block, "vertex", nil, nil)
		if err := w.scanBlock(w.p.VertexFunc.Block, w.p.VertexFunc.Block, "vertex", nil, w.vertexOpaque); err != nil {
			return err
		}
	}
	if w.p.FragmentFunc.Block != nil {
		w.fragmentOpaque = w.buildOpaqueLocals(w.p.FragmentFunc.Block, w.p.FragmentFunc.Block, "fragment", nil, nil)
		if err := w.scanBlock(w.p.FragmentFunc.Block, w.p.FragmentFunc.Block, "fragment", nil, w.fragmentOpaque); err != nil {
			return err
		}
	}
	if w.p.ComputeFunc.Block != nil {
		w.computeOpaque = w.buildOpaqueLocals(w.p.ComputeFunc.Block, w.p.ComputeFunc.Block, "compute", nil, nil)
		if err := w.scanBlock(w.p.ComputeFunc.Block, w.p.ComputeFunc.Block, "compute", nil, w.computeOpaque); err != nil {
			return err
		}
	}
	return nil
}

// buildOpaqueLocals maps the opaque parameters in seed, and any local
// aliases assigned from them or from bindings, to their binding indices.
func (w *pipeWriter) buildOpaqueLocals(top, b *shaderir.Block, stage string, fn *shaderir.Func, seed map[int]int) map[int]int {
	opaque := make(map[int]int, len(seed))
	maps.Copy(opaque, seed)
	for changed := true; changed; {
		changed = false
		var walk func(*shaderir.Block)
		walk = func(blk *shaderir.Block) {
			if blk == nil {
				return
			}
			for i := range blk.Stmts {
				s := &blk.Stmts[i]
				if s.Type == shaderir.Assign && len(s.Exprs) >= 2 && s.Exprs[0].Type == shaderir.LocalVariable {
					idx := s.Exprs[0].Index
					if _, ok := opaque[idx]; !ok && isHandleType(w.localType(top, blk, idx, stage, fn)) {
						if bound, ok := resolveHandleBinding(&s.Exprs[1], opaque); ok {
							opaque[idx] = bound
							changed = true
						}
					}
				}
				for _, child := range s.Blocks {
					walk(child)
				}
			}
		}
		walk(b)
	}
	return opaque
}

func (w *pipeWriter) scanBlock(top, b *shaderir.Block, stage string, fn *shaderir.Func, opaque map[int]int) error {
	if b == nil {
		return nil
	}
	for i := range b.Stmts {
		s := &b.Stmts[i]
		for j := range s.Exprs {
			if err := w.scanExpr(&s.Exprs[j], opaque); err != nil {
				return err
			}
		}
		for _, child := range s.Blocks {
			if err := w.scanBlock(top, child, stage, fn, opaque); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *pipeWriter) scanExpr(e *shaderir.Expr, opaque map[int]int) error {
	for i := range e.Exprs {
		if err := w.scanExpr(&e.Exprs[i], opaque); err != nil {
			return err
		}
	}
	if e.Type != shaderir.Call || len(e.Exprs) == 0 || e.Exprs[0].Type != shaderir.FunctionExpr {
		return nil
	}
	callee := e.Exprs[0]
	fn := w.funcByIndex(callee.Index)
	if fn == nil || !w.funcHasHandleParams(fn) {
		return nil
	}
	var bindings []int
	for i, pt := range fn.InParams {
		if !isHandleType(pt) {
			continue
		}
		if i+1 >= len(e.Exprs) {
			return fmt.Errorf("glsl: call to F%d misses a texture or sampler argument", callee.Index)
		}
		bound, ok := resolveHandleBinding(&e.Exprs[i+1], opaque)
		if !ok {
			return fmt.Errorf("glsl: cannot resolve texture or sampler argument %d of F%d", i+1, callee.Index)
		}
		bindings = append(bindings, bound)
	}
	return w.ensureSpec(fn, bindings)
}

func (w *pipeWriter) ensureSpec(f *shaderir.Func, bindings []int) error {
	name := specializedFuncName(f.Index, bindings)
	if w.specNames[name] {
		return nil
	}
	w.specNames[name] = true

	paramBindings := map[int]int{}
	var next int
	for i, pt := range f.InParams {
		if !isHandleType(pt) {
			continue
		}
		if next >= len(bindings) {
			return fmt.Errorf("glsl: too few texture or sampler bindings for F%d", f.Index)
		}
		paramBindings[i] = bindings[next]
		next++
	}
	if next != len(bindings) {
		return fmt.Errorf("glsl: too many texture or sampler bindings for F%d", f.Index)
	}

	fn := *f
	opaque := w.buildOpaqueLocals(fn.Block, fn.Block, "helper", &fn, paramBindings)
	if err := w.scanBlock(fn.Block, fn.Block, "helper", &fn, opaque); err != nil {
		return err
	}
	w.defs = append(w.defs, fnSpec{
		fn:           fn,
		name:         name,
		opaqueLocals: opaque,
	})
	return nil
}

func typeHasFloat(t shaderir.Type) bool {
	switch t.Main {
	case shaderir.Float, shaderir.Vec2, shaderir.Vec3, shaderir.Vec4,
		shaderir.Mat2, shaderir.Mat3, shaderir.Mat4,
		shaderir.Mat2x3, shaderir.Mat2x4, shaderir.Mat3x2, shaderir.Mat3x4, shaderir.Mat4x2, shaderir.Mat4x3:
		return true
	case shaderir.Array, shaderir.PtrFunction, shaderir.PtrPrivate:
		return len(t.Sub) > 0 && typeHasFloat(t.Sub[0])
	case shaderir.Struct:
		return slices.ContainsFunc(t.Sub, typeHasFloat)
	default:
		return false
	}
}

func (w *pipeWriter) precisePrefix(t shaderir.Type) string {
	if w.precise && typeHasFloat(t) {
		return "precise "
	}
	return ""
}

func (w *pipeWriter) registerStructs(t shaderir.Type) {
	switch t.Main {
	case shaderir.Struct:
		w.structName(t)
	case shaderir.Array, shaderir.PtrFunction, shaderir.PtrPrivate:
		if len(t.Sub) > 0 {
			w.registerStructs(t.Sub[0])
		}
	}
}

func (w *pipeWriter) structName(t shaderir.Type) string {
	key := t.String()
	if n, ok := w.structNames[key]; ok {
		return n
	}
	for _, f := range t.Sub {
		w.registerStructs(f)
	}
	n := fmt.Sprintf("S%d", len(w.structTypes))
	w.structNames[key] = n
	w.structTypes = append(w.structTypes, t)
	return n
}

func (w *pipeWriter) typeStr(t shaderir.Type) string {
	if t.Main == shaderir.Struct {
		return w.structName(t)
	}
	return basicTypeString(t.Main)
}

func (w *pipeWriter) arrayBaseAndDims(t shaderir.Type) (string, string) {
	var dims strings.Builder
	cur := t
	for cur.Main == shaderir.Array {
		if cur.Length == 0 {
			dims.WriteString("[]")
		} else {
			fmt.Fprintf(&dims, "[%d]", cur.Length)
		}
		cur = cur.Sub[0]
	}
	return w.typeStr(cur), dims.String()
}

func (w *pipeWriter) declVar(t shaderir.Type, name string) string {
	if t.Main == shaderir.Array {
		base, dims := w.arrayBaseAndDims(t)
		return fmt.Sprintf("%s %s%s", base, name, dims)
	}
	return fmt.Sprintf("%s %s", w.typeStr(t), name)
}

func (w *pipeWriter) zeroExpr(t shaderir.Type) string {
	switch t.Main {
	case shaderir.Bool:
		return "false"
	case shaderir.Int, shaderir.AtomicInt:
		return "0"
	case shaderir.Uint, shaderir.AtomicUint:
		return "0u"
	case shaderir.Float:
		return "0.0"
	case shaderir.Vec2:
		return "vec2(0.0)"
	case shaderir.Vec3:
		return "vec3(0.0)"
	case shaderir.Vec4:
		return "vec4(0.0)"
	case shaderir.IVec2:
		return "ivec2(0)"
	case shaderir.IVec3:
		return "ivec3(0)"
	case shaderir.IVec4:
		return "ivec4(0)"
	case shaderir.UVec2:
		return "uvec2(0u)"
	case shaderir.UVec3:
		return "uvec3(0u)"
	case shaderir.UVec4:
		return "uvec4(0u)"
	case shaderir.Mat2, shaderir.Mat3, shaderir.Mat4,
		shaderir.Mat2x3, shaderir.Mat2x4, shaderir.Mat3x2,
		shaderir.Mat3x4, shaderir.Mat4x2, shaderir.Mat4x3:
		return fmt.Sprintf("%s(0.0)", basicTypeString(t.Main))
	case shaderir.Struct:
		parts := make([]string, len(t.Sub))
		for i, f := range t.Sub {
			parts[i] = w.zeroExpr(f)
		}
		return fmt.Sprintf("%s(%s)", w.structName(t), strings.Join(parts, ", "))
	case shaderir.Array:
		if len(t.Sub) > 0 && t.Length > 0 {
			elem := w.zeroExpr(t.Sub[0])
			parts := make([]string, t.Length)
			for i := range parts {
				parts[i] = elem
			}
			base, dims := w.arrayBaseAndDims(t)
			return fmt.Sprintf("%s%s(%s)", base, dims, strings.Join(parts, ", "))
		}
	}
	return "0"
}

func hasLargeArray(t shaderir.Type) bool {
	switch t.Main {
	case shaderir.Array:
		if t.Length > 16 {
			return true
		}
		if len(t.Sub) > 0 {
			return hasLargeArray(t.Sub[0])
		}
	case shaderir.Struct:
		if slices.ContainsFunc(t.Sub, hasLargeArray) {
			return true
		}
	}
	return false
}

func (w *pipeWriter) emitInitTarget(indent, target string, t shaderir.Type, depth int) []string {
	switch t.Main {
	case shaderir.None:
		return nil
	case shaderir.Array:
		if len(t.Sub) == 0 || t.Length == 0 {
			return nil
		}
		if t.Length > 16 {
			idxVar := fmt.Sprintf("nsgo_i%d", depth)
			lines := []string{fmt.Sprintf("%sfor (int %s = 0; %s < %d; %s++) {", indent, idxVar, idxVar, t.Length, idxVar)}
			lines = append(lines, w.emitInitTarget(indent+"\t", fmt.Sprintf("%s[%s]", target, idxVar), t.Sub[0], depth+1)...)
			lines = append(lines, indent+"}")
			return lines
		}
		var lines []string
		for i := range t.Length {
			lines = append(lines, w.emitInitTarget(indent, fmt.Sprintf("%s[%d]", target, i), t.Sub[0], depth+1)...)
		}
		return lines
	case shaderir.Struct:
		if hasLargeArray(t) {
			var lines []string
			for i, f := range t.Sub {
				lines = append(lines, w.emitInitTarget(indent, fmt.Sprintf("%s.M%d", target, i), f, depth)...)
			}
			return lines
		}
		return []string{fmt.Sprintf("%s%s = %s;", indent, target, w.zeroExpr(t))}
	default:
		return []string{fmt.Sprintf("%s%s = %s;", indent, target, w.zeroExpr(t))}
	}
}

func (w *pipeWriter) emitInitLocal(indent, name string, t shaderir.Type, decl bool) []string {
	if t.Main == shaderir.None {
		return nil
	}
	if decl {
		qual := w.precisePrefix(t)
		if t.Main == shaderir.Array || (t.Main == shaderir.Struct && hasLargeArray(t)) {
			lines := []string{fmt.Sprintf("%s%s%s;", indent, qual, w.declVar(t, name))}
			return append(lines, w.emitInitTarget(indent, name, t, 0)...)
		}
		return []string{fmt.Sprintf("%s%s%s = %s;", indent, qual, w.declVar(t, name), w.zeroExpr(t))}
	}
	return w.emitInitTarget(indent, name, t, 0)
}

func (w *pipeWriter) texType(texIdx int) shaderir.BasicType {
	if texIdx >= 0 && texIdx < len(w.p.Bindings) {
		return w.p.Bindings[texIdx].Type.Main
	}
	return shaderir.Texture2D
}

func (w *pipeWriter) registerSamplerPair(texIdx, sampIdx int, comparison bool) string {
	key := [2]int{texIdx, sampIdx}
	if name, ok := w.pairByKey[key]; ok {
		return name
	}
	unit := uint32(len(w.samplerPairs))
	name := fmt.Sprintf("S_t%d_s%d", texIdx, sampIdx)
	if sampIdx < 0 {
		name = fmt.Sprintf("S_t%d_raw", texIdx)
	}
	w.pairByKey[key] = name
	var tg, tb, sg, sb uint32
	var texType shaderir.BasicType
	if texIdx >= 0 && texIdx < len(w.p.Bindings) {
		tg, tb = w.p.Bindings[texIdx].Group, w.p.Bindings[texIdx].Binding
		texType = w.p.Bindings[texIdx].Type.Main
	}
	if sampIdx >= 0 && sampIdx < len(w.p.Bindings) {
		sg, sb = w.p.Bindings[sampIdx].Group, w.p.Bindings[sampIdx].Binding
		if w.p.Bindings[sampIdx].Type.Main == shaderir.SamplerComparison {
			comparison = true
		}
	}
	w.samplerPairs = append(w.samplerPairs, SamplerPair{
		Name:           name,
		Unit:           unit,
		TextureGroup:   tg,
		TextureBinding: tb,
		SamplerGroup:   sg,
		SamplerBinding: sb,
		HasSampler:     sampIdx >= 0,
		TextureType:    texType,
		Comparison:     comparison,
	})
	return name
}

func (w *pipeWriter) emitFuncSpec(spec fnSpec) []string {
	f := spec.fn
	var params []string
	for i, pt := range f.InParams {
		if isHandleType(pt) {
			// The specialized function refers to this binding directly.
			continue
		}
		if pt.IsPtr() {
			params = append(params, "inout "+w.declVar(pt.Deref(), fmt.Sprintf("l%d", i)))
		} else {
			params = append(params, w.declVar(pt, fmt.Sprintf("l%d", i)))
		}
	}
	ret := "void"
	if f.Return.Main != shaderir.None {
		if f.Return.Main == shaderir.Array {
			base, dims := w.arrayBaseAndDims(f.Return)
			ret = base + dims
		} else {
			ret = w.typeStr(f.Return)
		}
	}
	lines := []string{fmt.Sprintf("%s %s(%s) {", ret, spec.name, strings.Join(params, ", "))}
	prev := w.opaqueLocals
	w.opaqueLocals = spec.opaqueLocals
	lines = append(lines, w.emitBlock(f.Block, f.Block, 1, "helper", &f)...)
	w.opaqueLocals = prev
	lines = append(lines, "}", "")
	return lines
}

const (
	// vertexExit takes the position from WebGPU's clip space to OpenGL's, in every place a vertex stage returns.
	vertexExit = "gl_Position = vec4(gl_Position.x, " + RowsUniform + " < 0 ? -gl_Position.y : gl_Position.y, gl_Position.z * 2.0 - gl_Position.w, gl_Position.w);"
	// fragmentPosition is @builtin(position), whose y counts from the target's top.
	fragmentPosition = "vec4(gl_FragCoord.x, " + RowsUniform + " > 0 ? float(" + RowsUniform + ") - gl_FragCoord.y : gl_FragCoord.y, gl_FragCoord.zw)"
)

func (w *pipeWriter) emitVertex() []string {
	prev := w.opaqueLocals
	w.opaqueLocals = w.vertexOpaque
	lines := []string{"void main() {"}
	lines = append(lines, w.emitBlock(w.p.VertexFunc.Block, w.p.VertexFunc.Block, 1, "vertex", nil)...)
	lines = append(lines, "\t"+vertexExit)
	lines = append(lines, "}", "")
	w.opaqueLocals = prev
	return lines
}

func (w *pipeWriter) emitFragment() []string {
	prev := w.opaqueLocals
	w.opaqueLocals = w.fragmentOpaque
	lines := []string{"void main() {"}
	lines = append(lines, w.emitBlock(w.p.FragmentFunc.Block, w.p.FragmentFunc.Block, 1, "fragment", nil)...)
	lines = append(lines, "}", "")
	w.opaqueLocals = prev
	return lines
}

func (w *pipeWriter) emitCompute() []string {
	prev := w.opaqueLocals
	w.opaqueLocals = w.computeOpaque
	lines := []string{"void main() {"}
	if w.computeIntImmZero {
		// Always 0u for any dispatched thread (gl_NumWorkGroups.x >= 1u),
		// but opaque to GLSL compilers; avoids an NVIDIA Blackwell OpenGL
		// compiler bug where integer reg+imm copy-propagation reads a
		// clobbered subroutine return register across CAL boundaries.
		lines = append(lines, "\tnsgo_zu = uint(gl_NumWorkGroups.x == 0u);")
	}
	lines = append(lines, w.zeroWorkgroups()...)
	lines = append(lines, w.emitBlock(w.p.ComputeFunc.Block, w.p.ComputeFunc.Block, 1, "compute", nil)...)
	lines = append(lines, "}", "")
	w.opaqueLocals = prev
	return lines
}

// zeroWorkgroups zeroes the workgroup variables before the kernel body runs, as WGSL requires and OpenGL/GLES shared memory does not guarantee: top-level fixed arrays are distributed across the workgroup's invocations, scalar/struct variables are zeroed by invocation 0, and memoryBarrierShared() + barrier() make the zeros visible to every invocation.
func (w *pipeWriter) zeroWorkgroups() []string {
	if len(w.p.Workgroups) == 0 {
		return nil
	}
	ws := w.p.ComputeFunc.WorkgroupSize
	threads := max(ws[0], 1) * max(ws[1], 1) * max(ws[2], 1)
	var lines []string
	var singleLines []string
	for i, wt := range w.p.Workgroups {
		name := fmt.Sprintf("W%d", i)
		if wt.Main == shaderir.Array && wt.Length > 0 && len(wt.Sub) > 0 {
			lines = append(lines, fmt.Sprintf("\tfor (uint nsgo_wi = gl_LocalInvocationIndex; nsgo_wi < %du; nsgo_wi += %du) {", wt.Length, threads))
			lines = append(lines, w.emitInitTarget("\t\t", fmt.Sprintf("%s[nsgo_wi]", name), wt.Sub[0], 0)...)
			lines = append(lines, "\t}")
			continue
		}
		singleLines = append(singleLines, w.emitInitTarget("\t\t", name, wt, 0)...)
	}
	if len(singleLines) > 0 {
		lines = append(lines, "\tif (gl_LocalInvocationIndex == 0u) {")
		lines = append(lines, singleLines...)
		lines = append(lines, "\t}")
	}
	return append(lines, "\tmemoryBarrierShared();", "\tbarrier();")
}

func (w *pipeWriter) localType(top, b *shaderir.Block, idx int, stage string, fn *shaderir.Func) shaderir.Type {
	switch stage {
	case "vertex":
		na := len(w.p.Attributes)
		nv := len(w.p.Varyings)
		switch {
		case idx < na:
			return w.p.Attributes[idx]
		case idx == na:
			return shaderir.Type{Main: shaderir.Vec4}
		case idx < na+nv+1:
			return w.p.Varyings[idx-na-1]
		}
	case "fragment":
		nv := len(w.p.Varyings)
		no := len(w.p.FragmentOutputs)
		switch {
		case idx == 0:
			return shaderir.Type{Main: shaderir.Vec4}
		case idx < nv+1:
			return w.p.Varyings[idx-1]
		case idx < nv+1+no:
			return w.p.FragmentOutputs[idx-nv-1]
		}
	case "helper":
		if fn != nil {
			ni := len(fn.InParams)
			no := len(fn.OutParams)
			if idx < ni {
				return fn.InParams[idx]
			}
			if idx < ni+no {
				return fn.OutParams[idx-ni]
			}
		}
	}
	if t, ok := findBlockLocalType(top, b, idx); ok {
		return t
	}
	return shaderir.Type{}
}

func findBlockLocalType(cur, target *shaderir.Block, idx int) (shaderir.Type, bool) {
	if cur == nil || !blockContains(cur, target) {
		return shaderir.Type{}, false
	}
	if rel := idx - cur.LocalVarIndexOffset; rel >= 0 && rel < len(cur.LocalVars) {
		return cur.LocalVars[rel], true
	}
	if cur == target {
		return shaderir.Type{}, false
	}
	for _, s := range cur.Stmts {
		for _, child := range s.Blocks {
			if t, ok := findBlockLocalType(child, target, idx); ok {
				return t, true
			}
		}
	}
	return shaderir.Type{}, false
}

func blockContains(cur, target *shaderir.Block) bool {
	if cur == target {
		return true
	}
	for _, s := range cur.Stmts {
		for _, child := range s.Blocks {
			if blockContains(child, target) {
				return true
			}
		}
	}
	return false
}

func (w *pipeWriter) localName(stage string, idx int) string {
	switch stage {
	case "vertex":
		na := len(w.p.Attributes)
		nv := len(w.p.Varyings)
		switch {
		case idx < na:
			return fmt.Sprintf("a%d", idx)
		case idx == na:
			return "gl_Position"
		case idx < na+nv+1:
			return fmt.Sprintf("v%d", idx-na-1)
		}
	case "fragment":
		nv := len(w.p.Varyings)
		no := len(w.p.FragmentOutputs)
		switch {
		case idx == 0:
			return fragmentPosition
		case idx < nv+1:
			return fmt.Sprintf("v%d", idx-1)
		case idx-nv-1 == w.p.FragDepthOutput():
			return "gl_FragDepth"
		case idx < nv+1+no:
			return fmt.Sprintf("fragColor%d", idx-nv-1)
		}
	}
	return fmt.Sprintf("l%d", idx)
}

func (w *pipeWriter) lvalueType(top, b *shaderir.Block, e shaderir.Expr, stage string, fn *shaderir.Func) (shaderir.Type, bool) {
	switch e.Type {
	case shaderir.LocalVariable:
		t := w.localType(top, b, e.Index, stage, fn)
		if t.IsPtr() {
			t = t.Deref()
		}
		return t, t.Main != shaderir.None
	case shaderir.PrivateVariable:
		if e.Index >= 0 && e.Index < len(w.p.Privates) {
			return w.p.Privates[e.Index], true
		}
	case shaderir.WorkgroupVariable:
		if e.Index >= 0 && e.Index < len(w.p.Workgroups) {
			return w.p.Workgroups[e.Index], true
		}
	case shaderir.BindingVariable:
		if e.Index >= 0 && e.Index < len(w.p.Bindings) {
			return w.p.Bindings[e.Index].Type, true
		}
	case shaderir.Index:
		if len(e.Exprs) >= 1 {
			bt, ok := w.lvalueType(top, b, e.Exprs[0], stage, fn)
			if !ok {
				return shaderir.Type{}, false
			}
			if bt.Main == shaderir.Array && len(bt.Sub) > 0 {
				return bt.Sub[0], true
			}
		}
	case shaderir.FieldSelector:
		if len(e.Exprs) >= 2 && e.Exprs[1].Type == shaderir.StructMember {
			bt, ok := w.lvalueType(top, b, e.Exprs[0], stage, fn)
			if ok && bt.Main == shaderir.Struct && e.Exprs[1].Index >= 0 && e.Exprs[1].Index < len(bt.Sub) {
				return bt.Sub[e.Exprs[1].Index], true
			}
		}
	}
	return shaderir.Type{}, false
}

func lvalueHasIndex(e shaderir.Expr) bool {
	switch e.Type {
	case shaderir.Index:
		return true
	case shaderir.FieldSelector:
		return len(e.Exprs) >= 1 && lvalueHasIndex(e.Exprs[0])
	}
	return false
}

func (w *pipeWriter) emitCopyTarget(indent, dst, src string, t shaderir.Type, depth int) []string {
	switch t.Main {
	case shaderir.Struct:
		var lines []string
		for i, f := range t.Sub {
			lines = append(lines, w.emitCopyTarget(indent, fmt.Sprintf("%s.M%d", dst, i), fmt.Sprintf("%s.M%d", src, i), f, depth)...)
		}
		return lines
	case shaderir.Array:
		if len(t.Sub) == 0 || t.Length == 0 {
			return nil
		}
		if t.Length > 16 {
			idxVar := fmt.Sprintf("nsgo_ci%d", depth)
			lines := []string{fmt.Sprintf("%sfor (int %s = 0; %s < %d; %s++) {", indent, idxVar, idxVar, t.Length, idxVar)}
			lines = append(lines, w.emitCopyTarget(indent+"\t", fmt.Sprintf("%s[%s]", dst, idxVar), fmt.Sprintf("%s[%s]", src, idxVar), t.Sub[0], depth+1)...)
			lines = append(lines, indent+"}")
			return lines
		}
		var lines []string
		for i := range t.Length {
			lines = append(lines, w.emitCopyTarget(indent, fmt.Sprintf("%s[%d]", dst, i), fmt.Sprintf("%s[%d]", src, i), t.Sub[0], depth)...)
		}
		return lines
	default:
		return []string{fmt.Sprintf("%s%s = %s;", indent, dst, src)}
	}
}

func (w *pipeWriter) emitBlock(top, b *shaderir.Block, level int, stage string, fn *shaderir.Func) []string {
	if b == nil {
		return nil
	}
	indent := strings.Repeat("\t", level)
	var lines []string
	for i, lt := range b.LocalVars {
		if lt.Main != shaderir.None && !isHandleType(lt) {
			lines = append(lines, w.emitInitLocal(indent, fmt.Sprintf("l%d", b.LocalVarIndexOffset+i), lt, true)...)
		}
	}
	for _, s := range b.Stmts {
		switch s.Type {
		case shaderir.ExprStmt:
			if s.Exprs[0].Type == shaderir.Call && len(s.Exprs[0].Exprs) >= 4 && s.Exprs[0].Exprs[0].BuiltinFunc == shaderir.AtomicCompareExchangeWeak {
				call := s.Exprs[0]
				lines = append(lines, fmt.Sprintf("%satomicCompSwap(%s, %s, %s);", indent, w.emitExpr(call.Exprs[1], stage), w.emitExpr(call.Exprs[2], stage), w.emitExpr(call.Exprs[3], stage)))
				break
			}
			lines = append(lines, fmt.Sprintf("%s%s;", indent, w.emitExpr(s.Exprs[0], stage)))
		case shaderir.BlockStmt:
			lines = append(lines, indent+"{")
			lines = append(lines, w.emitBlock(top, s.Blocks[0], level+1, stage, fn)...)
			lines = append(lines, indent+"}")
		case shaderir.Assign:
			if lhs := s.Exprs[0]; lhs.Type == shaderir.LocalVariable {
				if lt := w.localType(top, b, lhs.Index, stage, fn); isHandleType(lt) {
					// An opaque local alias is resolved where it is used.
					break
				}
			}
			if s.Exprs[1].Type == shaderir.Call && len(s.Exprs[1].Exprs) >= 4 && s.Exprs[1].Exprs[0].BuiltinFunc == shaderir.AtomicCompareExchangeWeak {
				call := s.Exprs[1]
				scalar := shaderir.Int
				scalarStr := "int"
				if w.isAtomicUint(call) {
					scalar = shaderir.Uint
					scalarStr = "uint"
				}
				resName := w.typeStr(shaderir.AtomicCompareExchangeResultType(scalar))
				lines = append(lines,
					indent+"{",
					fmt.Sprintf("%s\t%s nsgo_cmp = %s;", indent, scalarStr, w.emitExpr(call.Exprs[2], stage)),
					fmt.Sprintf("%s\t%s nsgo_orig = atomicCompSwap(%s, nsgo_cmp, %s);", indent, scalarStr, w.emitExpr(call.Exprs[1], stage), w.emitExpr(call.Exprs[3], stage)),
					fmt.Sprintf("%s\t%s = %s(nsgo_orig, nsgo_orig == nsgo_cmp);", indent, w.emitExpr(s.Exprs[0], stage), resName),
					indent+"}",
				)
				break
			}
			// NVIDIA's GLSL compiler rejects assigning a whole struct or array directly to a
			// dynamically indexed array element ("error C5025: lvalue in assignment too complex").
			// Evaluate the index and RHS once, then copy leaf fields individually.
			if lhs := s.Exprs[0]; lvalueHasIndex(lhs) {
				if lt, ok := w.lvalueType(top, b, lhs, stage, fn); ok && (lt.Main == shaderir.Struct || lt.Main == shaderir.Array) {
					rhs := w.emitExpr(s.Exprs[1], stage)
					lines = append(lines, indent+"{")
					if lhs.Type == shaderir.Index {
						lines = append(lines,
							fmt.Sprintf("%s\tuint nsgo_idx = uint(%s);", indent, w.emitExpr(lhs.Exprs[1], stage)),
							fmt.Sprintf("%s\t%s%s = %s;", indent, w.precisePrefix(lt), w.declVar(lt, "nsgo_val"), rhs),
						)
						dst := fmt.Sprintf("(%s)[nsgo_idx]", w.emitExpr(lhs.Exprs[0], stage))
						lines = append(lines, w.emitCopyTarget(indent+"\t", dst, "nsgo_val", lt, 0)...)
					} else {
						lines = append(lines, fmt.Sprintf("%s\t%s%s = %s;", indent, w.precisePrefix(lt), w.declVar(lt, "nsgo_val"), rhs))
						dst := w.emitExpr(lhs, stage)
						lines = append(lines, w.emitCopyTarget(indent+"\t", dst, "nsgo_val", lt, 0)...)
					}
					lines = append(lines, indent+"}")
					break
				}
			}
			lines = append(lines, fmt.Sprintf("%s%s = %s;", indent, w.emitExpr(s.Exprs[0], stage), w.emitExpr(s.Exprs[1], stage)))
		case shaderir.Init:
			if t := w.localType(top, b, s.InitIndex, stage, fn); t.Main != shaderir.None && !isHandleType(t) {
				lines = append(lines, w.emitInitLocal(indent, w.localName(stage, s.InitIndex), t, false)...)
			}
		case shaderir.If:
			lines = append(lines, fmt.Sprintf("%sif (%s) {", indent, w.emitExpr(s.Exprs[0], stage)))
			lines = append(lines, w.emitBlock(top, s.Blocks[0], level+1, stage, fn)...)
			if len(s.Blocks) > 1 {
				lines = append(lines, indent+"} else {")
				lines = append(lines, w.emitBlock(top, s.Blocks[1], level+1, stage, fn)...)
			}
			lines = append(lines, indent+"}")
		case shaderir.For:
			if s.IsForeverLoop() {
				lines = append(lines, indent+"for (;;) {")
				lines = append(lines, w.emitBlock(top, s.Blocks[0], level+1, stage, fn)...)
				lines = append(lines, indent+"}")
				break
			}
			v := w.localName(stage, s.ForVarIndex)
			var initStr, endStr string
			if len(s.Exprs) >= 2 {
				initStr = w.emitExpr(s.Exprs[0], stage)
				endStr = w.emitExpr(s.Exprs[1], stage)
			} else {
				initStr = glslConstLit(s.ForInit, s.ForVarType.Main == shaderir.Uint)
				endStr = glslConstLit(s.ForEnd, s.ForVarType.Main == shaderir.Uint)
			}
			deltaStr := glslConstLit(s.ForDelta, s.ForVarType.Main == shaderir.Uint)
			lines = append(lines, fmt.Sprintf("%sfor (%s = %s; %s %s %s; %s += %s) {",
				indent, w.declVar(s.ForVarType, v), initStr, v, opString(s.ForOp), endStr, v, deltaStr))
			lines = append(lines, w.emitBlock(top, s.Blocks[0], level+1, stage, fn)...)
			lines = append(lines, indent+"}")
		case shaderir.Continue:
			lines = append(lines, indent+"continue;")
		case shaderir.Break:
			lines = append(lines, indent+"break;")
		case shaderir.Return:
			switch stage {
			case "vertex":
				lines = append(lines, indent+vertexExit)
				lines = append(lines, indent+"return;")
			case "fragment":
				if len(s.Exprs) > 0 {
					lines = append(lines, fmt.Sprintf("%sfragColor = %s;", indent, w.emitExpr(s.Exprs[0], stage)))
				}
				lines = append(lines, indent+"return;")
			default:
				if len(s.Exprs) == 0 {
					lines = append(lines, indent+"return;")
				} else {
					lines = append(lines, fmt.Sprintf("%sreturn %s;", indent, w.emitExpr(s.Exprs[0], stage)))
				}
			}
		case shaderir.Discard:
			lines = append(lines, indent+"discard;")
		}
	}
	return lines
}

func (w *pipeWriter) emitExpr(e shaderir.Expr, stage string) string {
	switch e.Type {
	case shaderir.NumberExpr:
		return glslConstLit(e.Const, e.Unsigned)
	case shaderir.LocalVariable:
		return w.localName(stage, e.Index)
	case shaderir.BindingVariable:
		return fmt.Sprintf("B%d", e.Index)
	case shaderir.PrivateVariable:
		return fmt.Sprintf("P%d", e.Index)
	case shaderir.WorkgroupVariable:
		return fmt.Sprintf("W%d", e.Index)
	case shaderir.BuiltinInput:
		switch shaderir.StageBuiltin(e.Index) {
		case shaderir.BuiltinVertexIndex:
			if w.version == GLSLVersionES300 || w.version == GLSLVersionES310 {
				// OpenGL ES 3.0 and WebGL 2 have no draw with a base vertex, so their backends add it to the vertex buffers' offsets, where gl_VertexID misses it.
				w.usesDrawBase = true
				return "(uint(gl_VertexID) + nsgo_base.x)"
			}
			return "uint(gl_VertexID)"
		case shaderir.BuiltinInstanceIndex:
			w.usesDrawBase = true
			return "(uint(gl_InstanceID) + nsgo_base.y)"
		case shaderir.BuiltinFrontFacing:
			return "gl_FrontFacing"
		case shaderir.BuiltinPosition:
			return fragmentPosition
		case shaderir.BuiltinGlobalInvocationID:
			return "gl_GlobalInvocationID"
		case shaderir.BuiltinLocalInvocationID:
			return "gl_LocalInvocationID"
		case shaderir.BuiltinWorkgroupID:
			return "gl_WorkGroupID"
		case shaderir.BuiltinNumWorkgroups:
			return "gl_NumWorkGroups"
		case shaderir.BuiltinLocalInvocationIndex:
			return "gl_LocalInvocationIndex"
		}
	case shaderir.StructConstruct:
		if len(e.Exprs) == 0 {
			// WGSL's T() is T's zero value; a GLSL constructor takes every member.
			return w.zeroExpr(*e.StructType)
		}
		name := w.typeStr(*e.StructType)
		args := make([]string, len(e.Exprs))
		for i, a := range e.Exprs {
			args[i] = w.emitExpr(a, stage)
		}
		return fmt.Sprintf("%s(%s)", name, strings.Join(args, ", "))
	case shaderir.Unary:
		return fmt.Sprintf("(%s%s)", opString(e.Op), w.emitExpr(e.Exprs[0], stage))
	case shaderir.Binary:
		if w.computeIntImmZero && (e.Op == shaderir.Add || e.Op == shaderir.Sub) {
			lhs, rhs := e.Exprs[0], e.Exprs[1]
			lhsInt := lhs.Type == shaderir.NumberExpr && lhs.Const.Kind() == constant.Int
			rhsInt := rhs.Type == shaderir.NumberExpr && rhs.Const.Kind() == constant.Int
			if lhsInt != rhsInt {
				if rhsInt {
					z := "int(nsgo_zu)"
					if rhs.Unsigned {
						z = "nsgo_zu"
					}
					return fmt.Sprintf("(%s %s (%s + %s))", w.emitExpr(lhs, stage), opString(e.Op), w.emitExpr(rhs, stage), z)
				}
				z := "int(nsgo_zu)"
				if lhs.Unsigned {
					z = "nsgo_zu"
				}
				return fmt.Sprintf("((%s + %s) %s %s)", w.emitExpr(lhs, stage), z, opString(e.Op), w.emitExpr(rhs, stage))
			}
		}
		return fmt.Sprintf("(%s %s %s)", w.emitExpr(e.Exprs[0], stage), opString(e.Op), w.emitExpr(e.Exprs[1], stage))
	case shaderir.Selection:
		return fmt.Sprintf("((%s) ? (%s) : (%s))", w.emitExpr(e.Exprs[0], stage), w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
	case shaderir.FieldSelector:
		base := w.emitExpr(e.Exprs[0], stage)
		switch m := e.Exprs[1]; m.Type {
		case shaderir.SwizzlingExpr:
			return fmt.Sprintf("(%s).%s", base, m.Swizzling)
		case shaderir.StructMember:
			return fmt.Sprintf("(%s).M%d", base, m.Index)
		}
	case shaderir.Index:
		return fmt.Sprintf("(%s)[%s]", w.emitExpr(e.Exprs[0], stage), w.emitExpr(e.Exprs[1], stage))
	case shaderir.Call:
		callee := e.Exprs[0]
		if callee.Type == shaderir.FunctionExpr {
			fn := w.funcByIndex(callee.Index)
			if fn != nil && w.funcHasHandleParams(fn) {
				var bindings []int
				var args []string
				for i, pt := range fn.InParams {
					if isHandleType(pt) {
						bindings = append(bindings, w.handleIndex(e.Exprs[i+1]))
						continue
					}
					args = append(args, w.emitExpr(e.Exprs[i+1], stage))
				}
				return fmt.Sprintf("%s(%s)", specializedFuncName(callee.Index, bindings), strings.Join(args, ", "))
			}
			args := make([]string, len(e.Exprs)-1)
			for i, a := range e.Exprs[1:] {
				args[i] = w.emitExpr(a, stage)
			}
			return fmt.Sprintf("F%d(%s)", callee.Index, strings.Join(args, ", "))
		}
		switch callee.BuiltinFunc {
		case shaderir.TextureSample:
			texIdx := w.handleIndex(e.Exprs[1])
			sampIdx := w.handleIndex(e.Exprs[2])
			comb := w.registerSamplerPair(texIdx, sampIdx, false)
			if w.texType(texIdx) == shaderir.Texture2DArray && len(e.Exprs) >= 5 {
				return fmt.Sprintf("texture(%s, vec3(%s, float(%s)))", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage))
			}
			suffix := ""
			if texIdx >= 0 && texIdx < len(w.p.Bindings) && w.p.Bindings[texIdx].Type.Main == shaderir.TextureDepth2D {
				suffix = ".r"
			}
			if len(e.Exprs) >= 5 {
				return fmt.Sprintf("textureOffset(%s, %s, %s)%s", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), suffix)
			}
			return fmt.Sprintf("texture(%s, %s)%s", comb, w.emitExpr(e.Exprs[3], stage), suffix)
		case shaderir.TextureSampleLevel:
			texIdx := w.handleIndex(e.Exprs[1])
			comb := w.registerSamplerPair(texIdx, w.handleIndex(e.Exprs[2]), false)
			if w.texType(texIdx) == shaderir.Texture2DArray && len(e.Exprs) >= 6 {
				return fmt.Sprintf("textureLod(%s, vec3(%s, float(%s)), %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage))
			}
			lod := w.emitExpr(e.Exprs[4], stage)
			suffix := ""
			if texIdx >= 0 && texIdx < len(w.p.Bindings) && w.p.Bindings[texIdx].Type.Main == shaderir.TextureDepth2D {
				lod = fmt.Sprintf("float(%s)", lod)
				suffix = ".r"
			}
			if len(e.Exprs) >= 6 {
				return fmt.Sprintf("textureLodOffset(%s, %s, %s, %s)%s", comb, w.emitExpr(e.Exprs[3], stage), lod, w.emitExpr(e.Exprs[5], stage), suffix)
			}
			return fmt.Sprintf("textureLod(%s, %s, %s)%s", comb, w.emitExpr(e.Exprs[3], stage), lod, suffix)
		case shaderir.TextureSampleBias:
			texIdx := w.handleIndex(e.Exprs[1])
			comb := w.registerSamplerPair(texIdx, w.handleIndex(e.Exprs[2]), false)
			if w.texType(texIdx) == shaderir.Texture2DArray && len(e.Exprs) >= 6 {
				return fmt.Sprintf("texture(%s, vec3(%s, float(%s)), %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage))
			}
			if len(e.Exprs) >= 6 {
				return fmt.Sprintf("textureOffset(%s, %s, %s, %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[5], stage), w.emitExpr(e.Exprs[4], stage))
			}
			return fmt.Sprintf("texture(%s, %s, %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage))
		case shaderir.TextureSampleGrad:
			texIdx := w.handleIndex(e.Exprs[1])
			comb := w.registerSamplerPair(texIdx, w.handleIndex(e.Exprs[2]), false)
			if w.texType(texIdx) == shaderir.Texture2DArray && len(e.Exprs) >= 7 {
				return fmt.Sprintf("textureGrad(%s, vec3(%s, float(%s)), %s, %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage), w.emitExpr(e.Exprs[6], stage))
			}
			if len(e.Exprs) >= 7 {
				return fmt.Sprintf("textureGradOffset(%s, %s, %s, %s, %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage), w.emitExpr(e.Exprs[6], stage))
			}
			return fmt.Sprintf("textureGrad(%s, %s, %s, %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage))
		case shaderir.TextureSampleCompare:
			comb := w.registerSamplerPair(w.handleIndex(e.Exprs[1]), w.handleIndex(e.Exprs[2]), true)
			if len(e.Exprs) >= 6 {
				return fmt.Sprintf("textureOffset(%s, vec3(%s, %s), %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage))
			}
			return fmt.Sprintf("texture(%s, vec3(%s, %s))", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage))
		case shaderir.TextureSampleCompareLevel:
			comb := w.registerSamplerPair(w.handleIndex(e.Exprs[1]), w.handleIndex(e.Exprs[2]), true)
			if len(e.Exprs) >= 6 {
				return fmt.Sprintf("textureGradOffset(%s, vec3(%s, %s), vec2(0.0), vec2(0.0), %s)", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage), w.emitExpr(e.Exprs[5], stage))
			}
			return fmt.Sprintf("textureGrad(%s, vec3(%s, %s), vec2(0.0), vec2(0.0))", comb, w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage))
		case shaderir.TextureLoad:
			texIdx := w.handleIndex(e.Exprs[1])
			if texIdx >= 0 && texIdx < len(w.p.Bindings) && w.p.Bindings[texIdx].Kind == shaderir.BindingStorageTexture {
				return fmt.Sprintf("imageLoad(B%d, %s(%s))", texIdx, w.storageCoordType(texIdx), w.emitExpr(e.Exprs[2], stage))
			}
			comb := w.registerSamplerPair(texIdx, -1, false)
			if w.texType(texIdx) == shaderir.Texture2DArray && len(e.Exprs) >= 5 {
				return fmt.Sprintf("texelFetch(%s, ivec3(%s, int(%s)), int(%s))", comb, w.emitExpr(e.Exprs[2], stage), w.emitExpr(e.Exprs[3], stage), w.emitExpr(e.Exprs[4], stage))
			}
			if w.texType(texIdx) == shaderir.Texture3D {
				return fmt.Sprintf("texelFetch(%s, ivec3(%s), int(%s))", comb, w.emitExpr(e.Exprs[2], stage), w.emitExpr(e.Exprs[3], stage))
			}
			if texIdx >= 0 && texIdx < len(w.p.Bindings) && w.p.Bindings[texIdx].Type.Main == shaderir.TextureDepth2D {
				return fmt.Sprintf("texelFetch(%s, ivec2(%s), int(%s)).r", comb, w.emitExpr(e.Exprs[2], stage), w.emitExpr(e.Exprs[3], stage))
			}
			return fmt.Sprintf("texelFetch(%s, ivec2(%s), int(%s))", comb, w.emitExpr(e.Exprs[2], stage), w.emitExpr(e.Exprs[3], stage))
		case shaderir.TextureDimensions:
			texIdx := w.handleIndex(e.Exprs[1])
			if texIdx >= 0 && texIdx < len(w.p.Bindings) && w.p.Bindings[texIdx].Kind == shaderir.BindingStorageTexture {
				if w.p.Bindings[texIdx].Type.Main == shaderir.TextureStorage3D {
					return fmt.Sprintf("uvec3(imageSize(B%d))", texIdx)
				}
				return fmt.Sprintf("uvec2(imageSize(B%d))", texIdx)
			}
			comb := w.registerSamplerPair(texIdx, -1, false)
			lod := "0"
			if len(e.Exprs) >= 3 {
				lod = fmt.Sprintf("int(%s)", w.emitExpr(e.Exprs[2], stage))
			}
			switch w.texType(texIdx) {
			case shaderir.Texture3D:
				return fmt.Sprintf("uvec3(textureSize(%s, %s))", comb, lod)
			case shaderir.Texture2DArray:
				return fmt.Sprintf("uvec2(textureSize(%s, %s).xy)", comb, lod)
			case shaderir.TextureMultisampled2D:
				return fmt.Sprintf("uvec2(textureSize(%s))", comb)
			default:
				return fmt.Sprintf("uvec2(textureSize(%s, %s))", comb, lod)
			}
		case shaderir.TextureStore:
			texIdx := w.handleIndex(e.Exprs[1])
			return fmt.Sprintf("imageStore(B%d, %s(%s), %s)", texIdx, w.storageCoordType(texIdx), w.emitExpr(e.Exprs[2], stage), w.emitExpr(e.Exprs[3], stage))
		case shaderir.ArrayLength:
			return fmt.Sprintf("uint((%s).length())", w.emitExpr(e.Exprs[1], stage))
		case shaderir.WorkgroupBarrier:
			return "memoryBarrierShared(); barrier()"
		case shaderir.StorageBarrier:
			return "memoryBarrierBuffer(); barrier()"
		case shaderir.AtomicLoad:
			zero := "0"
			if w.isAtomicUint(e) {
				zero = "0u"
			}
			return fmt.Sprintf("atomicOr(%s, %s)", w.emitExpr(e.Exprs[1], stage), zero)
		case shaderir.AtomicStore:
			return fmt.Sprintf("atomicExchange(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicAdd:
			return fmt.Sprintf("atomicAdd(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicSub:
			val := w.emitExpr(e.Exprs[2], stage)
			if w.isAtomicUint(e) {
				return fmt.Sprintf("atomicAdd(%s, (0u - (%s)))", w.emitExpr(e.Exprs[1], stage), val)
			}
			return fmt.Sprintf("atomicAdd(%s, -(%s))", w.emitExpr(e.Exprs[1], stage), val)
		case shaderir.AtomicMax:
			return fmt.Sprintf("atomicMax(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicMin:
			return fmt.Sprintf("atomicMin(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicAnd:
			return fmt.Sprintf("atomicAnd(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicOr:
			return fmt.Sprintf("atomicOr(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicXor:
			return fmt.Sprintf("atomicXor(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		case shaderir.AtomicExchange:
			return fmt.Sprintf("atomicExchange(%s, %s)", w.emitExpr(e.Exprs[1], stage), w.emitExpr(e.Exprs[2], stage))
		default:
			args := make([]string, len(e.Exprs)-1)
			for i, a := range e.Exprs[1:] {
				args[i] = w.emitExpr(a, stage)
			}
			var cc compileContext
			if callee.BuiltinFunc == shaderir.Dfdy || callee.BuiltinFunc == shaderir.DfdyCoarse || callee.BuiltinFunc == shaderir.DfdyFine {
				// The window's y counts up, whereas WGSL's counts down, unless the vertex stage mirrored it.
				return fmt.Sprintf("(%s(%s) * (%s < 0 ? 1.0 : -1.0))", cc.builtinFuncString(callee.BuiltinFunc), strings.Join(args, ", "), RowsUniform)
			}
			return fmt.Sprintf("%s(%s)", cc.builtinFuncString(callee.BuiltinFunc), strings.Join(args, ", "))
		}
	}
	return "0"
}

func (w *pipeWriter) isAtomicUint(call shaderir.Expr) bool {
	if call.Unsigned {
		return true
	}
	if len(call.Exprs) > 1 {
		if t := w.storageExprType(call.Exprs[1]); t.Main == shaderir.AtomicUint {
			return true
		}
	}
	return false
}

func (w *pipeWriter) storageExprType(e shaderir.Expr) shaderir.Type {
	switch e.Type {
	case shaderir.BindingVariable:
		if e.Index >= 0 && e.Index < len(w.p.Bindings) {
			return w.p.Bindings[e.Index].Type
		}
	case shaderir.WorkgroupVariable:
		if e.Index >= 0 && e.Index < len(w.p.Workgroups) {
			return w.p.Workgroups[e.Index]
		}
	case shaderir.FieldSelector:
		base := w.storageExprType(e.Exprs[0])
		if m := e.Exprs[1]; m.Type == shaderir.StructMember && base.Main == shaderir.Struct && m.Index >= 0 && m.Index < len(base.Sub) {
			return base.Sub[m.Index]
		}
	case shaderir.Index:
		base := w.storageExprType(e.Exprs[0])
		if base.Main == shaderir.Array && len(base.Sub) > 0 {
			return base.Sub[0]
		}
	}
	return shaderir.Type{}
}

func glslConstLit(c constant.Value, unsigned bool) string {
	switch c.Kind() {
	case constant.Bool:
		if constant.BoolVal(c) {
			return "true"
		}
		return "false"
	case constant.Int:
		if unsigned {
			v, _ := constant.Uint64Val(c)
			return fmt.Sprintf("%du", v)
		}
		v, _ := constant.Int64Val(c)
		return fmt.Sprintf("%d", v)
	case constant.Float:
		f, _ := constant.Float64Val(c)
		s := fmt.Sprintf("%g", f)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return s
	}
	return "0"
}
