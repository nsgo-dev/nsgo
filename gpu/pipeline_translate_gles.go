//go:build !nsgo_noshader && (linux || (js && wasm) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

const pipelineGLESEnabled = true

func translatePipelineGLES(vs, fs *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.GLESError = runPipelineBackend("GLES", func() error {
		ver := glsl.GLSLVersionES300
		if programNeedsGLSLComputeVersion(vs) || programNeedsGLSLComputeVersion(fs) {
			ver = glsl.GLSLVersionES310
		}
		glesSrc, err := compileGLSLStages(vs, fs, ver)
		if err != nil {
			return err
		}
		if glesSrc.VertexSource == "" && glesSrc.FragmentSource == "" && glesSrc.ComputeSource == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.GLESVertex = glesSrc.VertexSource
		ps.GLESFragment = glesSrc.FragmentSource
		ps.GLESCompute = glesSrc.ComputeSource
		art.GLESVertexSource = glesSrc.VertexSource
		art.GLESFragmentSource = glesSrc.FragmentSource
		art.GLESUniformBlocks = convertGLSLUniformBlocks(glesSrc.UniformBlocks)
		art.GLESStorageBuffers = convertGLSLStorageBuffers(glesSrc.StorageBuffers)
		art.GLESStorageImages = convertGLSLStorageImages(glesSrc.StorageImages)
		art.GLESSamplerPairs = convertGLSLSamplerPairs(glesSrc.SamplerPairs)
		return nil
	})
}
