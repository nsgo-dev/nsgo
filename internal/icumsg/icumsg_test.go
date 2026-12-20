package icumsg

import (
	"strings"
	"testing"
)

func TestParseAndCheckUse(t *testing.T) {
	parts, err := Parse("{count, plural, =0 {none} one {# file for {name}} other {# files for {name}}}")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	order, uses := Args(parts)
	if len(order) != 2 || order[0] != "count" || order[1] != "name" {
		t.Fatalf("order = %v, want [count name]", order)
	}
	if err := CheckUse("count", "int", uses["count"]); err != nil {
		t.Errorf("CheckUse(count, int) = %v, want nil", err)
	}
	if err := CheckUse("name", "string", uses["name"]); err != nil {
		t.Errorf("CheckUse(name, string) = %v, want nil", err)
	}
	if err := CheckUse("count", "string", uses["count"]); err == nil || !strings.Contains(err.Error(), "cannot count") {
		t.Errorf("CheckUse(count, string) = %v, want cannot count error", err)
	}
	if err := CheckUse("name", "time.Time", UseDate); err != nil {
		t.Errorf("CheckUse(name, time.Time, UseDate) = %v, want nil", err)
	}
	if err := CheckUse("name", "string", UseDate); err == nil {
		t.Errorf("CheckUse(name, string, UseDate) = nil, want error")
	}
	if err := CheckUse("name", "int", UseSelect); err == nil {
		t.Errorf("CheckUse(name, int, UseSelect) = nil, want error")
	}
}

func TestConstantText(t *testing.T) {
	parts, err := Parse("Hello ''world'' '{literal}'")
	if err != nil {
		t.Fatal(err)
	}
	s, ok := ConstantText(parts)
	if !ok || s != "Hello 'world' {literal}" {
		t.Fatalf("ConstantText = (%q, %v), want (%q, true)", s, ok, "Hello 'world' {literal}")
	}
	parts, err = Parse("Hello, {name}!")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ConstantText(parts); ok {
		t.Fatal("ConstantText returned ok=true for parameterized message")
	}
}

func TestArgsPercentSkeleton(t *testing.T) {
	for _, tc := range []struct {
		msg         string
		wantPercent bool
	}{
		{"{rate, number, percent}", true},
		{"{rate, number, ::percent}", true},
		{"{rate, number, ::percent .0}", true},
		{"{rate, number, ::percent group-off .00}", true},
		{"{rate, number, ::.00}", false},
		{"{rate, number, ::integer}", false},
		{"{rate, number, ::group-off .0#}", false},
		{"{rate, number, ::sign-always .00}", false},
		{"{rate, number, ::sign-except-zero @@@}", false},
		{"{rate, number, ::sign-never @@#}", false},
		{"{rate, number, ::sign-auto @@+}", false},
		{"{rate, number, ::percent sign-always}", true},
	} {
		parts, err := Parse(tc.msg)
		if err != nil {
			t.Fatalf("Parse(%q) failed: %v", tc.msg, err)
		}
		_, uses := Args(parts)
		got := uses["rate"]
		if got&UseNumber == 0 {
			t.Errorf("%q: missing UseNumber in %v", tc.msg, got)
		}
		if (got&UsePercent != 0) != tc.wantPercent {
			t.Errorf("%q: UsePercent = %v, want %v (uses=%v)", tc.msg, got&UsePercent != 0, tc.wantPercent, got)
		}
	}
	for _, bad := range []string{
		"{n, number, ::#@}",
		"{n, number, ::@@+#}",
		"{n, number, ::@@@@@@@@@@@@@@@@@@@@@@}",
		"{n, number, ::sign-unknown}",
	} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", bad)
		}
	}
}
