//go:build darwin

package apple

import (
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// compiledPipeline is what gpuNewPipeline returned.
type compiledPipeline struct {
	pipeline *gpuPipeline
	err      error
}

type pipelineDepth struct {
	pipeline *gpuPipeline
	depth    uint
}

// inParallel calls do with 0 to n-1 on several threads, each call in an autorelease pool of its own, and returns when all are done. Metal compiles the shaders of an app's first start for seconds, and on one thread one after another.
func inParallel(n int, do func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range parallelWorkers(n) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				withPool(func() { do(i) })
			}
		})
	}
	wg.Wait()
}

// compilePipelines starts every distinct shader source that ops create at once
// and builds each new pipeline and its Metal states for passes right after its
// own library finishes. newPipeline hands the finished pipelines out.
func (f *frameRun) compilePipelines(ops []driver.GPUResourceOp, passes []driver.GPUPass) {
	if f.r.device == 0 {
		return
	}
	create, depths := framePipelineDepths(ops, passes, f.r.viewDepthFormat(), f.r.existingTexFormat, gpuPixelFormat)
	if len(create) < 2 {
		return
	}
	compiled := make([]compiledMetalPipeline, len(create))
	made := make([]compiledPipeline, len(create))
	inParallelGo(len(create), func(i int) {
		compiled[i], made[i].err = compileMetalPipeline(create[i].Pipeline)
	})

	items := make([]pipelineCompileItem, len(create))
	stateResults := make([][]objc.ID, len(create))
	for i, op := range create {
		if made[i].err != nil {
			items[i].skip = true
			continue
		}
		items[i] = pipelineCompileItem{
			vsSource:    compiled[i].vertexSource,
			preciseMath: op.Pipeline.PreciseMath,
			depths:      depths[i],
		}
		if compiled[i].fragmentEntry != "" && !compiled[i].sharedSource {
			items[i].fsSource = compiled[i].fragmentSource
		}
		if len(depths[i]) > 0 {
			stateResults[i] = make([]objc.ID, len(depths[i]))
		}
	}

	dev, devGen := f.r.device, f.r.deviceGen
	schedulePipelines(
		items,
		withPool,
		func(source string, preciseMath bool) (objc.ID, error) {
			return gpuGetMetalLibrary(dev, devGen, source, preciseMath)
		},
		func(lib objc.ID) {
			if lib != 0 {
				lib.Send(selRelease)
			}
		},
		func(i int, vsLib, fsLib objc.ID, vsErr, fsErr error) (*gpuPipeline, bool) {
			if vsErr != nil {
				made[i].err = vsErr
				return nil, false
			}
			if fsErr != nil {
				made[i].err = fsErr
				return nil, false
			}
			p, err := gpuNewPipelineFromLibs(dev, create[i].Pipeline, compiled[i], vsLib, fsLib)
			made[i].pipeline, made[i].err = p, err
			return p, err == nil
		},
		func(i int, p *gpuPipeline, depthIdx int, depth uint) {
			stateResults[i][depthIdx], _ = p.makeState(depth)
		},
	)

	f.compiled = make(map[*driver.GPUResourceOp]compiledPipeline, len(create))
	for i, op := range create {
		if p := made[i].pipeline; p != nil {
			for j, d := range depths[i] {
				if s := stateResults[i][j]; s != 0 {
					p.states[d] = s
				} else {
					if f.failedStates == nil {
						f.failedStates = map[pipelineDepth]bool{}
					}
					f.failedStates[pipelineDepth{pipeline: p, depth: d}] = true
				}
			}
		}
		f.compiled[op] = made[i]
	}
}

// newPipeline returns the pipeline op creates.
func (f *frameRun) newPipeline(op *driver.GPUResourceOp) (*gpuPipeline, error) {
	if c, ok := f.compiled[op]; ok {
		return c.pipeline, c.err
	}
	return gpuNewPipeline(f.r.device, f.r.deviceGen, op.Pipeline)
}

// compileStates makes the pipeline states that passes need and nothing has made yet, all at once. One that fails is left for its pass, which reports it.
func (f *frameRun) compileStates(passes []driver.GPUPass) {
	r := f.r
	var needs []pipelineDepth
	seen := map[pipelineDepth]bool{}
	for i := range passes {
		p := &passes[i]
		if p.IsCompute {
			continue
		}
		depth, ok := passDepthFormatFrom(p, r.viewDepthFormat(), r.existingTexFormat)
		if !ok {
			continue
		}
		for c := range p.Commands {
			if p.Commands[c].Kind != driver.GPUCmdSetPipeline {
				continue
			}
			n := pipelineDepth{r.pipelines[p.Commands[c].ID], depth}
			if n.pipeline == nil || seen[n] || f.failedStates[n] {
				continue
			}
			seen[n] = true
			if _, ok := n.pipeline.states[depth]; !ok {
				needs = append(needs, n)
			}
		}
	}
	if len(needs) < 2 {
		return
	}
	states := make([]objc.ID, len(needs))
	inParallel(len(needs), func(i int) { states[i], _ = needs[i].pipeline.makeState(needs[i].depth) })
	for i, n := range needs {
		if states[i] != 0 {
			n.pipeline.states[n.depth] = states[i]
		}
	}
}

func (r *gpuRender) viewDepthFormat() uint {
	if r.depth == nil {
		return 0
	}
	return gpuPixelFormat(r.depth.desc.Format)
}

func (r *gpuRender) existingTexFormat(id driver.GPUID) (uint, bool) {
	t := r.textures[id]
	if t == nil {
		return 0, false
	}
	return gpuPixelFormat(t.desc.Format), true
}

// passDepthFormat returns the pixel format of the depth attachment p draws with, 0 for none.
func (r *gpuRender) passDepthFormat(p *driver.GPUPass) uint {
	depth, _ := passDepthFormatFrom(p, r.viewDepthFormat(), r.existingTexFormat)
	return depth
}
