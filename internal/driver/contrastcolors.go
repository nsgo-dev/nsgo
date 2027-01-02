package driver

// ContrastColors holds the system colors of a user's contrast theme while one
// is active, such as a Windows contrast theme (core.Env.ContrastColors).
type ContrastColors struct {
	// Window is the primary surface background (Windows COLOR_WINDOW).
	Window Color
	// WindowText is the primary text drawn on Window (Windows COLOR_WINDOWTEXT).
	WindowText Color
	// Highlight is the selection or active highlight fill (Windows COLOR_HIGHLIGHT).
	Highlight Color
	// HighlightText is text drawn on Highlight (Windows COLOR_HIGHLIGHTTEXT).
	HighlightText Color
	// ButtonFace is a control's face fill (Windows COLOR_BTNFACE).
	ButtonFace Color
	// ButtonText is text drawn on ButtonFace (Windows COLOR_BTNTEXT).
	ButtonText Color
	// DisabledText is disabled text (Windows COLOR_GRAYTEXT).
	DisabledText Color
	// Link is hyperlink text (Windows COLOR_HOTLIGHT).
	Link Color
}
