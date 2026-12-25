package driver

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"weak"
)

// dataSpan is where an ImageSource's Data is.
type dataSpan struct {
	at uintptr
	n  int
}

// dataKey is the key of the bytes at a dataSpan, for as long as first has the buffer that was hashed.
type dataKey struct {
	first weak.Pointer[byte]
	key   string
}

// dataKeys holds the keys of the Data buffers alive, as canvases ask for the key of each image they draw every frame and hashing a file's bytes takes milliseconds. Collected buffers drop their entries.
var dataKeys struct {
	sync.Mutex
	m map[dataSpan]*dataKey
}

// inlineDataKey returns the key of data, which is not empty, hashing each buffer once. Any goroutine may call it.
//
// An address alone does not name a buffer, since a collected one's comes back in new ones (#738): an entry counts only while its weak pointer still has data's first byte, which it no longer does once the buffer hashed is gone. The table is keyed by address rather than by the weak pointer, as making one for memory Go does not manage ends the process.
func inlineDataKey(data []byte) string {
	first := &data[0]
	span := dataSpan{reflect.ValueOf(first).Pointer(), len(data)}
	dataKeys.Lock()
	known := dataKeys.m[span]
	dataKeys.Unlock()
	if known != nil && known.first.Value() == first {
		return known.key
	}
	k := &dataKey{key: fmt.Sprintf("data:%x", Sum256(data))}
	if !onCollected(first, span, k) {
		return k.key
	}
	k.first = weak.Make(first)
	dataKeys.Lock()
	if dataKeys.m == nil {
		dataKeys.m = map[dataSpan]*dataKey{}
	}
	dataKeys.m[span] = k
	dataKeys.Unlock()
	runtime.KeepAlive(first)
	return k.key
}

// onCollected drops k from span once first's buffer is collected, never for a go:embed variable's. It reports false for memory Go does not manage, such as a mapped file, which can change hands with no notice, so its key must not be kept: AddCleanup panics for it, and nothing else tells it apart.
func onCollected(first *byte, span dataSpan, k *dataKey) (managed bool) {
	defer func() { managed = recover() == nil }()
	runtime.AddCleanup(first, func(k *dataKey) { dropDataKey(span, k) }, k)
	return true
}

// dropDataKey removes k from span, unless a new buffer there has replaced it.
func dropDataKey(span dataSpan, k *dataKey) {
	dataKeys.Lock()
	defer dataKeys.Unlock()
	if dataKeys.m[span] == k {
		delete(dataKeys.m, span)
	}
}
