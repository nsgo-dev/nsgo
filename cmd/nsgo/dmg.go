package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// dmgName is the disk image's file: <slug>-<version>-macos-<arch>.dmg,
// each architecture's named apart so a release keeps both.
func dmgName(p *project, arch string) string {
	return p.releaseName("macos_"+arch, ".dmg")
}

// buildDMG puts app, the signed bundle, into a compressed read-only disk
// image in dir using the pure-Go mountless builder. sign.identity signs
// the image on macOS, which an ad hoc build leaves unsigned. It returns
// the image's path.
func buildDMG(ctx context.Context, p *project, app, dir, arch string) (string, error) {
	dmg := filepath.Join(dir, dmgName(p, arch))
	if err := buildDMGTo(ctx, p, app, dmg); err != nil {
		return "", err
	}
	if p.Sign.Identity != "" && p.Sign.Identity != "-" {
		stage(ctx, "signing the disk image")
		if err := run(ctx, "codesign", "--force", "--timestamp", "--sign", p.Sign.Identity, dmg); err != nil {
			return "", err
		}
	}
	return dmg, nil
}

// buildDMGTo builds a compressed read-only UDZO disk image at outPath from
// the existing .app bundle at app without mounting or invoking macOS tools.
// Opening the image shows app beside a link to /Applications over the
// background picture (dmgbackground.go), laid out by a .DS_Store (dsstore.go)
// with exact HFS+ CNIDs and dates in its alias record, under the volume's icon.
// It leaves app and its signatures untouched.
func buildDMGTo(ctx context.Context, p *project, app, outPath string) error {
	stage(ctx, "making the disk image")
	if err := ctx.Err(); err != nil {
		return err
	}
	epoch, err := sourceDateEpoch()
	if err != nil {
		return err
	}
	volTime := epoch
	if volTime.IsZero() {
		volTime = time.Now().UTC().Truncate(time.Second)
	}
	volume, err := p.displayName()
	if err != nil {
		return err
	}
	pic, err := dmgBackground(p)
	if err != nil {
		return err
	}
	icon, err := p.iconFile(p.MacOS.DMGIcon, ".icns")
	if err != nil {
		return err
	}

	hb, err := newHFSBuilder(volume, volTime)
	if err != nil {
		return err
	}
	if icon != nil {
		hb.root.finderFlags = finderHasCustomIcon
	}

	appName := filepath.Base(app)
	if err := addBundleToHFS(ctx, hb, hb.root, app, appName, epoch); err != nil {
		return err
	}
	if _, err := hb.addSymlink(hb.root, "Applications", "/Applications", volTime); err != nil {
		return err
	}
	bgDir, err := hb.addDir(hb.root, ".background", 0o755, volTime, finderIsInvisible)
	if err != nil {
		return err
	}
	bgFile, err := hb.addMemoryFile(bgDir, pic.name, pic.data, 0o644, volTime, finderIsInvisible)
	if err != nil {
		return err
	}
	if icon != nil {
		if _, err := hb.addMemoryFile(hb.root, ".VolumeIcon.icns", icon, 0o644, volTime, finderIsInvisible); err != nil {
			return err
		}
	}

	layout := layoutFor(pic.width, pic.height)
	layout.BackgroundAlias = macAlias(macAliasInfo{
		volume:        volume,
		volumeCreated: hb.volumeTime,
		parentCNID:    bgDir.cnid,
		parentName:    bgDir.name,
		fileCNID:      bgFile.cnid,
		fileCreated:   bgFile.createDate,
		fileName:      bgFile.name,
		path:          "/.background/" + pic.name,
	})
	dsData, err := dsStore(dmgRecords(appName, layout))
	if err != nil {
		return err
	}
	if _, err := hb.addMemoryFile(hb.root, ".DS_Store", dsData, 0o644, volTime, finderIsInvisible); err != nil {
		return err
	}

	vol, err := hb.build()
	if err != nil {
		return err
	}

	seed := fmt.Sprintf("%s:%s:%d:%d", volume, appName, hb.volumeTime, vol.totalBlocks)
	return writeFileAtomically(outPath, func(w io.Writer) error {
		bw := bufio.NewWriterSize(w, 256*1024)
		if err := writeUDZO(bw, vol, seed); err != nil {
			return err
		}
		return bw.Flush()
	})
}

func addBundleToHFS(ctx context.Context, hb *hfsBuilder, parent *hfsEntry, srcDir, name string, epoch time.Time) error {
	info, err := os.Lstat(srcDir)
	if err != nil {
		return err
	}
	mtime := dmgEntryTime(info.ModTime(), epoch)
	rootDir, err := hb.addDir(parent, name, hfsDirPerm(info.Mode().Perm()), mtime, 0)
	if err != nil {
		return err
	}
	return walkBundleIntoHFS(ctx, hb, rootDir, srcDir, "", epoch)
}

func walkBundleIntoHFS(ctx context.Context, hb *hfsBuilder, parent *hfsEntry, srcDir, relPrefix string, epoch time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	for _, de := range entries {
		name := de.Name()
		fullPath := filepath.Join(srcDir, name)
		relSlash := name
		if relPrefix != "" {
			relSlash = path.Join(relPrefix, name)
		}
		info, err := os.Lstat(fullPath)
		if err != nil {
			return err
		}
		mtime := dmgEntryTime(info.ModTime(), epoch)
		mode := info.Mode()
		switch {
		case mode&os.ModeSymlink != 0:
			target, err := os.Readlink(fullPath)
			if err != nil {
				return err
			}
			if _, err := hb.addSymlink(parent, name, target, mtime); err != nil {
				return err
			}
		case mode.IsDir():
			child, err := hb.addDir(parent, name, hfsDirPerm(mode.Perm()), mtime, 0)
			if err != nil {
				return err
			}
			if err := walkBundleIntoHFS(ctx, hb, child, fullPath, relSlash, epoch); err != nil {
				return err
			}
		case mode.IsRegular():
			perm := hfsFilePerm(relSlash, fullPath, mode.Perm())
			if _, err := hb.addDiskFile(parent, name, fullPath, uint64(info.Size()), perm, mtime, 0); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported file type %v in bundle: %s", mode.Type(), relSlash)
		}
	}
	return nil
}

func dmgEntryTime(mtime, epoch time.Time) time.Time {
	if !epoch.IsZero() {
		return epoch
	}
	return mtime.UTC()
}

func hfsDirPerm(perm os.FileMode) uint16 {
	if runtime.GOOS == "windows" {
		return 0o755
	}
	return uint16(perm & 0o7777)
}

// hfsFilePerm returns the POSIX file mode stored in HFS+. On Unix hosts it
// preserves the source mode verbatim; on Windows, where NTFS does not carry
// Unix execute bits, it restores 0o755 for executables inside Contents/MacOS,
// Contents/Helpers, or Mach-O/script binaries so the resulting .app launches
// cleanly on macOS.
func hfsFilePerm(relSlash, fullPath string, perm os.FileMode) uint16 {
	if runtime.GOOS != "windows" {
		return uint16(perm & 0o7777)
	}
	if strings.HasPrefix(relSlash, "Contents/MacOS/") ||
		strings.Contains(relSlash, "/Contents/MacOS/") ||
		strings.HasPrefix(relSlash, "Contents/Helpers/") ||
		strings.Contains(relSlash, "/Contents/Helpers/") ||
		isMachOOrScript(fullPath) {
		return 0o755
	}
	return 0o644
}

func isMachOOrScript(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var hdr [4]byte
	n, err := io.ReadFull(f, hdr[:])
	if err != nil && n < 2 {
		return false
	}
	if n >= 2 && hdr[0] == '#' && hdr[1] == '!' {
		return true
	}
	if n < 4 {
		return false
	}
	magic := binary.BigEndian.Uint32(hdr[:])
	switch magic {
	case 0xFEEDFACE, 0xFEEDFACF, 0xCEFAEDFE, 0xCFFAEDFE, 0xCAFEBABE, 0xBEBAFECA:
		return true
	}
	return false
}

func writeFileAtomically(dst string, write func(io.Writer) error) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".dmg-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := write(tmp); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		if runtime.GOOS == "windows" {
			_ = os.Remove(dst)
			if err2 := os.Rename(tmpPath, dst); err2 == nil {
				cleanup = false
				return nil
			}
		}
		return err
	}
	cleanup = false
	return nil
}

// hdiutil runs hdiutil, again while it fails with "Resource busy", as
// Spotlight or an antivirus holding an image makes it: after 2, 4, 8 and
// 16 seconds.
func hdiutil(ctx context.Context, args ...string) error {
	var err error
	for i := range 5 {
		if err = run(ctx, "hdiutil", args...); err == nil || !strings.Contains(err.Error(), "Resource busy") {
			return err
		}
		if i < 4 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(2<<i) * time.Second):
			}
		}
	}
	return err
}
