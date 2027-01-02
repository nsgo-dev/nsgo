package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Where there is no altool, App Store Connect's build uploads API takes the package: a build upload for the version, a file in it, whose parts go to the addresses the API answers with, and then a wait for the service to read it.

// uploadOperation is one part of a file: what to send where.
type uploadOperation struct {
	Method         string `json:"method"`
	URL            string `json:"url"`
	Offset         int64  `json:"offset"`
	Length         int64  `json:"length"`
	RequestHeaders []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"requestHeaders"`
}

func jsonAPIData(kind, id string, attributes, relationships map[string]any) map[string]any {
	data := map[string]any{"type": kind}
	if id != "" {
		data["id"] = id
	}
	if attributes != nil {
		data["attributes"] = attributes
	}
	if relationships != nil {
		data["relationships"] = relationships
	}
	return map[string]any{"data": data}
}

// uploadWithAPI delivers file to App Store Connect and waits until it took the package in or refused it.
func (u appleUploader) uploadWithAPI(ctx context.Context, file string, build appleUpload) error {
	apps, err := u.list(ctx, "apps", url.Values{"filter[bundleId]": {build.bundle}, "fields[apps]": {"bundleId"}, "limit": {"2"}})
	if err != nil {
		return err
	}
	if len(apps) != 1 || apps[0].ID == "" {
		return apiError(storeTargetAppStore, 0, "APP_NOT_FOUND", fmt.Errorf("App Store Connect has no matching app for %s visible to the API key", build.bundle))
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	// App Store Connect refuses a SHA-256 here and takes an MD5.
	sum := md5.New()
	size, err := io.Copy(sum, f)
	if err != nil {
		return err
	}
	event("uploading %s %s (%s) to App Store Connect", build.bundle, build.version, build.build)
	var upload struct{ Data ascResource }
	if err := u.store.doJSON(ctx, http.MethodPost, "/v1/buildUploads", jsonAPIData("buildUploads", "", map[string]any{
		"cfBundleShortVersionString": build.version, "cfBundleVersion": build.build, "platform": build.platform,
	}, map[string]any{"app": jsonAPIData("apps", apps[0].ID, nil, nil)}), &upload); err != nil {
		return err
	}
	uti := "com.apple.ipa"
	if strings.EqualFold(filepath.Ext(file), ".pkg") {
		uti = "com.apple.pkg"
	}
	var reservation struct {
		Data struct {
			ID         string `json:"id"`
			Attributes struct {
				Operations []uploadOperation `json:"uploadOperations"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := u.store.doJSON(ctx, http.MethodPost, "/v1/buildUploadFiles", jsonAPIData("buildUploadFiles", "", map[string]any{
		"assetType": "ASSET", "fileName": filepath.Base(file), "fileSize": size, "uti": uti,
	}, map[string]any{"buildUpload": jsonAPIData("buildUploads", upload.Data.ID, nil, nil)}), &reservation); err != nil {
		return err
	}
	operations := reservation.Data.Attributes.Operations
	var covered int64
	for _, op := range operations {
		if op.Offset < 0 || op.Length <= 0 || op.Length > size-op.Offset {
			return errors.New("App Store Connect asked for a part outside the package")
		}
		covered += op.Length
	}
	if upload.Data.ID == "" || reservation.Data.ID == "" || covered != size {
		return errors.New("App Store Connect did not say where to upload the whole package")
	}
	for i, op := range operations {
		if err := u.uploadPart(ctx, f, op); err != nil {
			return networkError(storeTargetAppStore, fmt.Errorf("uploading part %d of %d: %w", i+1, len(operations), err))
		}
	}
	if err := u.store.doJSON(ctx, http.MethodPatch, "/v1/buildUploadFiles/"+reservation.Data.ID, jsonAPIData("buildUploadFiles", reservation.Data.ID, map[string]any{
		"uploaded": true, "sourceFileChecksums": map[string]any{"file": map[string]any{"algorithm": "MD5", "hash": hex.EncodeToString(sum.Sum(nil))}},
	}, nil), nil); err != nil {
		return err
	}
	event("waiting for App Store Connect to read %s", filepath.Base(file))
	return u.awaitUpload(ctx, upload.Data.ID, build)
}

// uploadPart sends one part of the package, again when the connection or the service fails. The address is a secret of its own and takes no API key, so errors leave it out.
func (u appleUploader) uploadPart(ctx context.Context, f io.ReaderAt, op uploadOperation) error {
	// A part takes as long as the connection needs, unlike the API's small answers.
	client := &http.Client{Transport: u.store.client().Transport, Timeout: 30 * time.Minute}
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, op.Method, op.URL, io.NopCloser(io.NewSectionReader(f, op.Offset, op.Length)))
		if err != nil {
			return errors.New("App Store Connect gave an invalid address")
		}
		req.ContentLength = op.Length
		for _, h := range op.RequestHeaders {
			req.Header.Set(h.Name, h.Value)
		}
		retry := true
		resp, err := client.Do(req)
		if err == nil {
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			if resp.StatusCode/100 == 2 {
				return nil
			}
			err = fmt.Errorf("HTTP %d", resp.StatusCode)
			retry = resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests
		} else if wrapped, ok := errors.AsType[*url.Error](err); ok {
			err = wrapped.Err
		}
		if !retry || attempt == 4 || ctx.Err() != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(u.pollEvery(2 * time.Second)):
		}
	}
}

func (u appleUploader) pollEvery(otherwise time.Duration) time.Duration {
	if u.pollInterval > 0 {
		return u.pollInterval
	}
	return otherwise
}

// awaitUpload waits for the build upload to end, with what App Store Connect found wrong as the error of one it refuses.
func (u appleUploader) awaitUpload(ctx context.Context, id string, build appleUpload) error {
	timeout := u.waitTimeout
	if timeout <= 0 {
		timeout = time.Hour
	}
	deadline := time.Now().Add(timeout)
	for {
		var answer struct {
			Data struct {
				Attributes struct {
					State struct {
						State  string `json:"state"`
						Errors []struct {
							Code        string `json:"code"`
							Description string `json:"description"`
						} `json:"errors"`
					} `json:"state"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if err := u.store.doJSON(ctx, http.MethodGet, "/v1/buildUploads/"+id, nil, &answer); err != nil {
			return err
		}
		switch state := answer.Data.Attributes.State; state.State {
		case "COMPLETE":
			done("App Store Connect processed %s %s (%s)", build.bundle, build.version, build.build)
			return nil
		case "FAILED":
			var found []string
			for _, e := range state.Errors {
				found = append(found, strings.TrimSpace(e.Code+" "+e.Description))
			}
			return apiError(storeTargetAppStore, 0, "UPLOAD_FAILED", fmt.Errorf("App Store Connect rejected %s %s (%s): %s", build.bundle, build.version, build.build, strings.Join(found, "; ")))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("App Store Connect is still reading %s %s (%s) after %s: look at it there before uploading again", build.bundle, build.version, build.build, timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(u.pollEvery(15 * time.Second)):
		}
	}
}
