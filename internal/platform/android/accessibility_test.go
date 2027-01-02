package android

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestAccessibilityRolesAndStatesOnJVM compiles and runs Protocol.java and Accessibility.java on the JVM against Go's real ItemDirection spoken words in English and Simplified Chinese, verifying all 11 NSH 0.4.0 roles, Pressed, Busy, and all AccessibilityCurrent states.
func TestAccessibilityRolesAndStatesOnJVM(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	args := []string{
		"-d", dir,
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "Accessibility.java"),
		filepath.Join("testdata", "AccessibilityCheck.java"),
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}

	var payload writer
	writeDirection(&payload, &driver.MountItem{Kind: driver.ItemDirection, Language: "en"})
	writeDirection(&payload, &driver.MountItem{Kind: driver.ItemDirection, Language: "zh-Hans"})

	cmd := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.AccessibilityCheck")
	cmd.Stdin = bytes.NewReader(payload.buf)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("AccessibilityCheck: %v\n%s", err, out)
	}
}

func TestAccessibilityCurrentCapabilityAndWireEncoding(t *testing.T) {
	testhost.RequireSource(t)
	protoBytes, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	proto := string(protoBytes)
	if m := regexp.MustCompile(`static final int CAP_ACCESSIBILITY_CURRENT = (\d+);`).FindStringSubmatch(proto); m == nil || m[1] != strconv.Itoa(capAccessibilityCurrent) {
		t.Fatalf("Protocol.java CAP_ACCESSIBILITY_CURRENT = %v, want %d", m, capAccessibilityCurrent)
	}
	for name, want := range map[string]driver.AccessibilityCurrent{
		"CURRENT_NONE":     driver.AccessibilityCurrentNone,
		"CURRENT_TRUE":     driver.AccessibilityCurrentTrue,
		"CURRENT_PAGE":     driver.AccessibilityCurrentPage,
		"CURRENT_STEP":     driver.AccessibilityCurrentStep,
		"CURRENT_LOCATION": driver.AccessibilityCurrentLocation,
		"CURRENT_DATE":     driver.AccessibilityCurrentDate,
		"CURRENT_TIME":     driver.AccessibilityCurrentTime,
	} {
		if m := regexp.MustCompile(`static final int ` + name + ` = (\d+);`).FindStringSubmatch(proto); m == nil || m[1] != strconv.Itoa(int(want)) {
			t.Errorf("Protocol.java %s = %v, want %d", name, m, want)
		}
	}
	viewBytes, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	view := string(viewBytes)
	for _, needle := range []string{
		"Protocol.CAP_ACCESSIBILITY_CURRENT",
		"n.current = in.readUnsignedByte();",
		"n.level, n.current, n.valueText, spoken",
	} {
		if !strings.Contains(view, needle) {
			t.Errorf("NsgoView.java missing %q", needle)
		}
	}

	p := driver.ViewProps{Role: driver.RoleLink, Label: "Page 2", Current: driver.AccessibilityCurrentPage}
	var legacy, capable writer
	writeViewPropsWithCurrent(&legacy, &p, true, true, true, true, true, false)
	writeViewPropsWithCurrent(&capable, &p, true, true, true, true, true, true)
	if len(capable.buf) != len(legacy.buf)+1 {
		t.Fatalf("capable ViewProps len = %d, want legacy (%d) + 1", len(capable.buf), len(legacy.buf))
	}
	if !bytes.Equal(capable.buf[:len(legacy.buf)], legacy.buf) {
		t.Fatal("capable ViewProps prefix differs from legacy encoding")
	}
	if got := capable.buf[len(legacy.buf)]; got != byte(driver.AccessibilityCurrentPage) {
		t.Fatalf("trailing Current byte = %d, want %d", got, driver.AccessibilityCurrentPage)
	}
}

func TestAccessibilityPositionCapabilityAndWireEncoding(t *testing.T) {
	testhost.RequireSource(t)
	protoBytes, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`static final int ROLE_LIST = (\d+);`).FindStringSubmatch(string(protoBytes)); m == nil || m[1] != strconv.Itoa(int(driver.RoleList)) {
		t.Fatalf("Protocol.java ROLE_LIST = %v, want %d", m, driver.RoleList)
	}
	viewBytes, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	view := string(viewBytes)
	for _, needle := range []string{
		"Protocol.FEAT_ACCESSIBILITY_POSITION",
		"n.rowIndex = Math.max(in.readInt(), 0);",
		"info.setCollectionInfo(",
		"info.setCollectionItemInfo(",
	} {
		if !strings.Contains(view, needle) {
			t.Errorf("NsgoView.java missing %q", needle)
		}
	}

	p := driver.ViewProps{
		Role:     driver.RoleRow,
		Label:    "main.go",
		Position: driver.AccessibilityPosition{RowIndex: 5, RowCount: 42, PosInSet: 2, SetSize: 7},
	}
	var legacy writer
	capable := writer{accessibilityPosition: true}
	writeViewPropsWithCurrent(&legacy, &p, true, true, true, true, true, true)
	writeViewPropsWithCurrent(&capable, &p, true, true, true, true, true, true)
	if len(capable.buf) != len(legacy.buf)+16 {
		t.Fatalf("capable ViewProps len = %d, want legacy (%d) + 16", len(capable.buf), len(legacy.buf))
	}
	if !bytes.Equal(capable.buf[:len(legacy.buf)], legacy.buf) {
		t.Fatal("capable ViewProps prefix differs from legacy encoding")
	}
	tail := capable.buf[len(legacy.buf):]
	got := [4]uint32{
		binary.BigEndian.Uint32(tail[0:4]),
		binary.BigEndian.Uint32(tail[4:8]),
		binary.BigEndian.Uint32(tail[8:12]),
		binary.BigEndian.Uint32(tail[12:16]),
	}
	if want := [4]uint32{5, 42, 2, 7}; got != want {
		t.Fatalf("encoded position = %v, want %v", got, want)
	}
}

// TestIndeterminateRangeSendsNoRange checks that a range with no current value, such as an indeterminate progress bar, reaches the runtime as no range, as TalkBack would read it as 0 percent.
func TestIndeterminateRangeSendsNoRange(t *testing.T) {
	encode := func(v driver.AccessibilityValue) []byte {
		var w writer
		writeViewPropsFull(&w, &driver.ViewProps{Role: driver.RoleProgressBar, Value: v}, true, true, true, true)
		return w.buf
	}
	zero, none := encode(driver.AccessibilityValue{Max: 1}), encode(driver.AccessibilityValue{Max: 1, NoNow: true})
	differ := 0
	for i := range min(len(zero), len(none)) {
		if zero[i] != none[i] {
			differ++
			if zero[i]&^none[i] != 1<<3 {
				t.Errorf("byte %d is %08b at 0 and %08b with no value, want only the range flag dropped", i, zero[i], none[i])
			}
		}
	}
	if len(zero) != len(none) || differ != 1 {
		t.Errorf("a range with no value differs from one at 0 in %d bytes, want its flag alone", differ)
	}
}
