package core

import (
	"strings"
	"testing"
)

func TestReplacingTwinSetTwicePanics(t *testing.T) {
	var caught string
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{Children: []Node{
			// A style and classes stack, so both halves are fine.
			View{Style: Style{Width: Pt(10)}, StyleFunc: func() Style { return Style{Height: Pt(10)} },
				Class: "p-1", ClassFunc: func() string { return "m-1" }, TestID: "stacked"},
			Catch{
				Try: func(cx *Scope) Node {
					return Text{Content: "a", ContentFunc: func() string { return "b" }}
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caught = err.Error()
					return nil
				},
			},
		}}
	})
	h.commit()
	if h.find("stacked") == nil {
		t.Fatal("a View with Style, StyleFunc, Class and ClassFunc did not mount")
	}
	if !strings.Contains(caught, "core.Text sets both Content and ContentFunc") {
		t.Fatalf("caught %q", caught)
	}
}

func TestImageAndInputConfigTwinsSetTwicePanic(t *testing.T) {
	cases := []struct {
		name string
		node func() Node
		want string
	}{
		{
			name: "Image.Still",
			node: func() Node {
				return Image{Still: true, StillFunc: func() bool { return false }}
			},
			want: "core.Image sets both Still and StillFunc",
		},
		{
			name: "Input.Masked",
			node: func() Node {
				return Input{Masked: true, MaskedFunc: func() bool { return false }}
			},
			want: "core.Input sets both Masked and MaskedFunc",
		},
		{
			name: "Input.ReturnKeyType",
			node: func() Node {
				return Input{ReturnKeyType: ReturnKeySend, ReturnKeyTypeFunc: func() ReturnKeyType { return ReturnKeyDone }}
			},
			want: "core.Input sets both ReturnKeyType and ReturnKeyTypeFunc",
		},
		{
			name: "Input.SubmitBehavior",
			node: func() Node {
				return Input{SubmitBehavior: SubmitBehaviorSubmit, SubmitBehaviorFunc: func() SubmitBehavior { return SubmitBehaviorNewline }}
			},
			want: "core.Input sets both SubmitBehavior and SubmitBehaviorFunc",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var caught string
			h := newHost(t, Size{Width: 100, Height: 100}, func(*Scope) Node {
				return Catch{
					Try: func(*Scope) Node { return tc.node() },
					Fallback: func(_ *Scope, err error, _ func()) Node {
						caught = err.Error()
						return nil
					},
				}
			})
			h.commit()
			if !strings.Contains(caught, tc.want) {
				t.Fatalf("caught %q, want substring %q", caught, tc.want)
			}
		})
	}
}
