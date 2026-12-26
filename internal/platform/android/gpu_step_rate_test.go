package android

import (
	"bytes"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestGPUInstanceStepRate checks how a step rate reaches GpuView.java, and that a runtime which doesn't say it reads one is reported without the feature, so that no pipeline carries one to it.
func TestGPUInstanceStepRate(t *testing.T) {
	prog, err := wgsl.CompilePipeline(testhost.GPUStepRateWGSL)
	if err != nil {
		t.Fatal(err)
	}
	encode := func(rate uint32) []byte {
		stage := driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"}
		fragment := driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"}
		w := &writer{}
		if err := writeGPUResourceOp(w, &driver.GPUResourceOp{Kind: driver.GPUOpCreatePipeline, ID: 1, Pipeline: &driver.GPUPipelineDesc{
			Vertex: stage, Fragment: fragment,
			VertexBuffers: []driver.GPUVertexBufferLayout{{Stride: 0x5e, StepMode: driver.GPUStepInstance, StepRate: rate}},
		}}, 0); err != nil {
			t.Fatal(err)
		}
		return w.buf
	}
	stride := []byte{0, 0, 0, 0, 0, 0, 0, 0x5e}
	one, two := encode(1), encode(2)
	at := bytes.Index(one, stride) + len(stride)
	want := slices.Concat(one[:at], []byte{2, 0, 0, 0, 2}, one[at+1:])
	if one[at] != byte(driver.GPUStepInstance) || !bytes.Equal(encode(0), one) || !bytes.Equal(two, want) {
		t.Errorf("a rate of 2 is written as %x, one of 1 as %x", two[at:], one[at:])
	}

	for _, tc := range []struct {
		tail []byte
		want bool
	}{{nil, false}, {[]byte{0}, false}, {[]byte{1}, true}} {
		// A ready event of a runtime that reports everything up to its float formats, then tc.tail.
		w := &writer{}
		w.u32(7)
		w.u32(42)
		w.byte(byte(driver.GPUEventDeviceReady))
		w.u32(1)
		w.u32(4)
		w.u32(4)
		w.byte(byte(driver.GPUFormatRGBA8Unorm))
		for _, n := range []int{4, 8, 8, 4, 4, 4, 4, 1, 4} { // limits, features and the 3D limit
			w.buf = append(w.buf, make([]byte, n)...)
		}
		w.str("")
		w.str("")
		w.buf = append(w.buf, make([]byte, 1+8+5*4+4+1)...) // more features, the compute limits, color attachments and float formats
		w.buf = append(w.buf, tc.tail...)
		if _, ev := readGPUEvent(&reader{buf: w.buf}, 0); ev.Data.(*driver.GPUEvent).Features.InstanceStepRate != tc.want {
			t.Errorf("InstanceStepRate %t after %v, want %t", !tc.want, tc.tail, tc.want)
		}
	}
}
