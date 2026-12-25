package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBadgeSymbolName(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"bell", "bell.badge"},
		{"bell.fill", "bell.badge.fill"},
		{"envelope.open", "envelope.open.badge"},
		{"envelope.open.fill", "envelope.open.badge.fill"},
	} {
		if got := badgeSymbolName(tc.in); got != tc.want {
			t.Errorf("badgeSymbolName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestClassifyHeaderBadgeAndVoiceOverValue(t *testing.T) {
	none := driver.HeaderSymbol{Name: "bell", Label: "Inbox"}
	dot := driver.HeaderSymbol{Name: "bell", Label: "Inbox", HasBadge: true, Badge: ""}
	count := driver.HeaderSymbol{Name: "bell", Label: "Inbox", HasBadge: true, Badge: "3"}

	if classifyHeaderBadge(none) != headerBadgeNone {
		t.Error("unbadged classified wrong")
	}
	if classifyHeaderBadge(dot) != headerBadgeDot {
		t.Error("empty text badge should classify as dot")
	}
	if classifyHeaderBadge(count) != headerBadgeText {
		t.Error("non-empty text badge should classify as text")
	}

	if got := headerDotAccessibilityValue(dot, "New items"); got != "New items" {
		t.Errorf("dot accessibilityValue = %q, want %q", got, "New items")
	}
	if got := headerDotAccessibilityValue(count, "New items"); got != "" {
		t.Errorf("text badge accessibilityValue = %q, want empty (UIKit words text badges)", got)
	}
	if got := headerDotAccessibilityValue(none, "New items"); got != "" {
		t.Errorf("unbadged accessibilityValue = %q, want empty", got)
	}

	// Same count reuses UIBarButtonItem instances across badge transitions.
	if !sameHeaderSymbolButtons([]driver.HeaderSymbol{none}, []driver.HeaderSymbol{dot}) {
		t.Error("none -> dot should keep button")
	}
	if !sameHeaderSymbolButtons([]driver.HeaderSymbol{dot}, []driver.HeaderSymbol{count}) {
		t.Error("dot -> count should keep button")
	}
	if sameHeaderSymbolButtons([]driver.HeaderSymbol{none}, []driver.HeaderSymbol{none, count}) {
		t.Error("different count should rebuild buttons")
	}
}
