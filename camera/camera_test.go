package camera

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

func TestFacingString(t *testing.T) {
	cases := []struct {
		facing Facing
		want   string
	}{
		{FacingUnknown, "unknown"},
		{FacingFront, "front"},
		{FacingBack, "back"},
		{FacingExternal, "external"},
		{Facing(99), "unknown"},
	}
	for _, tc := range cases {
		if got := tc.facing.String(); got != tc.want {
			t.Errorf("Facing(%d).String() = %q, want %q", tc.facing, got, tc.want)
		}
	}
}

func TestPixelFormatString(t *testing.T) {
	cases := []struct {
		format PixelFormat
		want   string
	}{
		{FormatAny, "any"},
		{FormatBGRA, "bgra"},
		{FormatRGBA, "rgba"},
		{FormatNV12, "nv12"},
		{FormatI420, "i420"},
		{PixelFormat(99), "any"},
	}
	for _, tc := range cases {
		if got := tc.format.String(); got != tc.want {
			t.Errorf("PixelFormat(%d).String() = %q, want %q", tc.format, got, tc.want)
		}
	}
}

func TestValidateOptions(t *testing.T) {
	valid := []Options{
		{},
		{Device: "cam-0"},
		{Facing: FacingFront},
		{Width: 1280, Height: 720, FPS: 60, Format: FormatNV12},
		{Width: 640, Height: 480, FPS: 0, Format: FormatI420},
	}
	for _, o := range valid {
		if err := validateOptions(o); err != nil {
			t.Errorf("validateOptions(%+v) = %v, want nil", o, err)
		}
	}

	invalid := []Options{
		{Width: 640},
		{Height: 480},
		{Width: -1, Height: 480},
		{Width: 640, Height: -1},
		{FPS: -5},
		{Facing: Facing(9)},
		{Format: PixelFormat(9)},
	}
	for _, o := range invalid {
		if err := validateOptions(o); !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("validateOptions(%+v) = %v, want ErrInvalidOptions", o, err)
		}
	}
}

func TestFramesNilCallbackReturnsInvalidOptions(t *testing.T) {
	var gotErr error
	stop := Frames(nil, Options{}, nil, func(err error) { gotErr = err })
	stop()
	if !errors.Is(gotErr, ErrInvalidOptions) {
		t.Fatalf("Frames with nil callback: got %v, want ErrInvalidOptions", gotErr)
	}
}

func TestSelectDevice(t *testing.T) {
	devices := []Device{
		{ID: "front-1", Name: "Front", Facing: FacingFront},
		{ID: "back-1", Name: "Back", Facing: FacingBack, Default: true},
		{ID: "ext-1", Name: "USB Cam", Facing: FacingExternal},
	}

	if d, ok := selectDevice(devices, "", FacingUnknown); !ok || d.ID != "back-1" {
		t.Fatalf("default device = (%+v, %v), want back-1", d, ok)
	}
	if d, ok := selectDevice(devices, "ext-1", FacingFront); !ok || d.ID != "ext-1" {
		t.Fatalf("explicit ID = (%+v, %v), want ext-1", d, ok)
	}
	if _, ok := selectDevice(devices, "missing", FacingUnknown); ok {
		t.Fatal("missing explicit ID unexpectedly matched")
	}
	if d, ok := selectDevice(devices, "", FacingFront); !ok || d.ID != "front-1" {
		t.Fatalf("facing front = (%+v, %v), want front-1", d, ok)
	}
	if d, ok := selectDevice(devices, "", FacingExternal); !ok || d.ID != "ext-1" {
		t.Fatalf("facing external = (%+v, %v), want ext-1", d, ok)
	}
	if _, ok := selectDevice(nil, "", FacingUnknown); ok {
		t.Fatal("empty device list unexpectedly matched")
	}
}

func TestNormalizeRotationAndFacingInference(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 0}, {90, 90}, {180, 180}, {270, 270}, {360, 0}, {-90, 270}, {450, 90}, {88, 90},
	} {
		if got := normalizeRotation(tc.in); got != tc.want {
			t.Errorf("normalizeRotation(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	if got := inferFacingFromName("FaceTime HD Camera"); got != FacingFront {
		t.Errorf("FaceTime facing = %v, want front", got)
	}
	if got := inferFacingFromName("Rear Wide Camera"); got != FacingBack {
		t.Errorf("Rear facing = %v, want back", got)
	}
	if got := inferFacingFromName("Logitech USB Webcam"); got != FacingExternal {
		t.Errorf("USB webcam facing = %v, want external", got)
	}
}

func TestFramePlaneBytesAndConversions(t *testing.T) {
	// 4x2 BGRA test frame with solid green pixel (B=10, G=200, R=20, A=255).
	const w, h = 4, 2
	bgra := make([]byte, w*h*4)
	for i := 0; i < len(bgra); i += 4 {
		bgra[i+0] = 10
		bgra[i+1] = 200
		bgra[i+2] = 20
		bgra[i+3] = 255
	}
	src := Frame{
		Data:      bgra,
		Format:    FormatBGRA,
		Width:     w,
		Height:    h,
		Stride:    w * 4,
		Planes:    packedPlanes(w*4, h),
		Timestamp: 33 * time.Millisecond,
		Rotation:  90,
		Mirrored:  true,
	}
	if p := src.PlaneBytes(0); len(p) != len(bgra) {
		t.Fatalf("PlaneBytes(0) len = %d, want %d", len(p), len(bgra))
	}
	if p := src.PlaneBytes(1); p != nil {
		t.Fatalf("PlaneBytes(1) = %v, want nil", p)
	}

	// BGRA -> RGBA -> BGRA exact round-trip.
	rgba := convertFrame(src, FormatRGBA)
	if rgba.Format != FormatRGBA || rgba.Data[0] != 20 || rgba.Data[1] != 200 || rgba.Data[2] != 10 || rgba.Data[3] != 255 {
		t.Fatalf("BGRA->RGBA unexpected pixel: %+v", rgba.Data[:4])
	}
	if rgba.Rotation != 90 || !rgba.Mirrored || rgba.Timestamp != 33*time.Millisecond {
		t.Fatalf("BGRA->RGBA lost metadata: rot=%d mirrored=%v ts=%v", rgba.Rotation, rgba.Mirrored, rgba.Timestamp)
	}
	backBGRA := convertFrame(rgba, FormatBGRA)
	if !bytes.Equal(backBGRA.Data, src.Data) {
		t.Fatalf("RGBA->BGRA round-trip mismatch")
	}

	// BGRA -> NV12 -> I420 -> NV12 -> RGBA.
	nv12 := convertFrame(src, FormatNV12)
	if nv12.Format != FormatNV12 || len(nv12.Planes) != 2 {
		t.Fatalf("BGRA->NV12 unexpected layout: format=%v planes=%+v", nv12.Format, nv12.Planes)
	}
	if len(nv12.PlaneBytes(0)) != w*h || len(nv12.PlaneBytes(1)) != w*(h/2) {
		t.Fatalf("NV12 plane sizes unexpected: Y=%d UV=%d", len(nv12.PlaneBytes(0)), len(nv12.PlaneBytes(1)))
	}
	i420 := convertFrame(nv12, FormatI420)
	if i420.Format != FormatI420 || len(i420.Planes) != 3 {
		t.Fatalf("NV12->I420 unexpected layout: format=%v planes=%+v", i420.Format, i420.Planes)
	}
	nv12Again := convertFrame(i420, FormatNV12)
	if !bytes.Equal(nv12Again.Data, nv12.Data) {
		t.Fatalf("NV12->I420->NV12 round-trip mismatch")
	}
	fromNV12 := convertFrame(nv12, FormatRGBA)
	if fromNV12.Format != FormatRGBA || len(fromNV12.Data) != w*h*4 {
		t.Fatalf("NV12->RGBA unexpected output: %v len=%d", fromNV12.Format, len(fromNV12.Data))
	}
	if fromNV12.Data[1] < 170 || fromNV12.Data[0] > 50 || fromNV12.Data[2] > 50 || fromNV12.Data[3] != 255 {
		t.Fatalf("NV12->RGBA green pixel drifted too far: %v", fromNV12.Data[:4])
	}
	fromI420 := convertFrame(i420, FormatBGRA)
	if fromI420.Format != FormatBGRA || fromI420.Data[1] < 170 || fromI420.Data[3] != 255 {
		t.Fatalf("I420->BGRA green pixel drifted too far: %v", fromI420.Data[:4])
	}
	// Odd dimensions must not panic.
	odd := defaultPlanes(Frame{Width: 5, Height: 3, Format: FormatRGBA})
	oddNV12 := convertFrame(odd, FormatNV12)
	oddI420 := convertFrame(odd, FormatI420)
	_ = convertFrame(oddNV12, FormatBGRA)
	_ = convertFrame(oddI420, FormatRGBA)

	// Malformed plane strides/rows must not panic on conversion or PlaneBytes.
	badNV12 := Frame{
		Data:   make([]byte, 16),
		Format: FormatNV12,
		Width:  8,
		Height: 4,
		Planes: []Plane{{Offset: 0, Stride: 2, Rows: 4}, {Offset: 8, Stride: 2, Rows: 2}},
	}
	_ = convertFrame(badNV12, FormatI420)
	_ = convertFrame(badNV12, FormatBGRA)
	overflowFrame := Frame{
		Data:   make([]byte, 16),
		Format: FormatBGRA,
		Planes: []Plane{{Offset: 0, Stride: 1 << 30, Rows: 1 << 20}},
	}
	if p := overflowFrame.PlaneBytes(0); p != nil {
		t.Fatalf("overflow PlaneBytes(0) = %v, want nil", p)
	}
}

func TestAndroidWireCodecRoundTrip(t *testing.T) {
	listCmd := encodeAndroidListCmd(42)
	if listCmd[0] != androidCamCmdList || binary.BigEndian.Uint32(listCmd[1:5]) != 42 {
		t.Fatalf("encodeAndroidListCmd = %x", listCmd)
	}
	startCmd := encodeAndroidStartCmd(7, 99, Options{
		Device: "cam0",
		Facing: FacingBack,
		Width:  1280,
		Height: 720,
		FPS:    30,
		Format: FormatNV12,
	})
	if startCmd[0] != androidCamCmdStart || binary.BigEndian.Uint32(startCmd[1:5]) != 7 || binary.BigEndian.Uint32(startCmd[5:9]) != 99 {
		t.Fatalf("encodeAndroidStartCmd header invalid: %x", startCmd[:9])
	}
	stopCmd := encodeAndroidStopCmd(7)
	if stopCmd[0] != androidCamCmdStop || binary.BigEndian.Uint32(stopCmd[1:5]) != 7 {
		t.Fatalf("encodeAndroidStopCmd = %x", stopCmd)
	}
	creditCmd := encodeAndroidCreditCmd(7, 2)
	if creditCmd[0] != androidCamCmdCredit || binary.BigEndian.Uint32(creditCmd[1:5]) != 7 || binary.BigEndian.Uint32(creditCmd[5:9]) != 2 {
		t.Fatalf("encodeAndroidCreditCmd = %x", creditCmd)
	}

	// Build a devices report payload as CameraStream.java encodes it.
	var devBuf []byte
	devBuf = append(devBuf, androidCamRepDevices)
	devBuf = binary.BigEndian.AppendUint32(devBuf, 42)
	devBuf = append(devBuf, androidCamErrOK)
	devBuf = binary.BigEndian.AppendUint32(devBuf, 0)
	devBuf = binary.BigEndian.AppendUint32(devBuf, 2)
	appendStr := func(b []byte, s string) []byte {
		b = binary.BigEndian.AppendUint32(b, uint32(len(s)))
		return append(b, s...)
	}
	devBuf = appendStr(devBuf, "0")
	devBuf = appendStr(devBuf, "Back Camera (0)")
	devBuf = append(devBuf, byte(FacingBack), 1)
	devBuf = appendStr(devBuf, "1")
	devBuf = appendStr(devBuf, "Front Camera (1)")
	devBuf = append(devBuf, byte(FacingFront), 0)

	rep, ok := decodeAndroidDevicesReport(devBuf)
	if !ok || rep.reqID != 42 || rep.errCode != androidCamErrOK || len(rep.devices) != 2 {
		t.Fatalf("decodeAndroidDevicesReport = (%+v, %v)", rep, ok)
	}
	if rep.devices[0].ID != "0" || rep.devices[0].Facing != FacingBack || !rep.devices[0].Default {
		t.Fatalf("device[0] = %+v", rep.devices[0])
	}
	if rep.devices[1].ID != "1" || rep.devices[1].Facing != FacingFront || rep.devices[1].Default {
		t.Fatalf("device[1] = %+v", rep.devices[1])
	}

	// Build a frame report payload as CameraStream.java encodes it.
	planes, total := nv12Planes(4, 2)
	raw := bytes.Repeat([]byte{0x5a}, total)
	var frameBuf []byte
	frameBuf = append(frameBuf, androidCamRepFrame)
	frameBuf = binary.BigEndian.AppendUint32(frameBuf, 7)
	frameBuf = append(frameBuf, byte(FormatNV12))
	frameBuf = binary.BigEndian.AppendUint32(frameBuf, 4)
	frameBuf = binary.BigEndian.AppendUint32(frameBuf, 2)
	frameBuf = binary.BigEndian.AppendUint16(frameBuf, 90)
	frameBuf = append(frameBuf, 1) // mirrored
	frameBuf = binary.BigEndian.AppendUint64(frameBuf, uint64(123456789))
	frameBuf = append(frameBuf, byte(len(planes)))
	for _, p := range planes {
		frameBuf = binary.BigEndian.AppendUint32(frameBuf, uint32(p.Offset))
		frameBuf = binary.BigEndian.AppendUint32(frameBuf, uint32(p.Stride))
		frameBuf = binary.BigEndian.AppendUint32(frameBuf, uint32(p.Rows))
	}
	frameBuf = binary.BigEndian.AppendUint32(frameBuf, uint32(len(raw)))
	frameBuf = append(frameBuf, raw...)

	fRep, ok := decodeAndroidFrameReport(frameBuf)
	if !ok || fRep.streamID != 7 || fRep.frame.Format != FormatNV12 || fRep.frame.Width != 4 || fRep.frame.Height != 2 || fRep.frame.Rotation != 90 || !fRep.frame.Mirrored {
		t.Fatalf("decodeAndroidFrameReport = (%+v, %v)", fRep, ok)
	}
	if fRep.frame.Timestamp != 123456789*time.Nanosecond || !bytes.Equal(fRep.frame.Data, raw) {
		t.Fatalf("frame payload/timestamp mismatch")
	}

	// Error mapping coverage.
	if !errors.Is(mapAndroidCamError(androidCamErrDenied, "denied"), ErrDenied) {
		t.Fatal("denied error code did not wrap ErrDenied")
	}
	if !errors.Is(mapAndroidCamError(androidCamErrNotFound, "missing"), ErrNotFound) {
		t.Fatal("not-found error code did not wrap ErrNotFound")
	}
	if !errors.Is(mapAndroidCamError(androidCamErrInterrupted, "unplugged"), ErrInterrupted) {
		t.Fatal("interrupted error code did not wrap ErrInterrupted")
	}
	if !errors.Is(mapAndroidCamError(androidCamErrUnsupported, "old runtime"), ErrUnsupported) {
		t.Fatal("unsupported error code did not wrap ErrUnsupported")
	}
}
