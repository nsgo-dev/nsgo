package ui

import "github.com/nsgo-dev/nsgo/core"

// textValue reads a text prop, with its function taking precedence.
func textValue(text string, read func() string) string {
	if read != nil {
		return read()
	}
	return text
}

// textPair returns either text or read, never both, with read taking precedence.
func textPair(text string, read func() string) (string, func() string) {
	if read != nil {
		return "", read
	}
	return text, nil
}

// textNode builds a ui text element from either text or read, preferring read.
func textNode(text string, read func() string, size core.Points, weight core.FontWeight, c core.ColorSource) core.Text {
	txt, fn := textPair(text, read)
	s := core.Style{FontSize: size, FontWeight: weight}
	if c != nil {
		s = s.WithColor(c)
	}
	return core.Text{Content: txt, ContentFunc: fn, Style: s}
}

// textBinding supplies the fallback when a control has no explicit name.
func textBinding(text string, read func() string, fallback string, readFallback func() string) (string, func() string) {
	switch {
	case read != nil:
		return "", func() string {
			if label := read(); label != "" {
				return label
			}
			return textValue(fallback, readFallback)
		}
	case text != "":
		return text, nil
	case readFallback != nil:
		return "", readFallback
	default:
		return fallback, nil
	}
}
