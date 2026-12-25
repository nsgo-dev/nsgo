package layout

import "testing"

func TestGridTrackSizesRejectNegativeAndNonFinite(t *testing.T) {
	for _, s := range []string{
		"-100px 1fr",
		"-25% 1fr",
		"-1fr",
		"minmax(-10px, 1fr)",
		"minmax(0, -1fr)",
		"minmax(-10%, 1fr)",
		"fit-content(-10px)",
		"fit-content(-10%)",
		"repeat(2, -10px)",
		"repeat(2, -1fr)",
		"1e40px",
		"1e41%",
		"1e40fr",
		"fit-content(1e40px)",
	} {
		if _, _, err := ParseGridTemplate(s); err == nil {
			t.Errorf("ParseGridTemplate(%q) succeeded, want error", s)
		}
	}
	for _, s := range []string{
		"-10px",
		"-25%",
		"-1fr",
		"minmax(-10px, 1fr)",
		"fit-content(-10px)",
		"1e40fr",
	} {
		if _, err := ParseGridAutoTracks(s); err == nil {
			t.Errorf("ParseGridAutoTracks(%q) succeeded, want error", s)
		}
	}
	// Zero is non-negative however it is written, including -0 forms.
	if _, _, err := ParseGridTemplate("0 -0px 0% -0% -0fr fit-content(0) fit-content(-0px) fit-content(-0%)"); err != nil {
		t.Errorf("ParseGridTemplate zero forms failed: %v", err)
	}
	if _, err := ParseGridAutoTracks("0 -0px 0% -0% -0fr"); err != nil {
		t.Errorf("ParseGridAutoTracks zero forms failed: %v", err)
	}
}

func TestParseGridAutoFlowValidation(t *testing.T) {
	valid := map[string]GridAutoFlow{
		"row":          FlowRow,
		"column":       FlowColumn,
		"dense":        FlowRowDense,
		"row dense":    FlowRowDense,
		"dense row":    FlowRowDense,
		"column dense": FlowColumnDense,
		"dense column": FlowColumnDense,
	}
	for in, want := range valid {
		got, err := parseGridAutoFlow(in)
		if err != nil || got != want {
			t.Errorf("parseGridAutoFlow(%q) = (%v, %v), want (%v, nil)", in, got, err, want)
		}
	}
	for _, bad := range []string{
		"",
		"row row",
		"column column",
		"row column",
		"column row",
		"dense dense",
		"row dense dense",
		"banana",
	} {
		if got, err := parseGridAutoFlow(bad); err == nil {
			t.Errorf("parseGridAutoFlow(%q) = %v, nil; want error", bad, got)
		}
	}
}
