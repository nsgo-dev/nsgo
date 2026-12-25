package core

import (
	"reflect"
	"testing"
)

func TestBox(t *testing.T) {
	a := Text{Content: "a"}
	b := View{Class: "b"}
	tests := []struct {
		name     string
		class    string
		children []Node
	}{
		{"empty", "gap-3 p-6", nil},
		{"one child", "gap-3 p-6", []Node{a}},
		{"children in order", "gap-3 p-6", []Node{a, b}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Box(tt.class, tt.children...)
			want := View{Class: tt.class, Children: tt.children}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Box(%q, children...) = %#v, want %#v", tt.class, got, want)
			}
		})
	}
}
