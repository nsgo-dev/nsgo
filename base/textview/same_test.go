package textview

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// The typed comparisons replace reflect.DeepEqual, so a field they leave out would keep a view from following its change.
func TestSameComparesEveryField(t *testing.T) {
	blocks := []Block{Paragraph{}, Heading{}, Blockquote{}, List{}, CodeBlock{}, Table{}, Details{}, Math{}, Custom{}}
	for _, b := range blocks {
		checkFields(t, b, func(a, b any) bool { return sameBlock(a.(Block), b.(Block)) })
	}
	inlines := []Inline{Text{}, Code{}, Strong{}, Emphasis{}, Strikethrough{}, Underline{}, Mark{}, Span{}, Spoiler{}, Superscript{}, Subscript{}, Small{},
		Keyboard{}, Math{}, Link{}, Image{}, FootnoteReference{}, Custom{}}
	for _, in := range inlines {
		checkFields(t, in, func(a, b any) bool { return sameInline(a.(Inline), b.(Inline)) })
	}
	checkFields(t, ListItem{}, func(a, b any) bool { return sameListItem(a.(ListItem), b.(ListItem)) })
	checkFields(t, TableCell{}, func(a, b any) bool { return sameTableCell(a.(TableCell), b.(TableCell)) })
	checkFields(t, Footnote{}, func(a, b any) bool { return sameFootnotes([]Footnote{a.(Footnote)}, []Footnote{b.(Footnote)}) })
	checkFields(t, Heading{}, func(a, b any) bool { return sameHeadings([]Heading{a.(Heading)}, []Heading{b.(Heading)}) })
	checkFields(t, Document{}, func(a, b any) bool { return sameDocument(a.(Document), b.(Document)) })
}

// checkFields changes each field of zero in turn and wants same to notice.
func checkFields(t *testing.T, zero any, same func(a, b any) bool) {
	t.Helper()
	typ := reflect.TypeOf(zero)
	if !same(zero, zero) {
		t.Errorf("%v differs from itself", typ)
	}
	for i := range typ.NumField() {
		v := reflect.New(typ).Elem()
		if !fill(v.Field(i)) {
			t.Errorf("%v.%s: no sample value for %v", typ, typ.Field(i).Name, typ.Field(i).Type)
			continue
		}
		if same(zero, v.Interface()) {
			t.Errorf("%v.%s is not compared", typ, typ.Field(i).Name)
		}
	}
}

// fill gives v a value other than its zero.
func fill(v reflect.Value) bool {
	if !v.CanSet() {
		return false
	}
	if v.Type() == reflect.TypeFor[core.Length]() {
		v.Set(reflect.ValueOf(core.Pt(7)))
		return true
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(7)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(7)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(7)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		if e := v.Index(0); e.Kind() != reflect.Interface && e.Kind() != reflect.Slice && e.Kind() != reflect.Struct {
			return fill(e)
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf("v"))
	case reflect.Interface:
		v.Set(reflect.ValueOf("x"))
	case reflect.Struct:
		return v.NumField() > 0 && fill(v.Field(0))
	default:
		return false
	}
	return true
}
