//go:build !nsgo_noshader && ((linux && !android) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

const pipelineGLSLEnabled = true

func translatePipelineGLSL(prog *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.GLSLError = runPipelineBackend("GLSL", func() error {
		glSrc, err := glsl.CompilePipeline(prog, glsl.GLSLVersionDefault)
		if err != nil {
			if errors.Is(err, glsl.ErrUnsupportedVersion) {
				return unsupportedTranslationError{err: err}
			}
			return err
		}
		if glSrc.VertexSource == "" && glSrc.FragmentSource == "" && glSrc.ComputeSource == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.GLSLVertex = glSrc.VertexSource
		ps.GLSLFragment = glSrc.FragmentSource
		ps.GLSLCompute = glSrc.ComputeSource
		art.GLSLVertexSource = glSrc.VertexSource
		art.GLSLFragmentSource = glSrc.FragmentSource
		art.GLSLUniformBlocks = convertGLSLUniformBlocks(glSrc.UniformBlocks)
		art.GLSLSamplerPairs = convertGLSLSamplerPairs(glSrc.SamplerPairs)
		return nil
	})
}
