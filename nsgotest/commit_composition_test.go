package nsgotest_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestCommitCompositionCommitsOverAStaleValue checks that Ref.CommitComposition commits what is composed when the value the app set during the composition is older than the user's last edit, as the platforms drop such a value, rather than ending the composition with neither.
func TestCommitCompositionCommitsOverAStaleValue(t *testing.T) {
	var ref core.Ref
	var val *core.Signal[string]
	var changes []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		val = core.NewSignal(cx, "")
		return core.Input{
			TestID: "field",
			Ref:    &ref,
			Value:  val.Get,
			OnChange: func(s string) {
				changes = append(changes, s)
				val.Set(s)
			},
		}
	})
	app.Press("field")
	app.Type("field", "a")
	app.Compose("field", "ni")
	app.Post(func() { val.Set("") })
	app.Settle()
	// The user's edit after the value makes it stale, and leaves the value the app has, so it is not set again.
	app.Clear("field")
	changes = nil
	app.Post(ref.CommitComposition)
	app.Settle()
	v := app.Find("field")
	if v.Composing != "" || v.Text != "ni" {
		t.Fatalf("after the commit the field holds %q composing %q, want %q", v.Text, v.Composing, "ni")
	}
	if len(changes) != 1 || changes[0] != "ni" {
		t.Fatalf("the commit reported changes %q, want %q", changes, []string{"ni"})
	}
}
