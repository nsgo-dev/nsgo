package pty

import (
	"io"
	"testing"
	"time"
)

// On macOS 14 a read between bursts of shell output could return EAGAIN
// and cause the terminal to hang up a live shell.
func TestDarwinIdleRead(t *testing.T) {
	p, err := Start(Options{
		Path: "/bin/sh", Args: []string{"sh", "-c", "read line; printf 'received:%s' \"$line\""},
		Env: []string{"TERM=dumb"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	type result struct {
		out []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		out, err := io.ReadAll(p)
		done <- result{out, err}
	}()
	select {
	case r := <-done:
		t.Fatalf("idle read returned %q, %v", r.out, r.err)
	case <-time.After(100 * time.Millisecond):
	}
	if _, err := p.Write([]byte("hello\r")); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.err != nil || string(r.out) != "hello\r\nreceived:hello" {
			t.Fatalf("read after idle = %q, %v", r.out, r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("read did not finish after shell exit")
	}
}
