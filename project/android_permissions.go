package project

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// AndroidPermission declares one Android <uses-permission> entry in
// android.permissions or android.direct_permissions. In nsgo.yaml it may be
// written either as a plain permission name string (such as "CAMERA" or
// "android.permission.BLUETOOTH_CONNECT") or as a mapping with name and
// optional max_sdk_version and uses_permission_flags attributes.
type AndroidPermission struct {
	Name                string `yaml:"name"`
	MaxSDKVersion       int    `yaml:"max_sdk_version,omitempty"`
	UsesPermissionFlags string `yaml:"uses_permission_flags,omitempty"`
}

// UnmarshalYAML decodes an Android permission from either a plain string or a
// mapping with name, max_sdk_version and uses_permission_flags.
func (p *AndroidPermission) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag != "!!str" {
			return fmt.Errorf("line %d: android permission must be a string or a mapping", node.Line)
		}
		*p = AndroidPermission{Name: node.Value}
		return nil
	case yaml.MappingNode:
		seen := make(map[string]int, len(node.Content)/2)
		for i := 0; i+1 < len(node.Content); i += 2 {
			k := node.Content[i]
			if k.Kind != yaml.ScalarNode || k.Tag != "!!str" {
				return fmt.Errorf("line %d: android permission keys must be strings", k.Line)
			}
			if prev, dup := seen[k.Value]; dup {
				return fmt.Errorf("line %d: android permission repeats %q (first defined on line %d)", k.Line, k.Value, prev)
			}
			seen[k.Value] = k.Line
			switch k.Value {
			case "name", "max_sdk_version", "uses_permission_flags":
			default:
				return fmt.Errorf("line %d: field %s not found in android permission", k.Line, k.Value)
			}
		}
		var raw struct {
			Name                string `yaml:"name"`
			MaxSDKVersion       int    `yaml:"max_sdk_version"`
			UsesPermissionFlags string `yaml:"uses_permission_flags"`
		}
		if err := node.Decode(&raw); err != nil {
			return err
		}
		*p = AndroidPermission{
			Name:                raw.Name,
			MaxSDKVersion:       raw.MaxSDKVersion,
			UsesPermissionFlags: raw.UsesPermissionFlags,
		}
		return nil
	default:
		return fmt.Errorf("line %d: android permission must be a string or a mapping", node.Line)
	}
}

// MarshalYAML writes plain permission entries as strings and attributed entries
// as mappings.
func (p AndroidPermission) MarshalYAML() (any, error) {
	if p.MaxSDKVersion == 0 && p.UsesPermissionFlags == "" {
		return p.Name, nil
	}
	type plain AndroidPermission
	return plain(p), nil
}

// knownAndroidPermissionFlags are the Android manifest android:usesPermissionFlags names.
var knownAndroidPermissionFlags = map[string]bool{
	"neverForLocation": true,
}

func (c *Config) validateAndroidPermissions() error {
	for _, field := range []struct {
		name  string
		perms []AndroidPermission
	}{
		{"android.permissions", c.Android.Permissions},
		{"android.direct_permissions", c.Android.DirectPermissions},
	} {
		for i := range field.perms {
			p := &field.perms[i]
			p.Name = strings.TrimSpace(p.Name)
			if p.Name == "" {
				return fmt.Errorf("%s entry %d: permission name is empty", field.name, i+1)
			}
			if !strings.Contains(p.Name, ".") {
				p.Name = "android.permission." + p.Name
			}
			if p.MaxSDKVersion < 0 {
				return fmt.Errorf("%s entry %d (%s): max_sdk_version must be positive", field.name, i+1, p.Name)
			}
			p.UsesPermissionFlags = strings.TrimSpace(p.UsesPermissionFlags)
			if p.UsesPermissionFlags != "" {
				var parts []string
				for part := range strings.SplitSeq(p.UsesPermissionFlags, "|") {
					flag := strings.TrimSpace(part)
					if !knownAndroidPermissionFlags[flag] {
						return fmt.Errorf("%s entry %d (%s): unknown uses_permission_flags %q", field.name, i+1, p.Name, flag)
					}
					parts = append(parts, flag)
				}
				p.UsesPermissionFlags = strings.Join(parts, "|")
			}
		}
	}
	return nil
}
