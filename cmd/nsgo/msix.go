package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"hash/crc32"
	"image"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"github.com/nsgo-dev/nsgo/internal/appstartup"
)

// A store build of a Windows target is the Microsoft Store's package,
// <slug>-<version>-windows-<arch>.msix, written here as Windows SDK's
// makeappx would: a ZIP of the Windows package with its logos under
// Assets, AppxManifest.xml, AppxBlockMap.xml, which hashes every file in
// 64 KB blocks, and [Content_Types].xml. Its files are stored, so each
// block is its bytes as they are. The package is unsigned: the Store
// signs what it publishes, and Windows installs an unsigned package only
// with Add-AppxPackage -AllowUnsigned, for a publisher marked as
// unsigned's.

// msixBlock is how much of a file each of the block map's hashes covers.
const msixBlock = 64 << 10

// msixLogos are the package's logos: the Start menu's tile, the taskbar's
// and the Store's, each at the size Windows shows it at 100%.
var msixLogos = []struct {
	name string
	size int
}{
	{"Square150x150Logo.png", 150},
	{"Square44x44Logo.png", 44},
	{"StoreLogo.png", 50},
}

// buildMSIX writes the Store's package of the Windows package in dir,
// built for arch, Go's, beside it, and returns its path.
func buildMSIX(ctx context.Context, p *project, dir, arch string) (string, error) {
	stage(ctx, "writing the MSIX package")
	if p.Windows.Store.Identity == "" || p.Windows.Store.Publisher == "" {
		detailIn(ctx, "set windows.store's identity and publisher to Partner Center's to upload it to the Microsoft Store")
	}
	name := p.releaseName("windows_"+goArchName(arch), ".msix")
	var files []msixFile
	names := map[string]string{}
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil || file == dir {
			return err
		}
		rel, _ := filepath.Rel(dir, file)
		slash := filepath.ToSlash(rel)
		if !d.IsDir() && strings.HasSuffix(slash, ".msix") {
			return nil
		}
		if err := validateWindowsPath(slash); err != nil {
			return err
		}
		key := strings.ToLower(slash)
		if prev, dup := names[key]; dup {
			return fmt.Errorf("MSIX payload paths %q and %q collide on Windows", prev, slash)
		}
		names[key] = slash
		if d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		files = append(files, msixFile{slash, data})
		return nil
	})
	if err != nil {
		return "", err
	}
	img, err := p.windowsIconImage()
	if err != nil {
		return "", err
	}
	if img == nil {
		// A package must have logos; a clear one stands in.
		img = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	resources, err := msixResourceFiles(p, img)
	if err != nil {
		return "", err
	}
	for _, f := range resources {
		if _, dup := names[strings.ToLower(f.name)]; dup {
			return "", fmt.Errorf("MSIX payload reserves %q for generated resources", f.name)
		}
		files = append(files, f)
	}
	manifest, err := msixManifestWithWarn(p, arch, func(msg string) { warnIn(ctx, "%s", msg) })
	if err != nil {
		return "", err
	}
	files = append(files, msixFile{"AppxManifest.xml", manifest})
	data, err := writeMSIX(files)
	if err != nil {
		return "", err
	}
	out := filepath.Join(dir, name)
	return out, os.WriteFile(out, data, 0o644)
}

// msixFile is a file of the package, by its path in it.
type msixFile struct {
	name string
	data []byte
}

// writeMSIX archives files, the payload and its manifest, with the block
// map and the content types after them, as makeappx orders them.
func writeMSIX(files []msixFile) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	var blockMap bytes.Buffer
	blockMap.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="no"?>` + "\n")
	blockMap.WriteString(`<BlockMap xmlns="http://schemas.microsoft.com/appx/2010/blockmap" HashMethod="http://www.w3.org/2001/04/xmlenc#sha256">` + "\n")
	add := func(name string, data []byte) (int, error) {
		part := msixPartName(name)
		h := &zip.FileHeader{Name: part, Method: zip.Store, CreatorVersion: 45, ReaderVersion: 20, CRC32: crc32.ChecksumIEEE(data),
			CompressedSize64: uint64(len(data)), UncompressedSize64: uint64(len(data)),
			// 1980-01-01, the earliest a ZIP's date holds, keeps builds alike.
			ModifiedDate: 0x0021}
		w, err := zw.CreateRaw(h)
		if err != nil {
			return 0, err
		}
		_, err = w.Write(data)
		// The local header: 30 bytes, the name and no extra field.
		return 30 + len(part), err
	}
	for _, f := range files {
		lfh, err := add(f.name, f.data)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&blockMap, "  <File Name=\"%s\" Size=\"%d\" LfhSize=\"%d\">\n", xmlText(strings.ReplaceAll(f.name, "/", `\`)), len(f.data), lfh)
		for data := f.data; len(data) > 0; {
			n := min(len(data), msixBlock)
			sum := sha256.Sum256(data[:n])
			fmt.Fprintf(&blockMap, "    <Block Hash=\"%s\"/>\n", base64.StdEncoding.EncodeToString(sum[:]))
			data = data[n:]
		}
		blockMap.WriteString("  </File>\n")
	}
	blockMap.WriteString("</BlockMap>\n")
	if _, err := add("AppxBlockMap.xml", blockMap.Bytes()); err != nil {
		return nil, err
	}
	if _, err := add("[Content_Types].xml", msixContentTypes(files)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// msixPartName is a file's name in the ZIP: a part name of the Open
// Packaging Conventions, which escape what URIs do not keep.
func msixPartName(name string) string {
	var b strings.Builder
	for i := range len(name) {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("/-._~!$&'()*+,;=:@[]", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// msixContentTypes is [Content_Types].xml: a type for each extension the
// payload has, and for each file without one and the manifests by name.
func msixContentTypes(files []msixFile) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="no"?>` + "\n")
	b.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` + "\n")
	var exts []string
	var bare []string
	for _, f := range files {
		if f.name == "AppxManifest.xml" {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(path.Ext(path.Base(f.name)), "."))
		if ext == "" {
			bare = append(bare, f.name)
		} else if !slices.Contains(exts, ext) {
			exts = append(exts, ext)
		}
	}
	slices.Sort(exts)
	for _, ext := range exts {
		fmt.Fprintf(&b, "  <Default Extension=\"%s\" ContentType=\"%s\"/>\n", xmlText(msixPartName(ext)), msixContentType(ext))
	}
	for _, name := range bare {
		fmt.Fprintf(&b, "  <Override PartName=\"/%s\" ContentType=\"application/octet-stream\"/>\n", xmlText(msixPartName(name)))
	}
	b.WriteString("  <Override PartName=\"/AppxManifest.xml\" ContentType=\"application/vnd.ms-appx.manifest+xml\"/>\n")
	b.WriteString("  <Override PartName=\"/AppxBlockMap.xml\" ContentType=\"application/vnd.ms-appx.blockmap+xml\"/>\n")
	b.WriteString("</Types>\n")
	return b.Bytes()
}

// msixContentType is the MIME type makeappx gives files of ext.
func msixContentType(ext string) string {
	switch ext {
	case "exe", "dll":
		return "application/x-msdownload"
	case "png":
		return "image/png"
	case "jpg", "jpeg":
		return "image/jpeg"
	case "gif":
		return "image/gif"
	case "svg":
		return "image/svg+xml"
	case "ico":
		return "image/vnd.microsoft.icon"
	case "xml":
		return "application/xml"
	case "json":
		return "application/json"
	case "txt":
		return "text/plain"
	case "html", "htm":
		return "text/html"
	case "css":
		return "text/css"
	case "js":
		return "application/javascript"
	case "ttf":
		return "application/x-font-ttf"
	case "otf":
		return "application/x-font-otf"
	case "woff":
		return "application/font-woff"
	case "woff2":
		return "font/woff2"
	case "wasm":
		return "application/wasm"
	}
	return "application/octet-stream"
}

// msixArch is Windows's name of Go's architecture.
var msixArch = map[string]string{"amd64": "x64", "arm64": "arm64"}

// msixVersion is the package's version: four numbers up to 65535, the
// last 0 as the Store requires, from the version's leading numbers.
func msixVersion(v string) string {
	v, _, _ = strings.Cut(strings.TrimPrefix(v, "v"), "-")
	v, _, _ = strings.Cut(v, "+")
	parts := strings.Split(v, ".")
	out := []string{"0", "0", "0", "0"}
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil && n >= 0 {
			out[i] = strconv.Itoa(min(n, 65535))
		}
	}
	return strings.Join(out, ".")
}

// msixIdentityPattern is what a package's name may hold.
var msixIdentityPattern = regexp.MustCompile(`[^A-Za-z0-9.-]+`)

// msixProtocolPattern is what a Windows MSIX protocol name may hold.
var msixProtocolPattern = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)

// msixReservedProtocols are protocol names Windows reserves or forbids in MSIX
// windows.protocol declarations, beyond the system schemes validateURLSchemes
// already refuses.
var msixReservedProtocols = map[string]bool{
	"http": true, "https": true, "file": true, "ftp": true, "mailto": true, "tel": true,
	"sms": true, "facetime": true, "data": true, "about": true, "blob": true,
	"javascript": true, "asset": true, "x-apple-helpviewer": true,
	"shell": true, "search": true, "search-ms": true, "vbscript": true,
	"callto": true, "res": true, "ie.http": true, "ie.https": true, "bingmaps": true,
}

// validateMSIXIdentityName checks an MSIX Package/Identity/@Name against
// Windows ST_PackageName limits: 3 to 50 ASCII [A-Za-z0-9.-], no leading or
// trailing '.', no empty segments, and no Windows reserved package names.
func validateMSIXIdentityName(name string) error {
	if len(name) < 3 || len(name) > 50 {
		return fmt.Errorf("must be 3 to 50 ASCII letters, digits, '.' or '-'")
	}
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") {
		return fmt.Errorf("must not start or end with '.'")
	}
	for i := range len(name) {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			return fmt.Errorf("must use only ASCII letters, digits, '.' or '-'")
		}
	}
	if strings.HasPrefix(strings.ToLower(name), "xn--") {
		return fmt.Errorf("is a reserved Windows package name")
	}
	for seg := range strings.SplitSeq(name, ".") {
		if seg == "" {
			return fmt.Errorf("must not contain empty '.' segments")
		}
		if isWindowsReservedDeviceName(seg) || strings.HasPrefix(strings.ToLower(seg), "xn--") {
			return fmt.Errorf("uses reserved Windows package name %q", seg)
		}
	}
	return nil
}

func validateMSIXPublisher(publisher string) error {
	if publisher == "" || len(publisher) > 8192 || strings.IndexFunc(publisher, unicode.IsControl) >= 0 {
		return fmt.Errorf("windows.store.publisher %q must be 1 to 8192 characters without control characters", publisher)
	}
	key, val, ok := strings.Cut(publisher, "=")
	if !ok || strings.TrimSpace(key) == "" || strings.TrimSpace(val) == "" {
		return fmt.Errorf("windows.store.publisher %q must be a distinguished name such as CN=Example", publisher)
	}
	return nil
}

// msixProtocols validates URL schemes against the Windows MSIX protocol schema
// limits (2 to 39 lowercase characters, unique, not reserved by Windows).
func msixProtocols(schemes []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(schemes))
	for _, raw := range schemes {
		scheme := strings.ToLower(raw)
		if len(scheme) < 2 || len(scheme) > 39 {
			return nil, fmt.Errorf("url_schemes: an MSIX package registers schemes of 2 to 39 characters, not %q", raw)
		}
		if !msixProtocolPattern.MatchString(scheme) {
			return nil, fmt.Errorf("url_schemes: %q is not a valid MSIX protocol name", raw)
		}
		if msixReservedProtocols[scheme] ||
			strings.HasPrefix(scheme, "ms-") ||
			strings.HasPrefix(scheme, "microsoft.windows.") ||
			strings.HasPrefix(scheme, "windows.") ||
			strings.HasPrefix(scheme, "explorer.") {
			return nil, fmt.Errorf("url_schemes: %q is reserved by Windows and cannot be declared in an MSIX package", raw)
		}
		if seen[scheme] {
			return nil, fmt.Errorf("url_schemes: %q is declared twice in the MSIX package", raw)
		}
		seen[scheme] = true
		out = append(out, scheme)
	}
	return out, nil
}

// msixFileTypes converts file_types into Windows MSIX FileTypeAssociation
// declarations. Windows requires each FileType to be a single dot-prefixed
// extension of at most 64 characters (63 after the dot), containing no extra
// dots or invalid filename characters, and unique across the package.
// Extensions that cannot be declared in MSIX (such as tar.gz or duplicates
// across types) are omitted with a warning so cross-platform apps keep them on
// other targets; a type left with no extensions is omitted.
func msixFileTypes(types []fileType, warn func(string)) ([]msixFileType, error) {
	declaredExt := map[string]bool{}
	usedNames := map[string]bool{}
	var out []msixFileType
	for _, t := range types {
		if t.Folders || len(t.Extensions) == 0 || !t.On("windows") {
			continue
		}
		var exts []string
		for _, raw := range t.Extensions {
			ext := strings.ToLower(raw)
			reason := ""
			switch {
			case ext == "" || strings.ContainsRune(ext, '.') || len(ext) > 63 || !validMSIXFileTypeExt(ext):
				reason = "an MSIX package declares single-part extensions of at most 63 characters"
			case declaredExt[ext]:
				reason = "an earlier file type already declares it, and an MSIX package declares each extension once"
			}
			if reason != "" {
				if warn != nil {
					label := t.Name
					if label == "" {
						label = raw
					}
					warn(fmt.Sprintf("file_types %q: .%s is left out of the MSIX package: %s", label, raw, reason))
				}
				continue
			}
			declaredExt[ext] = true
			exts = append(exts, "."+ext)
		}
		if len(exts) == 0 {
			continue
		}
		if len(exts) > 1000 {
			return nil, fmt.Errorf("file_types %q: an MSIX file type association declares at most 1000 extensions, not %d", t.Name, len(exts))
		}
		display := t.Name
		if display == "" {
			display = exts[0]
		}
		if len(display) > 256 || strings.IndexFunc(display, unicode.IsControl) >= 0 {
			return nil, fmt.Errorf("file_types %q: an MSIX DisplayName must be at most 256 characters without control characters", display)
		}
		assocName := msixAssociationName(t.Name, exts[0][1:], usedNames)
		usedNames[assocName] = true
		out = append(out, msixFileType{
			Name:        assocName,
			DisplayName: display,
			Extensions:  exts,
		})
	}
	return out, nil
}

func validMSIXFileTypeExt(ext string) bool {
	for _, r := range ext {
		if r < 0x20 || unicode.IsSpace(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return false
		}
	}
	return true
}

// msixAssociationName derives a stable, unique, lowercase ASCII association
// Name of 1 to 64 characters (Windows ST_FileTypeAssociationName) from the
// type's display name, falling back to its first valid extension or "file".
func msixAssociationName(displayName, firstExt string, used map[string]bool) string {
	alnum := func(s string) string {
		var b strings.Builder
		for _, r := range strings.ToLower(s) {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	base := alnum(displayName)
	if base == "" {
		base = alnum(firstExt)
	}
	if base == "" {
		base = "file"
	}
	if len(base) > 64 {
		base = base[:64]
	}
	name := base
	for n := 2; used[name]; n++ {
		suffix := strconv.Itoa(n)
		prefix := base
		if len(prefix)+len(suffix) > 64 {
			prefix = prefix[:64-len(suffix)]
		}
		name = prefix + suffix
	}
	return name
}

// msixData is what AppxManifest.xml says.
type msixData struct {
	Identity, Publisher, PublisherName, Version, Arch string
	Name, Description, Exe                            string
	StartupTask                                       string
	Languages                                         []string
	FileTypes                                         []msixFileType
	URLSchemes                                        []string
	DeviceCapabilities                                []string
}

// msixFileType is a kind of document the package opens.
type msixFileType struct {
	Name, DisplayName string
	Extensions        []string
}

// msixManifest is the package's AppxManifest.xml: the app, which runs with full trust as desktop apps do, its logos, languages and file types, and the devices it uses.
func msixManifest(p *project, arch string) ([]byte, error) {
	return msixManifestWithWarn(p, arch, nil)
}

func msixManifestWithWarn(p *project, arch string, warn func(string)) ([]byte, error) {
	stem := p.outputStem()
	if err := validateWindowsFileName(stem); err != nil {
		return nil, fmt.Errorf("MSIX executable %q: %w", stem+".exe", err)
	}
	identity, err := msixIdentityName(p)
	if err != nil {
		return nil, err
	}
	d := msixData{
		Identity:      identity,
		Publisher:     p.Windows.Store.Publisher,
		PublisherName: p.Windows.Store.PublisherName,
		Version:       msixVersion(p.Version),
		Arch:          msixArch[arch],
		Name:          msixAppDisplayName,
		Description:   msixAppDisplayName,
		Exe:           stem + ".exe",
		StartupTask:   appstartup.WindowsTaskID,

		DeviceCapabilities: p.Windows.DeviceCapabilities,
	}
	if d.PublisherName == "" {
		d.PublisherName = p.maintainer()
	}
	if d.PublisherName == "" || len(d.PublisherName) > 256 || strings.IndexFunc(d.PublisherName, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("MSIX PublisherDisplayName %q must be 1 to 256 characters without control characters", d.PublisherName)
	}
	if d.Publisher == "" {
		d.Publisher = "CN=" + strings.NewReplacer(",", " ", "=", " ", "\"", " ", "+", " ", "<", " ", ">", " ", ";", " ", "#", " ").Replace(d.PublisherName)
	}
	if err := validateMSIXPublisher(d.Publisher); err != nil {
		return nil, err
	}
	n, err := msixResourceNames(p)
	if err != nil {
		return nil, err
	}
	for _, lang := range n.languages() {
		d.Languages = append(d.Languages, strings.ToLower(lang))
	}
	d.FileTypes, err = msixFileTypes(p.FileTypes, warn)
	if err != nil {
		return nil, err
	}
	d.URLSchemes, err = msixProtocols(p.URLSchemes)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err = msixManifestTemplate.Execute(&out, d)
	return out.Bytes(), err
}

var msixManifestTemplate = template.Must(template.New("msix").Funcs(template.FuncMap{"x": xmlText}).Parse(`<?xml version="1.0" encoding="utf-8"?>
<Package xmlns="http://schemas.microsoft.com/appx/manifest/foundation/windows10"
  xmlns:uap="http://schemas.microsoft.com/appx/manifest/uap/windows10"
  xmlns:uap3="http://schemas.microsoft.com/appx/manifest/uap/windows10/3"
  xmlns:desktop="http://schemas.microsoft.com/appx/manifest/desktop/windows10"
  xmlns:rescap="http://schemas.microsoft.com/appx/manifest/foundation/windows10/restrictedcapabilities"
  IgnorableNamespaces="uap uap3 desktop rescap">
  <Identity Name="{{x .Identity}}" Publisher="{{x .Publisher}}" Version="{{.Version}}" ProcessorArchitecture="{{.Arch}}"/>
  <Properties>
    <DisplayName>{{x .Name}}</DisplayName>
    <PublisherDisplayName>{{x .PublisherName}}</PublisherDisplayName>
    <Logo>Assets\StoreLogo.png</Logo>
  </Properties>
  <Dependencies>
    <TargetDeviceFamily Name="Windows.Desktop" MinVersion="10.0.17763.0" MaxVersionTested="10.0.26100.0"/>
  </Dependencies>
  <Resources>
{{- range .Languages}}
    <Resource Language="{{x .}}"/>
{{- end}}
  </Resources>
  <Applications>
    <Application Id="App" Executable="{{x .Exe}}" EntryPoint="Windows.FullTrustApplication">
      <uap:VisualElements DisplayName="{{x .Name}}" Description="{{x .Description}}" BackgroundColor="transparent"
        Square150x150Logo="Assets\Square150x150Logo.png" Square44x44Logo="Assets\Square44x44Logo.png"/>
      <Extensions>
        <desktop:Extension Category="windows.startupTask" Executable="{{x .Exe}}" EntryPoint="Windows.FullTrustApplication">
          <desktop:StartupTask TaskId="{{x .StartupTask}}" Enabled="false" DisplayName="{{x .Name}}"/>
        </desktop:Extension>
{{- range .FileTypes}}
        <uap:Extension Category="windows.fileTypeAssociation">
          <uap:FileTypeAssociation Name="{{x .Name}}">
            <uap:DisplayName>{{x .DisplayName}}</uap:DisplayName>
            <uap:SupportedFileTypes>
{{- range .Extensions}}
              <uap:FileType>{{x .}}</uap:FileType>
{{- end}}
            </uap:SupportedFileTypes>
          </uap:FileTypeAssociation>
        </uap:Extension>
{{- end}}
{{- range .URLSchemes}}
        <uap3:Extension Category="windows.protocol">
          <uap3:Protocol Name="{{x .}}" Parameters="-- &quot;%1&quot;"/>
        </uap3:Extension>
{{- end}}
      </Extensions>
    </Application>
  </Applications>
  <Capabilities>
    <Capability Name="internetClient"/>
    <rescap:Capability Name="runFullTrust"/>
{{- range .DeviceCapabilities}}
    <DeviceCapability Name="{{x .}}"/>
{{- end}}
  </Capabilities>
</Package>
`))
