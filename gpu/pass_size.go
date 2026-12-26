package gpu

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// maxPassSizes bounds how many passes a device remembers. An app that keeps making new targets starts over once it is reached.
const maxPassSizes = 256

// passKey tells a render pass from the others of a frame: its place in the encoder and what it draws to.
type passKey struct {
	index, layer, mip uint32
	color, depth      driver.GPUID
}

func passKeyOf(e *Encoder, colors []driver.GPUColorAttachment, depth *driver.GPUDepthStencilAttachment) passKey {
	var k passKey
	if e != nil {
		k.index = uint32(len(e.passes))
	}
	if len(colors) > 0 {
		k.color, k.layer, k.mip = colors[0].Texture, colors[0].ArrayLayer, colors[0].MipLevel
	}
	if depth != nil {
		k.depth = depth.Texture
	}
	return k
}

// passSizes remembers how many commands each render pass recorded last. A frame mostly records what the frame before did, and a command list that grows by appending leaves several times its size behind as garbage, every frame. The lists cannot be used again themselves, as the backend reads them after the frame. The zero value is ready to use.
type passSizes struct {
	mu   sync.Mutex
	last map[passKey]int
}

// commands returns an empty command list with room for what the pass recorded last and a few more, and nil for a pass that is new or was empty.
func (s *passSizes) commands(k passKey) []driver.GPUCommand {
	s.mu.Lock()
	n := s.last[k]
	s.mu.Unlock()
	if n == 0 {
		return nil
	}
	return make([]driver.GPUCommand, 0, n+n/8)
}

func (s *passSizes) note(k passKey, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, known := s.last[k]; s.last == nil || !known && len(s.last) >= maxPassSizes {
		s.last = map[passKey]int{}
	}
	s.last[k] = n
}
