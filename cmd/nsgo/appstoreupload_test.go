package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// uploadService is App Store Connect's build uploads API for one file, whose first part fails once.
type uploadService struct {
	t        *testing.T
	url      string
	final    string // the build upload's last state
	size     int64  // what the parts cover
	got      []byte
	requests []string
	failed   bool
	polls    int
}

func (s *uploadService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.requests = append(s.requests, r.Method+" "+r.URL.Path)
	if part, ok := strings.CutPrefix(r.URL.Path, "/part/"); ok {
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Part") != part {
			s.t.Errorf("part %s has headers %v", part, r.Header)
		}
		if !s.failed {
			s.failed = true
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		s.got = append(s.got, body...)
		return
	}
	if r.Header.Get("Authorization") != "Bearer token" {
		s.t.Errorf("%s %s has no token", r.Method, r.URL.Path)
	}
	var request struct {
		Data struct {
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	json.Unmarshal(body, &request)
	a := request.Data.Attributes
	switch r.Method + " " + r.URL.Path {
	case "GET /v1/apps":
		io.WriteString(w, `{"data":[{"type":"apps","id":"app"}]}`)
	case "POST /v1/buildUploads":
		if a["cfBundleShortVersionString"] != "1.2.3" || a["cfBundleVersion"] != "42" || a["platform"] != "MAC_OS" {
			s.t.Errorf("build upload %v", a)
		}
		io.WriteString(w, `{"data":{"type":"buildUploads","id":"up"}}`)
	case "POST /v1/buildUploadFiles":
		if a["uti"] != "com.apple.pkg" || a["fileName"] != "Example.pkg" || a["fileSize"] != 10.0 || a["assetType"] != "ASSET" {
			s.t.Errorf("file %v", a)
		}
		fmt.Fprintf(w, `{"data":{"type":"buildUploadFiles","id":"file","attributes":{"uploadOperations":[
			{"method":"PUT","url":"%s/part/1","offset":0,"length":6,"requestHeaders":[{"name":"X-Part","value":"1"}]},
			{"method":"PUT","url":"%[1]s/part/2","offset":6,"length":%d,"requestHeaders":[{"name":"X-Part","value":"2"}]}]}}}`, s.url, s.size-6)
	case "PATCH /v1/buildUploadFiles/file":
		sums, _ := json.Marshal(a["sourceFileChecksums"])
		if a["uploaded"] != true || string(sums) != `{"file":{"algorithm":"MD5","hash":"781e5e245d69b566979b86e28d23f2c7"}}` {
			s.t.Errorf("file's end %v, %s", a, sums)
		}
		io.WriteString(w, `{"data":{"type":"buildUploadFiles","id":"file"}}`)
	case "GET /v1/buildUploads/up":
		state := "PROCESSING"
		if s.polls++; s.polls > 1 {
			state = s.final
		}
		fmt.Fprintf(w, `{"data":{"type":"buildUploads","id":"up","attributes":{"state":{"state":%q,"errors":[{"code":"90129","description":"The name is taken."}]}}}}`, state)
	default:
		s.t.Errorf("unexpected %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestUploadWithAPI(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Example.pkg")
	if err := os.WriteFile(file, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, final, want string
		size              int64
	}{
		{name: "taken", final: "COMPLETE", size: 10},
		{name: "refused", final: "FAILED", size: 10, want: "The name is taken."},
		{name: "never read", final: "PROCESSING", size: 10, want: "still reading"},
		{name: "not all of it", size: 9, want: "the whole package"},
		{name: "more than it", size: 11, want: "outside the package"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &uploadService{t: t, final: tc.final, size: tc.size}
			server := httptest.NewServer(s)
			defer server.Close()
			s.url = server.URL
			u := appleUploader{
				store:        &appStoreClient{baseURL: server.URL, httpClient: server.Client(), tokenFunc: func(context.Context) (string, error) { return "token", nil }},
				pollInterval: time.Millisecond, waitTimeout: 50 * time.Millisecond,
			}
			err := u.uploadWithAPI(t.Context(), file, appleUpload{bundle: "dev.nsgo.example", version: "1.2.3", build: "42", platform: "MAC_OS"})
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("error = %v, want %q", err, tc.want)
				}
				return
			}
			if err != nil || string(s.got) != "0123456789" {
				t.Fatalf("uploaded %q, %v after %v", s.got, err, s.requests)
			}
		})
	}
}
