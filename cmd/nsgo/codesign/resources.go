package codesign

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// rule says what a bundle's seal makes of the files a pattern matches: the matching rule of the greatest weight decides.
type rule struct {
	pattern                string
	weight                 int // 1 when 0
	omit, optional, nested bool
	re                     *regexp.Regexp
}

// nestedDirectories are the directories of a macOS bundle that hold code.
const nestedDirectories = `^(Frameworks|SharedFrameworks|PlugIns|Plug-ins|XPCServices|Helpers|MacOS|Library/(Automator|Spotlight|LoginItems))/`

// bundleRules are codesign's own rules for a bundle whose resources lie in the directory prefix, Resources/ on macOS, or beside everything else on iOS: those of version 1, which only old systems read, and those of version 2.
func bundleRules(prefix string) (v1, v2 []rule) {
	localized := []rule{
		{pattern: `^` + prefix + `.*\.lproj/`, optional: true, weight: 1000},
		{pattern: `^` + prefix + `.*\.lproj/locversion.plist$`, omit: true, weight: 1100},
		{pattern: `^` + prefix + `Base\.lproj/`, weight: 1010},
	}
	all := `^` + prefix
	if prefix == "" {
		all = `^.*`
	}
	v1 = append([]rule{{pattern: all}, {pattern: `^version.plist$`}}, localized...)
	v2 = append([]rule{
		{pattern: `.*\.dSYM($|/)`, weight: 11},
		{pattern: `^(.*/)?\.DS_Store$`, omit: true, weight: 2000},
		{pattern: `^.*`},
		{pattern: `^Info\.plist$`, omit: true, weight: 20},
		{pattern: `^PkgInfo$`, omit: true, weight: 20},
		{pattern: `^embedded\.provisionprofile$`, weight: 20},
		{pattern: `^version\.plist$`, weight: 20},
	}, localized...)
	if prefix != "" {
		v2 = append(v2,
			rule{pattern: nestedDirectories, nested: true, weight: 10},
			rule{pattern: `^` + prefix, weight: 20},
			rule{pattern: `^[^/]+$`, nested: true, weight: 10})
	}
	for _, rules := range [][]rule{v1, v2} {
		for i := range rules {
			rules[i].re = regexp.MustCompile(rules[i].pattern)
			rules[i].weight = max(rules[i].weight, 1)
		}
	}
	return v1, v2
}

func matchRule(rules []rule, name string) *rule {
	var best *rule
	for i := range rules {
		if (best == nil || rules[i].weight > best.weight) && rules[i].re.MatchString(name) {
			best = &rules[i]
		}
	}
	return best
}

func describeRules(rules []rule) map[string]any {
	out := map[string]any{}
	for _, r := range rules {
		if r.weight == 1 {
			out[r.pattern] = true
			continue
		}
		v := map[string]any{"weight": float64(r.weight)}
		for key, on := range map[string]bool{"omit": r.omit, "optional": r.optional, "nested": r.nested} {
			if on {
				v[key] = true
			}
		}
		out[r.pattern] = v
	}
	return out
}

// sealResources writes the CodeResources of the bundle whose contents lie in root: the hash of every file but the main executable, which the signature covers itself, and the identity of the nested code.
func sealResources(root, prefix, executable string) ([]byte, error) {
	v1, v2 := bundleRules(prefix)
	files, files2 := map[string]any{}, map[string]any{}
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || file == root {
			return err
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		rule2 := matchRule(v2, name)
		if entry.IsDir() {
			if name == "_CodeSignature" || rule2 != nil && rule2.omit {
				return filepath.SkipDir
			}
			// Nested code is a directory with an extension where code belongs: other directories there only group it.
			if rule2 != nil && rule2.nested && strings.Contains(path.Base(name), ".") {
				files2[name], err = sealNested(file)
				if err != nil {
					return err
				}
				return filepath.SkipDir
			}
			return nil
		}
		// A stapled notarization ticket comes after the signature.
		if name == executable || name == "CodeResources" {
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(file)
			if err != nil {
				return err
			}
			if rule2 != nil && !rule2.omit {
				files2[name] = map[string]any{"symlink": filepath.ToSlash(target)}
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is no regular file, which a signature cannot seal", file)
		}
		if rule2 != nil && rule2.nested {
			files2[name], err = sealNested(file)
			return err
		}
		rule1 := matchRule(v1, name)
		if rule1 != nil && rule1.omit {
			rule1 = nil
		}
		if rule2 != nil && rule2.omit {
			rule2 = nil
		}
		if rule1 == nil && rule2 == nil {
			return nil
		}
		sum1, sum2, err := hashFile(file)
		if err != nil {
			return err
		}
		if rule1 != nil {
			files[name] = sum1
			if rule1.optional {
				files[name] = map[string]any{"hash": sum1, "optional": true}
			}
		}
		if rule2 != nil {
			v := map[string]any{"hash2": sum2}
			if rule2.optional {
				v["optional"] = true
			}
			files2[name] = v
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return encodeSeal(map[string]any{"files": files, "files2": files2, "rules": describeRules(v1), "rules2": describeRules(v2)}), nil
}

func hashFile(file string) (sum1, sum2 []byte, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	h1, h2 := sha1.New(), sha256.New()
	if _, err := io.Copy(io.MultiWriter(h1, h2), f); err != nil {
		return nil, nil, err
	}
	return h1.Sum(nil), h2.Sum(nil), nil
}

// sealNested names the nested code at file, a bundle or a Mach-O file, by its signature, which must exist already.
func sealNested(file string) (map[string]any, error) {
	main := file
	if info, err := os.Stat(file); err != nil {
		return nil, err
	} else if info.IsDir() {
		b, err := openBundle(file)
		if err != nil {
			return nil, err
		}
		main = filepath.Join(b.root, filepath.FromSlash(b.executable))
	}
	data, err := os.ReadFile(main)
	if err != nil {
		return nil, err
	}
	all, err := readSlices(data)
	if err != nil {
		return nil, fmt.Errorf("%s lies where a bundle keeps its code: %w", file, err)
	}
	var first *signature
	var hashes []string
	for _, arch := range all {
		m, err := parseImage(arch.data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if m.embedded() == nil {
			return nil, fmt.Errorf("%s has no signature: sign nested code before the code around it", file)
		}
		s, err := readSignature(m.embedded())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		hashes = append(hashes, fmt.Sprintf(`cdhash H"%x"`, s.cdhash))
		// The last is Apple silicon's, as joinSlices orders them, whose hash codesign gives there.
		first = s
	}
	requirement := strings.Join(hashes, " or ")
	if !first.adhoc && first.requirement != nil {
		if requirement, err = requirementText(first.requirement); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	return map[string]any{"cdhash": first.cdhash, "requirement": requirement}, nil
}

// encodeSeal writes a property list laid out as Apple's own encoder does, so that a seal is the one codesign writes, byte for byte.
func encodeSeal(v any) []byte {
	var b bytes.Buffer
	b.WriteString(xml.Header + `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n<plist version=\"1.0\">\n")
	escape := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace
	var write func(v any, indent string)
	write = func(v any, indent string) {
		switch v := v.(type) {
		case map[string]any:
			if len(v) == 0 {
				b.WriteString(indent + "<dict/>\n")
				return
			}
			b.WriteString(indent + "<dict>\n")
			for _, k := range slices.Sorted(maps.Keys(v)) {
				b.WriteString(indent + "\t<key>" + escape(k) + "</key>\n")
				write(v[k], indent+"\t")
			}
			b.WriteString(indent + "</dict>\n")
		case bool:
			b.WriteString(indent + "<true/>\n")
		case float64:
			fmt.Fprintf(&b, "%s<real>%v</real>\n", indent, v)
		case []byte:
			fmt.Fprintf(&b, "%s<data>\n%s%s\n%s</data>\n", indent, indent, base64.StdEncoding.EncodeToString(v), indent)
		case string:
			b.WriteString(indent + "<string>" + escape(v) + "</string>\n")
		}
	}
	write(v, "")
	b.WriteString("</plist>\n")
	return b.Bytes()
}
