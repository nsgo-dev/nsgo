package richeditor_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/richeditor"
)

func TestMarkdownCodeRoundTrips(t *testing.T) {
	kit, err := richeditor.Build(richeditor.StarterKit(richeditor.StarterOptions{})...)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{
		"````md\n```go\nhello\n```\nend\n````\n",
		"Type ``a`b`` now.\n",
		"```go\nhello\n```\n",
		"Type `abc` now.\n",
		"~~~markdown\n```\n  `````\nend\n~~~\n\nafter\n",
		"~~~~lang`name\n~~~\n```\n~~~~\n",
		"`` `start `` and `` end` `` and `` ` ``.\n",
		"``` ``both`` ``` and ``  a`b  ``.\n",
		"`  both  ` and ` left` and `right ` and `   `.\n",
		"**before** ````a`b```c``d*e```` *after*\n",
	} {
		doc, err := richeditor.ParseMarkdown(kit.Schema, source)
		if err != nil {
			t.Fatalf("parse %q: %v", source, err)
		}
		saved := richeditor.WriteMarkdown(doc)
		back, err := richeditor.ParseMarkdown(kit.Schema, saved)
		if err != nil {
			t.Fatalf("reparse %q: %v", saved, err)
		}
		if !doc.Eq(back) {
			t.Errorf("source %q saved as %q\ngot %s\nwant %s", source, saved, back, doc)
		}
	}
}
