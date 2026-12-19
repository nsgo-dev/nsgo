package project

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/targets"
	"go.yaml.in/yaml/v3"
)

// BuildCgoConfig is nsgo.yaml's build.cgo setting: either a boolean
// (true enables cgo for every cgo-capable native target, false or omitted
// keeps CGO_ENABLED=0) or a list of native targets and target groups
// expanded with targets.Expand.
type BuildCgoConfig struct {
	// All is true when build.cgo: true was configured.
	All bool `yaml:"-"`
	// Targets lists the native targets for which cgo is enabled, expanded
	// by Config.Validate.
	Targets []string `yaml:"-"`
}

// UnmarshalYAML decodes build.cgo from either a boolean or a list of target names.
func (c *BuildCgoConfig) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag == "!!null" {
			*c = BuildCgoConfig{}
			return nil
		}
		if node.Tag != "!!bool" {
			return fmt.Errorf("line %d: build.cgo must be true, false or a list of targets", node.Line)
		}
		var enabled bool
		if err := node.Decode(&enabled); err != nil {
			return err
		}
		*c = BuildCgoConfig{All: enabled}
		return nil
	case yaml.SequenceNode:
		list := make([]string, 0, len(node.Content))
		for _, item := range node.Content {
			if item.Kind != yaml.ScalarNode || item.Tag != "!!str" {
				return fmt.Errorf("line %d: build.cgo entries must be target names", item.Line)
			}
			list = append(list, item.Value)
		}
		*c = BuildCgoConfig{Targets: list}
		return nil
	default:
		return fmt.Errorf("line %d: build.cgo must be true, false or a list of targets", node.Line)
	}
}

func alwaysCgoTarget(target string) bool {
	switch target {
	case "ios", "ios_simulator", "tvos", "tvos_simulator", "watchos", "watchos_simulator", "android_x64":
		return true
	}
	return false
}

func targetSupportsCgo(target string) bool {
	if alwaysCgoTarget(target) {
		return true
	}
	switch target {
	case "macos_arm64", "macos_x64", "macos_universal",
		"windows_arm64", "windows_x64",
		"linux_arm64", "linux_x64",
		"android_arm64",
		"tui_macos_arm64", "tui_macos_x64",
		"tui_windows_arm64", "tui_windows_x64",
		"tui_linux_arm64", "tui_linux_x64":
		return true
	}
	return false
}

func (c *Config) validateBuildCgo() error {
	if len(c.Build.Cgo.Targets) == 0 {
		return nil
	}
	expanded, err := targets.Expand(c.Build.Cgo.Targets)
	if err != nil {
		return fmt.Errorf("build.cgo: %w", err)
	}
	for _, target := range expanded {
		if !targetSupportsCgo(target) {
			return fmt.Errorf("build.cgo: target %q does not support cgo (use build.cgo: true to enable cgo for all native targets)", target)
		}
	}
	c.Build.Cgo.Targets = expanded
	return nil
}

// CgoEnabled reports whether Go builds for target run with CGO_ENABLED=1.
// Apple mobile targets and android_x64 always require cgo; WebAssembly targets
// (web, harmonyos, mini programs and mini games) never support cgo; other
// native targets opt in through build.cgo.
func (c *Config) CgoEnabled(target string) bool {
	if alwaysCgoTarget(target) {
		return true
	}
	if target == "android_universal" {
		return c.CgoEnabled("android_arm64")
	}
	if !targetSupportsCgo(target) {
		return false
	}
	if c == nil {
		return false
	}
	if c.Build.Cgo.All {
		return true
	}
	if slices.Contains(c.Build.Cgo.Targets, target) {
		return true
	}
	switch target {
	case "macos_arm64", "macos_x64":
		return slices.Contains(c.Build.Cgo.Targets, "macos_universal")
	case "macos_universal":
		return slices.Contains(c.Build.Cgo.Targets, "macos_arm64") && slices.Contains(c.Build.Cgo.Targets, "macos_x64")
	}
	return false
}
