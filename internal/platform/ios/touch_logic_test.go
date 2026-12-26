package ios

import "testing"

func TestResolveTouchRoot(t *testing.T) {
	const surfaceRoot uintptr = 0x100
	const sheetRoot uintptr = 0x200

	if got := resolveTouchRoot(0, surfaceRoot); got != surfaceRoot {
		t.Fatalf("resolveTouchRoot(0, surface) = %#x, want %#x", got, surfaceRoot)
	}
	if got := resolveTouchRoot(sheetRoot, surfaceRoot); got != sheetRoot {
		t.Fatalf("resolveTouchRoot(sheet, surface) = %#x, want %#x", got, sheetRoot)
	}
}

func TestSheetSwipeBlockTransitions(t *testing.T) {
	type sheetID int
	cases := []struct {
		name        string
		prev, next  sheetID
		wantRestore bool
		wantBlock   bool
	}{
		{"idle to idle", 0, 0, false, false},
		{"idle to sheet A", 0, 1, false, true},
		{"sheet A to same sheet A", 1, 1, false, false},
		{"sheet A to sheet B", 1, 2, true, true},
		{"sheet A to idle", 1, 0, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotRestore, gotBlock := sheetSwipeBlock(tc.prev, tc.next)
			if gotRestore != tc.wantRestore || gotBlock != tc.wantBlock {
				t.Fatalf("sheetSwipeBlock(%v, %v) = (%v, %v), want (%v, %v)",
					tc.prev, tc.next, gotRestore, gotBlock, tc.wantRestore, tc.wantBlock)
			}
		})
	}
}

func TestSheetModalInPresentation(t *testing.T) {
	cases := []struct {
		noCloseOnSwipe bool
		blocked        bool
		want           bool
	}{
		{false, false, false},
		{false, true, true},
		{true, false, true},
		{true, true, true},
	}
	for _, tc := range cases {
		if got := sheetModalInPresentation(tc.noCloseOnSwipe, tc.blocked); got != tc.want {
			t.Fatalf("sheetModalInPresentation(%v, %v) = %v, want %v",
				tc.noCloseOnSwipe, tc.blocked, got, tc.want)
		}
	}
}
