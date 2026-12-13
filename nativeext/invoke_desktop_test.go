//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package nativeext

import (
	"bytes"
	"errors"
	"runtime"
	"testing"
)

func TestInvokeOnce(t *testing.T) {
	path, sha := buildFixtureLibrary(t)
	host := NewHost(nil, HostOptions{Scheduler: &manualScheduler{}})
	defer host.Close()
	var cb *Callback
	err := host.RegisterService("app.commands", "register", ServiceOptions{}, func(s *ServiceContext, _ ServiceRequest) ([]byte, error) {
		var err error
		_, cb, err = s.BindHandle(nil)
		return nil, err
	})
	if err != nil {
		t.Fatal(err)
	}
	ext, err := host.LoadBinary(t.Context(), path, LoadOptions{SHA256: sha})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ext.InvokeOnce("create_resource", nil, 0); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("before activation: %v", err)
	}
	if err := ext.Initialize(nil); err != nil {
		t.Fatal(err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatal(err)
	}
	if cb == nil {
		t.Fatal("missing command callback")
	}

	// This method creates the resource before trying to write its handle.
	// Count the effects even when no reply fits.
	before := len(ext.resources)
	for _, size := range []int{-1, maxInvokeBufSize + 1} {
		_, err := ext.InvokeOnce("create_resource", nil, size)
		var status *StatusError
		if !errors.As(err, &status) || status.Status != StatusInvalidArg {
			t.Errorf("output size %d: got %v, want StatusInvalidArg", size, err)
		}
	}
	if len(ext.resources) != before {
		t.Fatal("invalid size reached the extension")
	}
	if out, err := ext.InvokeOnce("create_resource", nil, 0); out != nil || !errors.Is(err, ErrBufferTooSmall) {
		t.Errorf("short receipt: got %q, %v", out, err)
	}
	if got := len(ext.resources) - before; got != 1 {
		t.Errorf("created %d resources, want one", got)
	}

	input := bytes.Repeat([]byte("a"), initialInvokeBufSize)
	for _, tc := range []struct {
		name   string
		once   func(int) ([]byte, error)
		invoke func() ([]byte, error)
		want   []byte
	}{
		{"method", func(n int) ([]byte, error) { return ext.InvokeOnce("big_response", nil, n) },
			func() ([]byte, error) { return ext.Invoke("big_response", nil) }, bytes.Repeat([]byte("X"), 10000)},
		{"callback", func(n int) ([]byte, error) { return cb.InvokeOnce(input, n) },
			func() ([]byte, error) { return cb.Invoke(input) }, append([]byte("cmd:"), input...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if out, err := tc.once(initialInvokeBufSize); out != nil || !errors.Is(err, ErrBufferTooSmall) {
				t.Errorf("short buffer: got %d bytes, %v", len(out), err)
			}
			if out, err := tc.once(len(tc.want)); err != nil || !bytes.Equal(out, tc.want) {
				t.Errorf("exact fit: got %d bytes, %v", len(out), err)
			}
			if out, err := tc.invoke(); err != nil || !bytes.Equal(out, tc.want) {
				t.Errorf("automatic retry: got %d bytes, %v", len(out), err)
			}
		})
	}
	stale := cb
	if err := ext.Deactivate(); err != nil {
		t.Fatal(err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatal(err)
	}
	if _, err := stale.InvokeOnce(nil, 4); !errors.Is(err, ErrInvalidHandle) {
		t.Errorf("released callback: %v", err)
	}
}

func TestInvokeOutputBounds(t *testing.T) {
	host := NewHost(nil, HostOptions{Scheduler: &manualScheduler{}})
	defer host.Close()
	var calls int
	grow := func(_ *runtime.Pinner, _ *cBytesV1, out *cBufferV1) uintptr {
		calls++
		out.len = out.cap + 1
		return uintptr(StatusBufferTooSmall)
	}
	size := initialInvokeBufSize
	if _, err := host.invokeWithOutput("invoke", nil, &size, grow); !errors.Is(err, ErrBufferTooSmall) || calls != 1 {
		t.Errorf("fixed buffer: %d calls, %v", calls, err)
	}
	calls = 0
	if _, err := host.invokeWithOutput("invoke", nil, nil, grow); !errors.Is(err, ErrBufferTooSmall) || calls != 2 {
		t.Errorf("automatic growth: %d calls, %v", calls, err)
	}

	// A changed capacity in the native descriptor cannot grow the Go allocation.
	_, err := host.invokeWithOutput("invoke", nil, &size, func(_ *runtime.Pinner, _ *cBytesV1, out *cBufferV1) uintptr {
		out.cap++
		out.len = out.cap
		return uintptr(StatusOK)
	})
	var status *StatusError
	if !errors.As(err, &status) || status.Status != StatusInternal {
		t.Errorf("oversized result: %v", err)
	}
}
