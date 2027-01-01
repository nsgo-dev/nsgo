package codesign

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// library is a library named name whose first section starts at 512, with a UUID after its name.
func library(name string) []byte {
	le := binary.LittleEndian
	id := le.AppendUint32(nil, 0x0d)
	length := (24 + len(name) + 8) &^ 7
	for _, v := range []uint32{uint32(length), 24, 0, 0, 0} {
		id = le.AppendUint32(id, v)
	}
	id = append(id, name...)
	id = append(id, make([]byte, length-len(id))...)
	uuid := append([]byte{0x1b, 0, 0, 0, 24, 0, 0, 0}, bytes.Repeat([]byte{7}, 16)...)
	segment := make([]byte, 72+80)
	le.PutUint32(segment, 0x19)
	le.PutUint32(segment[4:], uint32(len(segment)))
	copy(segment[8:], "__TEXT")
	le.PutUint64(segment[40:], 0)
	le.PutUint64(segment[48:], 1024)
	le.PutUint32(segment[64:], 1)
	copy(segment[72:], "__text")
	le.PutUint64(segment[72+40:], 4)
	le.PutUint32(segment[72+48:], 512)
	var out []byte
	for _, v := range []uint32{macho.Magic64, uint32(macho.CpuArm64), 0, 6, 3, uint32(len(segment) + len(id) + len(uuid)), 0, 0} {
		out = le.AppendUint32(out, v)
	}
	out = append(append(append(out, segment...), id...), uuid...)
	out = append(out, make([]byte, 1024-len(out))...)
	copy(out[512:], "code")
	return out
}

func TestSetInstallName(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib.dylib")
	for _, name := range []string{"@rpath/a.framework/a", "a", "@rpath/" + strings.Repeat("long", 20)} {
		if err := os.WriteFile(file, library("/build/liba.dylib"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := SetInstallName(file, name); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(got, library(name)) {
			t.Errorf("%s: the library differs from one linked with that name: %v", name, err)
		}
		if _, err := macho.NewFile(bytes.NewReader(got)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	before, _ := os.ReadFile(file)
	if err := SetInstallName(file, strings.Repeat("n", 600)); err == nil {
		t.Error("a name wrote over the code")
	}
	if after, _ := os.ReadFile(file); !bytes.Equal(before, after) {
		t.Error("a refused name changed the library")
	}
}
