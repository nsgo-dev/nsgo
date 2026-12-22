package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// nsgo check -format json: collects every diagnostic (go vet, go fix, gofmt,
// unknown Tailwind classes, catalogs, components, copies, plugins, warnings
// and stopping errors) into one JSON document on stdout, with progress lines
// staying on stderr.

const (
	severityError   = "error"
	severityWarning = "warning"
)

// checkDiagnostic is one entry in nsgo check -format json's output.
type checkDiagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Source   string `json:"source"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Message  string `json:"message"`
}

// checkJSONReport is the single JSON document nsgo check -format json prints
// on stdout.
type checkJSONReport struct {
	Version     int               `json:"version"`
	OK          bool              `json:"ok"`
	Root        string            `json:"root,omitempty"`
	Errors      int               `json:"errors"`
	Warnings    int               `json:"warnings"`
	Diagnostics []checkDiagnostic `json:"diagnostics"`
}

type checkCollectorKey struct{}

// checkCollector accumulates structured diagnostics during an nsgo check
// -format json run. It is safe for concurrent use by parallel target checks.
type checkCollector struct {
	mu          sync.Mutex
	root        string
	diagnostics []checkDiagnostic
}

func newCheckCollector() *checkCollector {
	return &checkCollector{}
}

func withCheckCollector(ctx context.Context, col *checkCollector) context.Context {
	if col == nil {
		return ctx
	}
	return context.WithValue(ctx, checkCollectorKey{}, col)
}

func checkCollectorOf(ctx context.Context) *checkCollector {
	col, _ := ctx.Value(checkCollectorKey{}).(*checkCollector)
	return col
}

func (c *checkCollector) setRoot(dir string) {
	if c == nil || dir == "" {
		return
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	c.mu.Lock()
	if c.root == "" {
		c.root = abs
	}
	c.mu.Unlock()
}

func (c *checkCollector) relFile(file string) string {
	if file == "" {
		return ""
	}
	c.mu.Lock()
	root := c.root
	c.mu.Unlock()
	if root != "" {
		candidate := file
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(root, candidate)
		}
		if resolved, err := filepath.EvalSymlinks(candidate); err == nil {
			candidate = resolved
		}
		if r, err := filepath.Rel(root, candidate); err == nil && !strings.HasPrefix(r, "..") {
			return filepath.ToSlash(r)
		}
	}
	return filepath.ToSlash(filepath.Clean(file))
}

func (c *checkCollector) add(d checkDiagnostic) {
	if c == nil {
		return
	}
	if d.File != "" {
		d.File = c.relFile(d.File)
	}
	c.mu.Lock()
	c.diagnostics = append(c.diagnostics, d)
	c.mu.Unlock()
}

func (c *checkCollector) hasErrors() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.diagnostics {
		if d.Severity == severityError {
			return true
		}
	}
	return false
}

func (c *checkCollector) report(capturedWarnings []string, err error) checkJSONReport {
	c.mu.Lock()
	root := c.root
	existing := append([]checkDiagnostic(nil), c.diagnostics...)
	c.mu.Unlock()

	diags := make([]checkDiagnostic, 0, len(capturedWarnings)+len(existing)+1)
	for _, w := range capturedWarnings {
		diags = append(diags, checkDiagnostic{
			Code:     "nsgo-warning",
			Severity: severityWarning,
			Source:   "nsgo",
			Message:  w,
		})
	}
	diags = append(diags, existing...)

	hasErr := false
	for _, d := range diags {
		if d.Severity == severityError {
			hasErr = true
			break
		}
	}
	if err != nil && !hasErr {
		diags = append(diags, checkDiagnostic{
			Code:     "nsgo-error",
			Severity: severityError,
			Source:   "nsgo",
			Message:  strings.TrimSpace(err.Error()),
		})
	}

	errCount := 0
	for _, d := range diags {
		if d.Severity == severityError {
			errCount++
		}
	}
	return checkJSONReport{
		Version:     1,
		OK:          errCount == 0,
		Root:        root,
		Errors:      errCount,
		Warnings:    len(diags) - errCount,
		Diagnostics: diags,
	}
}

func (c *checkCollector) writeJSON(w io.Writer, capturedWarnings []string, err error) (checkJSONReport, error) {
	rep := c.report(capturedWarnings, err)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return rep, enc.Encode(rep)
}

// checkWarn records d when JSON collection is active on ctx, or prints text as
// a human warning otherwise.
func checkWarn(ctx context.Context, d checkDiagnostic, text string) {
	if col := checkCollectorOf(ctx); col != nil {
		if d.Message == "" {
			d.Message = text
		}
		if d.Severity == "" {
			d.Severity = severityWarning
		}
		col.add(d)
		return
	}
	warn("%s", text)
}

// recordGoToolDiagnostics parses Go compiler / go vet / go fix output lines
// from err into structured diagnostics when col is non-nil. If no line has a
// file:line position, it emits a single error diagnostic carrying err's text.
func recordGoToolDiagnostics(col *checkCollector, code, source string, err error) {
	if col == nil || err == nil {
		return
	}
	found := parseGoDiagnostics(err.Error(), code, source)
	if len(found) == 0 {
		col.add(checkDiagnostic{
			Code:     code,
			Severity: severityError,
			Source:   source,
			Message:  strings.TrimSpace(err.Error()),
		})
		return
	}
	for _, d := range found {
		col.add(d)
	}
}

// parseGoDiagnostics extracts file:line[:col]: message lines from Go tool output
// (such as go vet, go build and go fix), keeping indented continuation lines
// attached to their preceding diagnostic.
func parseGoDiagnostics(output, code, source string) []checkDiagnostic {
	var found []checkDiagnostic
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "  ") {
			if len(found) > 0 {
				found[len(found)-1].Message += "\n" + strings.TrimRight(line, " \t")
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") || strings.HasPrefix(trimmed, "vet: ") {
			continue
		}
		if file, ln, col, msg, ok := parseFileLineCol(trimmed); ok {
			found = append(found, checkDiagnostic{
				Code:     code,
				Severity: severityError,
				Source:   source,
				File:     file,
				Line:     ln,
				Column:   col,
				Message:  msg,
			})
		}
	}
	return found
}

// parseFileLineCol parses "file:line:col: message" or "file:line: message",
// handling Windows drive prefixes such as "C:\dir\a.go:3:7: msg".
func parseFileLineCol(s string) (file string, line, col int, msg string, ok bool) {
	// Skip leading "target: " prefix from checkTargets error wrapping if present.
	searchFrom := 0
	if len(s) >= 2 && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z')) && s[1] == ':' {
		searchFrom = 2
	}
	colon1 := strings.IndexByte(s[searchFrom:], ':')
	if colon1 < 0 {
		return "", 0, 0, "", false
	}
	colon1 += searchFrom
	file = s[:colon1]
	// Require a plausible source file path (must contain a dot or slash, e.g. main.go or nsgo.yaml).
	if file == "" || strings.ContainsAny(file, " \t") && !strings.ContainsAny(file, `/\`) {
		return "", 0, 0, "", false
	}
	if !strings.Contains(file, ".") {
		return "", 0, 0, "", false
	}
	rest := s[colon1+1:]
	colon2 := strings.IndexByte(rest, ':')
	if colon2 <= 0 {
		return "", 0, 0, "", false
	}
	ln, err := strconv.Atoi(rest[:colon2])
	if err != nil || ln <= 0 {
		return "", 0, 0, "", false
	}
	rest = rest[colon2+1:]
	if strings.HasPrefix(rest, " ") {
		return file, ln, 0, strings.TrimSpace(rest), true
	}
	colon3 := strings.IndexByte(rest, ':')
	if colon3 <= 0 {
		return "", 0, 0, "", false
	}
	c, err := strconv.Atoi(rest[:colon3])
	if err != nil || c <= 0 {
		return "", 0, 0, "", false
	}
	rest = rest[colon3+1:]
	if !strings.HasPrefix(rest, " ") {
		return "", 0, 0, "", false
	}
	return file, ln, c, strings.TrimSpace(rest), true
}

func parseCheckFormat(value string) (string, error) {
	switch value {
	case "", "human":
		return "human", nil
	case "json":
		return "json", nil
	default:
		return "", fmt.Errorf("check: unknown -format %q (use human or json)", value)
	}
}
