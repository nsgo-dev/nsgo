package glgpu

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	glDiskCacheMaxFiles = 256
	glDiskCacheMaxBytes = 256 << 20 // 256 MiB
)

// DiskProgramCache persists OpenGL program binaries in a per-user cache directory
// keyed by driver identity (vendor, renderer, version) and shader content hash so
// large compute and render shaders load in milliseconds on subsequent launches even
// when the caller does not configure an explicit gpu.PipelineCache (#4738).
type DiskProgramCache struct {
	mu      sync.Mutex
	dir     string
	driverH string
}

var _ driver.GPUPipelineBlobCache = (*DiskProgramCache)(nil)

// NewDefaultDiskProgramCache returns a disk-backed OpenGL program binary cache under
// os.UserCacheDir()/nsgo/gl-program-cache scoped to vendor, renderer, and version.
// Returns nil if the cache directory cannot be determined or created.
func NewDefaultDiskProgramCache(vendor, renderer, version string) *DiskProgramCache {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return nil
	}
	return NewDiskProgramCache(filepath.Join(base, "nsgo", "gl-program-cache"), vendor, renderer, version)
}

// NewDiskProgramCache returns a disk-backed OpenGL program binary cache in dir
// scoped to vendor, renderer, and version.
func NewDiskProgramCache(dir, vendor, renderer, version string) *DiskProgramCache {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil
	}
	h := sha256.New()
	_, _ = h.Write([]byte("nsgo-gl-progbin-v1\x00"))
	_, _ = h.Write([]byte(vendor))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(renderer))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(version))
	return &DiskProgramCache{
		dir:     dir,
		driverH: hex.EncodeToString(h.Sum(nil))[:16],
	}
}

func (c *DiskProgramCache) path(key, backend string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(c.driverH))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(backend))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(key))
	return filepath.Join(c.dir, c.driverH+"-"+hex.EncodeToString(h.Sum(nil))[:32]+".bin")
}

func (c *DiskProgramCache) GetBackendBlob(key, backend string) ([]byte, bool) {
	if c == nil || key == "" || backend == "" {
		return nil, false
	}
	b, err := os.ReadFile(c.path(key, backend))
	if err != nil || len(b) == 0 {
		return nil, false
	}
	return b, true
}

func (c *DiskProgramCache) PutBackendBlob(key, backend string, data []byte) error {
	if c == nil || key == "" || backend == "" || len(data) == 0 {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	dst := c.path(key, backend)
	tmp, err := os.CreateTemp(c.dir, "prog-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		// On Windows os.Rename may fail if dst already exists from a concurrent process.
		_ = os.Remove(dst)
		if err2 := os.Rename(tmpName, dst); err2 != nil {
			_ = os.Remove(tmpName)
			return err2
		}
	}
	c.pruneLocked()
	return nil
}

func (c *DiskProgramCache) pruneLocked() {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	type item struct {
		path  string
		size  int64
		mtime int64
	}
	var items []item
	var total int64
	for _, de := range entries {
		if de.IsDir() || !strings.HasSuffix(de.Name(), ".bin") {
			continue
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		items = append(items, item{
			path:  filepath.Join(c.dir, de.Name()),
			size:  info.Size(),
			mtime: info.ModTime().UnixNano(),
		})
		total += info.Size()
	}
	if len(items) <= glDiskCacheMaxFiles && total <= glDiskCacheMaxBytes {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mtime < items[j].mtime })
	for len(items) > glDiskCacheMaxFiles || total > glDiskCacheMaxBytes {
		_ = os.Remove(items[0].path)
		total -= items[0].size
		items = items[1:]
	}
}

func sourceBlobCacheKey(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
