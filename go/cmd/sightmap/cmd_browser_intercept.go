// Request interception: `browser intercept add|list|clear`. A test driver makes
// a request named in the corpus fail, run slow or answer with a canned response,
// with no hook in the app. The rules live in the session daemon's collector
// (browser/intercept.go), which applies them to every tab through CDP Fetch, so
// they survive navigation and new tabs for the life of the session. These
// commands are thin clients of the daemon's /intercept endpoint, the way
// `inject --persist` is of /inject.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/sightmap/sightmap/go/browser"
)

const interceptUsage = `usage: browser intercept <add|list|clear>
  add REQUEST [--status N] [--body JSON | --body-file F] [--delay MS] [--skip N] [--times N] [--abort]
  add --url GLOB [--method M] [...same effect flags]
  list [--json]
  clear [ID]`

func runIntercept(args []string) error {
	if len(args) == 0 {
		return errors.New(interceptUsage)
	}
	switch args[0] {
	case "add":
		return runInterceptAdd(args[1:])
	case "list":
		return runInterceptList(args[1:])
	case "clear":
		return runInterceptClear(args[1:])
	default:
		return fmt.Errorf("intercept: unknown subcommand %q (want add|list|clear)\n%s", args[0], interceptUsage)
	}
}

// interceptFlags are the session flags every verb takes. --addr and --tab are
// accepted and ignored, so a caller can pass the session flags it gives every
// command: rules apply to the whole session, not to one tab.
func interceptFlags(fs *flag.FlagSet) (sightmapDir *string) {
	fs.String("addr", "", "(ignored: rules apply to the whole session)")
	fs.String("tab", "", "(ignored: rules apply to every tab)")
	return fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir (keys session lookup)")
}

func runInterceptAdd(args []string) error {
	fs := flag.NewFlagSet("intercept add", flag.ContinueOnError)
	sightmapDir := interceptFlags(fs)
	urlGlob := fs.String("url", "", "Route glob to match instead of a corpus request name, e.g. /api/todos/* (matched on the request's path)")
	method := fs.String("method", "", "With --url, only this HTTP method")
	status := fs.Int("status", 0, "Answer with this HTTP status instead of reaching the server (a body-less error status gets a small JSON error body)")
	body := fs.String("body", "", "Answer with this body (JSON unless --content-type says otherwise); implies --status 200 when none is given")
	bodyFile := fs.String("body-file", "", "Like --body, read from this file")
	contentType := fs.String("content-type", "", "Content-Type of the body (default application/json)")
	delay := fs.Int("delay", 0, "Hold the request this many milliseconds; alone it then passes through to the real server")
	skip := fs.Int("skip", 0, "Let the first N matching requests through untouched, then apply the rule (with --times M, to the following M)")
	times := fs.Int("times", 0, "Apply to the next N matching requests only (0 = every one)")
	abort := fs.Bool("abort", false, "Fail the request at the network level, as a dropped connection does")
	pos, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	var spec browser.InterceptSpec
	switch {
	case len(pos) > 1:
		return fmt.Errorf("intercept add: one request name, got %d arguments\n%s", len(pos), interceptUsage)
	case len(pos) == 1:
		spec.Request = pos[0]
	}
	spec.URL, spec.Method = *urlGlob, *method
	spec.Status, spec.DelayMs, spec.Times, spec.Abort, spec.ContentType = *status, *delay, *times, *abort, *contentType
	spec.Skip = *skip
	var bodyGiven bool
	fs.Visit(func(f *flag.Flag) { bodyGiven = bodyGiven || f.Name == "body" || f.Name == "body-file" })
	if bodyGiven {
		if *body != "" && *bodyFile != "" {
			return errors.New("intercept add: pass --body or --body-file, not both")
		}
		text := *body
		if *bodyFile != "" {
			b, err := os.ReadFile(*bodyFile)
			if err != nil {
				return fmt.Errorf("intercept add: %w", err)
			}
			text = string(b)
		}
		spec.Body = &text
	}

	var out struct {
		Rule    browser.InterceptRule `json:"rule"`
		Warning string                `json:"warning"`
	}
	if err := interceptCall(*sightmapDir, http.MethodPost, "", spec, &out); err != nil {
		return err
	}
	// The id alone goes to stdout, so a script can capture it: ID=$(... intercept add ...).
	fmt.Println(out.Rule.ID)
	fmt.Fprintf(os.Stderr, "intercept: %s %s\n", out.Rule.ID, describeRule(out.Rule))
	if out.Warning != "" {
		fmt.Fprintf(os.Stderr, "intercept: warning: %s\n", out.Warning)
	}
	return nil
}

func runInterceptList(args []string) error {
	fs := flag.NewFlagSet("intercept list", flag.ContinueOnError)
	sightmapDir := interceptFlags(fs)
	asJSON := fs.Bool("json", false, "Print the rules as JSON")
	if err := parseFlagsInterspersed(fs, args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("intercept list takes no arguments\n%s", interceptUsage)
	}
	var out struct {
		Rules []browser.InterceptRule `json:"rules"`
	}
	if err := interceptCall(*sightmapDir, http.MethodGet, "", nil, &out); err != nil {
		return err
	}
	if *asJSON {
		b, _ := json.MarshalIndent(out.Rules, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	if len(out.Rules) == 0 {
		fmt.Println("No intercept rules.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	for _, r := range out.Rules {
		fmt.Fprintf(w, "%s\t%s\t%s\thits %d\n", r.ID, r.Target, describeRule(r), r.Hits)
	}
	return w.Flush()
}

func runInterceptClear(args []string) error {
	fs := flag.NewFlagSet("intercept clear", flag.ContinueOnError)
	sightmapDir := interceptFlags(fs)
	ids, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	if len(ids) > 1 {
		return fmt.Errorf("intercept clear takes one rule id, or none to clear every rule\n%s", interceptUsage)
	}
	id := ""
	if len(ids) == 1 {
		id = ids[0]
	}
	var out struct {
		Removed int    `json:"removed"`
		Warning string `json:"warning"`
	}
	q := url.Values{}
	setNonEmpty(q, "id", id)
	if err := interceptCall(*sightmapDir, http.MethodDelete, q.Encode(), nil, &out); err != nil {
		if id != "" && strings.Contains(err.Error(), "no such rule id") {
			return fmt.Errorf("no intercept rule %q (see 'browser intercept list')", id)
		}
		return err
	}
	if id != "" {
		fmt.Fprintf(os.Stderr, "intercept: cleared %s\n", id)
	} else {
		fmt.Fprintf(os.Stderr, "intercept: cleared %d rule(s)\n", out.Removed)
	}
	if out.Warning != "" {
		fmt.Fprintf(os.Stderr, "intercept: warning: %s\n", out.Warning)
	}
	return nil
}

// describeRule is the one-line effect of a rule, for the add confirmation and
// the list.
func describeRule(r browser.InterceptRule) string {
	var parts []string
	switch {
	case r.Abort:
		parts = append(parts, "abort")
	case r.Status != 0:
		s := fmt.Sprintf("answer %d", r.Status)
		if r.Body != "" {
			s += fmt.Sprintf(" (%d-byte body)", len(r.Body))
		}
		parts = append(parts, s)
	}
	if r.DelayMs > 0 {
		parts = append(parts, fmt.Sprintf("delay %dms", r.DelayMs))
	}
	if len(parts) == 0 {
		parts = append(parts, "pass through")
	}
	if r.Skip > 0 {
		parts = append(parts, fmt.Sprintf("skip %d (%d left)", r.Skip, r.SkipLeft))
	}
	if r.Times > 0 {
		parts = append(parts, fmt.Sprintf("times %d (%d left)", r.Times, r.Left))
	}
	return fmt.Sprintf("%s: %s", strings.Join(r.Routes, " | "), strings.Join(parts, ", "))
}

// interceptCall sends one request to the daemon's /intercept endpoint and
// decodes the JSON answer into out. A 400 carries the daemon's own wording of
// what is wrong with the rule, which is returned as the error.
func interceptCall(sightmapDir, method, rawQuery string, in, out any) error {
	base, err := daemonBaseURL(sightmapDir)
	if err != nil {
		return err
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	u := base + "/intercept"
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("reach daemon: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	switch resp.StatusCode {
	case http.StatusOK:
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("parse daemon response: %w", err)
		}
		return nil
	case http.StatusBadRequest, http.StatusNotFound:
		return fmt.Errorf("intercept: %s", strings.TrimSpace(string(raw)))
	}
	return daemonError(resp.StatusCode, raw)
}
