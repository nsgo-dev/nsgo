package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
)

func TestNoBackup(t *testing.T) {
	key := testAPKKey(t)
	// Framework IDs from android.R.attr, kept here so the test does not trust the writer's table.
	const allowBackupID, rulesAttrID, gameResourceAttrID = 0x01010280, 0x0101063e, 0x01010025
	const rulesPath = "res/xml/nsgo_data_extraction_rules.xml"
	domains := []string{"root", "file", "database", "sharedpref", "external", "device_root", "device_file", "device_database", "device_sharedpref"}
	for _, format := range []struct {
		name, module, manifest, table string
		write                         func(io.Writer, []byte, Manifest, []File, *Key) error
	}{
		{"apk", "", "AndroidManifest.xml", "resources.arsc", Write},
		{"bundle", "base/", "base/manifest/AndroidManifest.xml", "base/resources.pb", WriteBundle},
	} {
		for _, tc := range []struct {
			name      string
			noBackup  bool
			targetSDK int
			rules     bool
		}{
			{name: "default"},
			{name: "off", noBackup: true, rules: true},
			{name: "off targeting 31", noBackup: true, targetSDK: 31, rules: true},
			{name: "off targeting 30", noBackup: true, targetSDK: 30},
		} {
			t.Run(format.name+"/"+tc.name, func(t *testing.T) {
				// A network policy and a game config come before the rules among the XML resources, after the icon.
				m := Manifest{Package: "dev.nsgo.test.backup", Label: "Backup", VersionCode: 1, Icon: []byte("PNG"),
					LoopbackCleartext: true, Game: true, NoBackup: tc.noBackup, TargetSDK: tc.targetSDK}
				const networkID = 0x7f020000
				const rulesID = networkID + 2
				var buf bytes.Buffer
				if err := format.write(&buf, androidruntime.Manifest, m, nil, key); err != nil {
					t.Fatal(err)
				}
				archive, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
				if err != nil {
					t.Fatal(err)
				}
				read := func(name string) []byte {
					t.Helper()
					f, err := archive.Open(name)
					if err != nil {
						t.Fatal(err)
					}
					defer f.Close()
					data, err := io.ReadAll(f)
					if err != nil {
						t.Fatal(err)
					}
					return data
				}
				hasRules := slices.ContainsFunc(archive.File, func(f *zip.File) bool { return f.Name == format.module+rulesPath })
				if hasRules != tc.rules {
					t.Fatalf("package has %s: %t, want %t", rulesPath, hasRules, tc.rules)
				}
				manifest, table := read(format.manifest), read(format.table)
				if strings.Contains(string(table), rulesPath) != tc.rules {
					t.Fatalf("table names %s: %t, want %t", rulesPath, !tc.rules, tc.rules)
				}

				if format.name == "bundle" {
					typedFalse := pbBytes(nil, 7, pbVarint(nil, 8, 0))
					if got := bytes.Contains(manifest, pbBytes(pbVarint(nil, 5, allowBackupID), 6, typedFalse)); got != tc.noBackup {
						t.Errorf("bundle manifest has typed allowBackup=false: %t, want %t", got, tc.noBackup)
					}
					ref := func(id uint32) []byte { return pbBytes(nil, 1, pbVarint(nil, 2, uint64(id))) }
					if got := bytes.Contains(manifest, pbBytes(pbVarint(nil, 5, rulesAttrID), 6, ref(rulesID))); got != tc.rules {
						t.Errorf("bundle manifest references the rules at %#x: %t, want %t", rulesID, got, tc.rules)
					}
					if !bytes.Contains(manifest, pbBytes(pbVarint(nil, 5, gameResourceAttrID), 6, ref(networkID+1))) {
						t.Error("bundle game config moved")
					}
					if !tc.rules {
						return
					}
					rules := read(format.module + rulesPath)
					for _, name := range []string{"data-extraction-rules", "cloud-backup", "device-transfer"} {
						if !bytes.Contains(rules, pbString(nil, 3, name)) {
							t.Errorf("bundle rules lack <%s>", name)
						}
					}
					for _, domain := range domains {
						if !bytes.Contains(rules, pbString(pbString(nil, 2, "domain"), 3, domain)) {
							t.Errorf("bundle rules lack the %s domain", domain)
						}
					}
					return
				}

				doc := decodeXML(t, manifest)
				app := doc.root.child(t, "application")
				attrByID := func(id uint32) (xmlAttribute, bool) {
					for _, a := range app.attrs {
						if a.id == id {
							return a, true
						}
					}
					return xmlAttribute{}, false
				}
				allow, ok := attrByID(allowBackupID)
				if ok != tc.noBackup {
					t.Fatalf("manifest has android:allowBackup: %t, want %t", ok, tc.noBackup)
				}
				if ok && (allow.kind != typeBool || allow.data != 0) {
					t.Errorf("android:allowBackup = %+v, want false", allow)
				}
				rulesAttr, ok := attrByID(rulesAttrID)
				if ok != tc.rules {
					t.Fatalf("manifest has android:dataExtractionRules: %t, want %t", ok, tc.rules)
				}
				if app.value(t, "networkSecurityConfig") != networkID || app.child(t, "meta-data").value(t, "resource") != networkID+1 {
					t.Error("network policy or game config moved")
				}
				if !tc.rules {
					return
				}
				if rulesAttr.kind != typeReference || rulesAttr.data != rulesID {
					t.Errorf("android:dataExtractionRules = %+v, want reference to %#x", rulesAttr, rulesID)
				}
				root := decodeXML(t, read(rulesPath)).root
				if root.name != "data-extraction-rules" || len(root.kids) != 2 {
					t.Fatalf("rules root = %s with %d children", root.name, len(root.kids))
				}
				for i, section := range []string{"cloud-backup", "device-transfer"} {
					s := root.kids[i]
					if s.name != section {
						t.Fatalf("section %d = %s, want %s", i, s.name, section)
					}
					var got []string
					for _, exclude := range s.kids {
						if exclude.name != "exclude" || exclude.plain(t, "path") != "." {
							t.Fatalf("%s: %+v does not exclude a whole domain", section, exclude)
						}
						got = append(got, exclude.plain(t, "domain"))
					}
					if !slices.Equal(got, domains) {
						t.Errorf("%s excludes %v, want %v", section, got, domains)
					}
				}
			})
		}
	}
}
