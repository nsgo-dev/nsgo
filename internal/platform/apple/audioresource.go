//go:build darwin

package apple

// AVPlayer opens an http(s) URL itself, so a streamed MP3 has no file for mp3tag to copy. A player first asks for the start of the file and reads its header there; only an MP3 whose header has to change then plays through a videoResource, which serves AVFoundation the server's ranges with the encoder's name in the header changed. Everything else, live streams and playlists among them, stays AVFoundation's own.

import (
	"context"
	"errors"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag"
)

const (
	// mp3HeaderTimeout is how long a player waits for the start of a file before it plays it as it is.
	mp3HeaderTimeout = 5 * time.Second
	// mp3HeaderRequest is the bytes asked for at a time: ffmpeg's ID3v2 tag and the first frame fit unless the tag holds a picture, which a second request skips.
	mp3HeaderRequest = 4 << 10
	// mp3HeaderSkip is the most read past to get to the first frame from a server that ignores ranges.
	mp3HeaderSkip = 1 << 20
)

// streamedMP3 is the URL of source when it may name an MP3, or nil: its extension does not say otherwise.
func streamedMP3(source string) *url.URL {
	u := videoResourceURL(source)
	if u == nil {
		return nil
	}
	switch strings.ToLower(path.Ext(u.Path)) {
	case ".aac", ".ac3", ".aif", ".aiff", ".caf", ".flac", ".m4a", ".m4b", ".mp4", ".mov", ".ogg", ".opus", ".pls", ".wav":
		return nil
	}
	return u
}

// findPatch reads the header of the MP3 r streams. It finds none in a response without a length, as a live stream's, one that fails and one that takes too long.
func (r *videoResource) findPatch(ctx context.Context) mp3tag.Patch {
	ctx, cancel := context.WithTimeout(ctx, mp3HeaderTimeout)
	defer cancel()
	h := &mp3Header{resource: r, ctx: ctx}
	defer h.close()
	return mp3tag.Find(h).KeepBitrate()
}

// mp3Header reads the start of a streamed file at rising offsets, as mp3tag.Find does.
type mp3Header struct {
	resource *videoResource
	ctx      context.Context
	// bytes are those last read, from at on, and body the rest of a response from a server that ignores ranges.
	bytes []byte
	at    int64
	body  io.ReadCloser
}

func (h *mp3Header) close() {
	if h.body != nil {
		h.body.Close()
		h.body = nil
	}
}

func (h *mp3Header) ReadAt(p []byte, at int64) (int, error) {
	if at < h.at || at+int64(len(p)) > h.at+int64(len(h.bytes)) {
		if err := h.fetch(at); err != nil {
			return 0, err
		}
	}
	n := copy(p, h.bytes[at-h.at:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// fetch reads mp3HeaderRequest bytes from at on, or as many as there are.
func (h *mp3Header) fetch(at int64) error {
	var body io.Reader
	if h.body != nil {
		skip := at - h.at - int64(len(h.bytes))
		if at < h.at || skip > mp3HeaderSkip {
			return errors.New("the first frame is too far into the file")
		}
		if skip < 0 {
			body = io.MultiReader(strings.NewReader(string(h.bytes[at-h.at:])), h.body)
		} else if _, err := io.CopyN(io.Discard, h.body, skip); err != nil {
			return err
		} else {
			body = h.body
		}
	} else {
		t, head, _, err := h.resource.response(h.ctx, videoResourceRange{offset: at, length: mp3HeaderRequest})
		if err != nil {
			return err
		}
		if head.status == 200 {
			h.body = t
		} else {
			defer t.Close()
		}
		body = t
	}
	buf := make([]byte, mp3HeaderRequest)
	n, err := io.ReadFull(body, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return err
	}
	h.bytes, h.at = buf[:n], at
	return nil
}
