### Breaking

- A Linux copy dpkg or pacman owns no longer updates itself unless its package carries NSGo's direct-release marker, which `nsgo build` writes only into the direct channel's `.deb` and Arch packages: a package a distribution, a PPA or the AUR built, from source or from the release's files, now reports `updater.ManagedStore` with `Store` naming its package manager and never runs `pkexec` (#4718 by @oneo-me). An app that should update such copies, as before, sets a policy before `nsgo.Run`:

  ```go
  updater.Configure(updater.Config{Policy: func(o updater.Origin) updater.Action {
  	if o.Kind == updater.OriginPackage && (o.Manager == "dpkg" || o.Manager == "pacman") {
  		return updater.ActionPackage
  	}
  	return updater.DefaultPolicy(o)
  }})
  ```

### Added

- `updater.Origin`, in `Capability` and `Status`, reports where a Linux copy came from: an AppImage, an unowned executable or the package dpkg, pacman, rpm, Nix, Guix, Homebrew, Flatpak or Snap owns, whether it carries NSGo's direct-release marker and whether its location is writable, and the update policy, `updater.Config`'s `Policy`, lets the app choose how each updates, with `nsgotest.UpdaterOrigin` to test it (#4718 by @oneo-me).
