package gpu_test

import (
	"fmt"
	"image"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// topologyWGSL passes each vertex's position through and its color on to the fragment.
const topologyWGSL = `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec3<f32>, @location(1) color: vec4<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 1.0);
	out.color = color;
	return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return in.color;
}
`

// topologySize is the width and height of the target topology tests draw on.
const topologySize = 8

// topologyDraw is one draw of a topology test: vertices of x, y and z in clip space and an RGBA color, and indices when it is indexed.
type topologyDraw struct {
	topology gpu.PrimitiveTopology
	verts    []float32
	indices  []uint16
	blend    *gpu.BlendState
}

// pixelX and pixelY are the clip-space coordinates of the center of pixel column x and row y on the topologySize target.
func pixelX(x float32) float32 { return (x+0.5)*2/topologySize - 1 }
func pixelY(y float32) float32 { return 1 - (y+0.5)*2/topologySize }

// topologyVertex returns a vertex at the center of pixel (x, y) at depth z with color rgba.
func topologyVertex(x, y, z float32, rgba [4]float32) []float32 {
	return []float32{pixelX(x), pixelY(y), z, rgba[0], rgba[1], rgba[2], rgba[3]}
}

// drawTopologies draws draws in order, depth-tested with CompareLess and depth-written, in one pass on a topologySize software surface cleared to transparent black and depth 1, and returns the surface.
func drawTopologies(t *testing.T, draws ...topologyDraw) *image.RGBA {
	t.Helper()
	sr := gpu.NewSoftwareRenderer(topologySize, topologySize, gpu.FormatDepth24Plus)
	t.Cleanup(sr.Close)
	dev := sr.Device()
	mod, err := gpu.CompileWGSL(topologyWGSL)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{
		ColorAttachments: []gpu.ColorAttachment{{LoadOp: gpu.LoadClear}},
		DepthStencil:     &gpu.DepthStencilAttachment{DepthLoadOp: gpu.LoadClear, ClearDepth: 1},
	})
	pass.ClearColor(core.RGBA(0x000000, 0))
	for _, d := range draws {
		pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			VertexBuffers: []gpu.VertexBufferLayout{{Stride: 28, Attributes: []gpu.VertexAttribute{
				{Location: 0, Format: gpu.VertexFloat32x3},
				{Location: 1, Format: gpu.VertexFloat32x4, Offset: 12},
			}}},
			Primitive:    gpu.PrimitiveState{Topology: d.topology},
			DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth24Plus, DepthWrite: true, DepthCompare: gpu.CompareLess},
			Targets:      []gpu.ColorTargetState{{Blend: d.blend}},
		})
		if err != nil {
			t.Fatalf("CreatePipeline: %v", err)
		}
		t.Cleanup(func() { pipe.Close() })
		vb, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(d.verts...)})
		if err != nil {
			t.Fatalf("CreateBuffer: %v", err)
		}
		t.Cleanup(func() { vb.Close() })
		pass.SetPipeline(pipe)
		pass.SetVertexBuffer(0, vb, 0)
		if d.indices == nil {
			pass.Draw(uint32(len(d.verts)/7), 0)
			continue
		}
		data := make([]byte, 0, 2*len(d.indices)+2)
		for _, i := range d.indices {
			data = append(data, byte(i), byte(i>>8))
		}
		if len(data)%4 != 0 {
			data = append(data, 0, 0)
		}
		ib, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageIndex, Data: data})
		if err != nil {
			t.Fatalf("CreateBuffer(index): %v", err)
		}
		t.Cleanup(func() { ib.Close() })
		pass.SetIndexBuffer(ib, gpu.IndexUint16, 0)
		pass.DrawIndexed(uint32(len(d.indices)), 0, 0)
	}
	pass.End()
	dev.Submit(enc.Finish())
	if err := sr.LastError(); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	return sr.Image()
}

// litPixels lists the pixels of img with any red, as "x,y" in row order.
func litPixels(img *image.RGBA) []string {
	var lit []string
	for y := range topologySize {
		for x := range topologySize {
			if img.RGBAAt(x, y).R != 0 {
				lit = append(lit, fmt.Sprintf("%d,%d", x, y))
			}
		}
	}
	return lit
}

// pixelRun lists the pixels from (x0, y0) to (x1, y1) inclusive along a row or a column, as litPixels does.
func pixelRun(x0, y0, x1, y1 int) []string {
	var out []string
	for y := min(y0, y1); y <= max(y0, y1); y++ {
		for x := min(x0, x1); x <= max(x0, x1); x++ {
			out = append(out, fmt.Sprintf("%d,%d", x, y))
		}
	}
	return out
}

// sortedPixels merges pixel lists into litPixels' row order.
func sortedPixels(lists ...[]string) []string {
	var all []string
	for _, l := range lists {
		all = append(all, l...)
	}
	slices.SortFunc(all, func(a, b string) int {
		var ax, ay, bx, by int
		fmt.Sscanf(a, "%d,%d", &ax, &ay)
		fmt.Sscanf(b, "%d,%d", &bx, &by)
		if ay != by {
			return ay - by
		}
		return ax - bx
	})
	return slices.Compact(all)
}

// The software device draws each of the five topologies as the primitives it names: points as single pixels, lines one pixel wide covering their start and not their end, and triangles filled (#5324).
func TestSoftwareTopologies(t *testing.T) {
	white := [4]float32{1, 1, 1, 1}
	// A square's corners at the centers of pixels (1, 1), (6, 1), (6, 6) and (1, 6), clockwise on screen.
	var square []float32
	for _, c := range [][2]float32{{1, 1}, {6, 1}, {6, 6}, {1, 6}} {
		square = append(square, topologyVertex(c[0], c[1], 0.5, white)...)
	}
	cases := []struct {
		name     string
		topology gpu.PrimitiveTopology
		indices  []uint16
		want     []string
	}{
		{"point list", gpu.TopologyPointList, nil, []string{"1,1", "6,1", "1,6", "6,6"}},
		{"line list", gpu.TopologyLineList, nil, sortedPixels(pixelRun(1, 1, 5, 1), pixelRun(2, 6, 6, 6))},
		{"line strip", gpu.TopologyLineStrip, nil, sortedPixels(pixelRun(1, 1, 5, 1), pixelRun(6, 1, 6, 5), pixelRun(2, 6, 6, 6))},
		{"indexed line strip", gpu.TopologyLineStrip, []uint16{0, 1, 2, 3, 0}, sortedPixels(pixelRun(1, 1, 5, 1), pixelRun(6, 1, 6, 5), pixelRun(2, 6, 6, 6), pixelRun(1, 2, 1, 6))},
		{"triangle list", gpu.TopologyTriangleList, []uint16{0, 1, 2, 0, 2, 3}, sortedPixels(pixelRun(1, 1, 5, 1), pixelRun(1, 2, 5, 2), pixelRun(1, 3, 5, 3), pixelRun(1, 4, 5, 4), pixelRun(1, 5, 5, 5))},
		{"triangle strip", gpu.TopologyTriangleStrip, []uint16{0, 1, 3, 2}, sortedPixels(pixelRun(1, 1, 5, 1), pixelRun(1, 2, 5, 2), pixelRun(1, 3, 5, 3), pixelRun(1, 4, 5, 4), pixelRun(1, 5, 5, 5))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			img := drawTopologies(t, topologyDraw{topology: c.topology, verts: square, indices: c.indices})
			if got := litPixels(img); !slices.Equal(got, c.want) {
				t.Fatalf("lit pixels %v, want %v", got, c.want)
			}
		})
	}
}

// Two vertices drawn as a line list make a depth-tested line whose color and depth interpolate along it, where triangles would draw nothing (#5324).
func TestSoftwareLineListDepthAndVaryings(t *testing.T) {
	// A blue quad at depth 0.5 behind a line across row 3 whose depth runs from 0.25 at its left end to 0.75 at its right, and whose red runs from 0 to 1.
	quad := []float32{
		-1, -1, 0.5, 0, 0, 1, 1, 1, -1, 0.5, 0, 0, 1, 1, 1, 1, 0.5, 0, 0, 1, 1,
		-1, -1, 0.5, 0, 0, 1, 1, 1, 1, 0.5, 0, 0, 1, 1, -1, 1, 0.5, 0, 0, 1, 1,
	}
	line := []float32{-1, pixelY(3), 0.25, 0, 1, 0, 1, 1, pixelY(3), 0.75, 1, 1, 0, 1}
	img := drawTopologies(t,
		topologyDraw{topology: gpu.TopologyTriangleList, verts: quad},
		topologyDraw{topology: gpu.TopologyLineList, verts: line},
	)
	for y := range topologySize {
		for x := range topologySize {
			got := img.RGBAAt(x, y)
			// The line's depth at a pixel center is 0.25 + 0.5*(x+0.5)/8, nearer than the quad left of x = 3.5.
			if y != 3 || x >= 4 {
				if got.R != 0 || got.G != 0 || got.B != 255 {
					t.Errorf("pixel (%d, %d) = %v, want the quad's blue", x, y, got)
				}
				continue
			}
			wantR := (float64(x) + 0.5) / topologySize * 255
			if d := float64(got.R) - wantR; d < -1.5 || d > 1.5 || got.G != 255 || got.B != 0 {
				t.Errorf("pixel (%d, %d) = %v, want red %.1f and green 255 from the line", x, y, got, wantR)
			}
		}
	}
}

// A line strip's segments and a line list's segments are lines, not triangles: six vertices make three segments, and a strip covers each pixel once, so additive blending never doubles one at a shared vertex (#5324).
func TestSoftwareLinesAreNotTriangles(t *testing.T) {
	quarter := [4]float32{1, 1, 1, 0.25}
	var zigzag []float32
	for _, c := range [][2]float32{{0, 0}, {7, 0}, {7, 2}, {0, 2}, {0, 7}, {7, 7}} {
		zigzag = append(zigzag, topologyVertex(c[0], c[1], 0.5, quarter)...)
	}
	list := litPixels(drawTopologies(t, topologyDraw{topology: gpu.TopologyLineList, verts: zigzag}))
	if want := sortedPixels(pixelRun(0, 0, 6, 0), pixelRun(1, 2, 7, 2), pixelRun(0, 7, 6, 7)); !slices.Equal(list, want) {
		t.Errorf("line list lit %v, want %v", list, want)
	}
	strip := drawTopologies(t, topologyDraw{topology: gpu.TopologyLineStrip, verts: zigzag, blend: gpu.BlendAdditive()})
	want := sortedPixels(pixelRun(0, 0, 6, 0), pixelRun(7, 0, 7, 1), pixelRun(1, 2, 7, 2), pixelRun(0, 2, 0, 6), pixelRun(0, 7, 6, 7))
	if got := litPixels(strip); !slices.Equal(got, want) {
		t.Errorf("line strip lit %v, want %v", got, want)
	}
	for y := range topologySize {
		for x := range topologySize {
			if r := strip.RGBAAt(x, y).R; r > 65 {
				t.Errorf("pixel (%d, %d) has red %d, want at most one quarter-alpha line's 64", x, y, r)
			}
		}
	}
}
