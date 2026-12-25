package web

import "github.com/nsgo-dev/nsgo/internal/driver"

// inputShowsNothing reports whether c configures an invisible text sink (such
// as Editor's, RichEditor's, or Terminal's hidden input): its caret is hidden,
// its text color is fully transparent, and it displays no visible placeholder.
// On the web, such sinks get opacity: 0 and overflow: hidden so a textarea's
// default overflow: auto does not promote every sink into composited scroller
// layers.
func inputShowsNothing(c *driver.InputConfig) bool {
	if c == nil || !c.HideCaret {
		return false
	}
	if c.Placeholder != "" && (c.PlaceholderColor == 0 || c.PlaceholderColor.IsDeferred() || c.PlaceholderColor&0xff != 0) {
		return false
	}
	return !c.Style.Color.IsDeferred() && c.Style.Color&0xff == 0
}
