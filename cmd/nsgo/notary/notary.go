// Package notary notarizes macOS software without Apple's tools: it submits files to Apple's notary service through its HTTP API, as notarytool does, and fetches the tickets the service issues, as stapler does.
package notary

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	defaultServiceURL = "https://appstoreconnect.apple.com/notary/v2"
	defaultTicketURL  = "https://api.apple-cloudkit.com/database/1/com.apple.gk.ticket-delivery/production/public/records/lookup"
	// region is where Apple's upload bucket lies.
	region = "us-west-2"
)

// Client talks to the notary service.
type Client struct {
	// Token returns a JSON web token of an App Store Connect API key, asked for anew for each request, as tokens last minutes.
	Token func(ctx context.Context) (string, error)
	// HTTP makes the requests; http.DefaultClient without one.
	HTTP *http.Client
	// Poll is how long to wait between two looks at a submission or a ticket, 10 seconds when 0.
	Poll time.Duration

	// The services' addresses, Apple's when empty; tests replace them.
	serviceURL, uploadURL, ticketURL string
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) wait(ctx context.Context) error {
	poll := c.Poll
	if poll == 0 {
		poll = 10 * time.Second
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(poll):
		return nil
	}
}

// statusError is an answer that is no success.
type statusError struct {
	code int
	text string
}

func (e *statusError) Error() string {
	return strings.TrimSpace(fmt.Sprintf("HTTP %d %s", e.code, e.text))
}

// temporary reports whether asking again may help: the connection failed, or the service is busy or failing.
func temporary(err error) bool {
	if status, ok := errors.AsType[*statusError](err); ok {
		return status.code == http.StatusTooManyRequests || status.code >= 500
	}
	_, ok := errors.AsType[*url.Error](err)
	return ok && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}

func (c *Client) do(req *http.Request, answer any) error {
	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode/100 != 2 {
		return &statusError{resp.StatusCode, string(body[:min(len(body), 1000)])}
	}
	if raw, ok := answer.(*[]byte); ok {
		*raw = body
		return nil
	}
	if answer == nil {
		return nil
	}
	return json.Unmarshal(body, answer)
}

// call makes a request of the notary service's API.
func (c *Client) call(ctx context.Context, method, path string, body, answer any) error {
	base := c.serviceURL
	if base == "" {
		base = defaultServiceURL
	}
	var content io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		content = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, content)
	if err != nil {
		return err
	}
	token, err := c.Token(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.do(req, answer)
}

// Rejected is the verdict on software the service refuses a ticket.
type Rejected struct {
	// Status is the service's word for it, such as Invalid.
	Status string
	// Log is the service's JSON report of what it found, when there is one.
	Log string
}

func (r *Rejected) Error() string { return strings.TrimSpace(r.Status + "\n" + r.Log) }

// Submit uploads file, a disk image, an installer package or a zip archive, and waits for the verdict, which takes minutes. It returns a *Rejected error when the service refuses the file.
func (c *Client) Submit(ctx context.Context, file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	var submission struct {
		Data struct {
			ID         string
			Attributes struct {
				AccessKey    string `json:"awsAccessKeyId"`
				SecretKey    string `json:"awsSecretAccessKey"`
				SessionToken string `json:"awsSessionToken"`
				Bucket       string
				Object       string
			}
		}
	}
	if err := c.call(ctx, http.MethodPost, "/submissions", map[string]any{"submissionName": filepath.Base(file), "sha256": sum}, &submission); err != nil {
		return fmt.Errorf("submitting to the notary service: %w", err)
	}
	a := submission.Data.Attributes
	if submission.Data.ID == "" || a.Bucket == "" || a.Object == "" {
		return errors.New("the notary service gave no place to upload to")
	}
	base := c.uploadURL
	if base == "" {
		base = "https://" + a.Bucket + ".s3." + region + ".amazonaws.com"
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, base+"/"+escapePath(strings.TrimPrefix(a.Object, "/")), io.NopCloser(f))
	if err != nil {
		return err
	}
	req.ContentLength = size
	req.Header.Set("X-Amz-Security-Token", a.SessionToken)
	signAWS(req, a.AccessKey, a.SecretKey, region, sum, time.Now())
	if err := c.do(req, nil); err != nil {
		return fmt.Errorf("uploading to the notary service: %w", err)
	}
	return c.verdict(ctx, submission.Data.ID)
}

func (c *Client) verdict(ctx context.Context, id string) error {
	failures := 0
	for {
		if err := c.wait(ctx); err != nil {
			return err
		}
		var answer struct {
			Data struct{ Attributes struct{ Status string } }
		}
		if err := c.call(ctx, http.MethodGet, "/submissions/"+id, nil, &answer); err != nil {
			// A wait of minutes outlives a lost connection or a busy service.
			if failures++; temporary(err) && failures < 10 {
				continue
			}
			return fmt.Errorf("asking the notary service about submission %s: %w", id, err)
		}
		failures = 0
		switch status := answer.Data.Attributes.Status; status {
		case "Accepted":
			return nil
		case "In Progress", "":
		default:
			return &Rejected{Status: status, Log: c.log(ctx, id)}
		}
	}
}

// log is the service's report on a submission, or nothing when it cannot be had, as the verdict matters more.
func (c *Client) log(ctx context.Context, id string) string {
	var answer struct {
		Data struct {
			Attributes struct{ DeveloperLogURL string }
		}
	}
	if err := c.call(ctx, http.MethodGet, "/submissions/"+id+"/logs", nil, &answer); err != nil {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, answer.Data.Attributes.DeveloperLogURL, nil)
	if err != nil {
		return ""
	}
	var report []byte
	if err := c.do(req, &report); err != nil {
		return ""
	}
	return strings.TrimSpace(string(report))
}

// escapePath escapes all of a path but what AWS's signatures leave as it is, which is less than net/url does.
func escapePath(path string) string {
	var b strings.Builder
	for _, c := range []byte(path) {
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("-._~/", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// signAWS signs a request to S3 and the headers it has by AWS's Signature Version 4. sum is the body's SHA-256.
func signAWS(req *http.Request, accessKey, secretKey, region, sum string, now time.Time) {
	stamp := now.UTC().Format("20060102T150405Z")
	day := stamp[:8]
	req.Header.Set("X-Amz-Content-Sha256", sum)
	req.Header.Set("X-Amz-Date", stamp)
	lines := []string{"host:" + req.URL.Host}
	for name := range req.Header {
		lines = append(lines, strings.ToLower(name)+":"+strings.TrimSpace(req.Header.Get(name)))
	}
	slices.Sort(lines)
	names := make([]string, len(lines))
	for i, line := range lines {
		names[i], _, _ = strings.Cut(line, ":")
	}
	headers := strings.Join(names, ";")
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), "", strings.Join(lines, "\n") + "\n", headers, sum}, "\n")
	scope := day + "/" + region + "/s3/aws4_request"
	hash := sha256.Sum256([]byte(canonical))
	key := []byte("AWS4" + secretKey)
	for _, part := range []string{day, region, "s3", "aws4_request", "AWS4-HMAC-SHA256\n" + stamp + "\n" + scope + "\n" + hex.EncodeToString(hash[:])} {
		m := hmac.New(sha256.New, key)
		m.Write([]byte(part))
		key = m.Sum(nil)
	}
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+",SignedHeaders="+headers+",Signature="+hex.EncodeToString(key))
}

// Ticket fetches the ticket of notarized code by its code directory's hash. A new ticket can take a moment to appear, so it asks several times.
func (c *Client) Ticket(ctx context.Context, cdhash []byte) ([]byte, error) {
	address := c.ticketURL
	if address == "" {
		address = defaultTicketURL
	}
	// 2 is the record's version, then the hash's type, SHA-256.
	name := "2/2/" + hex.EncodeToString(cdhash)
	body, err := json.Marshal(map[string]any{"records": []any{map[string]any{"recordName": name}}})
	if err != nil {
		return nil, err
	}
	const attempts = 12
	for i := 1; ; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		var answer struct {
			Records []struct {
				Reason string
				Fields struct{ SignedTicket struct{ Value []byte } }
			}
		}
		err = c.do(req, &answer)
		if err == nil && len(answer.Records) > 0 && len(answer.Records[0].Fields.SignedTicket.Value) > 0 {
			return answer.Records[0].Fields.SignedTicket.Value, nil
		}
		if err != nil && !temporary(err) || i == attempts {
			if err == nil {
				err = errors.New("Apple has no ticket for it")
			}
			return nil, fmt.Errorf("fetching the notarization ticket %s: %w", name, err)
		}
		if err := c.wait(ctx); err != nil {
			return nil, err
		}
	}
}
