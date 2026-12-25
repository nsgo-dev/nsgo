package msl

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// Apple's Metal compiler for AMD GPUs miscompiles a loop that continues and holds another loop that continues as well: the outer loop ends the first time the inner one does (seen on a Radeon RX 6900 XT, fast math on or off; Apple GPUs are right). So a loop that continues and holds a loop that continues runs its body in a loop of one pass, which its continue leaves and its break leaves with a flag set, the shape the WGSL front end already gives a loop with a continuing block; only the innermost loops keep their continue (#5650).

// loopFrame is how the loop being written leaves its body.
type loopFrame struct {
	// pass is whether the body runs in a loop of one pass, which a continue leaves.
	pass bool
	// brk names the flag a break sets before it leaves that pass, or is empty when the body never breaks.
	brk string
}

// loops is the stack of loops being written, innermost last.
type loops struct {
	frames []loopFrame
	seq    int
}

// enter starts a loop whose body is body, returning the lines that open and close the body inside the loop's braces at indent and how many levels deeper the body goes.
func (l *loops) enter(body *shaderir.Block, indent string) (head, tail []string, deeper int) {
	f := loopFrame{pass: continues(body) && nestedContinues(body)}
	if !f.pass {
		l.frames = append(l.frames, f)
		return nil, nil, 0
	}
	n := l.seq
	l.seq++
	if breaks(body) {
		f.brk = fmt.Sprintf("__brk%d", n)
		head = append(head, fmt.Sprintf("%sbool %s = false;", indent, f.brk))
	}
	head = append(head, fmt.Sprintf("%sfor (int __pass%d = 0; __pass%d < 1; __pass%d++) {", indent, n, n, n))
	tail = append(tail, indent+"}")
	if f.brk != "" {
		tail = append(tail, fmt.Sprintf("%sif (%s) {", indent, f.brk), indent+"\tbreak;", indent+"}")
	}
	l.frames = append(l.frames, f)
	return head, tail, 1
}

// leave ends the innermost loop.
func (l *loops) leave() {
	l.frames = l.frames[:len(l.frames)-1]
}

func (l *loops) top() loopFrame {
	if len(l.frames) == 0 {
		return loopFrame{}
	}
	return l.frames[len(l.frames)-1]
}

// continueLines continues the innermost loop.
func (l *loops) continueLines(indent string) []string {
	if l.top().pass {
		return []string{indent + "break;"}
	}
	return []string{indent + "continue;"}
}

// breakLines leaves the innermost loop.
func (l *loops) breakLines(indent string) []string {
	if f := l.top(); f.brk != "" {
		return []string{fmt.Sprintf("%s%s = true;", indent, f.brk), indent + "break;"}
	}
	return []string{indent + "break;"}
}

// continues reports whether b continues the loop it is the body of.
func continues(b *shaderir.Block) bool {
	return ownStmt(b, shaderir.Continue)
}

// breaks reports whether b leaves the loop it is the body of.
func breaks(b *shaderir.Block) bool {
	return ownStmt(b, shaderir.Break)
}

// ownStmt reports whether b holds a statement of type t outside the loops nested in it, which would belong to those loops.
func ownStmt(b *shaderir.Block, t shaderir.StmtType) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		if s.Type == t {
			return true
		}
		if s.Type == shaderir.For {
			continue
		}
		for _, sub := range s.Blocks {
			if ownStmt(sub, t) {
				return true
			}
		}
	}
	return false
}

// nestedContinues reports whether a loop nested in b, at any depth, continues.
func nestedContinues(b *shaderir.Block) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		if s.Type == shaderir.For && continues(s.Blocks[0]) {
			return true
		}
		if slices.ContainsFunc(s.Blocks, nestedContinues) {
			return true
		}
	}
	return false
}
