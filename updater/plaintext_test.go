package updater

import "testing"

func TestPlainText(t *testing.T) {
	for _, tc := range []struct{ markdown, want string }{
		{"", ""},
		{"Fixes a crash.", "Fixes a crash."},
		// A heading, then a paragraph whose wrapped lines join.
		{"## What's new ##\n\nSync is\nfaster now.", "What's new\nSync is faster now."},
		{"What's new\n==========\nSync", "What's new\nSync"},
		{"## New\n- One\n## Fixed\n- Two", "New\n• One\n\nFixed\n• Two"},
		// Lists, nested, ordered and of tasks; a rule between.
		{"- One\n  - Two\n* Three\n\n---\n\n1. First\n2) Second\n- [x] Done", "• One\n  • Two\n• Three\n1. First\n2. Second\n• Done"},
		// Emphasis, code, links, images, autolinks, HTML and escapes.
		{"**Bold** and *it* and __b__ and _i_ and ~~gone~~", "Bold and it and b and i and gone"},
		{"Run `nsgo  build` or ``a ` b``", "Run nsgo  build or a ` b"},
		{"[Docs](https://example.com/docs) ![icon](icon.png) [ref][1] <https://example.com> <br/>x \\*not\\*", "Docs icon ref https://example.com x *not*"},
		{"[1]: https://example.com\nText", "Text"},
		// What only looks like a mark stays.
		{"snake_case_name, 2 * 3 * 4, a ~ b, #hashtag", "snake_case_name, 2 * 3 * 4, a ~ b, #hashtag"},
		{"> Quoted\n> - item", "Quoted\n• item"},
		// Code blocks as they are.
		{"```go\nfunc main() {\n    **x**\n}\n```\nAfter", "func main() {\n    **x**\n}\nAfter"},
		// Tables as their cells.
		{"| Key | Value |\n|:---|---:|\n| `a` | **b** |", "Key  Value\na  b"},
		{"中文 **加粗**\r\n\r\n- 项目", "中文 加粗\n• 项目"},
	} {
		if got := plainText(tc.markdown); got != tc.want {
			t.Errorf("plainText(%q) = %q, want %q", tc.markdown, got, tc.want)
		}
	}
}
