package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/andybalholm/brotli"
)

type wasmEncoding struct {
	name, extension string
	compress        func(io.Writer) io.WriteCloser
}

var (
	// Quality 8 halves level 9's 32 MiB hash table and is about 20% faster, for a module about 0.5% larger.
	wasmBrotliLevel = 8
	wasmGzipLevel   = gzip.BestCompression
)

// Prefer Brotli when the browser accepts both at the same weight.
var wasmEncodings = [...]wasmEncoding{
	{"br", ".br", func(w io.Writer) io.WriteCloser { return brotli.NewWriterLevel(w, wasmBrotliLevel) }},
	{"gzip", ".gz", func(w io.Writer) io.WriteCloser {
		gw, _ := gzip.NewWriterLevel(w, wasmGzipLevel)
		return gw
	}},
}

// wasmCopies names the client-decoded compressed module files written beside
// the plain wasm for static hosts that do not negotiate Content-Encoding.
type wasmCopies struct {
	gzipPath   string
	gzipSize   int64
	brotliPath string
	brotliSize int64
}

// writeWebWasmCopies leaves smaller representations beside the original
// module: .br and .gz for servers that negotiate content encoding, and
// .gzip or .brotli for static hosts where the loader decodes the response.
// Brotli and gzip run in parallel, streaming from path so large modules are
// not held in memory.
func writeWebWasmCopies(path, compress string) (wasmCopies, error) {
	copies, err := precompressWebFiles([]string{path}, compress)
	if err != nil {
		return wasmCopies{}, err
	}
	return copies[0], nil
}

// precompressWebFiles precompresses every file in paths with both Brotli and
// gzip (and any configured static .gzip/.brotli copy) using a bounded worker
// pool where each (file, encoding) pair is an independent job. On error, all
// workers finish and any files written by this call are removed cleanly.
func precompressWebFiles(paths []string, compress string) ([]wasmCopies, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	sizes := make([]int64, len(paths))
	for i, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		sizes[i] = info.Size()
	}

	type compressJob struct {
		fileIdx  int
		encIdx   int
		path     string
		size     int64
		dst      string
		static   string
		encoding wasmEncoding
	}
	jobs := make([]compressJob, 0, len(paths)*len(wasmEncodings))
	for i, path := range paths {
		for j, encoding := range wasmEncodings {
			static := ""
			switch {
			case encoding.name == "gzip" && (compress == "" || compress == "gzip"):
				static = path + ".gzip"
			case encoding.name == "br" && compress == "brotli":
				static = path + ".brotli"
			}
			jobs = append(jobs, compressJob{
				fileIdx:  i,
				encIdx:   j,
				path:     path,
				size:     sizes[i],
				dst:      path + encoding.extension,
				static:   static,
				encoding: encoding,
			})
		}
	}

	type jobResult struct {
		size    int64
		err     error
		written []string
	}
	results := make([]jobResult, len(jobs))
	workers := min(max(runtime.GOMAXPROCS(0), 2), len(jobs))
	work := make(chan int, len(jobs))
	for i := range jobs {
		work <- i
	}
	close(work)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for idx := range work {
				job := jobs[idx]
				sz, err := compressFile(job.path, job.size, job.dst, job.static, job.encoding.compress)
				res := jobResult{size: sz, err: err}
				if err == nil && sz > 0 {
					res.written = append(res.written, job.dst)
					if job.static != "" {
						res.written = append(res.written, job.static)
					}
				}
				results[idx] = res
			}
		})
	}
	wg.Wait()

	var firstErr error
	for _, res := range results {
		if res.err != nil {
			firstErr = res.err
			break
		}
	}
	if firstErr != nil {
		for _, res := range results {
			for _, p := range res.written {
				_ = os.Remove(p)
			}
		}
		return nil, firstErr
	}

	out := make([]wasmCopies, len(paths))
	for idx, job := range jobs {
		sz := results[idx].size
		if sz == 0 || job.static == "" {
			continue
		}
		base := filepath.Base(job.path)
		switch job.encoding.name {
		case "gzip":
			out[job.fileIdx].gzipPath = base + ".gzip"
			out[job.fileIdx].gzipSize = sz
		case "br":
			out[job.fileIdx].brotliPath = base + ".brotli"
			out[job.fileIdx].brotliSize = sz
		}
	}
	return out, nil
}

// compressFile compresses src into dst, and into static when it is not
// empty, without holding either file in memory. It reports the compressed
// size, or 0 and no files when compression does not make the module
// smaller.
func compressFile(src string, srcSize int64, dst, static string, compress func(io.Writer) io.WriteCloser) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dst), ".nsgo-wasm-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(out.Name())
	writers := []io.Writer{out}
	var extra *os.File
	if static != "" {
		extra, err = os.CreateTemp(filepath.Dir(static), ".nsgo-wasm-*")
		if err != nil {
			out.Close()
			return 0, err
		}
		defer os.Remove(extra.Name())
		writers = append(writers, extra)
	}
	w := compress(io.MultiWriter(writers...))
	_, err = io.Copy(w, in)
	err = errors.Join(err, w.Close(), out.Close())
	if extra != nil {
		err = errors.Join(err, extra.Close())
	}
	if err != nil {
		return 0, err
	}
	info, err := os.Stat(out.Name())
	if err != nil {
		return 0, err
	}
	if info.Size() >= srcSize {
		return 0, nil
	}
	names := []string{out.Name()}
	if extra != nil {
		names = append(names, extra.Name())
	}
	for _, name := range names {
		if err := os.Chmod(name, 0o644); err != nil {
			return 0, err
		}
	}
	if err := os.Rename(out.Name(), dst); err != nil {
		return 0, err
	}
	if extra != nil {
		if err := os.Rename(extra.Name(), static); err != nil {
			return 0, err
		}
	}
	return info.Size(), nil
}

// webFiles negotiates encoded modules and data chunks from the release
// manifest and leaves other files to http.FileServer.
func webFiles(dir string) http.Handler {
	root := http.Dir(dir)
	files := http.FileServer(root)
	var config webApp
	if data, err := os.ReadFile(dir + "/nsgo.json"); err == nil {
		_ = json.Unmarshal(data, &config)
	}
	var chunkFiles map[string]struct{}
	if chunks := config.WasmChunks; config.Release && chunks != nil {
		chunkFiles = make(map[string]struct{}, len(chunks.Boot)+len(chunks.Lazy)+len(chunks.Data))
		for _, chunk := range chunks.Boot {
			chunkFiles[chunk.Wasm] = struct{}{}
		}
		for _, chunk := range chunks.Lazy {
			chunkFiles[chunk.Wasm] = struct{}{}
			if chunk.Dict != "" {
				chunkFiles[chunk.Dict] = struct{}{}
			}
		}
		for _, chunk := range chunks.Data {
			chunkFiles[chunk.File] = struct{}{}
		}
	}
	base := config.Base
	if parsed, err := url.Parse(base); err == nil {
		base = parsed.Path
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if base != "" && base != "/" && strings.HasPrefix(r.URL.Path, base) {
			clone := r.Clone(r.Context())
			u := r.URL.Clone()
			u.Path, u.RawPath = "/"+strings.TrimPrefix(r.URL.Path, base), ""
			clone.URL = u
			r = clone
		}
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && strings.Contains(r.Header.Get("Accept"), "text/html") {
			f, err := root.Open(r.URL.Path)
			if err == nil {
				f.Close()
			} else if os.IsNotExist(err) {
				f, err = root.Open("index.html")
				if err == nil {
					defer f.Close()
					if stat, err := f.Stat(); err == nil {
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						http.ServeContent(w, r, "index.html", stat.ModTime(), f)
						return
					}
				}
			}
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		_, chunk := chunkFiles[path]
		if config.Release && (path == config.Wasm || chunk) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			w.Header().Add("Vary", "Accept-Encoding")
			if serveEncodedWasm(w, r, root) {
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func serveEncodedWasm(w http.ResponseWriter, r *http.Request, root http.Dir) bool {
	weights := encodingWeights(strings.Join(r.Header.Values("Accept-Encoding"), ","))
	weight := func(name string) float64 {
		if q, ok := weights[name]; ok {
			return q
		}
		return weights["*"]
	}
	choices := wasmEncodings
	if weight(choices[1].name) > weight(choices[0].name) {
		choices[0], choices[1] = choices[1], choices[0]
	}
	for _, encoding := range choices {
		if q := weight(encoding.name); q <= 0 || q < weights["identity"] {
			continue
		}
		file, err := root.Open(r.URL.Path + encoding.extension)
		if err != nil {
			continue
		}
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			file.Close()
			continue
		}
		contentType := "application/wasm"
		if !strings.HasSuffix(r.URL.Path, ".wasm") {
			contentType = "application/octet-stream"
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Encoding", encoding.name)
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		http.ServeContent(w, r, r.URL.Path, info.ModTime(), file)
		file.Close()
		return true
	}
	return false
}

func encodingWeights(header string) map[string]float64 {
	weights := map[string]float64{}
	for value := range strings.SplitSeq(header, ",") {
		name, parameter, _ := strings.Cut(value, ";")
		name = strings.ToLower(strings.TrimSpace(name))
		q := float64(1)
		if parameter = strings.TrimSpace(parameter); parameter != "" {
			value, _ := strings.CutPrefix(parameter, "q=")
			parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			q = 0
			if err == nil && parsed >= 0 && parsed <= 1 {
				q = parsed
			}
		}
		weights[name] = q
	}
	return weights
}
