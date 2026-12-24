package main

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
)

func (p *project) androidWidgets() ([]apk.Widget, error) {
	l, err := p.widgetLocalizations()
	if err != nil {
		return nil, err
	}
	text := func(value string) map[string]string {
		out := map[string]string{"": value}
		if resolved := l.resolve(value); resolved.key != "" {
			out[""] = l.texts[l.source][resolved.key]
			for lang, entries := range l.texts {
				out[lang] = entries[resolved.key]
			}
		}
		return out
	}
	var out []apk.Widget
	for _, w := range p.WidgetsOn("android") {
		names := map[string]string{"": w.Kind}
		if w.Name != "" {
			names = text(w.Name)
		}
		var params []apk.WidgetParameter
		for _, param := range w.Parameters {
			params = append(params, apk.WidgetParameter{Name: param.Name, Titles: text(widgetParameterTitle(param))})
		}
		out = append(out, apk.Widget{Kind: w.Kind, Names: names, Descriptions: text(w.Description), Families: widgetKindFamilies(w), Parameters: params})
	}
	return out, nil
}

// androidWidgetRuntime refuses a package whose generated factory cannot load.
// Runtime binaries are refreshed separately from Java-source pull requests.
func (p *project) androidWidgetRuntime(classes []byte) error {
	if len(p.WidgetsOn("android")) > 0 && !bytes.Contains(classes, []byte("Ldev/oneo/nsgo/NsgoComponents;")) {
		return fmt.Errorf("widgets: the bundled Android runtime predates App Widgets; update NSGo to a version with the rebuilt Android runtime")
	}
	if slices.ContainsFunc(p.WidgetsOn("android"), func(w widgetKind) bool { return len(w.Parameters) > 0 }) && !bytes.Contains(classes, []byte("Ldev/oneo/nsgo/WidgetConfigure;")) {
		return fmt.Errorf("widgets: the bundled Android runtime predates widgets with parameters; update NSGo to a version with the rebuilt Android runtime")
	}
	return nil
}

// androidLibraryWidgets is what an AAR carries of the app's widgets. With a runtime whose AppWidgets its generated providers cannot extend, it warns and carries none, as AARs did before embedded hosts got widgets, so such a build keeps working.
func (p *project) androidLibraryWidgets(classesJar []byte) (apk.LibraryWidgets, error) {
	if len(p.WidgetsOn("android")) == 0 {
		return apk.LibraryWidgets{}, nil
	}
	if err := apk.CheckWidgetRuntime(classesJar); err != nil {
		warn("widgets omitted from the AAR: %v; the bundled Android runtime predates widgets in embedded hosts, so update NSGo to a version with the rebuilt Android runtime", err)
		return apk.LibraryWidgets{}, nil
	}
	if slices.ContainsFunc(p.WidgetsOn("android"), func(w widgetKind) bool { return len(w.Parameters) > 0 }) {
		if err := apk.CheckWidgetConfigureRuntime(classesJar); err != nil {
			return apk.LibraryWidgets{}, fmt.Errorf("widgets: %v; the bundled Android runtime predates widgets with parameters, so update NSGo to a version with the rebuilt Android runtime", err)
		}
	}
	widgets, err := p.androidWidgets()
	if err != nil {
		return apk.LibraryWidgets{}, err
	}
	return apk.AARWidgets(widgets), nil
}
