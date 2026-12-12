package driver

import (
	"reflect"
	"testing"
)

func TestCompositionUnderlineSegments(t *testing.T) {
	for _, c := range []struct {
		style     CompositionUnderline
		x0, x1, w float32
		want      [][3]float32
	}{
		{CompositionUnderlineSolid, 0, 10, 1, [][3]float32{{0, 10, 0}}},
		{CompositionUnderlineNone, 0, 10, 1, nil},
		{CompositionUnderlineDotted, 0, 5, 1, [][3]float32{{0, 1, 0}, {2, 3, 0}, {4, 5, 0}}},
		{CompositionUnderlineDotted, 0, 4.5, 1, [][3]float32{{0, 1, 0}, {2, 3, 0}, {4, 4.5, 0}}},
		{CompositionUnderlineDashed, 0, 8, 1, [][3]float32{{0, 3, 0}, {5, 8, 0}}},
		{CompositionUnderlineWavy, 0, 6, 2, [][3]float32{{0, 2, 0}, {4, 6, -2}}},
		{CompositionUnderlineDotted, 5, 5, 1, nil},
		{CompositionUnderlineSolid, 0, 5, 0, nil},
	} {
		if got := c.style.Segments(c.x0, c.x1, c.w); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%d.Segments(%v, %v, %v) = %v, want %v", c.style, c.x0, c.x1, c.w, got, c.want)
		}
	}
}
