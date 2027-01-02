package android

import (
	"bytes"
	"encoding/binary"
	"image"
	"io"
	"math"
	"os/exec"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvasdither"
)

func ditherOps(d *driver.Drawing, enabled bool) ([]byte, []uint32) {
	w := writer{canvasDither: enabled}
	writeDrawing(&w, d, true)
	r := reader{buf: w.buf}
	n := int(r.u32())
	ops := append([]byte(nil), r.buf[:n]...)
	r.buf = r.buf[n:]
	slotCount := int(r.u32())
	offsets := make([]uint32, slotCount)
	for i := range slotCount {
		offsets[i] = r.u32()
		r.byte() // color flag
		r.u32()  // node id
	}
	return ops, offsets
}

// TestCanvasDitherWire checks that DRAW_DITHER is emitted only when
// featCanvasDither is negotiated and a painting op's Dither state changes,
// respects Save/Restore, and keeps animated DrawSlot offsets aligned.
func TestCanvasDitherWire(t *testing.T) {
	plain := driver.NewDrawing(nil).
		SetFillColor(driver.RGB(0x112233)).
		FillRect(0, 0, 20, 20)
	plainOff, _ := ditherOps(plain, false)
	plainOn, _ := ditherOps(plain, true)
	if !bytes.Equal(plainOff, plainOn) {
		t.Fatalf("undithered drawing differed with featCanvasDither:\noff=%x\non =%x", plainOff, plainOn)
	}

	d := driver.NewDrawing(nil).
		SetFillColor(driver.RGB(0x112233)).
		FillRect(0, 0, 10, 10).
		Save().
		SetDither(true).
		FillRect(10, 0, 10, 10).
		FillRect(20, 0, 10, 10). // still dithered: no redundant DRAW_DITHER
		SetDither(false).
		FillRect(30, 0, 10, 10).
		SetDither(true).
		FillRect(40, 0, 10, 10).
		Restore().
		FillRect(50, 0, 10, 10) // Restore brought dither back to false: no DRAW_DITHER

	legacyBytes, _ := ditherOps(d, false)
	dNoDither := driver.NewDrawing(nil).
		SetFillColor(driver.RGB(0x112233)).
		FillRect(0, 0, 10, 10).
		Save().
		FillRect(10, 0, 10, 10).
		FillRect(20, 0, 10, 10).
		FillRect(30, 0, 10, 10).
		FillRect(40, 0, 10, 10).
		Restore().
		FillRect(50, 0, 10, 10)
	wantLegacy, _ := ditherOps(dNoDither, false)
	if !bytes.Equal(legacyBytes, wantLegacy) {
		t.Fatalf("old runtime received DRAW_DITHER bytes:\ngot =%x\nwant=%x", legacyBytes, wantLegacy)
	}

	newBytes, _ := ditherOps(d, true)
	// Expected 3 DRAW_DITHER transitions (on, off, on) = 6 extra bytes.
	if got, want := len(newBytes), len(legacyBytes)+6; got != want {
		t.Fatalf("dithered ops length = %d, want %d (+6 bytes for 3 transitions)", got, want)
	}

	// Bound animated argument offset must point to the float32 X after DRAW_DITHER.
	anim := driver.NewDrawing(nil).
		SetDither(true).
		SetFillColor(driver.RGB(0xff0000)).
		BeginPath().
		Rect(42.5, 10, 20, 20).Bind(driver.ArgX, splitTestNode(1)).
		Fill()
	animOps, offsets := ditherOps(anim, true)
	if len(offsets) != 1 {
		t.Fatalf("slot count = %d, want 1", len(offsets))
	}
	gotX := math.Float32frombits(binary.BigEndian.Uint32(animOps[offsets[0] : offsets[0]+4]))
	if gotX != 42.5 {
		t.Errorf("bound ArgX at offset %d = %v, want 42.5", offsets[0], gotX)
	}
}

// TestCanvasDitherNegotiates checks that featCanvasDither negotiates only when
// both sides advertise it on protocol v2.
func TestCanvasDitherNegotiates(t *testing.T) {
	const before = supportedProtocolFeatures &^ featCanvasDither
	for _, c := range []struct {
		name       string
		goes, java uint64
		version    uint32
		want       bool
	}{
		{"both new", supportedProtocolFeatures, supportedProtocolFeatures, 2, true},
		{"old runtime, new Go", supportedProtocolFeatures, before, 2, false},
		{"new runtime, old Go", before, supportedProtocolFeatures, 2, false},
		{"version 1 runtime", supportedProtocolFeatures, supportedProtocolFeatures, 1, false},
	} {
		reply, err := negotiateHandshake(2, 1, c.goes, handshakeRequest{ProtocolVersion: c.version, MinSupportedVersion: 1, Features: c.java})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := reply.NegotiatedFeatures&featCanvasDither != 0; got != c.want {
			t.Errorf("%s: canvasDither negotiated %v, want %v", c.name, got, c.want)
		}
		if got, want := reply.NegotiatedFeatures&before, c.goes&c.java&before; c.version == 2 && got != want {
			t.Errorf("%s: other features = %#x, want %#x", c.name, got, want)
		}
	}
}

func bgraToRGBA(bgra []byte) []byte {
	rgba := make([]byte, len(bgra))
	for i := 0; i < len(bgra); i += 4 {
		rgba[i] = bgra[i+2]
		rgba[i+1] = bgra[i+1]
		rgba[i+2] = bgra[i]
		rgba[i+3] = bgra[i+3]
	}
	return rgba
}

func colorToARGB(c driver.Color) int32 {
	r := uint32(c>>24) & 0xff
	g := uint32(c>>16) & 0xff
	b := uint32(c>>8) & 0xff
	a := uint32(c) & 0xff
	return int32(a<<24 | r<<16 | g<<8 | b)
}

// TestCanvasDitherJava verifies byte-for-byte parity between Java CanvasDither
// and Go internal/platform/canvasdither (shadows and gradients), CanvasNode
// Paint.setDither / BitmapShader / dithered shadow dispatch, and CanvasSplit +
// CanvasDamage handling of DRAW_DITHER on the host JVM.
func TestCanvasDitherJava(t *testing.T) {
	var input bytes.Buffer
	writeInt := func(v int32) { binary.Write(&input, binary.BigEndian, v) }
	writeFloat := func(v float32) { binary.Write(&input, binary.BigEndian, v) }
	writeDouble := func(v float64) { binary.Write(&input, binary.BigEndian, v) }

	// 1. Shadow parity cases against Go canvasdither.Shadow.
	type shadowCase struct {
		name  string
		mask  *image.Alpha
		sigma float64
		color driver.Color
		clip  image.Rectangle
	}
	makeBox := func(bounds, ink image.Rectangle, v byte) *image.Alpha {
		m := image.NewAlpha(bounds)
		for y := ink.Min.Y; y < ink.Max.Y; y++ {
			for x := ink.Min.X; x < ink.Max.X; x++ {
				m.Pix[m.PixOffset(x, y)] = v
			}
		}
		return m
	}
	shadowCases := []shadowCase{
		{"sigma 0 opaque", makeBox(image.Rect(0, 0, 32, 32), image.Rect(4, 4, 24, 24), 255), 0, driver.RGB(0x123456), image.Rect(0, 0, 32, 32)},
		{"black faint blur", makeBox(image.Rect(-10, -5, 90, 85), image.Rect(20, 20, 60, 50), 255), 8.5, driver.RGBA(0x000000, 0.08), image.Rect(0, 0, 80, 80)},
		{"gray clipped", makeBox(image.Rect(0, 0, 100, 100), image.Rect(25, 25, 75, 75), 200), 6.0, driver.RGBA(0x505050, 0.35), image.Rect(13, 17, 61, 59)},
		{"colored wide", makeBox(image.Rect(-20, -20, 140, 120), image.Rect(30, 30, 80, 70), 220), 17.3, driver.RGBA(0x1e1b4b, 0.12), image.Rect(5, 11, 113, 97)},
		{"empty mask", makeBox(image.Rect(0, 0, 20, 20), image.Rectangle{}, 0), 5.0, driver.RGBA(0x000000, 0.5), image.Rect(0, 0, 20, 20)},
	}
	writeInt(int32(len(shadowCases)))
	for _, sc := range shadowCases {
		b := sc.mask.Rect
		writeInt(int32(b.Min.X))
		writeInt(int32(b.Min.Y))
		writeInt(int32(b.Dx()))
		writeInt(int32(b.Dy()))
		input.Write(sc.mask.Pix)
		writeDouble(sc.sigma)
		writeInt(colorToARGB(sc.color))
		writeInt(int32(sc.clip.Min.X))
		writeInt(int32(sc.clip.Min.Y))
		writeInt(int32(sc.clip.Max.X))
		writeInt(int32(sc.clip.Max.Y))
	}

	// 2. Gradient parity cases against Go canvasdither.Gradient.
	stops := []driver.GradientStop{
		{Offset: 0.1, Color: driver.RGBA(0x3366ff, 0.8)},
		{Offset: 0.5, Color: driver.RGB(0x18181b)},
		{Offset: 0.5, Color: driver.RGB(0xffffff)},
		{Offset: 0.9, Color: driver.RGBA(0xff0000, 0.05)},
	}
	opaqueStops := []driver.GradientStop{
		{Offset: 0, Color: driver.RGB(0x18181b)},
		{Offset: 1, Color: driver.RGB(0x27272a)},
	}
	turned := driver.CanvasLinear(0, 0, 1, 0, stops...)
	turned.Transform = [6]float32{0, 60, -40, 0, 15, 25}
	withSpread := func(g *driver.CanvasGradient, s driver.GradientSpread) *driver.CanvasGradient {
		g.Spread = s
		return g
	}
	type gradCase struct {
		name  string
		g     *driver.CanvasGradient
		m     [6]float64
		alpha float64
		rect  image.Rectangle
	}
	gradCases := []gradCase{
		{"opaque linear", driver.CanvasLinear(0, 0, 80, 10, opaqueStops...), [6]float64{1, 0, 0, 1, 0, 0}, 1.0, image.Rect(5, 3, 69, 27)},
		{"translucent linear", driver.CanvasLinear(10, 5, 70, 35, stops...), [6]float64{0.5, 0, 0, 0.5, 7, -3}, 0.7, image.Rect(3, 5, 59, 41)},
		{"repeat linear", withSpread(driver.CanvasLinear(20, 5, 40, 5, stops...), driver.SpreadRepeat), [6]float64{1, 0, 0, 1, 0, 0}, 0.8, image.Rect(0, 0, 48, 24)},
		{"reflect linear", withSpread(driver.CanvasLinear(20, 5, 40, 5, stops...), driver.SpreadReflect), [6]float64{1, 0, 0, 1, 0, 0}, 0.8, image.Rect(0, 0, 48, 24)},
		{"concentric radial", driver.CanvasRadial(40, 30, 5, 40, 30, 50, stops...), [6]float64{1, 0, 0, 1, 0, 0}, 0.9, image.Rect(7, 9, 73, 55)},
		{"two-circle radial", driver.CanvasRadial(30, 25, 4, 45, 35, 50, stops...), [6]float64{1, 0, 0, 1, 0, 0}, 0.6, image.Rect(5, 5, 75, 55)},
		{"conic", driver.CanvasConic(1, 40, 30, stops...), [6]float64{1, 0, 0, 1, 0, 0}, 0.75, image.Rect(11, 7, 67, 49)},
		{"turned", turned, [6]float64{0.5, 0, 0, 0.5, 3, -2}, 0.85, image.Rect(0, 0, 48, 40)},
	}
	writeInt(int32(len(gradCases)))
	for _, gc := range gradCases {
		kind := int32(0)
		if gc.g.Conic {
			kind = 2
		} else if gc.g.Radial {
			kind = 1
		}
		writeInt(kind)
		writeFloat(gc.g.X1)
		writeFloat(gc.g.Y1)
		writeFloat(gc.g.R1)
		writeFloat(gc.g.X2)
		writeFloat(gc.g.Y2)
		writeFloat(gc.g.R2)
		writeFloat(gc.g.Angle)
		for _, v := range gc.g.Transform {
			writeFloat(v)
		}
		writeInt(int32(gc.g.Spread))
		writeInt(int32(len(gc.g.Stops)))
		for _, st := range gc.g.Stops {
			writeFloat(st.Offset)
			writeInt(colorToARGB(st.Color))
		}
		for _, v := range gc.m {
			writeDouble(v)
		}
		writeDouble(gc.alpha)
		writeInt(int32(gc.rect.Min.X))
		writeInt(int32(gc.rect.Min.Y))
		writeInt(int32(gc.rect.Dx()))
		writeInt(int32(gc.rect.Dy()))
	}

	// 3. CanvasNode.Player playback scenario:
	//    (0) opaque linear gradient, SetDither(true) -> native LinearGradient with Paint.isDither() == true
	//    (1) opaque conic gradient, SetDither(true) -> BitmapShader with Paint.isDither() == false
	//    (2) translucent linear gradient, SetDither(true) -> BitmapShader with Paint.isDither() == false
	//    (3) solid fill with shadow, SetDither(true) -> drawBitmap (shadow) + drawPath (no shadowLayer)
	//    (4) stroke with shadow, SetDither(true) -> drawBitmap (shadow) + drawPath (no shadowLayer)
	//    (5) opaque linear gradient after Restore (dither back to false) -> native LinearGradient with Paint.isDither() == false
	opaqueGrad := driver.CanvasLinear(0, 0, 100, 0, opaqueStops...)
	opaqueConic := driver.CanvasConic(1, 50, 20, opaqueStops...)
	translucentGrad := driver.CanvasLinear(0, 0, 100, 0,
		driver.GradientStop{Color: driver.RGBA(0x000000, 0.08)},
		driver.GradientStop{Offset: 1, Color: driver.RGBA(0x000000, 0.01)})
	playDrawing := driver.NewDrawing(nil).
		Save().
		SetDither(true).
		SetFillGradient(opaqueGrad).FillRect(0, 0, 100, 40).
		SetFillGradient(opaqueConic).FillRect(0, 0, 100, 40).
		SetFillGradient(translucentGrad).FillRect(0, 40, 100, 40).
		SetFillColor(driver.RGB(0x3366cc)).SetShadow(driver.RGBA(0x1e1b4b, 0.1), 10, 4, 16).FillRect(20, 20, 40, 40).
		SetStrokeColor(driver.RGB(0x3366cc)).SetLineWidth(6).BeginPath().MoveTo(20, 90).LineTo(80, 90).Stroke().
		Restore().
		SetFillGradient(opaqueGrad).FillRect(0, 0, 100, 20)
	playOps, _ := ditherOps(playDrawing, true)
	writeInt(int32(len(playOps)))
	input.Write(playOps)

	// 4. CanvasSplit + CanvasDamage with DRAW_DITHER in static prefix and animated suffix.
	splitDrawing := driver.NewDrawing(nil).
		SetDither(true).
		SetFillGradient(opaqueGrad).FillRect(0, 0, 100, 40).
		SetFillGradient(opaqueGrad).BeginPath().Rect(10, 50, 20, 20).Bind(driver.ArgX, splitTestNode(1)).Fill()
	a := driver.NewAnimator(nil)
	a.Apply([]driver.AnimationOp{{Kind: driver.AnimCreateValue, Node: 1, Value: 10}})
	a.BindCanvas(1, splitDrawing.Slots)
	beforeOps, splitOffsets := ditherOps(splitDrawing.WithOps(append([]driver.DrawOp(nil), a.CanvasOps(1, splitDrawing)...)), true)
	a.Apply([]driver.AnimationOp{{Kind: driver.AnimSet, Node: 1, Value: 60}})
	afterOps, _ := ditherOps(splitDrawing.WithOps(append([]driver.DrawOp(nil), a.CanvasOps(1, splitDrawing)...)), true)
	if len(splitOffsets) != 1 || len(beforeOps) != len(afterOps) {
		t.Fatalf("unexpected split ops: offsets=%v len=%d/%d", splitOffsets, len(beforeOps), len(afterOps))
	}
	writeInt(int32(len(beforeOps)))
	input.Write(beforeOps)
	input.Write(afterOps)
	writeInt(int32(splitOffsets[0]))

	java, classes := compileCanvasText(t)
	cmd := exec.CommandContext(t.Context(), java, "-Djava.awt.headless=true", "-cp", classes, "dev.oneo.nsgo.CanvasDitherCheck")
	cmd.Stdin = &input
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	outBytes, err := cmd.Output()
	if err != nil {
		t.Fatalf("CanvasDitherCheck: %v\n%s", err, &stderr)
	}
	out := bytes.NewReader(outBytes)
	readInt := func() int32 {
		var v int32
		if err := binary.Read(out, binary.BigEndian, &v); err != nil {
			t.Fatalf("readInt: %v", err)
		}
		return v
	}
	readDouble := func() float64 {
		var v float64
		if err := binary.Read(out, binary.BigEndian, &v); err != nil {
			t.Fatalf("readDouble: %v", err)
		}
		return v
	}
	readBool := func() bool {
		var v byte
		if err := binary.Read(out, binary.BigEndian, &v); err != nil {
			t.Fatalf("readBool: %v", err)
		}
		return v != 0
	}

	// Verify shadow parity byte-for-byte.
	for _, sc := range shadowCases {
		wantBGRA, wantRect := canvasdither.Shadow(sc.mask, sc.sigma, sc.color, sc.clip)
		hasRes := readInt()
		if wantRect.Empty() {
			if hasRes != 0 {
				t.Errorf("shadow %s: Java returned non-empty result, want empty", sc.name)
			}
			continue
		}
		if hasRes == 0 {
			t.Errorf("shadow %s: Java returned empty, want %v", sc.name, wantRect)
			continue
		}
		gx, gy, gw, gh := int(readInt()), int(readInt()), int(readInt()), int(readInt())
		gotRect := image.Rect(gx, gy, gx+gw, gy+gh)
		gotRGBA := make([]byte, gw*gh*4)
		if _, err := io.ReadFull(out, gotRGBA); err != nil {
			t.Fatalf("shadow %s: read rgba: %v", sc.name, err)
		}
		if gotRect != wantRect {
			t.Errorf("shadow %s: rect = %v, want %v", sc.name, gotRect, wantRect)
			continue
		}
		wantRGBA := bgraToRGBA(wantBGRA)
		if !bytes.Equal(gotRGBA, wantRGBA) {
			for i := range wantRGBA {
				if gotRGBA[i] != wantRGBA[i] {
					t.Errorf("shadow %s: first byte mismatch at %d (px %d ch %d): got %d, want %d",
						sc.name, i, i/4, i%4, gotRGBA[i], wantRGBA[i])
					break
				}
			}
		}
	}

	// Verify gradient parity byte-for-byte.
	for _, gc := range gradCases {
		wantGrad := canvasdither.NewGradient(gc.g, gc.m, gc.alpha)
		gotLen := int(readInt())
		if wantGrad == nil {
			if gotLen != 0 {
				t.Errorf("gradient %s: Java returned %d bytes, want nil", gc.name, gotLen)
			}
			continue
		}
		gotRGBA := make([]byte, gotLen)
		if _, err := io.ReadFull(out, gotRGBA); err != nil {
			t.Fatalf("gradient %s: read rgba: %v", gc.name, err)
		}
		wantBGRA := make([]byte, gc.rect.Dx()*gc.rect.Dy()*4)
		wantGrad.Draw(wantBGRA, gc.rect.Dx()*4, gc.rect)
		wantRGBA := bgraToRGBA(wantBGRA)
		if !bytes.Equal(gotRGBA, wantRGBA) {
			for i := range wantRGBA {
				if gotRGBA[i] != wantRGBA[i] {
					px := i / 4
					t.Errorf("gradient %s: first byte mismatch at (%d,%d) ch %d: got %d, want %d",
						gc.name, gc.rect.Min.X+px%gc.rect.Dx(), gc.rect.Min.Y+px/gc.rect.Dx(), i%4, gotRGBA[i], wantRGBA[i])
					break
				}
			}
		}
	}

	// Verify CanvasNode.Player draw dispatch.
	drawCount := int(readInt())
	gotDraws := make([]string, drawCount)
	for i := range drawCount {
		n := int(readInt())
		buf := make([]byte, n)
		if _, err := io.ReadFull(out, buf); err != nil {
			t.Fatalf("read draw %d: %v", i, err)
		}
		gotDraws[i] = string(buf)
	}
	wantDraws := []string{
		"path:d1:s0:linear", // opaque linear gradient under SetDither(true): Paint.setDither(true)
		"path:d0:s0:bitmap", // opaque conic gradient under SetDither(true): BitmapShader
		"path:d0:s0:bitmap", // translucent gradient under SetDither(true): BitmapShader
		"bitmap:d0:s0:none", // dithered fill shadow bitmap
		"path:d1:s0:none",   // fill foreground with no setShadowLayer
		"bitmap:d0:s0:none", // dithered stroke shadow bitmap
		"path:d1:s0:none",   // stroke foreground with no setShadowLayer
		"path:d0:s0:linear", // opaque gradient after Restore: Paint.setDither(false)
	}
	if !slices.Equal(gotDraws, wantDraws) {
		t.Errorf("CanvasNode draws:\ngot  %v\nwant %v", gotDraws, wantDraws)
	}

	// Verify CanvasSplit + CanvasDamage with DRAW_DITHER.
	splitAt := int(readInt())
	if splitAt <= 0 {
		t.Errorf("CanvasSplit.analyze with DRAW_DITHER returned split=%d, want > 0", splitAt)
	}
	bounded := readBool()
	empty := readBool()
	x0, y0, x1, y1 := readDouble(), readDouble(), readDouble(), readDouble()
	if !bounded || empty || x0 != 10 || y0 != 50 || x1 != 80 || y1 != 70 {
		t.Errorf("CanvasDamage with DRAW_DITHER = (bounded=%v empty=%v [%v,%v,%v,%v]), want (true, false, [10,50,80,70])",
			bounded, empty, x0, y0, x1, y1)
	}
	suffixDithered := readBool()
	if !suffixDithered {
		t.Errorf("CanvasNode.Player.playSuffix lost State.dither across split boundary")
	}
}
