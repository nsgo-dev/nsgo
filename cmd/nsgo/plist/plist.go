// Package plist reads property lists, XML and binary, and writes XML ones, the format of Apple bundles' Info.plist, entitlements and resource seals.
package plist

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Decode reads an XML or binary property list into Go values: maps,
// slices, strings, dates' included, bools, int64s, float64s and []byte
// for data.
func Decode(data []byte) (any, error) {
	if bytes.HasPrefix(data, []byte(binaryMagic)) {
		return decodeBinary(data)
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	var value func(start xml.StartElement) (any, error)
	text := func() (string, error) {
		var b strings.Builder
		for {
			t, err := d.Token()
			if err != nil {
				return "", err
			}
			switch t := t.(type) {
			case xml.CharData:
				b.Write(t)
			case xml.EndElement:
				return b.String(), nil
			}
		}
	}
	next := func() (xml.StartElement, bool, error) {
		for {
			t, err := d.Token()
			if err != nil {
				return xml.StartElement{}, false, err
			}
			switch t := t.(type) {
			case xml.StartElement:
				return t, true, nil
			case xml.EndElement:
				return xml.StartElement{}, false, nil
			}
		}
	}
	value = func(start xml.StartElement) (any, error) {
		switch start.Name.Local {
		case "dict":
			m := map[string]any{}
			for {
				_, ok, err := next()
				if err != nil || !ok {
					return m, err
				}
				key, err := text()
				if err != nil {
					return nil, err
				}
				v, _, err := next()
				if err != nil {
					return nil, err
				}
				if m[key], err = value(v); err != nil {
					return nil, err
				}
			}
		case "array":
			var a []any
			for {
				e, ok, err := next()
				if err != nil || !ok {
					return a, err
				}
				v, err := value(e)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
		case "true", "false":
			_, err := text()
			return start.Name.Local == "true", err
		case "integer":
			s, err := text()
			if err != nil {
				return nil, err
			}
			return strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		case "real":
			s, err := text()
			if err != nil {
				return nil, err
			}
			return strconv.ParseFloat(strings.TrimSpace(s), 64)
		case "data":
			s, err := text()
			if err != nil {
				return nil, err
			}
			return base64.StdEncoding.DecodeString(strings.Join(strings.Fields(s), ""))
		default: // string, date
			return text()
		}
	}
	for {
		start, ok, err := next()
		if err != nil {
			if err == io.EOF {
				return nil, errors.New("an empty property list")
			}
			return nil, err
		}
		if ok && start.Name.Local != "plist" {
			return value(start)
		}
	}
}

// Encode writes v, as Decode reads it, as an XML property list.
func Encode(v any) []byte {
	var b bytes.Buffer
	b.WriteString(xml.Header + `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n<plist version=\"1.0\">\n")
	esc := func(s string) string {
		var e bytes.Buffer
		xml.EscapeText(&e, []byte(s))
		return e.String()
	}
	var write func(v any, indent string)
	write = func(v any, indent string) {
		switch v := v.(type) {
		case map[string]any:
			keys := slices.Sorted(maps.Keys(v))
			b.WriteString(indent + "<dict>\n")
			for _, k := range keys {
				b.WriteString(indent + "\t<key>" + esc(k) + "</key>\n")
				write(v[k], indent+"\t")
			}
			b.WriteString(indent + "</dict>\n")
		case []any:
			b.WriteString(indent + "<array>\n")
			for _, e := range v {
				write(e, indent+"\t")
			}
			b.WriteString(indent + "</array>\n")
		case []string:
			b.WriteString(indent + "<array>\n")
			for _, e := range v {
				write(e, indent+"\t")
			}
			b.WriteString(indent + "</array>\n")
		case bool:
			if v {
				b.WriteString(indent + "<true/>\n")
			} else {
				b.WriteString(indent + "<false/>\n")
			}
		case int:
			fmt.Fprintf(&b, "%s<integer>%d</integer>\n", indent, v)
		case int64:
			fmt.Fprintf(&b, "%s<integer>%d</integer>\n", indent, v)
		case float64:
			fmt.Fprintf(&b, "%s<real>%v</real>\n", indent, v)
		case []byte:
			fmt.Fprintf(&b, "%s<data>%s</data>\n", indent, base64.StdEncoding.EncodeToString(v))
		case string:
			b.WriteString(indent + "<string>" + esc(v) + "</string>\n")
		}
	}
	write(v, "")
	b.WriteString("</plist>\n")
	return b.Bytes()
}
