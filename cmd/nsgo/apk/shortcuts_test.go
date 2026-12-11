package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"

	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
)

func TestAndroidStaticShortcutsAPKAndBundle(t *testing.T) {
	key := testAPKKey(t)
	shortcuts := []Shortcut{
		{ID: "new_note", Title: "New Note", Subtitle: "Start a blank note", Link: "notes://new"},
		{ID: "search", Title: "Search", Link: "notes://search"},
	}
	for _, format := range []struct {
		name, module, manifest string
		write                  func(io.Writer, []byte, Manifest, []File, *Key) error
	}{
		{"apk", "", "AndroidManifest.xml", Write},
		{"bundle", "base/", "base/manifest/AndroidManifest.xml", WriteBundle},
	} {
		t.Run(format.name, func(t *testing.T) {
			m := Manifest{
				Package:     "com.example.notes",
				Label:       "Notes",
				VersionName: "1.0.0",
				VersionCode: 1,
				Icon:        []byte("PNG"),
				Shortcuts:   shortcuts,
			}
			var buf bytes.Buffer
			if err := format.write(&buf, androidruntime.Manifest, m, nil, key); err != nil {
				t.Fatalf("%s write: %v", format.name, err)
			}
			zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			if err != nil {
				t.Fatal(err)
			}
			openFile := func(name string) []byte {
				t.Helper()
				f, err := zr.Open(name)
				if err != nil {
					t.Fatalf("missing %s in %s: %v", name, format.name, err)
				}
				defer f.Close()
				data, err := io.ReadAll(f)
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
			manifestBytes := openFile(format.manifest)
			xmlBytes := openFile(format.module + shortcutsXMLFile)

			if format.name == "apk" {
				doc := decodeXML(t, manifestBytes)
				app := doc.root.child(t, "application")
				act := app.child(t, "activity")
				if act.value(t, "launchMode") != 2 {
					t.Errorf("NsgoActivity launchMode = %d, want 2 (singleTask)", act.value(t, "launchMode"))
				}
				var foundMeta bool
				for _, kid := range act.kids {
					if kid.name == "meta-data" && kid.string(t, "name") == shortcutsMetaName {
						foundMeta = true
						if got, want := kid.value(t, "resource"), m.shortcutsXMLResourceID(); got != want {
							t.Errorf("shortcuts meta-data resource = %#x, want %#x", got, want)
						}
					}
				}
				if !foundMeta {
					t.Fatal("manifest missing android.app.shortcuts meta-data on NsgoActivity")
				}

				scDoc := decodeXML(t, xmlBytes)
				if scDoc.root.name != "shortcuts" || len(scDoc.root.kids) != 2 {
					t.Fatalf("shortcuts.xml root = %s with %d kids, want shortcuts with 2", scDoc.root.name, len(scDoc.root.kids))
				}
				ids := m.shortcutLabelIDs()
				first := scDoc.root.kids[0]
				if first.string(t, "shortcutId") != "new_note" {
					t.Errorf("first shortcutId = %q", first.string(t, "shortcutId"))
				}
				if first.value(t, "shortcutShortLabel") != ids[0].shortID {
					t.Errorf("first shortcutShortLabel = %#x, want %#x", first.value(t, "shortcutShortLabel"), ids[0].shortID)
				}
				if first.value(t, "shortcutLongLabel") != ids[0].longID {
					t.Errorf("first shortcutLongLabel = %#x, want %#x", first.value(t, "shortcutLongLabel"), ids[0].longID)
				}
				if first.value(t, "icon") != iconResourceID {
					t.Errorf("first icon = %#x, want %#x", first.value(t, "icon"), iconResourceID)
				}
				intent := first.child(t, "intent")
				if intent.string(t, "action") != shortcutAction || intent.string(t, "data") != "notes://new" || intent.string(t, "targetPackage") != "com.example.notes" {
					t.Errorf("intent attrs unexpected: action=%q data=%q pkg=%q", intent.string(t, "action"), intent.string(t, "data"), intent.string(t, "targetPackage"))
				}
				extra := intent.child(t, "extra")
				if extra.string(t, "name") != shortcutExtraID || extra.string(t, "value") != "new_note" {
					t.Errorf("extra attrs unexpected: name=%q value=%q", extra.string(t, "name"), extra.string(t, "value"))
				}
			} else {
				if !bytes.Contains(manifestBytes, []byte(shortcutsMetaName)) {
					t.Fatal("bundle manifest missing android.app.shortcuts")
				}
				if !bytes.Contains(xmlBytes, []byte("new_note")) || !bytes.Contains(xmlBytes, []byte("notes://new")) {
					t.Fatal("bundle shortcuts.xml missing shortcut data")
				}
			}
		})
	}
}
