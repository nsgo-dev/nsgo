package core

// withDynamicColors is a copy of t in the colors of d (Theme.Dynamic).
func (t *Theme) withDynamicColors(d DynamicColors) *Theme {
	c := t.Clone()
	schemePalette(&c.Light, d.Light, false)
	schemePalette(&c.Dark, d.Dark, true)
	return c
}

// schemePalette sets p's roles from s, Material 3's in one appearance.
func schemePalette(p *Palette, s ColorScheme, dark bool) {
	// State layers are the content's color over the fill, as Material's.
	layer := func(over, under Color, f float32) Color { return over.Faded(f).Over(under) }
	text := s.OnSurface
	focus, scrollbar, track, raised, field := float32(0.55), float32(0.30), float32(0.25), s.SurfaceContainerLowest, s.SurfaceContainerLowest
	if dark {
		focus, scrollbar, track, raised, field = 0.8, 0.35, 0.28, s.SurfaceContainerHigh, s.SurfaceContainerLow
	}
	p.Background, p.Surface = s.Surface, s.SurfaceContainerLow
	p.SurfaceHover, p.SurfacePressed = text.Faded(0.08), text.Faded(0.12)
	p.Border, p.Text, p.TextMuted = s.OutlineVariant, text, s.OnSurfaceVariant
	p.Accent, p.AccentText = s.Primary, s.OnPrimary
	p.AccentHover, p.AccentPressed = layer(s.OnPrimary, s.Primary, 0.08), layer(s.OnPrimary, s.Primary, 0.12)
	p.Selection, p.Focus, p.Scrollbar = s.Primary.Faded(0.24), s.Primary.Faded(focus), text.Faded(scrollbar)
	for name, c := range map[string]Color{
		// ui's roles.
		"inset": s.SurfaceContainer, "raised": raised, "field": field, "fieldBorder": s.Outline,
		"line": text.Faded(0.12), "faint": text.Faded(0.38), "accentFill": s.Primary, "accentContainer": s.PrimaryContainer,
		"light": text, "onLight": s.Surface, "track": text.Faded(track), "code": text,
		// The system's tab bar, switch and Material 3 controls, as Material 3 colors them.
		"tabBarBackground": s.SurfaceContainer, "tabBarIdle": s.OnSurfaceVariant,
		"tabBarSelected": s.OnSecondaryContainer, "tabBarIndicator": s.SecondaryContainer,
		"switchTrackOff": s.SurfaceContainerHighest, "switchThumbOff": s.Outline,
		"systemContainer": s.SecondaryContainer, "systemOnContainer": s.OnSecondaryContainer,
		"systemOutline": s.Outline,
		// shadcn/ui's tokens.
		"foreground": text, "card": s.SurfaceContainerLow, "card-foreground": text,
		"popover": s.SurfaceContainer, "popover-foreground": text,
		"primary": s.Primary, "primary-foreground": s.OnPrimary,
		"secondary": s.SecondaryContainer, "secondary-foreground": s.OnSecondaryContainer,
		"muted": s.SurfaceContainerHighest, "muted-foreground": s.OnSurfaceVariant, "accent-foreground": s.OnPrimary,
		"input": s.Outline, "ring": s.Primary,
		"sidebar": s.SurfaceContainerLow, "sidebar-foreground": text,
		"sidebar-primary": s.Primary, "sidebar-primary-foreground": s.OnPrimary,
		"sidebar-accent": s.SecondaryContainer, "sidebar-accent-foreground": s.OnSecondaryContainer,
		"sidebar-border": s.OutlineVariant, "sidebar-ring": s.Primary,
	} {
		p.SetColor(name, c)
	}
}
