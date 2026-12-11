package apk

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestAARWidgets(t *testing.T) {
	if got := AARWidgets(nil); got.Receivers != "" || got.Resources != nil || got.Classes != nil || got.Symbols != nil {
		t.Fatalf("no widgets gave %+v", got)
	}
	widgets := []Widget{
		{Kind: "counter", Names: map[string]string{"": "Counter", "zh-Hans": "计数", "bad_tag": "x"}, Descriptions: map[string]string{"": `@Tom's "count" & more`}, Families: []string{"small", "medium"}},
		{Kind: "weather"},
	}
	got := AARWidgets(widgets)

	// The receivers are elements of <application>, naming the APK's components.
	var manifest struct {
		Receivers []struct {
			Name     string `xml:"name,attr"`
			Label    string `xml:"label,attr"`
			Exported string `xml:"exported,attr"`
			Actions  []struct {
				Name string `xml:"name,attr"`
			} `xml:"intent-filter>action"`
			Meta []struct {
				Name     string `xml:"name,attr"`
				Value    string `xml:"value,attr"`
				Resource string `xml:"resource,attr"`
			} `xml:"meta-data"`
		} `xml:"receiver"`
	}
	if err := xml.Unmarshal([]byte(`<application xmlns:android="http://schemas.android.com/apk/res/android">`+got.Receivers+`</application>`), &manifest); err != nil {
		t.Fatalf("receivers are no XML: %v\n%s", err, got.Receivers)
	}
	if len(manifest.Receivers) != 2 {
		t.Fatalf("receivers %+v", manifest.Receivers)
	}
	counter := manifest.Receivers[0]
	if counter.Name != widgetComponent("counter") || manifest.Receivers[1].Name != widgetComponent("weather") || counter.Label != "@string/nsgo_widget_0_name" {
		t.Fatalf("receiver %+v", counter)
	}
	meta := map[string]string{}
	for _, m := range counter.Meta {
		meta[m.Name] = m.Value + m.Resource
	}
	if meta["android.appwidget.provider"] != "@xml/nsgo_widget_0" || meta["dev.oneo.nsgo.widget.kind"] != "counter" || meta["dev.oneo.nsgo.widget.families"] != "small,medium" || meta["dev.oneo.nsgo.widget.description"] != "@string/nsgo_widget_0_description" {
		t.Fatalf("meta-data %v", meta)
	}
	if counter.Exported != "false" || len(counter.Actions) != len(widgetActions) || counter.Actions[0].Name != "android.appwidget.action.APPWIDGET_UPDATE" {
		t.Fatalf("receiver %+v", counter)
	}

	files := map[string]string{}
	for _, f := range got.Resources {
		files[f.Name] = string(f.Data)
		if err := xml.Unmarshal(f.Data, new(struct{})); err != nil {
			t.Errorf("%s is no XML: %v\n%s", f.Name, err, f.Data)
		}
	}
	for _, name := range []string{"res/xml/nsgo_widget_0.xml", "res/xml/nsgo_widget_1.xml", "res/layout/nsgo_widget.xml", "res/layout/nsgo_widget_timer.xml", "res/values/nsgo_widgets.xml", "res/values-b+zh+Hans/nsgo_widgets.xml"} {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %s in %v", name, slices.Sorted(maps.Keys(files)))
		}
	}
	if len(files) != 6 {
		t.Errorf("a tag without a configuration got a directory: %d files", len(files))
	}
	provider := files["res/xml/nsgo_widget_0.xml"]
	for _, want := range []string{`android:initialLayout="@layout/nsgo_widget"`, `android:description="@string/nsgo_widget_0_description"`, `android:resizeMode="horizontal|vertical"`, `android:widgetCategory="home_screen"`, `android:minWidth="158dp"`} {
		if !strings.Contains(provider, want) {
			t.Errorf("provider lacks %s:\n%s", want, provider)
		}
	}
	values := files["res/values/nsgo_widgets.xml"]
	for _, want := range []string{
		`<string name="nsgo_widget_0_name" formatted="false">"Counter"</string>`,
		`<string name="nsgo_widget_0_description" formatted="false">"\@Tom\'s \"count\" &amp; more"</string>`,
		`<string name="nsgo_widget_1_name" formatted="false">"weather"</string>`,
		`<string name="nsgo_widget_1_description" formatted="false">""</string>`,
	} {
		if !strings.Contains(values, want) {
			t.Errorf("strings lack %s:\n%s", want, values)
		}
	}
	if zh := files["res/values-b+zh+Hans/nsgo_widgets.xml"]; !strings.Contains(zh, `"计数"`) || strings.Contains(zh, "Counter") {
		t.Errorf("Chinese strings:\n%s", zh)
	}

	r := string(got.Symbols)
	for _, want := range []string{"int layout nsgo_widget ", "int layout nsgo_widget_timer ", "int string nsgo_widget_0_name ", "int string nsgo_widget_1_description ", "int xml nsgo_widget_0 ", "int xml nsgo_widget_1 "} {
		if !strings.Contains(r, want) {
			t.Errorf("R.txt lacks %q:\n%s", want, r)
		}
	}

	if len(got.Classes) != 2 || got.Classes[0].Name != strings.ReplaceAll(widgetComponent("counter"), ".", "/")+".class" {
		t.Fatalf("classes %v", got.Classes)
	}
}

func TestProviderClass(t *testing.T) {
	name := "dev/oneo/nsgo/widgets/Kabc"
	class := providerClass(name)
	if binary.BigEndian.Uint32(class) != 0xcafebabe || binary.BigEndian.Uint16(class[6:]) != 52 {
		t.Fatalf("header % x", class[:8])
	}
	at, err := classAccessOffset(class)
	if err != nil {
		t.Fatal(err)
	}
	// public final super, this class #2 and superclass #4, as the pool lists them.
	if got := class[at : at+6]; !bytes.Equal(got, []byte{0, 0x31, 0, 2, 0, 4}) {
		t.Fatalf("access and names % x", got)
	}
	for _, s := range []string{name, widgetBaseClass, "<init>", "()V", "Code"} {
		if !bytes.Contains(class, []byte(s)) {
			t.Errorf("class lacks %q", s)
		}
	}
	// The class ends with the constructor's code and three empty tables.
	if !bytes.HasSuffix(class, []byte{0x2a, 0xb7, 0, 8, 0xb1, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("tail % x", class[len(class)-11:])
	}
}

func TestCheckWidgetRuntime(t *testing.T) {
	jar := func(class []byte) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		if class != nil {
			f, _ := w.Create(widgetBaseClass + ".class")
			f.Write(class)
		}
		w.Close()
		return b.Bytes()
	}
	final := providerClass(widgetBaseClass)
	open := slices.Clone(final)
	at, err := classAccessOffset(open)
	if err != nil {
		t.Fatal(err)
	}
	binary.BigEndian.PutUint16(open[at:], 0x0021)
	if err := CheckWidgetRuntime(jar(open)); err != nil {
		t.Errorf("an extendable AppWidgets: %v", err)
	}
	if err := CheckWidgetRuntime(jar(final)); err == nil {
		t.Error("accepted a final AppWidgets")
	}
	if err := CheckWidgetRuntime(jar(nil)); err == nil {
		t.Error("accepted a runtime without AppWidgets")
	}
	if err := CheckWidgetRuntime(jar(open[:at])); err == nil {
		t.Error("accepted a truncated class")
	}
}

func TestAppendJar(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, _ := w.Create("a.class")
	f.Write([]byte("a"))
	w.Close()
	out, err := AppendJar(b.Bytes(), []File{{Name: "b.class", Data: []byte("b")}})
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range z.File {
		r, _ := f.Open()
		data, _ := io.ReadAll(r)
		r.Close()
		got = append(got, f.Name+"="+string(data))
	}
	if !slices.Equal(got, []string{"a.class=a", "b.class=b"}) {
		t.Fatalf("entries %v", got)
	}
}
