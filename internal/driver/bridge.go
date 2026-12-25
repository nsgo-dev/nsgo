package driver

import "sync"

// Commands and reports drain independently: a command can cause an immediate
// report, and a report can in turn send a command.
type serviceBridge struct {
	commands, reports bridgeQueue
}

// A bridgeQueue delivers messages in order to its current handler. While one
// caller drains, other callers (including the handler) only append or change
// the handler. Setting it to nil leaves the backlog for the next connection.
type bridgeQueue struct {
	sync.Mutex
	handler  func([]byte)
	pending  [][]byte
	draining bool
	idle     *sync.Cond
}

func (q *bridgeQueue) connected() bool {
	q.Lock()
	defer q.Unlock()
	return q.handler != nil
}

func (q *bridgeQueue) set(fn func([]byte)) {
	q.Lock()
	q.handler = fn
	if fn != nil && !q.draining && len(q.pending) != 0 {
		q.drainLocked(q.popLocked())
	}
	q.Unlock()
}

func (q *bridgeQueue) push(msg []byte) {
	q.Lock()
	q.pushLocked(msg)
	q.Unlock()
}

func (q *bridgeQueue) pushLocked(msg []byte) {
	if q.handler == nil || q.draining {
		q.pending = append(q.pending, msg)
		return
	}
	if len(q.pending) != 0 {
		q.pending = append(q.pending, msg)
		q.drainLocked(q.popLocked())
		return
	}
	q.drainLocked(msg)
}

// Take the first message directly so a connected, idle bridge needs no queue.
// Check the handler again after each call in case it changed while unlocked.
func (q *bridgeQueue) drainLocked(msg []byte) {
	q.draining = true
	locked := true
	defer func() {
		if !locked {
			q.Lock()
			q.finishDrainLocked()
			q.Unlock()
		}
	}()
	for {
		fn := q.handler
		locked = false
		q.Unlock()
		fn(msg)
		q.Lock()
		locked = true
		if q.handler == nil || len(q.pending) == 0 {
			break
		}
		msg = q.popLocked()
	}
	q.finishDrainLocked()
}

func (q *bridgeQueue) finishDrainLocked() {
	q.draining = false
	if q.idle != nil {
		q.idle.Broadcast()
	}
}

func (q *bridgeQueue) waitIdleLocked() {
	if !q.draining {
		return
	}
	if q.idle == nil {
		q.idle = sync.NewCond(&q.Mutex)
	}
	for q.draining {
		q.idle.Wait()
	}
}

func (q *bridgeQueue) popLocked() []byte {
	msg := q.pending[0]
	q.pending[0] = nil
	q.pending = q.pending[1:]
	if len(q.pending) == 0 {
		q.pending = nil
	}
	return msg
}
