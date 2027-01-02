package plist

import (
	"encoding/base64"
	"reflect"
	"testing"
)

// The list Apple's plutil writes for the value below.
const appleBinary = "YnBsaXN0MDDaAQIDBAUGBwgJCgsODxAREhMUFRZUbGlzdFRkYXRhVGxlc3NUZGF0ZVR3aWRlVHRleHRSbm9RblN5ZXNUcmVhbKIMDRABXxAdYSBzdHJpbmcgb2YgbW9yZSB0aGFuIGZpZnRlZW5DeHl6E//////////+M0HHg7aSgAAAYk9gWX1TYWJjCBIAARFwCSM/+AAAAAAAAAgdIicsMTY7PkBESUxObnJ7hImNjpOUAAAAAAAAAQEAAAAAAAAAFwAAAAAAAAAAAAAAAAAAAJ0="

func TestDecodeBinary(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(appleBinary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	want := map[string]any{
		"text": "abc", "wide": "你好", "yes": true, "no": false, "n": int64(70000), "less": int64(-2), "real": 1.5,
		"data": []byte("xyz"), "date": "2026-01-02T03:04:05Z", "list": []any{int64(1), "a string of more than fifteen"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Decode = %#v, %v\nwant %#v", got, err, want)
	}
	for n := range len(data) {
		Decode(data[:n]) // no damage may panic
		damaged := append([]byte(nil), data...)
		damaged[n] ^= 0xff
		Decode(damaged)
	}
}
