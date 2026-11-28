//go:build darwin

package apple

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

const gpuPlaneWGSL = `
@group(0) @binding(0) var tex: texture_2d<f32>;
@group(0) @binding(1) var samp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let s = textureSample(tex, samp, in.uv);
	return vec4<f32>(s.r, s.g, 0.0, 1.0);
}
`

// testPixelBuffer makes an IOSurface-backed CVPixelBuffer of width x height in Core Video pixel format pixel and fills each plane's row y with fill(plane, y), which returns the row's bytes.
func testPixelBuffer(t *testing.T, pixel uint32, width, height int, fill func(plane, y int) []byte) uintptr {
	t.Helper()
	cv, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatal(err)
	}
	var (
		create   func(alloc uintptr, w, h int, format uint32, attrs uintptr, out *uintptr) int32
		lock     func(uintptr, uint64) int32
		unlock   func(uintptr, uint64) int32
		planes   func(uintptr) int
		base     func(uintptr, int) uintptr
		stride   func(uintptr, int) int
		planeRow func(uintptr, int) int
	)
	purego.RegisterLibFunc(&create, cv, "CVPixelBufferCreate")
	purego.RegisterLibFunc(&lock, cv, "CVPixelBufferLockBaseAddress")
	purego.RegisterLibFunc(&unlock, cv, "CVPixelBufferUnlockBaseAddress")
	purego.RegisterLibFunc(&planes, cv, "CVPixelBufferGetPlaneCount")
	purego.RegisterLibFunc(&base, cv, "CVPixelBufferGetBaseAddressOfPlane")
	purego.RegisterLibFunc(&stride, cv, "CVPixelBufferGetBytesPerRowOfPlane")
	purego.RegisterLibFunc(&planeRow, cv, "CVPixelBufferGetHeightOfPlane")
	empty := cfDictionaryCreate(0, nil, nil, 0, keyCallBacks, valueCBs)
	defer cfRelease(empty)
	key := constant(cv, "kCVPixelBufferIOSurfacePropertiesKey")
	attrs := cfDictionaryCreate(0, &key, &empty, 1, keyCallBacks, valueCBs)
	defer cfRelease(attrs)
	var pb uintptr
	if rc := create(0, width, height, pixel, attrs, &pb); rc != 0 || pb == 0 {
		t.Skipf("CVPixelBufferCreate(%q) = %d", string(binary.BigEndian.AppendUint32(nil, pixel)), rc)
	}
	t.Cleanup(func() { cfRelease(pb) })
	if lock(pb, 0) != 0 {
		t.Fatal("CVPixelBufferLockBaseAddress failed")
	}
	for p := range planes(pb) {
		b, s := base(pb, p), stride(pb, p)
		for y := range planeRow(pb, p) {
			row := fill(p, y)
			copy(unsafe.Slice((*byte)(unsafe.Pointer(b+uintptr(y*s))), len(row)), row)
		}
	}
	unlock(pb, 0)
	return pb
}

// TestMetalImportIOSurface imports the planes of NV12 and P010 CVPixelBuffers, as VideoToolbox decodes into, and checks each samples to the same pixels as the same bytes uploaded with GPUOpWriteTexture, and that imports that do not match their surface report errors. It runs in a child process with Metal's API validation.
func TestMetalImportIOSurface(t *testing.T) {
	if os.Getenv("MTL_DEBUG_LAYER") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "MTL_DEBUG_LAYER=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if strings.Contains(string(out), "--- SKIP") {
			t.Skipf("%s", out)
		}
		return
	}
	prog, err := wgsl.CompilePipeline(gpuPlaneWGSL)
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan *driver.GPUEvent, 32)
	var layer *GPULayer
	withPool(func() {
		layer = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(ev *driver.GPUEvent) { events <- ev })
		if layer != nil {
			layer.Resize(8, 8, 1)
		}
	})
	if layer == nil {
		t.Skip("Metal unavailable")
	}
	t.Cleanup(func() { withPool(layer.Release) })
	next := func() *driver.GPUEvent {
		t.Helper()
		select {
		case ev := <-events:
			return ev
		case <-time.After(15 * time.Second):
			t.Fatal("no GPU event")
			return nil
		}
	}
	ready := next()
	if ready.Kind != driver.GPUEventDeviceReady || !ready.Features.SupportsImport(driver.GPUExternalIOSurface) {
		t.Fatalf("first event = %+v, want a device that imports IOSurfaces", ready)
	}
	gen := ready.Generation

	const (
		quad driver.GPUID = iota + 1
		indices
		samp
		layout
		pipe
		firstID
	)
	var idx []byte
	for _, i := range []uint16{0, 1, 2, 0, 2, 3} {
		idx = binary.LittleEndian.AppendUint16(idx, i)
	}
	rgba := driver.GPUFormatRGBA8Unorm
	layer.Submit(driver.GPUFrame{Generation: gen, Ops: []driver.GPUResourceOp{
		{Kind: driver.GPUOpCreateBuffer, ID: quad, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferVertex, Data: gpuFloats(
			-1, -1, .5, 0, 1, 1, -1, .5, 1, 1, 1, 1, .5, 1, 0, -1, 1, .5, 0, 0)}},
		{Kind: driver.GPUOpCreateBuffer, ID: indices, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferIndex, Data: idx}},
		{Kind: driver.GPUOpCreateSampler, ID: samp, Sampler: &driver.GPUSamplerDesc{}},
		{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{Entries: []driver.GPUBindGroupLayoutEntry{
			{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
			{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
		}}},
		{Kind: driver.GPUOpCreatePipeline, ID: pipe, Pipeline: &driver.GPUPipelineDesc{
			Label:    "plane",
			Vertex:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
			Fragment: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
			Layouts:  []driver.GPUID{layout},
			VertexBuffers: []driver.GPUVertexBufferLayout{{Stride: 20, Attributes: []driver.GPUVertexAttribute{
				{Format: driver.GPUVertexFloat32x3, Location: 0}, {Format: driver.GPUVertexFloat32x2, Offset: 12, Location: 1},
			}}},
			Targets:     []driver.GPUColorTargetState{{Format: rgba, WriteMask: driver.GPUColorWriteAll}},
			SampleCount: 1,
		}},
	}})

	nextID := firstID
	id := func() driver.GPUID { nextID++; return nextID }
	readback := uint64(0)
	// draw samples tex across a target of its size and reads the target back.
	draw := func(tex driver.GPUID, w, h uint32) []byte {
		t.Helper()
		group, target := id(), id()
		readback++
		layer.Submit(driver.GPUFrame{Generation: gen, Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{Layout: layout, Entries: []driver.GPUBindGroupEntry{
				{Binding: 0, Texture: tex}, {Binding: 1, Sampler: samp},
			}}},
			{Kind: driver.GPUOpCreateTexture, ID: target, Texture: &driver.GPUTextureDesc{Width: w, Height: h, Layers: 1, MipLevels: 1, Format: rgba, Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc}},
		}, Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{Texture: target, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
				{Kind: driver.GPUCmdSetPipeline, ID: pipe},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: quad},
				{Kind: driver.GPUCmdSetIndexBuffer, ID: indices, IndexFormat: driver.GPUIndexUint16},
				{Kind: driver.GPUCmdSetViewport, F2: float32(w), F3: float32(h), F5: 1},
				{Kind: driver.GPUCmdDrawIndexed, U0: 6},
			},
		}}})
		layer.Submit(driver.GPUFrame{Generation: gen, Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpReadTexture, ID: target, ReadbackID: readback},
			{Kind: driver.GPUOpDestroyTexture, ID: target},
			{Kind: driver.GPUOpDestroyBindGroup, ID: group},
		}})
		ev := next()
		if ev.Kind != driver.GPUEventReadback || ev.ReadbackID != readback || ev.Message != "" {
			t.Fatalf("readback %d = %+v", readback, ev)
		}
		return ev.Pixels
	}

	notSurface := CFString("frame")
	t.Cleanup(func() { cfRelease(notSurface) })
	const width, height = 6, 4
	for _, c := range []struct {
		name    string
		pixel   uint32
		formats [2]driver.GPUTextureFormat
		bpc     int // bytes a component
	}{
		{"NV12", fourCC("420v"), [2]driver.GPUTextureFormat{driver.GPUFormatR8Unorm, driver.GPUFormatRG8Unorm}, 1},
		{"P010", fourCC("x420"), [2]driver.GPUTextureFormat{driver.GPUFormatR16Unorm, driver.GPUFormatRG16Unorm}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			// rows[plane][y] holds the bytes of each plane's rows: a ramp, with P010's 10 bits in the high bits of 16.
			var rows [2][][]byte
			for plane, comps := range []int{1, 2} {
				pw, ph := width>>plane, height>>plane
				for y := range ph {
					var row []byte
					for x := range pw * comps {
						v := (y*pw*comps + x + 1) * 255 / (ph * pw * comps)
						if c.bpc == 2 {
							row = binary.LittleEndian.AppendUint16(row, uint16(v*1023/255)<<6)
						} else {
							row = append(row, byte(v))
						}
					}
					rows[plane] = append(rows[plane], row)
				}
			}
			pb := testPixelBuffer(t, c.pixel, width, height, func(plane, y int) []byte { return rows[plane][y] })
			for plane, format := range c.formats {
				pw, ph := uint32(width>>plane), uint32(height>>plane)
				imported, uploaded := id(), id()
				layer.Submit(driver.GPUFrame{Generation: gen, Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpImportTexture, ID: imported, External: &driver.GPUExternalTextureDesc{Kind: driver.GPUExternalIOSurface, Width: pw, Height: ph, Format: format, Handle: pb, Plane: uint32(plane)}},
					{Kind: driver.GPUOpCreateTexture, ID: uploaded, Texture: &driver.GPUTextureDesc{Width: pw, Height: ph, Layers: 1, MipLevels: 1, Format: format, Usage: driver.GPUTextureSampled | driver.GPUTextureCopyDst}},
					{Kind: driver.GPUOpWriteTexture, ID: uploaded, Data: slices.Concat(rows[plane]...), TextureDst: driver.GPUTextureCopy{Texture: uploaded}, DataLayout: driver.GPUDataLayout{BytesPerRow: uint32(len(rows[plane][0])), RowsPerImage: ph}},
				}})
				got, want := draw(imported, pw, ph), draw(uploaded, pw, ph)
				if !slices.Equal(got, want) {
					t.Errorf("plane %d samples to %v, but its upload to %v", plane, got, want)
				}
				// Each texel's first channel is the ramp's.
				for i := range int(pw * ph) {
					x, y := i%int(pw), i/int(pw)
					off := x * len(rows[plane][0]) / int(pw)
					v := float64(rows[plane][y][off])
					if c.bpc == 2 {
						v = math.Round(float64(binary.LittleEndian.Uint16(rows[plane][y][off:])) * 255 / 65535)
					}
					if math.Abs(float64(got[i*4])-v) > 1 {
						t.Errorf("plane %d texel (%d, %d) samples to %d, want %v", plane, x, y, got[i*4], v)
						break
					}
				}
				layer.Submit(driver.GPUFrame{Generation: gen, Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpDestroyTexture, ID: imported}, {Kind: driver.GPUOpDestroyTexture, ID: uploaded},
				}})
			}

			for name, bad := range map[string]driver.GPUExternalTextureDesc{
				"chroma as luma": {Width: width / 2, Height: height / 2, Format: c.formats[0], Plane: 1},
				"luma at half":   {Width: width / 2, Height: height / 2, Format: c.formats[0]},
				"third plane":    {Width: width / 2, Height: height / 2, Format: c.formats[1], Plane: 2},
				"not a surface":  {Width: width, Height: height, Format: c.formats[0], Handle: notSurface},
			} {
				bad.Kind = driver.GPUExternalIOSurface
				if bad.Handle == 0 {
					bad.Handle = pb
				}
				tex := id()
				layer.Submit(driver.GPUFrame{Generation: gen, Ops: []driver.GPUResourceOp{{Kind: driver.GPUOpImportTexture, ID: tex, External: &bad}}})
				if ev := next(); ev.Kind != driver.GPUEventError || ev.ErrorCode != driver.GPUErrorInvalidDescriptor {
					t.Errorf("%s: import = %+v, want an invalid descriptor error", name, ev)
				}
			}
		})
	}
}
