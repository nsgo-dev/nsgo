package updater

import "github.com/nsgo-dev/nsgo/core"

// Origin is what NSGo found out, as the app started, about where the running copy came from: its Kind, the Manager and Package that own it, whether that package carries NSGo's direct-release marker (Direct), whether the app may write the directory holding the copy (Writable), and its Path. A probe that failed or ran out of time reports OriginUnknown, naming the Manager and Package it found if any, rather than a guess. Only Linux reports one so far; elsewhere it is the zero Origin, and the build's channel decides how the app updates.
//
// Manager is dpkg, pacman, rpm, Nix, Guix, Homebrew, Flatpak or Snap, as each spells itself, or "". nsgo build marks the direct channel's Debian and Arch packages in their metadata, with the control field NSGo-Channel: direct and the .PKGINFO entry xdata = nsgo-channel=direct, rather than with a file they install, so a package a distribution, a PPA or an AUR PKGBUILD builds, from source or from the release's files, is not Direct.
type Origin = core.UpdaterOrigin

// OriginKind is the form an installed copy takes.
type OriginKind = core.UpdaterOriginKind

const (
	// OriginUnknown says a probe failed or ran out of time, or the platform reports nothing.
	OriginUnknown = core.UpdaterOriginUnknown
	// OriginAppImage is an AppImage the app runs from.
	OriginAppImage = core.UpdaterOriginAppImage
	// OriginBinary is an executable no package manager owns.
	OriginBinary = core.UpdaterOriginBinary
	// OriginPackage is a copy Origin.Manager owns.
	OriginPackage = core.UpdaterOriginPackage
)

// Action is how an installed copy updates, which the app's update policy chooses (SetPolicy).
type Action = core.UpdaterAction

const (
	// ActionNone leaves the copy to its Manager: it reports ManagedStore with Store naming the Manager, or ManagedChannel when none is known, and checks no feed and keeps no schedule.
	ActionNone = core.UpdaterActionNone
	// ActionPackage installs the release's package through the Manager, dpkg or pacman, which asks the user for administrator rights through pkexec: ManagedSelf.
	ActionPackage = core.UpdaterActionPackage
	// ActionReplace replaces the AppImage the app runs from in place: ManagedSelf.
	ActionReplace = core.UpdaterActionReplace
	// ActionPage offers the release's page, which installs nothing: ManagedPage.
	ActionPage = core.UpdaterActionPage
)

// SetPolicy has policy choose how the running copy updates from what NSGo found out about where it came from, in place of DefaultPolicy; nil restores DefaultPolicy. Call it before nsgo.Run, which asks policy once as the app starts and reports the result through Status and CapabilityOf. An action the copy cannot take offers the release's page instead: a package where neither dpkg nor pacman owns the copy, as releases carry no other, or a replacement of anything but an AppImage whose directory is writable, as they carry no bare executable. A policy may read what the app keeps of its own, such as its user's earlier answer to whether to update a copy their package manager installed. Builds of the none, store and steam channels, development builds and builds without a feed check nothing and never ask it.
func SetPolicy(policy func(Origin) Action) { core.SetUpdaterPolicy(policy) }

// DefaultPolicy is the conservative update policy an app has unless it sets its own: an AppImage whose directory is writable replaces itself, a read-only AppImage or an executable no package manager owns offers the release's page, a package carrying NSGo's direct-release marker installs the next one through dpkg or pacman, and every other copy, owned without the marker or unknown, is left to its package manager (ActionNone), so pkexec never runs for a package NSGo did not build for the direct channel.
func DefaultPolicy(o Origin) Action { return core.DefaultUpdaterPolicy(o) }
