package notary

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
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

// The two examples of AWS's documentation of Signature Version 4 in Authorization headers.
func TestSignAWS(t *testing.T) {
	for _, c := range []struct {
		method, path, body string
		headers            map[string]string
		want               string
	}{
		{http.MethodGet, "test.txt", "", map[string]string{"Range": "bytes=0-9"}, "f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"},
		{http.MethodPut, "test$file.text", "Welcome to Amazon S3.", map[string]string{"Date": "Fri, 24 May 2013 00:00:00 GMT", "X-Amz-Storage-Class": "REDUCED_REDUNDANCY"}, "98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd"},
	} {
		req, err := http.NewRequest(c.method, "https://examplebucket.s3.amazonaws.com/"+escapePath(c.path), nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		signAWS(req, "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1", fmt.Sprintf("%x", sha256.Sum256([]byte(c.body))), time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC))
		if got := req.Header.Get("Authorization"); !strings.HasSuffix(got, ",Signature="+c.want) {
			t.Errorf("%s %s is signed %s, want %s", c.method, c.path, got, c.want)
		}
	}
}

func TestSubmit(t *testing.T) {
	const content = "disk image"
	file := filepath.Join(t.TempDir(), "app.dmg")
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, verdict := range []string{"Accepted", "Invalid"} {
		t.Run(verdict, func(t *testing.T) {
			uploaded, looks := false, 0
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				if strings.HasPrefix(r.URL.Path, "/submissions") && r.Header.Get("Authorization") != "Bearer token" {
					t.Errorf("%s has the authorization %q", r.URL, r.Header.Get("Authorization"))
				}
				switch r.Method + " " + r.URL.Path {
				case "POST /submissions":
					var in map[string]string
					if err := json.Unmarshal(body, &in); err != nil || in["submissionName"] != "app.dmg" || in["sha256"] != fmt.Sprintf("%x", sha256.Sum256([]byte(content))) {
						t.Errorf("submitted %s", body)
					}
					io.WriteString(w, `{"data":{"id":"7","attributes":{"awsAccessKeyId":"A","awsSecretAccessKey":"S","awsSessionToken":"T","bucket":"b","object":"prod/a:b/7"}}}`)
				case "PUT /bucket/prod/a:b/7":
					uploaded = string(body) == content && r.Header.Get("X-Amz-Security-Token") == "T" && strings.Contains(r.RequestURI, "a%3Ab")
				case "GET /submissions/7":
					looks++
					switch looks {
					case 1:
						io.WriteString(w, `{"data":{"attributes":{"status":"In Progress"}}}`)
					case 2:
						http.Error(w, "busy", http.StatusServiceUnavailable)
					default:
						fmt.Fprintf(w, `{"data":{"attributes":{"status":%q}}}`, verdict)
					}
				case "GET /submissions/7/logs":
					fmt.Fprintf(w, `{"data":{"attributes":{"developerLogUrl":%q}}}`, server.URL+"/log")
				case "GET /log":
					io.WriteString(w, `{"issues":["unsigned"]}`)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL)
				}
			}))
			defer server.Close()
			c := Client{Token: func(context.Context) (string, error) { return "token", nil }, Poll: time.Millisecond, serviceURL: server.URL, uploadURL: server.URL + "/bucket"}
			err := c.Submit(t.Context(), file)
			if !uploaded {
				t.Error("the file was not uploaded as it is")
			}
			if verdict == "Accepted" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			if rejected, ok := errors.AsType[*Rejected](err); !ok || rejected.Status != "Invalid" || rejected.Log != `{"issues":["unsigned"]}` {
				t.Errorf("the verdict on a refused file is %v", err)
			}
		})
	}
}

func TestTicket(t *testing.T) {
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"records":[{"recordName":"2/2/abcd"}]}` {
			t.Errorf("asked for %s", body)
		}
		if asked++; asked == 1 {
			io.WriteString(w, `{"records":[{"recordName":"2/2/abcd","reason":"Record not found","serverErrorCode":"NOT_FOUND"}]}`)
			return
		}
		io.WriteString(w, `{"records":[{"fields":{"signedTicket":{"value":"dGlja2V0","type":"BYTES"}}}]}`)
	}))
	defer server.Close()
	c := Client{Poll: time.Millisecond, ticketURL: server.URL}
	if got, err := c.Ticket(t.Context(), []byte{0xab, 0xcd}); err != nil || string(got) != "ticket" {
		t.Errorf("the ticket is %q, %v", got, err)
	}
}
