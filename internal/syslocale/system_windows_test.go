package syslocale

import (
	"strings"
	"testing"
)

func TestSystemReadsTheUsersLocale(t *testing.T) {
	if got := System(); got == "" || strings.Contains(got, "_") {
		t.Errorf("System = %q, want a BCP 47 tag", got)
	}
}
