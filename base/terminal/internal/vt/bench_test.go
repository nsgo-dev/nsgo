package vt

import (
	"bytes"
	"strconv"
	"testing"
)

// benchScreen is a screen of colored text that fills an 80×24 terminal.
func benchScreen() []byte {
	var b bytes.Buffer
	for row := range 24 {
		b.WriteString("\x1b[" + strconv.Itoa(row+1) + ";1H")
		for col := range 8 {
			b.WriteString("\x1b[3" + strconv.Itoa(col%8) + "mcolumn " + strconv.Itoa(col) + " ")
		}
		b.WriteString("\x1b[0m")
	}
	return b.Bytes()
}

// BenchmarkWrite measures feeding the library a screen, which crosses into
// C once and back into Go for nothing.
func BenchmarkWrite(b *testing.B) {
	loadLib(b)
	term, err := NewTerminal(80, 24, Effects{})
	if err != nil {
		b.Fatal(err)
	}
	defer term.Free()
	screen := benchScreen()
	b.ReportAllocs()
	for b.Loop() {
		term.Write(screen)
	}
}

// BenchmarkRender measures updating a render state and reading every cell
// of an 80×24 screen, a crossing per row and per cell.
func BenchmarkRender(b *testing.B) {
	loadLib(b)
	term, err := NewTerminal(80, 24, Effects{})
	if err != nil {
		b.Fatal(err)
	}
	defer term.Free()
	term.Write(benchScreen())
	r, err := NewRenderState()
	if err != nil {
		b.Fatal(err)
	}
	defer r.Free()
	b.ReportAllocs()
	for b.Loop() {
		if err := r.Update(term); err != nil {
			b.Fatal(err)
		}
		r.Rows()
		for r.NextRow() {
			_ = r.RowCells()
		}
	}
}
