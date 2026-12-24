//go:build darwin && !ios

package apple

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader"
)

// TestShaderLayerReleasesCompiledMetalPipelines verifies that real Metal
// pipelines are shared across active ShaderLayers, retained across in-flight
// draws, released once no layer draws them, and cleanly recompiled if drawn
// again later.
func TestShaderLayerReleasesCompiledMetalPipelines(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	releaseLoop := holdMainLoop()
	defer releaseLoop()

	ir1, err := shader.CompileFragment([]byte(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(1, 0, 0, 1)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	ir2, err := shader.CompileFragment([]byte(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(0, 0, 1, 1)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	p1 := &driver.ShaderProgram{IR: ir1}
	p2 := &driver.ShaderProgram{IR: ir2}

	waitReady := func(ch <-chan struct{}, label string) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(10 * time.Second):
			t.Fatalf("timed out waiting for %s to compile", label)
		}
	}

	var l1, l2, l3 *ShaderLayer
	ready1 := make(chan struct{}, 1)
	ready2 := make(chan struct{}, 1)
	readySwap := make(chan struct{}, 1)
	ready3 := make(chan struct{}, 1)

	OnMainSync(func() {
		l1 = NewShaderLayer(1)
		l2 = NewShaderLayer(1)
		l1.Resize(8, 8, 1)
		l2.Resize(8, 8, 1)
		l1.Ready = func() {
			select {
			case ready1 <- struct{}{}:
			default:
			}
		}
		l2.Ready = func() {
			select {
			case ready2 <- struct{}{}:
			default:
			}
		}
		l1.Set(&driver.Shader{Program: p1})
		l2.Set(&driver.Shader{Program: p1})
	})
	defer OnMainSync(func() {
		l1.Release()
		l2.Release()
		l3.Release()
	})

	waitReady(ready1, "l1 p1")
	waitReady(ready2, "l2 p1")

	OnMainSync(func() {
		if !l1.Drawable() || !l2.Drawable() {
			t.Fatalf("drawable l1=%v l2=%v, want true, true", l1.Drawable(), l2.Drawable())
		}
		if got := pipelines.refsOf(p1); got != 2 {
			t.Fatalf("refsOf(p1) = %d, want 2", got)
		}
		// Queue a draw on l2 and swap l1 to p2: p1 must stay alive for l2.
		l2.Draw(nil)
		l1.Ready = func() {
			select {
			case readySwap <- struct{}{}:
			default:
			}
		}
		l1.Set(&driver.Shader{Program: p2})
		if got := pipelines.refsOf(p1); got != 1 {
			t.Fatalf("after l1 swap, refsOf(p1) = %d, want 1", got)
		}
		if got := pipelines.refsOf(p2); got != 1 {
			t.Fatalf("after l1 swap, refsOf(p2) = %d, want 1", got)
		}
		// Releasing l2 while its draw may be in flight drops p1 cleanly.
		l2.Release()
		l2 = nil
		if got := pipelines.refsOf(p1); got != 0 {
			t.Fatalf("after l2 release, refsOf(p1) = %d, want 0", got)
		}
	})

	waitReady(readySwap, "l1 p2")

	OnMainSync(func() {
		if !l1.Drawable() {
			t.Fatal("l1 not drawable after swapping to p2")
		}
		l1.Draw(nil)
		l1.Release()
		l1 = nil
		if got := pipelines.refsOf(p2); got != 0 {
			t.Fatalf("after l1 release, refsOf(p2) = %d, want 0", got)
		}
		// Re-creating a layer with p1 recompiles cleanly after release.
		l3 = NewShaderLayer(1)
		l3.Resize(8, 8, 1)
		l3.Ready = func() {
			select {
			case ready3 <- struct{}{}:
			default:
			}
		}
		l3.Set(&driver.Shader{Program: p1})
	})

	waitReady(ready3, "l3 p1 recreate")

	OnMainSync(func() {
		if !l3.Drawable() || pipelines.refsOf(p1) != 1 {
			t.Fatalf("recreated l3 drawable=%v refsOf(p1)=%d, want true, 1", l3.Drawable(), pipelines.refsOf(p1))
		}
		l3.Release()
		l3 = nil
		if got := pipelines.refsOf(p1); got != 0 {
			t.Fatalf("after final release, refsOf(p1) = %d, want 0", got)
		}
	})
}
