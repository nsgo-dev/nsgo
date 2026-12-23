package gpu_test

import (
	"encoding/binary"
	"errors"
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// computeTarget is a renderer the compute tests run on: the software device, and the host's hardware GPU where its backend runs compute.
type computeTarget struct {
	name string
	dev  *gpu.Device
	// wait delivers the readbacks requested so far.
	wait      func()
	lastError func() error
	image     func() (*image.RGBA, error)
}

// softwareTarget runs compute on a software renderer of width by height pixels.
func softwareTarget(t testing.TB, width, height int) computeTarget {
	t.Helper()
	sr := gpu.NewSoftwareRenderer(width, height, gpu.FormatUndefined)
	t.Cleanup(sr.Close)
	return computeTarget{
		name:      "software",
		dev:       sr.Device(),
		wait:      sr.WaitIdle,
		lastError: sr.LastError,
		image:     func() (*image.RGBA, error) { return sr.Image(), nil },
	}
}

// hardwareTarget runs compute on a hardware renderer of width by height pixels, reporting false where the host has no hardware GPU or its backend runs no compute.
func hardwareTarget(t testing.TB, width, height int) (computeTarget, bool) {
	t.Helper()
	r, err := gpu.NewHardwareRenderer(width, height, gpu.FormatUndefined)
	if errors.Is(err, gpu.ErrUnsupported) {
		return computeTarget{}, false
	}
	if err != nil {
		t.Fatalf("NewHardwareRenderer: %v", err)
	}
	t.Cleanup(r.Close)
	if !r.Device().SupportsCompute() {
		return computeTarget{}, false
	}
	return computeTarget{
		name:      string(r.Device().Adapter().API),
		dev:       r.Device(),
		wait:      r.WaitIdle,
		lastError: r.LastError,
		image:     r.Image,
	}, true
}

// computeRendererTarget runs compute on the device gpu.NewComputeRenderer picks, reporting false where the host has none.
func computeRendererTarget(t testing.TB) (computeTarget, bool) {
	t.Helper()
	r, err := gpu.NewComputeRenderer()
	if errors.Is(err, gpu.ErrUnsupported) {
		return computeTarget{}, false
	}
	if err != nil {
		t.Fatalf("NewComputeRenderer: %v", err)
	}
	t.Cleanup(r.Close)
	return computeTarget{
		name:      string(r.Device().Adapter().API),
		dev:       r.Device(),
		wait:      r.WaitIdle,
		lastError: r.LastError,
		image:     r.Image,
	}, true
}

// forEachComputeTarget runs fn as a subtest on the software device and, where the host's hardware GPU runs compute, on it too, so each backend is held to the same results. One of a 1 by 1 surface, which needs none, runs on the device for compute alone as well, where that is another one.
func forEachComputeTarget(t *testing.T, width, height int, fn func(t *testing.T, ct computeTarget)) {
	t.Run("software", func(t *testing.T) { fn(t, softwareTarget(t, width, height)) })
	t.Run("hardware", func(t *testing.T) {
		ct, ok := hardwareTarget(t, width, height)
		if !ok {
			t.Skip("no hardware GPU that runs compute")
		}
		fn(t, ct)
	})
	if width != 1 || height != 1 {
		return
	}
	t.Run("compute", func(t *testing.T) {
		ct, ok := computeRendererTarget(t)
		if !ok || ct.dev.SupportsRenderPasses() {
			t.Skip("no hardware GPU device for compute alone")
		}
		fn(t, ct)
	})
}

// submit submits enc's commands and fails t on an error the device reports.
func (ct computeTarget) submit(t testing.TB, enc *gpu.Encoder) {
	t.Helper()
	ct.dev.Submit(enc.Finish())
	ct.wait()
	if err := ct.lastError(); err != nil {
		t.Fatalf("%s device error: %v", ct.name, err)
	}
}

// readBytes reads size bytes of buf from offset back, failing t if the read fails.
func (ct computeTarget) readBytes(t testing.TB, buf *gpu.Buffer, offset, size uint64) []byte {
	t.Helper()
	var (
		raw  []byte
		err  error
		done bool
	)
	ct.dev.ReadBuffer(buf, offset, size, func(data []byte, e error) { raw, err, done = data, e, true })
	ct.wait()
	if !done {
		t.Fatalf("%s ReadBuffer: no callback", ct.name)
	}
	if err != nil {
		t.Fatalf("%s ReadBuffer: %v", ct.name, err)
	}
	return raw
}

func (ct computeTarget) readUint32s(t testing.TB, buf *gpu.Buffer, count int) []uint32 {
	t.Helper()
	raw := ct.readBytes(t, buf, 0, uint64(count*4))
	if len(raw) != count*4 {
		t.Fatalf("%s ReadBuffer returned %d bytes, want %d", ct.name, len(raw), count*4)
	}
	out := make([]uint32, count)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	return out
}

func (ct computeTarget) readInt32s(t testing.TB, buf *gpu.Buffer, count int) []int32 {
	t.Helper()
	u := ct.readUint32s(t, buf, count)
	out := make([]int32, count)
	for i, v := range u {
		out[i] = int32(v)
	}
	return out
}

// readTexture reads region of tex back, failing t if the read fails.
func (ct computeTarget) readTexture(t testing.TB, tex *gpu.Texture, region gpu.TextureRegion) []byte {
	t.Helper()
	var (
		px   []byte
		err  error
		done bool
	)
	ct.dev.ReadTexture(tex, region, func(rgba []byte, e error) { px, err, done = rgba, e, true })
	ct.wait()
	if !done {
		t.Fatalf("%s ReadTexture: no callback", ct.name)
	}
	if err != nil {
		t.Fatalf("%s ReadTexture: %v", ct.name, err)
	}
	return px
}
