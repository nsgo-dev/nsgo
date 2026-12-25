package ios

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// nonFileDropTypes are Uniform Type Identifiers that represent inline text,
// web links, or internal NSGo view drags rather than dropped files or media.
var nonFileDropTypes = map[string]bool{
	"nsgo.view":                        true,
	"public.text":                      true,
	"public.plain-text":                true,
	"public.utf8-plain-text":           true,
	"public.utf16-plain-text":          true,
	"public.utf16-external-plain-text": true,
	"public.rtf":                       true,
	"public.html":                      true,
	"public.url":                       true,
	"public.url-name":                  true,
	"com.apple.flat-rtfd":              true,
	"com.apple.uikit.attributedstring": true,
}

// preferredFileDropTypes are checked in order when an item provider conforms to
// multiple Uniform Type Identifiers.
var preferredFileDropTypes = []string{
	"public.file-url",
	"public.image",
	"public.movie",
	"public.audio",
	"com.adobe.pdf",
	"public.archive",
}

// dropTypeIdentifier selects the best Uniform Type Identifier to load as a
// file representation from an item provider's registered type identifiers.
// It returns "" for drags that carry only inline text, web links, or internal
// NSGo view-drag markers.
func dropTypeIdentifier(utis []string) string {
	if len(utis) == 0 {
		return ""
	}
	if slices.Contains(utis, "nsgo.view") {
		return ""
	}
	for _, pref := range preferredFileDropTypes {
		if slices.Contains(utis, pref) {
			return pref
		}
	}
	for _, uti := range utis {
		if uti == "" || nonFileDropTypes[uti] {
			continue
		}
		// Skip internal UIKit / WebKit drag metadata types.
		if strings.HasPrefix(uti, "com.apple.uikit.") || strings.HasPrefix(uti, "com.apple.WebKit.") {
			continue
		}
		return uti
	}
	return ""
}

// sessionHasFileDropTypes reports whether any dragged item in a session has a
// file or media type suitable for OnFileDrop.
func sessionHasFileDropTypes(items [][]string) bool {
	for _, utis := range items {
		if dropTypeIdentifier(utis) != "" {
			return true
		}
	}
	return false
}

// newDropBatchDir creates a unique batch directory under <baseTempDir>/nsgo-drop/.
func newDropBatchDir(baseTempDir string) (string, error) {
	root := filepath.Join(baseTempDir, "nsgo-drop")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(root, "drop-*")
}

// sanitizeDropName cleans a filename for staging into a flat batch directory,
// falling back to srcPath's base name and extension when suggestedName is empty
// or lacks an extension.
func sanitizeDropName(srcPath, suggestedName string) string {
	srcBase := filepath.Base(srcPath)
	srcExt := filepath.Ext(srcBase)

	name := strings.TrimSpace(suggestedName)
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, "\x00", "")
	if name == "" || name == "." || name == ".." {
		name = srcBase
	}
	if name == "" || name == "." || name == ".." {
		name = "file"
	}
	if filepath.Ext(name) == "" && srcExt != "" {
		name += srcExt
	}
	return name
}

// uniqueDropName returns a collision-free filename within a single drop batch,
// comparing names case-insensitively to match APFS.
func uniqueDropName(name string, used map[string]bool) string {
	if used == nil {
		return name
	}
	key := strings.ToLower(name)
	if !used[key] {
		used[key] = true
		return name
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s-%d%s", stem, n, ext)
		ckey := strings.ToLower(candidate)
		if !used[ckey] {
			used[ckey] = true
			return candidate
		}
	}
}

// stageDroppedFile copies srcPath into batchDir under a sanitized, unique name
// and returns its file:// URL.
func stageDroppedFile(batchDir, srcPath, suggestedName string, used map[string]bool) (string, error) {
	if srcPath == "" {
		return "", os.ErrNotExist
	}
	name := uniqueDropName(sanitizeDropName(srcPath, suggestedName), used)
	dstPath := filepath.Join(batchDir, name)

	in, err := os.Open(srcPath)
	if err != nil {
		return "", err
	}
	defer in.Close()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dstPath)
		return "", err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dstPath)
		return "", err
	}
	return (&url.URL{Scheme: "file", Path: dstPath}).String(), nil
}
