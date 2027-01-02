package apple

import (
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// parallelWorkers returns the worker count for n independent Metal compile tasks.
// It exceeds GOMAXPROCS so threads blocked in Metal or waiting on a shared shader
// source do not starve unrelated work, while capping thread growth for large batches.
func parallelWorkers(n int) int {
	if n <= 0 {
		return 0
	}
	return min(n, max(runtime.GOMAXPROCS(0)*4, 32))
}

// inParallelGo calls do with 0 to n-1 across pure-Go goroutines (without locking
// OS threads or pushing Objective-C autorelease pools).
func inParallelGo(n int, do func(i int)) {
	if n <= 0 {
		return
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(n, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				do(i)
			}
		})
	}
	wg.Wait()
}

type texFormatState struct {
	format uint
	exists bool
}

// frameTextureFormats records the final Metal pixel format of every texture ID
// created, imported, or destroyed by ops.
func frameTextureFormats(ops []driver.GPUResourceOp, pixelFormat func(driver.GPUTextureFormat) uint) map[driver.GPUID]texFormatState {
	var formats map[driver.GPUID]texFormatState
	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case driver.GPUOpCreateTexture:
			if op.Texture != nil {
				if formats == nil {
					formats = map[driver.GPUID]texFormatState{}
				}
				formats[op.ID] = texFormatState{format: pixelFormat(op.Texture.Format), exists: true}
			}
		case driver.GPUOpImportTexture:
			if op.External != nil {
				if formats == nil {
					formats = map[driver.GPUID]texFormatState{}
				}
				formats[op.ID] = texFormatState{format: pixelFormat(op.External.Format), exists: true}
			}
		case driver.GPUOpDestroyTexture:
			if formats == nil {
				formats = map[driver.GPUID]texFormatState{}
			}
			formats[op.ID] = texFormatState{exists: false}
		}
	}
	return formats
}

// passDepthFormatFrom returns the Metal pixel format of the depth attachment p
// draws with (0 for none), and false when p names a depth texture that does not exist.
func passDepthFormatFrom(p *driver.GPUPass, viewDepth uint, texFormat func(driver.GPUID) (uint, bool)) (uint, bool) {
	if ds := p.DepthStencil; ds != nil {
		if ds.Texture != 0 {
			return texFormat(ds.Texture)
		}
		return viewDepth, true
	}
	if len(p.ColorAttachments) > 0 && !slices.ContainsFunc(p.ColorAttachments, func(ca driver.GPUColorAttachment) bool { return ca.Texture == 0 }) {
		// Only a pass that draws into the view gets the view's depth without asking.
		return 0, true
	}
	return viewDepth, true
}

// framePipelineDepths collects every GPUOpCreatePipeline in ops alongside the
// distinct Metal depth attachment pixel formats its surviving pipeline will be
// drawn with in passes, taking into account textures created or destroyed in ops.
func framePipelineDepths(
	ops []driver.GPUResourceOp,
	passes []driver.GPUPass,
	viewDepth uint,
	existingTexFormat func(driver.GPUID) (uint, bool),
	pixelFormat func(driver.GPUTextureFormat) uint,
) ([]*driver.GPUResourceOp, [][]uint) {
	var create []*driver.GPUResourceOp
	var latest map[driver.GPUID]int
	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case driver.GPUOpCreatePipeline:
			if op.Pipeline != nil {
				if latest == nil {
					latest = map[driver.GPUID]int{}
				}
				latest[op.ID] = len(create)
				create = append(create, op)
			}
		case driver.GPUOpDestroyPipeline:
			delete(latest, op.ID)
		}
	}
	if len(create) == 0 {
		return nil, nil
	}
	depths := make([][]uint, len(create))
	if len(passes) == 0 || len(latest) == 0 {
		return create, depths
	}
	overlay := frameTextureFormats(ops, pixelFormat)
	texFormat := func(id driver.GPUID) (uint, bool) {
		if st, ok := overlay[id]; ok {
			return st.format, st.exists
		}
		if existingTexFormat == nil {
			return 0, false
		}
		return existingTexFormat(id)
	}
	for i := range passes {
		p := &passes[i]
		if p.IsCompute {
			continue
		}
		depth, ok := passDepthFormatFrom(p, viewDepth, texFormat)
		if !ok {
			continue
		}
		for c := range p.Commands {
			if p.Commands[c].Kind != driver.GPUCmdSetPipeline {
				continue
			}
			idx, ok := latest[p.Commands[c].ID]
			if !ok {
				continue
			}
			if !slices.Contains(depths[idx], depth) {
				depths[idx] = append(depths[idx], depth)
			}
		}
	}
	return create, depths
}

type libSourceKey struct {
	source      string
	preciseMath bool
}

type pipelineCompileItem struct {
	vsSource    string
	fsSource    string // empty when vertex-only or sharing vsSource
	preciseMath bool
	depths      []uint
	skip        bool // true when IR->MSL compilation already failed
}

type libCompileSlot[L any] struct {
	source      string
	preciseMath bool
	done        chan struct{}
	lib         L
	err         error
}

// schedulePipelines compiles every distinct shader source in items at once, and
// builds each pipeline and its depth states as soon as its own library (or both
// vertex and fragment libraries) finishes, without waiting for other sources.
//
// run wraps each Metal-calling callback (for Objective-C autorelease pools on
// darwin). Goroutines waiting on shader libraries stay outside run and outside
// the state worker semaphore so waiting never pins an OS thread or starves
// unrelated shader sources.
func schedulePipelines[L any, P any](
	items []pipelineCompileItem,
	run func(func()),
	compileLib func(source string, preciseMath bool) (L, error),
	releaseLib func(L),
	buildPipeline func(i int, vsLib, fsLib L, vsErr, fsErr error) (P, bool),
	buildState func(i int, p P, depthIdx int, depth uint),
) {
	if len(items) == 0 {
		return
	}
	libByKey := map[libSourceKey]*libCompileSlot[L]{}
	var libs []*libCompileSlot[L]
	vsSlots := make([]*libCompileSlot[L], len(items))
	fsSlots := make([]*libCompileSlot[L], len(items))
	addLib := func(source string, preciseMath bool) *libCompileSlot[L] {
		key := libSourceKey{source: source, preciseMath: preciseMath}
		if s := libByKey[key]; s != nil {
			return s
		}
		s := &libCompileSlot[L]{source: source, preciseMath: preciseMath, done: make(chan struct{})}
		libByKey[key] = s
		libs = append(libs, s)
		return s
	}
	totalStates := 0
	for i := range items {
		if items[i].skip {
			continue
		}
		vsSlots[i] = addLib(items[i].vsSource, items[i].preciseMath)
		if items[i].fsSource != "" {
			fsSlots[i] = addLib(items[i].fsSource, items[i].preciseMath)
		}
		totalStates += len(items[i].depths)
	}
	if len(libs) == 0 {
		return
	}

	var libWG sync.WaitGroup
	for _, s := range libs {
		libWG.Go(func() {
			defer close(s.done)
			run(func() {
				s.lib, s.err = compileLib(s.source, s.preciseMath)
			})
		})
	}

	sem := make(chan struct{}, parallelWorkers(max(len(items), totalStates)))
	var zeroL L
	var pipeWG sync.WaitGroup
	for i := range items {
		if items[i].skip {
			continue
		}
		vsSlot, fsSlot := vsSlots[i], fsSlots[i]
		depths := items[i].depths
		pipeWG.Go(func() {
			<-vsSlot.done
			if vsSlot.err != nil {
				buildPipeline(i, zeroL, zeroL, vsSlot.err, nil)
				return
			}
			fsLib := vsSlot.lib
			if fsSlot != nil {
				<-fsSlot.done
				if fsSlot.err != nil {
					buildPipeline(i, vsSlot.lib, zeroL, nil, fsSlot.err)
					return
				}
				fsLib = fsSlot.lib
			}
			sem <- struct{}{}
			var p P
			var ok bool
			run(func() {
				p, ok = buildPipeline(i, vsSlot.lib, fsLib, nil, nil)
				if ok && len(depths) == 1 {
					buildState(i, p, 0, depths[0])
				}
			})
			<-sem
			if !ok || len(depths) <= 1 {
				return
			}
			var stateWG sync.WaitGroup
			for j, depth := range depths {
				stateWG.Go(func() {
					sem <- struct{}{}
					run(func() {
						buildState(i, p, j, depth)
					})
					<-sem
				})
			}
			stateWG.Wait()
		})
	}

	pipeWG.Wait()
	libWG.Wait()
	if releaseLib != nil {
		run(func() {
			for _, s := range libs {
				if s.err == nil {
					releaseLib(s.lib)
				}
			}
		})
	}
}
