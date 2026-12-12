package driver

// DynamicColors is the system's color scheme taken from the wallpaper,
// as Material You makes it on Android 12 and later, in both appearances
// (core.Env.DynamicColors).
type DynamicColors struct {
	Light, Dark ColorScheme
}

// ColorScheme is Material 3's color roles in one appearance. Each On
// role is what is drawn on the role it names.
type ColorScheme struct {
	Primary, OnPrimary, PrimaryContainer, OnPrimaryContainer         Color
	Secondary, OnSecondary, SecondaryContainer, OnSecondaryContainer Color
	Tertiary, OnTertiary, TertiaryContainer, OnTertiaryContainer     Color
	// Surface is the page, SurfaceDim and SurfaceBright its darkest and
	// lightest forms, and SurfaceVariant a surface set apart.
	Surface, OnSurface, SurfaceVariant, OnSurfaceVariant Color
	SurfaceDim, SurfaceBright                            Color
	// The containers rise from Lowest to Highest above the page.
	SurfaceContainerLowest, SurfaceContainerLow, SurfaceContainer Color
	SurfaceContainerHigh, SurfaceContainerHighest                 Color
	// Outline is an edge that matters, as a text field's; OutlineVariant
	// a decorative one, as a divider.
	Outline, OutlineVariant Color
}
