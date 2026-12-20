//go:build linux && !android

package linux

import "testing"

func TestIdentifySecretServiceProvider(t *testing.T) {
	cases := []struct {
		name     string
		comm     string
		exe      string
		busNames []string
		want     string
	}{
		{"gnome keyring comm", "gnome-keyring-d", "/usr/bin/gnome-keyring-daemon", nil, "GNOME Keyring"},
		{"gnome keyring nixos wrapped", ".gnome-keyring-", "/nix/store/abc-gnome-keyring/bin/.gnome-keyring-daemon-wrapped", nil, "GNOME Keyring"},
		{"gnome keyring sandbox bus name", "", "", []string{"org.gnome.keyring"}, "GNOME Keyring"},
		{"kde kwallet6", "kwalletd6", "/run/current-system/sw/bin/kwalletd6", nil, "KDE KWallet"},
		{"kde kwallet bus name", "", "", []string{"org.kde.kwalletd6"}, "KDE KWallet"},
		{"keepassxc", "keepassxc", "/usr/bin/keepassxc", nil, "KeePassXC"},
		{"oo7 daemon", "oo7-daemon", "/usr/libexec/oo7-daemon", nil, "oo7"},
		{"custom daemon fallback", "my-vault", "/usr/bin/.my-vault-wrapped", nil, "my-vault"},
		{"unknown fallback", "", "", nil, "Secret Service"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := identifySecretServiceProvider(tc.comm, tc.exe, tc.busNames); got != tc.want {
				t.Fatalf("identifySecretServiceProvider(%q, %q, %v) = %q, want %q", tc.comm, tc.exe, tc.busNames, got, tc.want)
			}
		})
	}
}

func TestIsCandidateSecretBusName(t *testing.T) {
	for _, name := range []string{"org.gnome.keyring", "org.kde.kwalletd6", "org.keepassxc.KeePassXC.MainWindow"} {
		if !isCandidateSecretBusName(name) {
			t.Errorf("expected %q to be a candidate bus name", name)
		}
	}
	for _, name := range []string{"", ":1.42", "org.freedesktop.secrets", "org.freedesktop.Notifications"} {
		if isCandidateSecretBusName(name) {
			t.Errorf("expected %q not to be a candidate bus name", name)
		}
	}
}
