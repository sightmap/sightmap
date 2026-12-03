package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sightmap/sightmap/go/device"
	"github.com/sightmap/sightmap/go/sightmap"
)

func deviceUsage() {
	fmt.Fprint(os.Stderr, `sightmap device — drive an app in the local iOS Simulator (macOS, Apple Silicon, Xcode 26+)
or on an Android emulator or device (adb)

Session:
  doctor [--fix] [--platform ios|android]           check prerequisites; builds the simulator helper and probe
  start [--device NAME|UDID] [--app PATH | --bundle-id ID] [--label L] [--console-limit N] [--detach]
        [--network auto|har|rn-cdp|summary|off] [--network-limit N] [--metro-port N]
        [--probe [--probe-fields none]]
                                                    boot, enable accessibility, install, launch, run the daemon
                                                    (blocks the shell; --detach backgrounds it). On a running
                                                    session: reinstall (--app) and relaunch the same app.
                                                    --probe loads an in-app probe: SwiftUI view types and one
                                                    node per Text in snapshots
  start --platform android [--device SERIAL|AVD] [--app APP.apk | --package ID] [...]
                                                    the same on Android; --device names a connected device or an
                                                    AVD to boot. An .apk or --package implies --platform android
  status                                            session health
  stop [--shutdown]                                 stop the daemon and the app (--shutdown: the simulator or emulator too)
  launch | relaunch                                 foreground the app | restart it (re-enables accessibility)

Observe:
  snapshot [--view V] [--include-offscreen] [--out F] [--tree-out F]
  screenshot --out F.png
  console list [--limit N] [--grep S] [--level L[,L]] [--all] [--since INDEX] [--follow]
                                                    levels: debug info default warning error fault stdout stderr;
                                                    --grep is case-insensitive; --all adds Apple frameworks;
                                                    --since pages forward from an index; --follow streams
  console get INDEX
  network list [--limit N] [--grep S] [--source har|rn-cdp|summary] [--since INDEX] [--follow] [--unredacted]
                                                    the app's requests, matched against the corpus's requests:;
                                                    credentials are redacted unless --unredacted
  network get INDEX [--unredacted] [--request-file F] [--response-file F]
                                                    body files are redacted too unless --unredacted

Act (TARGET: snapshot id, accessibility identifier, component query, or a selector):
  click TARGET [--settle DUR]                       DUR: how long to wait for the target (default 3s)
  fill TARGET TEXT [--clear] [--settle DUR]
  scroll up|down|left|right [--in TARGET] [--until TARGET] [--max N]
  swipe X1 Y1 X2 Y2 [--duration S]                  screen points (not pixels), origin top-left
  tap-xy X Y                                        screen points; off-screen points are refused
  type TEXT
  key NAME                                          return delete tab escape space up down left right …
  button NAME                                       home lock siri side apple_pay volume_up volume_down
                                                    (Android: home back menu app_switch lock volume_up volume_down)
  openurl URL

Run log (.sightmap/.device-runs/<run>.jsonl: one line per action):
  run new [--label L] | run current
  run note TEXT [--kind K]                          record an annotation, e.g. --kind session-start
  run tail [--follow] [--since SEQ] [--run ID]

Every command takes --json and --sightmap-dir DIR (default .sightmap).
`)
}

// deviceFlags is the flag set every device command shares.
type deviceFlags struct {
	fs          *flag.FlagSet
	json        *bool
	sightmapDir *string
}

func newDeviceFlags(name string) *deviceFlags {
	fs := flag.NewFlagSet("device "+name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return &deviceFlags{
		fs:          fs,
		json:        fs.Bool("json", false, "machine-readable output"),
		sightmapDir: fs.String("sightmap-dir", ".sightmap", "path to .sightmap/ dir"),
	}
}

// deviceExit carries a device command's exit status; runDevice has already
// printed whatever the user needs to see.
type deviceExit struct{ code int }

func (e deviceExit) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func usageErr(format string, args ...any) error {
	return &device.Error{Code: "usage", Message: fmt.Sprintf(format, args...), Hint: "run `sightmap device help`"}
}

func runDevice(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		deviceUsage()
		return nil
	}
	cmd, rest := args[0], args[1:]
	if cmd == "_daemon" {
		return runDeviceDaemon(rest)
	}
	f := newDeviceFlags(cmd)
	err := deviceCommand(cmd, rest, f)
	if err == nil {
		return nil
	}
	var exit deviceExit
	if errors.As(err, &exit) {
		os.Exit(exit.code)
	}
	if errors.Is(err, flag.ErrHelp) {
		deviceUsage()
		return nil
	}
	e := device.AsError(err)
	if *f.json {
		printJSON(map[string]any{"ok": false, "error": e})
	} else {
		fmt.Fprintln(os.Stderr, "error: "+e.Message)
		if e.Hint != "" {
			fmt.Fprintln(os.Stderr, "Next: "+e.Hint)
		}
	}
	if e.Code == "usage" {
		os.Exit(2)
	}
	os.Exit(1)
	return nil
}

func printJSON(v any) {
	data, _ := json.Marshal(v)
	fmt.Println(string(data))
}

func deviceCommand(cmd string, args []string, f *deviceFlags) error {
	switch cmd {
	case "doctor":
		return deviceDoctor(args, f)
	case "start":
		return deviceStart(args, f)
	case "status":
		return deviceStatus(args, f)
	case "stop":
		return deviceStop(args, f)
	case "run":
		return deviceRun(args, f)
	}
	req, err := deviceRequest(cmd, args, f)
	if err != nil {
		return err
	}
	session, err := device.RequireSession(*f.sightmapDir)
	if err != nil {
		return err
	}
	if req.follow {
		if filter, ok := req.args.(device.NetworkFilter); ok {
			return followNetwork(session, filter, *f.json)
		}
		return followConsole(session, req.args.(device.ConsoleFilter), *f.json)
	}
	var result json.RawMessage
	if err := device.Call(session.Socket, req.cmd, req.args, &result, 2*time.Minute); err != nil {
		return err
	}
	if req.cmd == "networkGet" {
		if err := saveNetworkBodies(result, req.reqFile, req.rspFile); err != nil {
			return err
		}
	}
	// A snapshot with nothing to act on is printed, but fails: the app is most
	// likely still loading, and a script must not take it for a real screen.
	var empty *device.Error
	if req.cmd == "snapshot" {
		var r struct{ Coverage device.CoverageCounts }
		json.Unmarshal(result, &r)
		if r.Coverage.Interactive == 0 {
			empty = &device.Error{Code: "empty", Message: "0 interactive elements; the app may still be loading", Hint: "wait a moment and snapshot again"}
		}
	}
	switch {
	case *f.json && empty != nil:
		printJSON(map[string]any{"ok": false, "error": empty, "result": result})
	case *f.json:
		printJSON(map[string]any{"ok": true, "result": result})
	default:
		fmt.Println(formatDeviceResult(req.cmd, result))
		if empty != nil {
			fmt.Fprintf(os.Stderr, "error: %s\nNext: %s\n", empty.Message, empty.Hint)
		}
	}
	if empty != nil {
		return deviceExit{1}
	}
	return nil
}

type deviceReq struct {
	cmd    string
	args   any
	follow bool
	// reqFile and rspFile receive a network entry's bodies (network get).
	reqFile, rspFile string
}

func parseNum(s, name string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, usageErr("%s must be a number, got %q", name, s)
	}
	return v, nil
}

func absPath(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// deviceRequest maps one daemon-backed command line to its request.
func deviceRequest(cmd string, args []string, f *deviceFlags) (*deviceReq, error) {
	fs := f.fs
	var (
		view, out, treeOut, in, until, grep, level, settle *string
		source, reqFile, rspFile                           *string
		offscreen, clear, all, ignoreCase, follow          *bool
		unredacted                                         *bool
		maxScrolls, limit, since                           *int
		duration                                           *float64
	)
	switch cmd {
	case "snapshot":
		view = fs.String("view", "", "apply this view's components instead of inferring the view")
		offscreen = fs.Bool("include-offscreen", false, "list off-screen elements too")
		out = fs.String("out", "", "also write the snapshot here, with a .tree.json companion for the offline tools")
		treeOut = fs.String("tree-out", "", "write the ComponentNode tree JSON here")
	case "click":
		settle = fs.String("settle", "", "how long to wait for a missing target or a moving screen (default 3s)")
	case "fill":
		clear = fs.Bool("clear", false, "empty the field first")
		settle = fs.String("settle", "", "how long to wait for a missing target or a moving screen (default 3s)")
	case "scroll":
		in = fs.String("in", "", "scroll inside this element")
		until = fs.String("until", "", "scroll until this target is tappable")
		maxScrolls = fs.Int("max", 20, "give up after this many swipes")
	case "swipe":
		duration = fs.Float64("duration", 0, "swipe duration in seconds")
	case "screenshot":
		out = fs.String("out", "", "PNG file to write")
	case "console":
		limit = fs.Int("limit", 50, "the most recent N entries (0: all)")
		grep = fs.String("grep", "", "case-insensitive substring of the message or subsystem")
		ignoreCase = fs.Bool("i", false, "accepted for familiarity; --grep is always case-insensitive")
		level = fs.String("level", "", "comma-separated levels")
		all = fs.Bool("all", false, "include Apple framework entries")
		since = fs.Int("since", -1, "only entries after this index, oldest first; --limit then takes the first N")
		follow = fs.Bool("follow", false, "keep printing new entries until interrupted")
	case "network":
		limit = fs.Int("limit", 50, "the most recent N entries (0: all)")
		grep = fs.String("grep", "", "case-insensitive substring of the method, URL, status, source or matched request name")
		source = fs.String("source", "", "only entries from this source: har, rn-cdp or summary")
		since = fs.Int("since", -1, "only entries after this index, oldest first; --limit then takes the first N")
		follow = fs.Bool("follow", false, "keep printing new entries until interrupted")
		unredacted = fs.Bool("unredacted", false, "show credentials (Authorization, cookies, token/password/secret/key fields)")
		reqFile = fs.String("request-file", "", "network get: write the request body here (redacted unless --unredacted)")
		rspFile = fs.String("response-file", "", "network get: write the response body here (redacted unless --unredacted)")
	}
	p, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return nil, usageErr("%v", err)
	}
	_ = ignoreCase
	need := func(n int, usage string) error {
		if len(p) < n {
			return usageErr("usage: sightmap device %s", usage)
		}
		return nil
	}
	switch cmd {
	case "snapshot":
		return &deviceReq{cmd: "snapshot", args: device.SnapshotArgs{View: *view, IncludeOffscreen: *offscreen, Out: absPath(*out), TreeOut: absPath(*treeOut), JSON: *f.json}}, nil
	case "click":
		if err := need(1, "click TARGET"); err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "click", args: device.TargetArgs{Target: p[0], Settle: *settle}}, nil
	case "fill":
		if err := need(2, "fill TARGET TEXT [--clear]"); err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "fill", args: device.TargetArgs{Target: p[0], Text: p[1], Clear: *clear, Settle: *settle}}, nil
	case "scroll":
		if err := need(1, "scroll up|down|left|right [--in TARGET] [--until TARGET] [--max N]"); err != nil {
			return nil, err
		}
		switch p[0] {
		case "up", "down", "left", "right":
		default:
			return nil, usageErr("scroll direction must be up, down, left or right, not %q", p[0])
		}
		return &deviceReq{cmd: "scroll", args: device.ScrollArgs{Direction: p[0], In: *in, Until: *until, Max: *maxScrolls}}, nil
	case "swipe":
		if err := need(4, "swipe X1 Y1 X2 Y2 [--duration S]"); err != nil {
			return nil, err
		}
		var v [4]float64
		for i, name := range []string{"x1", "y1", "x2", "y2"} {
			if v[i], err = parseNum(p[i], name); err != nil {
				return nil, err
			}
		}
		return &deviceReq{cmd: "swipe", args: device.PointArgs{X1: v[0], Y1: v[1], X2: v[2], Y2: v[3], Duration: *duration}}, nil
	case "tap-xy":
		if err := need(2, "tap-xy X Y  (screen points, not pixels)"); err != nil {
			return nil, err
		}
		x, err := parseNum(p[0], "x")
		if err != nil {
			return nil, err
		}
		y, err := parseNum(p[1], "y")
		if err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "tapXY", args: device.PointArgs{X: x, Y: y}}, nil
	case "type":
		if err := need(1, "type TEXT"); err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "type", args: device.ValueArgs{Text: p[0]}}, nil
	case "key":
		if err := need(1, "key NAME"); err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "key", args: device.ValueArgs{Key: p[0]}}, nil
	case "button":
		if err := need(1, "button NAME"); err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "button", args: device.ValueArgs{Name: p[0]}}, nil
	case "openurl":
		if err := need(1, "openurl URL"); err != nil {
			return nil, err
		}
		return &deviceReq{cmd: "openurl", args: device.ValueArgs{URL: p[0]}}, nil
	case "screenshot":
		if *out == "" {
			return nil, usageErr("usage: sightmap device screenshot --out F.png")
		}
		return &deviceReq{cmd: "screenshot", args: device.ValueArgs{Out: absPath(*out)}}, nil
	case "launch", "relaunch":
		return &deviceReq{cmd: cmd, args: struct{}{}}, nil
	case "console":
		if len(p) > 0 && p[0] == "list" {
			filter := device.ConsoleFilter{Limit: *limit, Grep: *grep, Level: *level, All: *all}
			if *since >= 0 {
				filter.Since = since
			}
			return &deviceReq{cmd: "consoleList", args: filter, follow: *follow}, nil
		}
		if len(p) > 1 && p[0] == "get" {
			i, err := strconv.Atoi(p[1])
			if err != nil {
				return nil, usageErr("console get takes an index, got %q", p[1])
			}
			return &deviceReq{cmd: "consoleGet", args: device.ValueArgs{Index: i}}, nil
		}
		return nil, usageErr("usage: sightmap device console list [--limit N] [--grep S] [--level L] | console get INDEX")
	case "network":
		if len(p) > 0 && p[0] == "list" {
			filter := device.NetworkFilter{Limit: *limit, Grep: *grep, Source: *source, Unredacted: *unredacted}
			if *since >= 0 {
				filter.Since = since
			}
			return &deviceReq{cmd: "networkList", args: filter, follow: *follow}, nil
		}
		if len(p) > 1 && p[0] == "get" {
			i, err := strconv.Atoi(p[1])
			if err != nil {
				return nil, usageErr("network get takes an index, got %q", p[1])
			}
			return &deviceReq{cmd: "networkGet", args: device.ValueArgs{Index: i, Unredacted: *unredacted}, reqFile: absPath(*reqFile), rspFile: absPath(*rspFile)}, nil
		}
		return nil, usageErr("usage: sightmap device network list [--limit N] [--grep S] [--source S] [--since INDEX] [--follow] | network get INDEX")
	}
	return nil, usageErr("unknown device command %q", cmd)
}

func consoleLine(e device.ConsoleEntry) string {
	where := ""
	if e.Subsystem != "" {
		where = " " + e.Subsystem
		if e.Category != "" {
			where += ":" + e.Category
		}
	}
	msg, _, _ := strings.Cut(e.Message, "\n")
	return fmt.Sprintf("#%d %-7s%s  %s", e.Index, e.Level, where, msg)
}

// consoleLines renders a console list; following, it leaves out the notes
// about an empty or truncated list.
func consoleLines(l device.ConsoleList, following bool) []string {
	var lines []string
	if l.Dropped > 0 {
		lines = append(lines, fmt.Sprintf("(%d earlier entries dropped; the console keeps the latest %d)", l.Dropped, l.Capacity))
	}
	for _, e := range l.Entries {
		lines = append(lines, consoleLine(e))
	}
	if following {
		return lines
	}
	if len(l.Entries) == 0 {
		lines = append(lines, "(no console entries match)")
	} else if more := l.Total - len(l.Entries); more > 0 {
		lines = append(lines, fmt.Sprintf("(%d more match; raise --limit, or page on with --since %d)", more, l.Last))
	}
	return lines
}

// followConsole prints the entries filter selects, then new ones as they
// arrive, until interrupted; with --json, one entry per line.
func followConsole(session *device.SessionInfo, filter device.ConsoleFilter, asJSON bool) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	for first := true; ; first = false {
		var l device.ConsoleList
		if err := device.Call(session.Socket, "consoleList", filter, &l, 30*time.Second); err != nil {
			return err
		}
		if asJSON {
			for _, e := range l.Entries {
				printJSON(e)
			}
		} else if lines := consoleLines(l, true); len(lines) > 0 {
			fmt.Println(strings.Join(lines, "\n"))
		}
		last := l.Last
		filter.Since, filter.Limit = &last, 0
		if first && !asJSON {
			fmt.Fprintln(os.Stderr, "(following; Ctrl-C to stop)")
		}
		select {
		case <-sig:
			return nil
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func networkLine(e device.NetworkEntry) string {
	what := strings.TrimSpace(e.Method + " " + e.URL)
	if what == "" {
		what = "(host not logged)"
	}
	status := "→ " + strconv.Itoa(e.Status)
	if e.Status == 0 {
		status = "→ no response"
	}
	if e.Error != "" {
		status += " " + e.Error
	}
	detail := []string{e.Source}
	if e.DurationMs > 0 {
		detail = append([]string{fmt.Sprintf("%d ms", e.DurationMs)}, detail...)
	}
	return fmt.Sprintf("#%d %s %s %s (%s)%s", e.Index, matchSlot(e.Matches), what, status, strings.Join(detail, ", "), propsSlot(e.Props))
}

// networkLines renders a network list; following, it leaves out the notes
// about an empty or truncated list.
func networkLines(l device.NetworkList, following bool) []string {
	var lines []string
	if l.Dropped > 0 {
		lines = append(lines, fmt.Sprintf("(%d earlier entries dropped; the session keeps the latest %d)", l.Dropped, l.Capacity))
	}
	for _, e := range l.Entries {
		lines = append(lines, networkLine(e))
	}
	if following {
		return lines
	}
	if len(l.Entries) == 0 {
		lines = append(lines, "(no network entries match; `sightmap device status` shows which sources are capturing)")
	} else if more := l.Total - len(l.Entries); more > 0 {
		lines = append(lines, fmt.Sprintf("(%d more match; raise --limit, or page on with --since %d)", more, l.Last))
	}
	return lines
}

func formatNetworkEntry(e device.NetworkEntry) string {
	lines := []string{networkLine(e), "time:     " + e.Time, "source:   " + e.Source}
	if e.Protocol != "" {
		lines = append(lines, "protocol: "+e.Protocol)
	}
	if e.Source == device.SourceSummary {
		lines = append(lines, "(the summary source has status, timing and host only: CFNetwork redacts the path, headers and bodies)")
	}
	if len(e.Props) > 0 {
		lines = append(lines, "", "Properties:")
		for _, p := range e.Props {
			lines = append(lines, fmt.Sprintf("  %s = %s", p.Name, p.Value))
		}
	}
	for _, block := range []struct {
		label string
		hs    []sightmap.Header
	}{{"Request headers", e.ReqHeaders}, {"Response headers", e.RspHeaders}} {
		if len(block.hs) == 0 {
			continue
		}
		lines = append(lines, "", block.label+":")
		for _, h := range block.hs {
			lines = append(lines, fmt.Sprintf("  %s: %s", h.Name, h.Value))
		}
	}
	for _, block := range []struct {
		label string
		b     *sightmap.Body
	}{{"Request body", e.ReqBody}, {"Response body", e.RspBody}} {
		if block.b == nil {
			continue
		}
		header := fmt.Sprintf("%s (%s, %d bytes", block.label, cmp.Or(block.b.ContentType, "unknown type"), block.b.Size)
		if block.b.Truncated {
			header += fmt.Sprintf("; stored the first %d", len(block.b.Content))
		}
		content := block.b.Content
		if len(content) > 4096 {
			header += "; showing the first 4096, --request-file / --response-file for all"
			content = content[:4096]
		}
		lines = append(lines, "", header+"):")
		if content == "" {
			content = "(not captured)"
		}
		lines = append(lines, content)
	}
	return strings.Join(lines, "\n")
}

// saveNetworkBodies writes a network get result's bodies to the files asked for.
func saveNetworkBodies(raw json.RawMessage, reqFile, rspFile string) error {
	var e device.NetworkEntry
	json.Unmarshal(raw, &e)
	for _, w := range []struct {
		path string
		b    *sightmap.Body
		what string
	}{{reqFile, e.ReqBody, "request"}, {rspFile, e.RspBody, "response"}} {
		if w.path == "" {
			continue
		}
		if w.b == nil {
			return &device.Error{Code: "no_body", Message: fmt.Sprintf("entry #%d has no %s body captured", e.Index, w.what)}
		}
		if err := os.WriteFile(w.path, []byte(w.b.Content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// followNetwork is followConsole for network entries.
func followNetwork(session *device.SessionInfo, filter device.NetworkFilter, asJSON bool) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	for first := true; ; first = false {
		var l device.NetworkList
		if err := device.Call(session.Socket, "networkList", filter, &l, 30*time.Second); err != nil {
			return err
		}
		if asJSON {
			for _, e := range l.Entries {
				printJSON(e)
			}
		} else if lines := networkLines(l, true); len(lines) > 0 {
			fmt.Println(strings.Join(lines, "\n"))
		}
		last := l.Last
		filter.Since, filter.Limit = &last, 0
		if first && !asJSON {
			fmt.Fprintln(os.Stderr, "(following; Ctrl-C to stop)")
		}
		select {
		case <-sig:
			return nil
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func waited(r map[string]any) string {
	if n, _ := r["retries"].(float64); n > 0 {
		return fmt.Sprintf(" after %d re-read(s) while the screen settled", int(n))
	}
	return ""
}

// formatDeviceResult renders a daemon result for people, in the shape of
// `sightmap browser` output.
func formatDeviceResult(cmd string, raw json.RawMessage) string {
	var r map[string]any
	json.Unmarshal(raw, &r)
	str := func(k string) string { s, _ := r[k].(string); return s }
	num := func(k string) string { return strconv.FormatFloat(asFloat(r[k]), 'f', -1, 64) }
	switch cmd {
	case "snapshot":
		return str("text")
	case "click":
		return fmt.Sprintf("✓ clicked %s at (%s, %s)%s", str("target"), num("x"), num("y"), waited(r))
	case "fill":
		line := fmt.Sprintf("✓ filled %s → value %q", str("target"), str("value"))
		if p := str("placeholder"); p != "" {
			line += fmt.Sprintf(" (empty; the field shows its placeholder %q)", p)
		}
		return line + waited(r)
	case "scroll":
		if found := str("found"); found != "" {
			if n := asFloat(r["matches"]); n > 1 {
				return fmt.Sprintf("✓ %s is on screen after %s scroll(s) %s (first of %s matches); snapshot ids refreshed, act on it by id %s", found, num("scrolls"), str("direction"), num("matches"), str("id"))
			}
			return fmt.Sprintf("✓ %s is on screen after %s scroll(s) %s; snapshot ids refreshed, act on it by id %s or by the same target", found, num("scrolls"), str("direction"), str("id"))
		}
		return fmt.Sprintf("✓ scrolled %s; take a new snapshot", str("direction"))
	case "swipe":
		return fmt.Sprintf("✓ swiped (%s, %s) → (%s, %s)", num("x1"), num("y1"), num("x2"), num("y2"))
	case "tapXY":
		return fmt.Sprintf("✓ tapped (%s, %s)", num("x"), num("y"))
	case "type":
		return fmt.Sprintf("✓ typed %q", str("text"))
	case "key":
		return "✓ pressed " + str("key")
	case "button":
		return "✓ pressed " + str("name")
	case "openurl":
		return "✓ opened " + str("url")
	case "screenshot":
		return "✓ wrote " + str("out")
	case "launch":
		return fmt.Sprintf("✓ launched %s (pid %s)", str("bundleId"), num("pid"))
	case "relaunch", "restart":
		what := "relaunched"
		if installed := str("installed"); installed != "" {
			what = "installed " + installed + " and relaunched"
		}
		line := fmt.Sprintf("✓ %s %s (pid %s)", what, str("bundleId"), num("pid"))
		if cmd == "restart" {
			line += " in the running session"
		}
		if ready, ok := r["ready"].(bool); ok && !ready {
			line += "; accessibility tree not readable yet, snapshot again shortly"
		}
		return line
	case "runNew", "runCurrent":
		if str("run") == "" {
			return "(no run yet)"
		}
		return str("run") + "\n" + str("path")
	case "consoleList":
		var l device.ConsoleList
		json.Unmarshal(raw, &l)
		return strings.Join(consoleLines(l, false), "\n")
	case "consoleGet":
		var e device.ConsoleEntry
		json.Unmarshal(raw, &e)
		lines := []string{fmt.Sprintf("#%d %s", e.Index, e.Level), "time:      " + e.Time, "source:    " + e.Source}
		if e.Subsystem != "" {
			sub := "subsystem: " + e.Subsystem
			if e.Category != "" {
				sub += " (" + e.Category + ")"
			}
			lines = append(lines, sub)
		}
		return strings.Join(append(lines, "", e.Message), "\n")
	case "networkList":
		var l device.NetworkList
		json.Unmarshal(raw, &l)
		return strings.Join(networkLines(l, false), "\n")
	case "networkGet":
		var e device.NetworkEntry
		json.Unmarshal(raw, &e)
		return formatNetworkEntry(e)
	}
	out, _ := json.MarshalIndent(r, "", "  ")
	return string(out)
}

func asFloat(v any) float64 {
	f, _ := v.(float64)
	return f
}

func deviceDoctor(args []string, f *deviceFlags) error {
	fix := f.fs.Bool("fix", false, "run the unprivileged fixes, then check again")
	platformFlag := f.fs.String("platform", "", "ios or android (default: ios on macOS, else android)")
	if _, err := parseFlagsAroundArgs(f.fs, args); err != nil {
		return usageErr("%v", err)
	}
	platform, err := devicePlatform(*platformFlag, "", "")
	if err != nil {
		return err
	}
	var progress io.Writer = os.Stderr
	if *f.json {
		progress = io.Discard
	}
	var checks []device.Check
	if platform == device.PlatformAndroid {
		checks = device.DoctorAndroid(context.Background())
	} else {
		checks = device.Doctor(context.Background(), *fix, progress)
	}
	if session := device.LiveSession(*f.sightmapDir); session != nil {
		var s device.Status
		if err := device.Call(session.Socket, "status", nil, &s, 10*time.Second); err == nil && s.Network != nil {
			checks = append(checks, networkCheck(*s.Network))
		}
		if s.Probe != nil {
			checks = append(checks, probeCheck(*s.Probe))
		}
	}
	failed := 0
	for _, c := range checks {
		if !c.OK {
			failed++
		}
	}
	if *f.json {
		printJSON(map[string]any{"ok": failed == 0, "result": checks})
	} else {
		width := 0
		for _, c := range checks {
			width = max(width, len(c.Name))
		}
		for _, c := range checks {
			icon := "ok  "
			if !c.OK {
				icon = "FAIL"
			}
			fmt.Printf("[%s] %-*s  %s\n", icon, width, c.Name, c.Detail)
			if c.Fix != "" {
				fmt.Printf("       %s  fix: %s\n", strings.Repeat(" ", width), c.Fix)
			}
		}
		if failed > 0 {
			fmt.Printf("\n%d check(s) failed.\n", failed)
		} else {
			fmt.Println("\nAll checks passed.")
		}
	}
	if failed > 0 {
		return deviceExit{1}
	}
	return nil
}

// daemonConfig is what `start` hands the detached daemon.
type daemonConfig struct {
	device.Config
	Helper  string `json:"helper"`
	ADB     string `json:"adb,omitempty"`
	LogFile string `json:"logFile"`
}

// devicePlatform resolves --platform: explicit, else implied by an .apk or
// --package, else iOS on a Mac and Android elsewhere.
func devicePlatform(flag, appPath, pkg string) (string, error) {
	switch strings.ToLower(flag) {
	case device.PlatformIOS, device.PlatformAndroid:
		if strings.ToLower(flag) == device.PlatformIOS && (pkg != "" || strings.HasSuffix(strings.ToLower(appPath), ".apk")) {
			return "", usageErr("--platform ios takes an .app and --bundle-id, not an .apk or --package")
		}
		return strings.ToLower(flag), nil
	case "":
	default:
		return "", usageErr("--platform must be ios or android, not %q", flag)
	}
	if pkg != "" || strings.HasSuffix(strings.ToLower(appPath), ".apk") || runtime.GOOS != "darwin" {
		return device.PlatformAndroid, nil
	}
	return device.PlatformIOS, nil
}

func deviceStart(args []string, f *deviceFlags) error {
	fs := f.fs
	deviceName := fs.String("device", "", "simulator name or UDID (default: a booted one, else the newest iPhone); on Android a serial, model or AVD name")
	appFlag := fs.String("app", "", "the .app bundle built for the simulator, or an .apk, to install")
	bundleID := fs.String("bundle-id", "", "an installed app's bundle id")
	packageFlag := fs.String("package", "", "an Android app's package name (implies --platform android)")
	platformFlag := fs.String("platform", "", "ios or android (default: android for an .apk or --package, else ios on macOS)")
	label := fs.String("label", "", "a label for the run log")
	detach := fs.Bool("detach", false, "run the daemon in the background and return once it is ready")
	consoleLimit := fs.Int("console-limit", 5000, "how many console entries the session keeps")
	network := fs.String("network", device.NetworkAuto, "network source: auto, har, rn-cdp, summary or off")
	networkLimit := fs.Int("network-limit", 1000, "how many network entries the session keeps")
	metroPort := fs.Int("metro-port", 0, "where rn-cdp looks for Metro (default: the app's RCT_jsLocation, else 8081)")
	probe := fs.Bool("probe", false, "load an in-app probe into the app for a richer tree: SwiftUI view types and each Text as its own node")
	probeFields := fs.String("probe-fields", "", "with --probe, `none` leaves app views' stored fields out of the tree")
	if _, err := parseFlagsAroundArgs(fs, args); err != nil {
		return usageErr("%v", err)
	}
	if *networkLimit < 1 {
		return usageErr("--network-limit must be at least 1, not %d", *networkLimit)
	}
	if *probeFields != "" && (*probeFields != device.ProbeFieldsNone || !*probe) {
		return usageErr("--probe-fields takes `none`, with --probe")
	}
	if !device.ValidNetworkMode(*network) {
		return usageErr("--network takes %s, not %q", strings.Join(device.NetworkModes, ", "), *network)
	}
	ctx := context.Background()
	sightmapDir := absPath(*f.sightmapDir)
	appPath := absPath(*appFlag)
	platform, err := devicePlatform(*platformFlag, appPath, *packageFlag)
	if err != nil {
		return err
	}
	if platform == device.PlatformAndroid && *packageFlag != "" {
		*bundleID = *packageFlag
	}
	if appPath != "" {
		if _, err := os.Stat(appPath); err != nil {
			return &device.Error{Code: "bad_app", Message: appPath + " does not exist", Hint: "build the app (for the simulator on iOS) and pass the .app or .apk path"}
		}
	}
	progress := func(s string) {
		if !*f.json {
			fmt.Fprintln(os.Stderr, s)
		}
	}

	if existing := device.LiveSession(sightmapDir); existing != nil {
		if *deviceName != "" && *deviceName != existing.UDID && !strings.HasPrefix(existing.DeviceName, *deviceName+",") {
			return &device.Error{Code: "session_running", Message: fmt.Sprintf("a session is already running on %s (%s)", existing.DeviceName, existing.UDID), Hint: "run `sightmap device stop` first"}
		}
		if cmpOr(existing.Platform, device.PlatformIOS) != platform && (*platformFlag != "" || appPath != "" || *bundleID != "") {
			return &device.Error{Code: "session_running", Message: fmt.Sprintf("a %s session is already running on %s", cmpOr(existing.Platform, device.PlatformIOS), existing.DeviceName), Hint: "run `sightmap device stop` first"}
		}
		wanted := *bundleID
		if wanted == "" && appPath != "" {
			var err error
			if platform == device.PlatformAndroid {
				wanted, err = device.APKPackage(ctx, appPath)
			} else {
				wanted, err = device.PlistValue(appPath, "CFBundleIdentifier")
			}
			if err != nil {
				return err
			}
		}
		if wanted != "" && wanted != existing.BundleID {
			again := "--bundle-id " + wanted
			if platform == device.PlatformAndroid {
				again = "--package " + wanted
			}
			if appPath != "" {
				again = "--app " + strconv.Quote(appPath)
			}
			return &device.Error{Code: "session_running",
				Message: fmt.Sprintf("a session for %s is already running on %s; it can't switch to %s", existing.BundleID, existing.DeviceName, wanted),
				Hint:    fmt.Sprintf("run `sightmap device stop`, then `sightmap device start %s --detach`", again)}
		}
		if *probe && existing.Probe && *probeFields != existing.ProbeFields {
			return &device.Error{Code: "session_running",
				Message: fmt.Sprintf("the running session was started with --probe-fields %q; it can't restart with %q", existing.ProbeFields, *probeFields),
				Hint:    "run `sightmap device stop`, then start again"}
		}
		if *probe != existing.Probe {
			want, have := "with", "without"
			if !*probe {
				want, have = "without", "with"
			}
			return &device.Error{Code: "session_running",
				Message: fmt.Sprintf("the running session was started %s --probe; it can't restart %s it", have, want),
				Hint:    "run `sightmap device stop`, then start again"}
		}
		var result json.RawMessage
		if err := device.Call(existing.Socket, "restart", device.ValueArgs{App: appPath}, &result, 5*time.Minute); err != nil {
			return err
		}
		if *f.json {
			printJSON(map[string]any{"ok": true, "result": result})
		} else {
			fmt.Println(formatDeviceResult("restart", result))
		}
		return nil
	}

	started := time.Now()
	var dc daemonConfig
	if platform == device.PlatformAndroid {
		if dc, err = prepareAndroid(ctx, *deviceName, appPath, *bundleID, progress); err != nil {
			return err
		}
	} else if dc, err = prepareIOS(ctx, *deviceName, appPath, *bundleID, *probe, *probeFields, progress); err != nil {
		return err
	}
	dc.SightmapDir, dc.RunLabel, dc.ConsoleLimit = sightmapDir, *label, *consoleLimit
	dc.Network, dc.NetworkLimit, dc.MetroPort = *network, *networkLimit, *metroPort
	if err := os.MkdirAll(dc.RunDir, 0o755); err != nil {
		return err
	}
	dc.LogFile = filepath.Join(dc.RunDir, "daemon.log")

	var info *device.SessionInfo
	var foreground *device.Daemon
	if *detach {
		if info, err = spawnDeviceDaemon(dc, sightmapDir); err != nil {
			return err
		}
	} else {
		if foreground, err = serveDevice(dc, os.Stderr); err != nil {
			return err
		}
		info = &foreground.Info
	}
	var ready map[string]any
	if err := device.Call(info.Socket, "ready", nil, &ready, 2*time.Minute); err != nil {
		ready = map[string]any{"ready": false, "error": device.AsError(err)}
	}
	if *f.json {
		printJSON(map[string]any{"ok": true, "result": map[string]any{"session": info, "sessionFile": info.File, "ready": ready, "seconds": time.Since(started).Seconds()}})
	} else {
		fmt.Println(formatDeviceStart(info, ready, time.Since(started)))
	}
	if foreground != nil {
		if !*f.json {
			fmt.Fprintln(os.Stderr, "daemon running in the foreground; Ctrl-C or `sightmap device stop` ends it (use --detach in scripts)")
		}
		stopOnSignal(foreground)
		foreground.Wait()
	}
	return nil
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// sessionOnDevice refuses a start on a device that a daemon started from
// another sightmap directory already drives: installing and launching there
// would take its app away and overwrite its logs in the shared runDir.
func sessionOnDevice(runDir string) error {
	other := device.LiveDeviceSession(runDir)
	if other == nil {
		return nil
	}
	return &device.Error{Code: "session_running",
		Message: fmt.Sprintf("a session for %s is already running on %s, started from %s", other.BundleID, other.DeviceName, cmp.Or(other.SightmapDir, "another sightmap directory")),
		Hint:    fmt.Sprintf("stop it with `sightmap device stop --sightmap-dir %s`, or pass --device to use another device", cmp.Or(other.SightmapDir, "<dir>"))}
}

// prepareAndroid picks (or boots) the device, installs the APK, and returns
// the daemon's configuration.
func prepareAndroid(ctx context.Context, deviceName, apk, pkg string, progress func(string)) (daemonConfig, error) {
	path, err := device.FindADB()
	if err != nil {
		return daemonConfig{}, err
	}
	adb := device.ADB{Path: path}
	devices, err := adb.ListAndroidDevices(ctx)
	if err != nil {
		return daemonConfig{}, err
	}
	d, err := device.PickAndroidDevice(devices, deviceName)
	if err != nil && device.Code(err) == "no_device" {
		avds := device.ListAVDs(ctx)
		avd := ""
		switch {
		case deviceName != "" && slices.Contains(avds, deviceName):
			avd = deviceName
		case deviceName == "" && len(avds) == 1:
			avd = avds[0]
		}
		if avd == "" {
			return daemonConfig{}, err
		}
		if d, err = adb.BootAVD(ctx, avd, progress); err != nil {
			return daemonConfig{}, err
		}
	} else if err != nil {
		return daemonConfig{}, err
	}
	runDir := filepath.Join(device.CacheDir(), "sessions", d.Serial)
	if err := sessionOnDevice(runDir); err != nil {
		return daemonConfig{}, err
	}
	if pkg == "" && apk == "" {
		return daemonConfig{}, usageErr("start --platform android needs --app APP.apk or --package ID")
	}
	if pkg == "" {
		if pkg, err = device.APKPackage(ctx, apk); err != nil {
			return daemonConfig{}, err
		}
	}
	if apk != "" {
		progress("installing " + apk + "…")
		if err := (device.AndroidSim{ADB: adb}).Install(ctx, d.Serial, apk); err != nil {
			return daemonConfig{}, err
		}
	}
	cfg := device.Config{Platform: device.PlatformAndroid, UDID: d.Serial, DeviceName: d.Label(), BundleID: pkg, AppPath: apk, Process: pkg,
		RunDir: runDir}
	return daemonConfig{Config: cfg, ADB: path}, nil
}

// prepareIOS builds the helper, picks and prepares the simulator, installs the
// app, and returns the daemon's configuration.
func prepareIOS(ctx context.Context, deviceName, appPath, bundleID string, probe bool, probeFields string, progress func(string)) (daemonConfig, error) {
	helper, err := device.BuildHelper(ctx, writerFunc(progress))
	if err != nil {
		return daemonConfig{}, err
	}
	devices, err := device.ListDevices(ctx)
	if err != nil {
		return daemonConfig{}, err
	}
	d, err := device.PickDevice(devices, deviceName)
	if err != nil {
		return daemonConfig{}, err
	}
	runDir := filepath.Join(device.CacheDir(), "sessions", d.UDID)
	if err := sessionOnDevice(runDir); err != nil {
		return daemonConfig{}, err
	}
	if err := device.PrepareDevice(ctx, d, progress); err != nil {
		return daemonConfig{}, err
	}
	if bundleID == "" && appPath == "" {
		return daemonConfig{}, usageErr("start needs --app PATH or --bundle-id ID")
	}
	cfg := device.Config{Platform: device.PlatformIOS, UDID: d.UDID, DeviceName: d.Label(), BundleID: bundleID, AppPath: appPath,
		RunDir: runDir}
	if probe {
		if cfg.Probe, err = device.BuildProbe(ctx); err != nil {
			return daemonConfig{}, err
		}
		cfg.ProbeFields = probeFields
	}
	if appPath != "" {
		if cfg.BundleID == "" {
			if cfg.BundleID, err = device.PlistValue(appPath, "CFBundleIdentifier"); err != nil {
				return daemonConfig{}, err
			}
		}
		progress("installing " + appPath + "…")
		if err := (device.Simctl{}).Install(ctx, d.UDID, appPath); err != nil {
			return daemonConfig{}, err
		}
	}
	installed := appPath
	if installed == "" {
		if installed, err = device.AppContainer(ctx, d.UDID, cfg.BundleID); err != nil {
			return daemonConfig{}, err
		}
	}
	if cfg.Process, err = device.PlistValue(installed, "CFBundleExecutable"); err != nil {
		return daemonConfig{}, err
	}
	return daemonConfig{Config: cfg, Helper: helper}, nil
}

type writerFunc func(string)

func (w writerFunc) Write(p []byte) (int, error) {
	for _, line := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
		w(line)
	}
	return len(p), nil
}

func formatDeviceStart(info *device.SessionInfo, ready map[string]any, took time.Duration) string {
	app := fmt.Sprintf("launched %s (already installed)", info.BundleID)
	if info.AppPath != "" {
		app = fmt.Sprintf("installed %s and launched %s", info.AppPath, info.BundleID)
	}
	file := info.File
	if rel, err := filepath.Rel(cwd(), file); err == nil && !strings.HasPrefix(rel, "..") {
		file = rel
	}
	what := "simulator"
	if info.Platform == device.PlatformAndroid {
		what = "android"
	}
	lines := []string{
		fmt.Sprintf("✓ %s session started in %.1f s", what, took.Seconds()),
		fmt.Sprintf("  device:  %s (%s)", info.DeviceName, info.UDID),
		"  app:     " + app,
		fmt.Sprintf("  daemon:  pid %d; session file %s; log %s", info.PID, file, info.LogFile),
		fmt.Sprintf("  run:     %s (`sightmap device run tail --follow` to follow)", info.Run),
	}
	if e, ok := ready["error"].(map[string]any); ok {
		lines = append(lines, fmt.Sprintf("  ⚠ accessibility tree not readable yet: %v. Next: %v", e["message"], e["hint"]))
	} else if e, ok := ready["error"].(*device.Error); ok {
		lines = append(lines, fmt.Sprintf("  ⚠ accessibility tree not readable yet: %s. Next: %s", e.Message, e.Hint))
	} else if r, _ := ready["ready"].(bool); !r {
		lines = append(lines, "  ⚠ the app shows no interactive elements yet; snapshot again shortly")
	}
	if p, ok := ready["probe"]; ok {
		var st device.ProbeStatus
		if raw, err := json.Marshal(p); err == nil && json.Unmarshal(raw, &st) == nil {
			if st.State == "unavailable" {
				lines = append(lines, "  ⚠ probe not loaded; snapshots are the plain accessibility tree: "+st.Reason)
			} else {
				lines = append(lines, "  probe:   "+st.State+" (in-app SwiftUI structure merged into snapshots)")
			}
		}
	}
	return strings.Join(append(lines, "  next:    sightmap device snapshot"), "\n")
}

// spawnDeviceDaemon starts the daemon in its own session (so it survives a
// one-shot agent shell) and waits until it is serving.
func spawnDeviceDaemon(dc daemonConfig, sightmapDir string) (*device.SessionInfo, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	logf, err := os.OpenFile(dc.LogFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	defer logf.Close()
	config, _ := json.Marshal(dc)
	cmd := exec.Command(self, "device", "_daemon", string(config))
	cmd.Stdout, cmd.Stderr = logf, logf
	configureDetachedDaemon(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	deadline := time.After(90 * time.Second)
	for {
		select {
		case err := <-done:
			return nil, &device.Error{Code: "daemon_failed", Message: fmt.Sprintf("the daemon exited during startup (%v):\n%s", err, tailFile(dc.LogFile, 2000)), Hint: "see " + dc.LogFile}
		case <-deadline:
			stopUnstartedDaemon(cmd.Process, done)
			return nil, &device.Error{Code: "daemon_timeout", Message: "the daemon did not start within 90 s, so it was stopped", Hint: "see " + dc.LogFile}
		case <-time.After(150 * time.Millisecond):
		}
		if info := device.ReadSession(sightmapDir); info != nil && info.PID == cmd.Process.Pid {
			return info, nil
		}
	}
}

// stopUnstartedDaemon ends a daemon that missed the start deadline. Left
// running, it would hold the simulator although start reported a failure, and
// a retried start would spawn a second daemon for the same simulator.
//
// A daemon still starting up has no signal handler yet, so SIGTERM ends it
// without closing its session, and children it already started (adb logcat,
// the simulator helper) would outlive it. They share its process group
// (configureDetachedDaemon), so the group is killed afterwards.
func stopUnstartedDaemon(p *os.Process, done <-chan error) {
	defer killGroup(p.Pid)
	if p.Signal(syscall.SIGTERM) == nil {
		select {
		case <-done:
			return
		case <-time.After(10 * time.Second):
		}
	}
	p.Kill()
}

// serveDevice runs the daemon in this process, logging to log.
func serveDevice(dc daemonConfig, log io.Writer) (*device.Daemon, error) {
	logf := func(s string) { fmt.Fprintf(log, "[%s] %s\n", time.Now().UTC().Format(time.RFC3339), s) }
	var s *device.Session
	if dc.Platform == device.PlatformAndroid {
		adb := device.ADB{Path: dc.ADB}
		s = device.NewSession(dc.Config, device.NewADBHelper(adb, dc.UDID, dc.BundleID, logf), device.AndroidSim{ADB: adb})
	} else {
		s = device.NewSession(dc.Config, device.NewHelperClient(dc.Helper, logf), device.Simctl{})
	}
	s.Log = logf
	d, err := device.Serve(s, true, dc.LogFile)
	if err != nil {
		s.Close()
		return nil, err
	}
	return d, nil
}

func stopOnSignal(d *device.Daemon) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		d.Stop(false)
	}()
}

func runDeviceDaemon(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: sightmap device _daemon CONFIG-JSON (started by `device start --detach`)")
	}
	var dc daemonConfig
	if err := json.Unmarshal([]byte(args[0]), &dc); err != nil {
		return err
	}
	d, err := serveDevice(dc, os.Stderr)
	if err != nil {
		return err
	}
	stopOnSignal(d)
	d.Wait()
	return nil
}

func deviceStatus(args []string, f *deviceFlags) error {
	if _, err := parseFlagsAroundArgs(f.fs, args); err != nil {
		return usageErr("%v", err)
	}
	session := device.LiveSession(*f.sightmapDir)
	if session == nil {
		if *f.json {
			printJSON(map[string]any{"ok": true, "result": map[string]bool{"running": false}})
		} else {
			fmt.Println("✗ no running session. Next: run `sightmap device start --detach`")
		}
		return deviceExit{1}
	}
	var s device.Status
	if err := device.Call(session.Socket, "status", nil, &s, 10*time.Second); err != nil {
		return err
	}
	if *f.json {
		printJSON(map[string]any{"ok": true, "result": map[string]any{"running": true, "status": s}})
		return nil
	}
	helper := "idle"
	if s.Helper.Alive {
		helper = "running"
	}
	if s.Helper.Restarts > 0 {
		helper += fmt.Sprintf(", restarted %dx", s.Helper.Restarts)
	}
	logs := ""
	if !s.Console.Streaming {
		logs = " (log stream not running)"
	}
	app := s.BundleID
	if s.AppPID > 0 {
		app += fmt.Sprintf(" (pid %d)", s.AppPID)
	}
	if s.AppExited {
		app += " exited; run `sightmap device relaunch`"
	}
	if s.AppPath != "" {
		app += "  " + s.AppPath
	}
	fmt.Printf("✓ session running (daemon pid %d, since %s)\n  device:  %s (%s)\n  app:     %s\n  helper:  %s\n  console: %d entries%s\n",
		s.PID, s.StartedAt, s.DeviceName, s.UDID, app, helper, s.Console.Entries, logs)
	if s.Network != nil {
		fmt.Println(strings.Join(networkStatusLines(*s.Network), "\n"))
	}
	if s.Probe != nil {
		fmt.Println(probeStatusLine(*s.Probe))
	}
	fmt.Printf("  session: %s\n  run:     %s (%d entries)\n", session.File, s.Run.Run, s.Run.Seq)
	return nil
}

func probeStatusLine(p device.ProbeStatus) string {
	line := "  probe:   " + p.State
	switch {
	case p.Reason != "":
		line += ": " + p.Reason
	case p.State == "loaded":
		line += fmt.Sprintf(" (%d dumps, %d cache hits", p.Dumps, p.CacheHits)
		if p.LastDump != nil {
			line += fmt.Sprintf("; last %d hosts, %d skipped off screen, %d KB, %d ms", p.LastDump.Hosts, p.LastDump.Skipped, p.LastDump.Bytes/1024, p.LastDump.TotalMS)
		}
		if p.WarmupMS > 0 {
			line += fmt.Sprintf("; warm-up %d ms", p.WarmupMS)
		}
		line += ")"
	}
	if len(p.Excluded) > 0 {
		line += "; left out after a crash: " + strings.Join(p.Excluded, ", ")
	}
	return line
}

// probeCheck is doctor's report on a running session's in-app probe.
func probeCheck(p device.ProbeStatus) device.Check {
	c := device.Check{Name: "probe", OK: p.State != "unavailable", Detail: strings.TrimPrefix(probeStatusLine(p), "  probe:   ")}
	if !c.OK {
		c.Fix = "snapshots fall back to the plain accessibility tree; fix the cause above, then `sightmap device restart`"
	}
	return c
}

func networkStatusLines(n device.NetStatus) []string {
	lines := []string{fmt.Sprintf("  network: %d entries (--network %s)", n.Entries, n.Mode)}
	for _, src := range n.Sources {
		line := fmt.Sprintf("    %-8s %-11s %s", src.Name, src.State, src.Detail)
		if src.Entries > 0 {
			line += fmt.Sprintf(" [%d entries]", src.Entries)
		}
		lines = append(lines, line)
	}
	return lines
}

// networkCheck is doctor's report on a running session's network sources.
func networkCheck(n device.NetStatus) device.Check {
	var active, other []string
	for _, src := range n.Sources {
		if src.State == "active" {
			active = append(active, src.Name+" ("+src.Detail+")")
		} else {
			other = append(other, src.Name+" "+src.State+": "+src.Detail)
		}
	}
	c := device.Check{Name: "network", OK: len(active) > 0 || n.Mode == device.NetworkOff}
	switch {
	case n.Mode == device.NetworkOff:
		c.Detail = "off (--network off)"
	case len(active) == 0:
		c.Detail = "no source is capturing; " + strings.Join(other, "; ")
		c.Fix = "see `sightmap device status`; for full detail, build the app with the get-task-allow entitlement (a Debug build) and restart the session"
	default:
		c.Detail = "active: " + strings.Join(active, "; ")
		if len(other) > 0 {
			c.Detail += ". Not used: " + strings.Join(other, "; ")
		}
	}
	return c
}

func deviceStop(args []string, f *deviceFlags) error {
	shutdown := f.fs.Bool("shutdown", false, "shut the simulator down too")
	if _, err := parseFlagsAroundArgs(f.fs, args); err != nil {
		return usageErr("%v", err)
	}
	session := device.ReadSession(*f.sightmapDir)
	if session == nil || device.LiveSession(*f.sightmapDir) == nil {
		if *f.json {
			printJSON(map[string]any{"ok": true, "result": map[string]bool{"stopped": false}})
		} else {
			fmt.Println("(no running session)")
		}
		return nil
	}
	if err := device.Call(session.Socket, "stop", device.StopArgs{Shutdown: *shutdown}, nil, time.Minute); err != nil {
		return err
	}
	for i := 0; i < 100 && device.ReadSession(*f.sightmapDir) != nil; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if *f.json {
		printJSON(map[string]any{"ok": true, "result": map[string]bool{"stopped": true, "shutdown": *shutdown}})
	} else if *shutdown {
		fmt.Println("✓ stopped; simulator or emulator shut down")
	} else {
		fmt.Println("✓ stopped")
	}
	return nil
}

func formatRunEntry(e device.RunEntry) string {
	if e.Action == "note" {
		kind := ""
		if e.Kind != "" {
			kind = " [" + e.Kind + "]"
		}
		return fmt.Sprintf("%d %s note%s %s", e.Seq, e.TS, kind, e.Text)
	}
	mark := "✓"
	if !e.OK {
		mark = "✗"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d %s %s %s", e.Seq, e.TS, mark, e.Action)
	keys := make([]string, 0, len(e.Args))
	for k := range e.Args {
		if k != "target" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, _ := json.Marshal(e.Args[k])
		fmt.Fprintf(&b, " %s=%s", k, v)
	}
	if t := e.Target; t != nil {
		what := t.Role
		if t.Component != "" {
			what = "[" + t.Component + "]"
		}
		fmt.Fprintf(&b, " → %s %s", t.ID, what)
		if t.Identifier != "" {
			b.WriteString(" " + t.Identifier)
		}
		if t.Text != "" {
			b.WriteString(" " + strconv.Quote(t.Text))
		}
	}
	if e.View != "" {
		fmt.Fprintf(&b, " (view %s)", e.View)
	}
	if e.Error != nil {
		first, _, _ := strings.Cut(e.Error.Message, "\n")
		b.WriteString(" error: " + first)
	}
	return b.String()
}

func deviceRun(args []string, f *deviceFlags) error {
	fs := f.fs
	label := fs.String("label", "", "a label for the new run")
	kind := fs.String("kind", "", "what a note is, e.g. session-start")
	follow := fs.Bool("follow", false, "keep printing new entries")
	since := fs.Int("since", 0, "only entries after this sequence number")
	runID := fs.String("run", "", "a run id (default: the session's current run, else the newest)")
	p, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return usageErr("%v", err)
	}
	sub := ""
	if len(p) > 0 {
		sub = p[0]
	}
	switch sub {
	case "note":
		if len(p) < 2 {
			return usageErr("usage: sightmap device run note TEXT [--kind K]")
		}
		session, err := device.RequireSession(*f.sightmapDir)
		if err != nil {
			return err
		}
		if err := device.Call(session.Socket, "runNote", device.ValueArgs{Text: p[1], Kind: *kind}, nil, 10*time.Second); err != nil {
			return err
		}
		if *f.json {
			printJSON(map[string]any{"ok": true})
		} else {
			fmt.Println("✓ noted")
		}
		return nil
	case "new", "current":
		session, err := device.RequireSession(*f.sightmapDir)
		if err != nil {
			return err
		}
		cmd := map[string]string{"new": "runNew", "current": "runCurrent"}[sub]
		var result json.RawMessage
		if err := device.Call(session.Socket, cmd, device.ValueArgs{Label: *label}, &result, 10*time.Second); err != nil {
			return err
		}
		if *f.json {
			printJSON(map[string]any{"ok": true, "result": result})
		} else {
			fmt.Println(formatDeviceResult(cmd, result))
		}
		return nil
	case "tail":
	default:
		return usageErr("usage: sightmap device run new [--label L] | run current | run note TEXT [--kind K] | run tail [--follow] [--since SEQ] [--run ID]")
	}
	path := ""
	switch {
	case *runID != "":
		path = filepath.Join(*f.sightmapDir, device.RunsDir, strings.TrimSuffix(*runID, ".jsonl")+".jsonl")
	default:
		if session := device.LiveSession(*f.sightmapDir); session != nil {
			var cur device.RunInfo
			if device.Call(session.Socket, "runCurrent", nil, &cur, 10*time.Second) == nil {
				path = cur.Path
			}
		}
		if path == "" {
			path = device.LatestRun(*f.sightmapDir)
		}
	}
	if path == "" {
		return &device.Error{Code: "not_found", Message: "no run log found", Hint: "run `sightmap device start --detach` (or `sightmap device run new`) first"}
	}
	last := *since
	emit := func() error {
		entries, err := device.ReadRun(path, last)
		if err != nil {
			return &device.Error{Code: "not_found", Message: err.Error()}
		}
		for _, e := range entries {
			if *f.json {
				printJSON(e)
			} else {
				fmt.Println(formatRunEntry(e))
			}
			last = e.Seq
		}
		return nil
	}
	if err := emit(); err != nil || !*follow {
		return err
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-sig:
			return nil
		case <-ticker.C:
			if err := emit(); err != nil {
				return err
			}
		}
	}
}
