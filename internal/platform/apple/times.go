//go:build darwin

package apple

import (
	"fmt"
	"os"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/sysdigest"
)

var timesT0 = time.Now()

func timed(what string, start time.Time, n int, text string) {
	if os.Getenv("NSGO_TIMES") != "" {
		fmt.Fprintf(os.Stderr, "    %-8s %6.2f..%6.2f = %5.2f s  %d %s\n", what, start.Sub(timesT0).Seconds(), time.Since(timesT0).Seconds(), time.Since(start).Seconds(), n, text)
	}
}

func keep(name, text string) {
	if dir := os.Getenv("NSGO_KEEP"); dir != "" {
		_ = os.WriteFile(dir+"/"+name, []byte(text), 0o644)
	}
}

func describe(p *driver.GPUPipelineDesc) string {
	s := fmt.Sprintf("topology %v cull %v vertex %d", p.Primitive.Topology, p.Primitive.CullMode, len(p.VertexBuffers))
	for _, b := range p.VertexBuffers {
		s += fmt.Sprintf(" [%d: %d attributes]", b.Stride, len(b.Attributes))
	}
	for _, t := range p.Targets {
		s += fmt.Sprintf(" format %v blend %v", t.Format, t.Blend != nil)
	}
	if c, err := compileMetalPipeline(p); err == nil {
		v, f := sysdigest.Sum256([]byte(c.vertexSource)), sysdigest.Sum256([]byte(c.fragmentSource))
		s += fmt.Sprintf(" vs %x/%s fs %x/%s shared %v", v[:3], c.vertexEntry, f[:3], c.fragmentEntry, c.sharedSource)
	}
	return s
}
