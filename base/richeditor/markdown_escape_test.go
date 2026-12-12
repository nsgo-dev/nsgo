package richeditor

import "testing"

func TestMarkdownTextEscapesRoundTrip(t *testing.T) {
	for _, tc := range []struct{ source, html string }{
		{"file_name\n", "<p>file_name</p>"},
		{"a*b\n", "<p>a*b</p>"},
		{"[draft]\n", "<p>[draft]</p>"},
		{"hello\n", "<p>hello</p>"},
		{`\*plain\* \[draft\] \~hi\~ \!`, `<p>*plain* [draft] ~hi~ !</p>`},
		{"a\\`b", "<p>a`b</p>"},
		{`C:\notes\file \\ \\\*`, `<p>C:\notes\file \ \*</p>`},
		{`**file\_name** and *a\*b*`, `<p><strong>file_name</strong> and <em>a*b</em></p>`},
		{"a\\_b `a\\_b \\\\` \\*x\\*", `<p>a_b <code>a\_b \\</code> *x*</p>`},
		{"```\na\\_b\n```\n\na\\_b\n", `<pre><code>a\_b</code></pre><p>a_b</p>`},
	} {
		md := tc.source
		for i := range 3 {
			s := kitSession(t, SessionConfig{Markdown: md})
			if got := s.HTML(); got != tc.html {
				t.Errorf("read %d of %q: got %q, want %q", i+1, md, got, tc.html)
				break
			}
			saved := s.Markdown()
			if i > 0 && saved != md {
				t.Errorf("save %d of %q: got %q, want %q", i+1, tc.source, saved, md)
				break
			}
			md = saved
		}
	}
}
