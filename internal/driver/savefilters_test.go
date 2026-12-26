package driver

import (
	"reflect"
	"testing"
)

func TestSaveFilters(t *testing.T) {
	every := SaveFilter{Name: "All files"}
	for _, c := range []struct {
		name string
		r    SaveRequest
		want []SaveFilter
	}{
		{"no type", SaveRequest{Name: "README"}, nil},
		{"the name's extension", SaveRequest{Name: "a.ZIP"}, []SaveFilter{{"Files", []string{".zip"}}, every}},
		{"one named type", SaveRequest{Name: "a", Types: []string{".txt"}, TypesName: "Notes"}, []SaveFilter{{"Notes", []string{".txt"}}, every}},
		{"several", SaveRequest{Name: "a.png", Filters: []SaveFilter{{"PNG", []string{".png"}}, {"", []string{".jpg"}}}},
			[]SaveFilter{{"PNG", []string{".png"}}, {"Files", []string{".jpg"}}, every}},
		{"its own entry for every file", SaveRequest{Name: "a.png", Filters: []SaveFilter{{"PNG", []string{".png"}}, {"Any", nil}}},
			[]SaveFilter{{"PNG", []string{".png"}}, {"Any", nil}}},
		{"an empty entry", SaveRequest{Name: "a.png", Filters: []SaveFilter{{}}}, []SaveFilter{every}},
	} {
		if got := c.r.SaveFilters(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	r := SaveRequest{Filters: []SaveFilter{{Types: []string{".png"}}}}
	if r.SaveFilters(); r.Filters[0].Name != "" {
		t.Error("SaveFilters changed the request")
	}
}
