package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"maps"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/project"

	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
)

// TestEncodeManifestScreenOrientation checks that android.screen_orientation lands on NsgoActivity as ActivityInfo's integer, and that an app without it keeps the runtime's activity.
func TestEncodeManifestScreenOrientation(t *testing.T) {
	encode := func(orientation string) (*xmlNode, error) {
		data, err := EncodeManifest(androidruntime.Manifest, Manifest{Package: "dev.oneo.nsgo.test", ScreenOrientation: orientation})
		if err != nil {
			return nil, err
		}
		return decodeXML(t, data).root.child(t, "application").child(t, "activity"), nil
	}
	activity, err := encode("")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range activity.attrs {
		if a.id == androidAttrs["screenOrientation"].id {
			t.Fatalf("an app without screen_orientation declares android:screenOrientation = %d", int32(a.data))
		}
	}
	for name, want := range map[string]int32{"landscape": 0, "sensorPortrait": 7, "unspecified": -1, "locked": 14} {
		activity, err := encode(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := activity.attr(t, "screenOrientation"); got.kind != typeInt || int32(got.data) != want {
			t.Errorf("%s: android:screenOrientation = %+v, want %d as an integer", name, got, want)
		}
		if got := activity.attr(t, "launchMode"); got.data != 2 {
			t.Errorf("%s: launchMode = %d, want singleTask", name, got.data)
		}
	}
	if _, err := encode("Landscape"); err == nil {
		t.Fatal("an unknown orientation encoded")
	}
}

// TestScreenOrientationsMatchProject keeps the values nsgo.yaml accepts and the ones the manifest encodes the same.
func TestScreenOrientationsMatchProject(t *testing.T) {
	got := slices.Sorted(maps.Keys(screenOrientations))
	want := slices.Sorted(slices.Values(project.AndroidScreenOrientations))
	if !slices.Equal(got, want) {
		t.Fatalf("apk encodes %v, project accepts %v", got, want)
	}
}

// TestWriteExtractsNativeLibraries checks what the runtime relies on to exec libnsgo.so from the native library directory: the manifest asks the installer to extract native libraries, and the APK keeps them compressed so it does.
func TestWriteExtractsNativeLibraries(t *testing.T) {
	var buf bytes.Buffer
	err := Write(&buf, androidruntime.Manifest, Manifest{Package: "dev.oneo.nsgo.test", Label: "Test", VersionName: "1.0.0", VersionCode: 1, MinSDK: 30, ScreenOrientation: "landscape"},
		[]File{{Name: "classes.dex", Data: []byte("dex")}, {Name: "lib/arm64-v8a/libnsgo.so", Data: bytes.Repeat([]byte("go"), 64)}}, testAPKKey(t))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var manifest []byte
	for _, f := range zr.File {
		switch f.Name {
		case "lib/arm64-v8a/libnsgo.so":
			if f.Method != zip.Deflate {
				t.Errorf("libnsgo.so is stored with method %d, want deflated", f.Method)
			}
		case "AndroidManifest.xml":
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			manifest, err = io.ReadAll(r)
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	root := decodeXML(t, manifest).root
	if got := root.child(t, "application").attr(t, "extractNativeLibs"); got.kind != typeBool || got.data == 0 {
		t.Fatalf("android:extractNativeLibs = %+v, want true", got)
	}
	if got := root.child(t, "uses-sdk").attr(t, "minSdkVersion"); got.data != 30 {
		t.Fatalf("minSdkVersion = %d, want 30", got.data)
	}
}
