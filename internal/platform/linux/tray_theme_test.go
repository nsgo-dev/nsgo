package linux

import "testing"

func TestLinuxTrayBarDark(t *testing.T) {
	tests := []struct {
		name           string
		appDark        bool
		currentDesktop string
		sessionDesktop string
		desktopSession string
		plasmaTheme    string
		want           bool
	}{
		{
			name:           "gnome light style still has dark top bar",
			appDark:        false,
			currentDesktop: "ubuntu:GNOME",
			want:           true,
		},
		{
			name:           "gnome dark style has dark top bar",
			appDark:        true,
			currentDesktop: "GNOME",
			want:           true,
		},
		{
			name:           "gnome classic via session desktop",
			appDark:        false,
			sessionDesktop: "gnome-classic",
			want:           true,
		},
		{
			name:           "unity keeps dark top bar in light mode",
			appDark:        false,
			currentDesktop: "Unity:Unity7:ubuntu",
			want:           true,
		},
		{
			name:           "kde breeze twilight has dark panel with light apps",
			appDark:        false,
			currentDesktop: "KDE",
			plasmaTheme:    "breeze-dark",
			want:           true,
		},
		{
			name:           "kde explicit light plasma theme with dark apps",
			appDark:        true,
			currentDesktop: "KDE",
			plasmaTheme:    "breeze-light",
			want:           false,
		},
		{
			name:           "kde adaptive default follows light session",
			appDark:        false,
			currentDesktop: "KDE",
			plasmaTheme:    "default",
			want:           false,
		},
		{
			name:           "kde adaptive default follows dark session",
			appDark:        true,
			currentDesktop: "KDE",
			plasmaTheme:    "default",
			want:           true,
		},
		{
			name:           "kde missing plasmarc follows session",
			appDark:        false,
			desktopSession: "plasma",
			want:           false,
		},
		{
			name:           "xfce follows light session",
			appDark:        false,
			currentDesktop: "XFCE",
			want:           false,
		},
		{
			name:           "xfce follows dark session",
			appDark:        true,
			currentDesktop: "XFCE",
			want:           true,
		},
		{
			name:    "unset desktop follows session",
			appDark: true,
			want:    true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := linuxTrayBarDark(tc.appDark, tc.currentDesktop, tc.sessionDesktop, tc.desktopSession, func() string {
				return tc.plasmaTheme
			})
			if got != tc.want {
				t.Fatalf("linuxTrayBarDark = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParsePlasmaTheme(t *testing.T) {
	rc := `
# comment
[PlasmaViews][Panel 2]
floating=1

[Theme]
name=breeze-dark

[Wallpapers]
usersWallpapers=
`
	if got := parsePlasmaTheme(rc); got != "breeze-dark" {
		t.Fatalf("parsePlasmaTheme = %q, want %q", got, "breeze-dark")
	}
	if got := parsePlasmaTheme("[General]\nname=ignored\n"); got != "" {
		t.Fatalf("parsePlasmaTheme outside [Theme] = %q, want empty", got)
	}
}
