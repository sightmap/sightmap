package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/sightmap"
)

func runBrowser(args []string) error {
	if len(args) == 0 {
		browserUsage()
		return nil
	}
	switch args[0] {
	case "install":
		return runBrowserInstall(args[1:])
	case "start":
		return runBrowserStart(args[1:])
	case "stop":
		return runStop(args[1:])
	case "status":
		return runStatus(args[1:])
	case "navigate":
		return runNavigate(args[1:])
	case "back":
		return runBack(args[1:])
	case "forward":
		return runForward(args[1:])
	case "storage":
		return runStorage(args[1:])
	case "front", "activate":
		return runFront(args[1:])
	case "eval":
		return runEval(args[1:])
	case "inject", "add-script":
		return runInject(args[1:])
	case "intercept":
		return runIntercept(args[1:])
	case "mcp":
		return runMCP(args[1:])
	case "click":
		return runClick(args[1:])
	case "fill":
		return runFill(args[1:])
	case "hover":
		return runHover(args[1:])
	case "focus":
		return runFocus(args[1:])
	case "blur":
		return runBlur(args[1:])
	case "keypress", "key-press":
		return runKeyPress(args[1:])
	case "keys":
		return runKeys(args[1:])
	case "get":
		return runGet(args[1:])
	case "expect":
		return runExpect(args[1:])
	case "watch":
		return runWatch(args[1:])
	case "run":
		return runRun(args[1:])
	case "scroll":
		return runScroll(args[1:])
	case "drag":
		return runDrag(args[1:])
	case "wait-for", "wait_for":
		return runWaitFor(args[1:])
	case "dialog":
		return runDialog(args[1:])
	case "screenshot":
		return runScreenshot(args[1:])
	case "bounds":
		return runBounds(args[1:])
	case "clear-storage":
		return runClearStorage(args[1:])
	case "tabs":
		return runTabs(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "sightmap browser: unknown subcommand %q\n", args[0])
		browserUsage()
		return nil
	}
}

func browserUsage() {
	fmt.Fprint(os.Stderr, `sightmap browser — Chrome session management and interaction

Setup:
  install                                                           download Chrome for Testing

Session:
  start [--detach] [--attach HOST:PORT] [--port N] [--extensions PATH] [--url URL] [--profile DIR]  launch (or attach to) Chrome + sightmap server (blocks the shell; --detach backgrounds it)
  stop
  status
  navigate <url> [--timeout-ms N]               load a page; waits for its load event (default 30 000 ms bound; a parsed page whose load is late is used as it is)
  back | forward [--settle]                     step through the tab's history, waiting for the page to arrive (then expect --url)
  front                                         foreground the tab (Page.bringToFront) so it's visible & rAF runs (fixes hidden-tab throttling)
  eval [--timeout-ms N] <script>                run a script; awaits a returned Promise (default 30 000 ms bound)
  inject [--file PATH | <script>] [--persist]   run a script now; --persist re-injects it on every new document/tab (whole session)
  inject --list | --remove ID                   list or remove persisted scripts

Network faults (rules last for the session; they survive navigation and new tabs):
  intercept add REQUEST|--url GLOB [--method M] [--status N] [--body JSON|--body-file F] [--delay MS] [--skip N] [--times N] [--abort]
                                                fail, delay or stub a request named in the corpus (REQUEST is a requests: name); prints the rule id;
                                                --skip N lets the first N matches through, then the rule applies (to the next --times M)
  intercept list [--json]                       the rules, with how many matches each has left
  intercept clear [ID]                          remove one rule, or all of them

WebMCP (tools a page exposes via document.modelContext):
  mcp list [--json]                             enumerate the page's WebMCP tools (name, description, input schema)
  mcp call <tool> [--args JSON] [--param k=v] [--json]   invoke a tool via executeTool; prints its result, non-zero exit on tool error

Work in a loop: observe (snapshot, get) -> act (click/fill/keys by query) -> check (expect).
Actions take --settle to wait until the page stops changing; eval is the last resort.

Interaction (component queries like 'IssueRow[identifier=WEB-143]', or IDs from snapshot):
  click    COMPONENT-ID | --x N --y N
  fill     COMPONENT-ID VALUE
  hover    COMPONENT-ID | --x N --y N
  focus    COMPONENT-ID                focus an element without a click or a key (document.activeElement afterwards)
  blur     [COMPONENT-ID]              take focus off that element if it has it (else do nothing); with no target, off whatever is focused
  keypress KEY | MOD+...+KEY          one key or a chord: c  KeyC  Escape  Shift+KeyV  Meta+K  Alt+Shift+P  ControlOrMeta+Enter
                                      (mods: Shift Control/Ctrl Alt/Option Meta/Cmd ControlOrMeta; keys: a character, a code name
                                      like KeyC/Digit1/Period, Enter Tab Escape Space Home End PageUp/Down Arrow* F1-F12)
  keys     KEY... [--type TEXT] [--focus QUERY]   a key sequence in one call: keys g m   keys Meta+k --type prio Enter
  scroll   [--component-id ID] [--delta-x N] [--delta-y N]
  drag        SOURCE (--to TARGET [--to-position above|below|center] | --delta-x N --delta-y N) [--steps N] [--from-offset X,Y] [--hold]
                pointer drag: scrolls SOURCE into view, presses inside it, moves in N steps (default 10), releases
                --hold stops at the drop point with the button down (expect/get/screenshot see it mid-drag); drag --release drops it (it takes no --steps/--from-offset, --hold no --settle);
                a plain drag is refused while one is held
  wait-for    --url PATTERN | --selector SEL | --component QUERY | --view NAME | --load  [--timeout-ms N]
  dialog      accept|dismiss [--text INPUT]
  screenshot  [--out FILE] [--stdout] [--full-page | --component NAME | --selector SEL] [--expand-pct N]
  bounds      QUERY... | --selector SEL | --all   viewport-% bounding boxes (JSON)

State (component queries against the corpus; use these instead of eval):
  get     QUERY... [--props a,b] [--count]     each match's corpus properties and text as JSON lines; 'page' = url + title
                                               --props Row.group reads a property of the nearest enclosing Row
  expect  [QUERY] [--prop k=v] [--text S] [--count N|>=N|<=N] [--gone] [--focused] [--url PATH] [--title T] [--timeout-ms N]
                                               wait until every condition holds (default 5 s); on timeout print what was seen, exit 1
                                               e.g. expect Toast --text 'Reverted.'   expect 'Row[id=7]' --prop text*=Done
  watch   QUERY... [--props a,b] [--props-for QUERY=a,b] [--for DURATION] [--heartbeat DURATION]
                                               stay attached and print a JSON line for every change in the queries' matches (start,
                                               samples, gaps, end), until SIGINT/SIGTERM or --for: a session's state timeline, not a wait
  storage get [KEY[.path]] [--session]         the page's localStorage/sessionStorage value (JSON paths read into it); expect --storage KEY=V checks it
  run     FILE|- [--keep-going] [--quiet]      browser steps, one per line (navigate /path --settle, keys j, expect ...);
                                               stops at the first failing step and says which, with the page it was on

Session utilities:
  clear-storage [--origin URL]   wipe cookies + storage (reset session state)

Tabs:
  tabs list
  tabs new [URL]
  tabs close  <target-id>
  tabs resize <width> <height>

`)
}

// cdpVersionAlive reports whether a genuine Chrome DevTools endpoint is
// listening at addr (host:port). It is deliberately stricter than a bare
// TCP/HTTP probe: the sightmap HTTP server can occupy the same port and answer
// /json/version with a 404, which an err==nil check mistakes for a live browser
// . A real DevTools endpoint returns HTTP 200 with a JSON body that
// carries a browser-level webSocketDebuggerUrl (and a "Browser" string), so we
// require those before declaring CDP alive.
func cdpVersionAlive(ctx context.Context, addr string) bool {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/json/version", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var v struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
		Browser              string `json:"Browser"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return false
	}
	return v.WebSocketDebuggerURL != "" || v.Browser != ""
}

func isPortAlive(port int) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return cdpVersionAlive(ctx, fmt.Sprintf("127.0.0.1:%d", port))
}

// serverAlive reports whether the sightmap HTTP server (console/network + live
// corpus reload) answers on port. It is distinct from cdpVersionAlive, which
// probes Chrome's DevTools endpoint: the two are separate processes on separate
// ports, and a reaped daemon can leave Chrome's CDP up while the server is gone.
func serverAlive(port int) bool {
	if port <= 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://127.0.0.1:%d/sightmap/version", port), nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func pollCDPReady(addr string) error {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		alive := cdpVersionAlive(ctx, addr)
		cancel()
		if alive {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("timed out waiting for CDP at %s", addr)
}

// ── stop ──────────────────────────────────────────────────────────────────────

// defaultProfileDir reconstructs the Chrome --user-data-dir the corpus at
// sightmapDir would use, mirroring browser start. Lets stop/status reap a
// profile's Chrome even when the session file is gone.
func defaultProfileDir(sightmapDir string) string {
	cfg := sightmap.LoadConfig(sightmapDir)
	name := cfg.Name
	if name == "" {
		name = filepath.Base(cwd())
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".sightmap", "profiles", name)
}

// portOrProfileAlive reports whether the CDP port answers OR any process for the
// profile is still running — the real "is Chrome still up" check.
func portOrProfileAlive(port int, profile string) bool {
	if port > 0 && isPortAlive(port) {
		return true
	}
	return profile != "" && profileProcessAlive(profile)
}

// runStop reaps the session's Chrome robustly: kill the whole process GROUP (not
// just the leader — macOS can relaunch the recorded PID), fall back to reaping by
// the profile --user-data-dir (covers a missing session file and PID reuse), and
// only remove the session file once the port AND profile are actually dead (so we
// never leave an invisible orphan).
func runStop(args []string) error {
	sightmapDir, _ := resolveSightmapDir(args)
	info, infoErr := browser.ReadSessionInfo(sightmapDir)
	hasSession := infoErr == nil && (info.Port > 0 || info.PID > 0 || info.Pgid > 0)

	// Attached session: the browser is caller-owned, so never kill it. Signal the
	// daemon (info.PID is the daemon's own pid in attach mode) to detach, and drop
	// the session file. The daemon's own signal handler also tears down; both
	// removing the file is harmless.
	if hasSession && info.Attached {
		if info.PID > 0 {
			if proc, perr := os.FindProcess(info.PID); perr == nil {
				_ = proc.Signal(syscall.SIGTERM)
			}
		}
		_ = browser.RemoveSessionFile(sightmapDir)
		fmt.Fprintln(os.Stderr, "detached (browser left running)")
		return nil
	}

	profile := ""
	if hasSession {
		profile = info.Profile
	}
	if profile == "" {
		profile = defaultProfileDir(sightmapDir)
	}

	acted := false
	switch {
	case hasSession && info.Pgid > 0:
		fmt.Fprintf(os.Stderr, "stopping Chrome (pgid %d, port %d)...\n", info.Pgid, info.Port)
		_ = terminateGroup(info.Pgid)
		acted = true
	case hasSession && info.PID > 0:
		fmt.Fprintf(os.Stderr, "stopping Chrome (pid %d, port %d)...\n", info.PID, info.Port)
		if proc, perr := os.FindProcess(info.PID); perr == nil {
			_ = proc.Signal(syscall.SIGTERM)
			acted = true
		}
	}

	// Grace period, then SIGKILL the group if still up.
	if acted {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) && portOrProfileAlive(info.Port, profile) {
			time.Sleep(200 * time.Millisecond)
		}
		if info.Pgid > 0 && portOrProfileAlive(info.Port, profile) {
			_ = killGroup(info.Pgid)
		}
	}

	// Profile-path fallback: reap survivors / the no-session orphan.
	if !hasSession || portOrProfileAlive(info.Port, profile) {
		if reapByProfile(profile) {
			acted = true
			time.Sleep(400 * time.Millisecond)
		}
	}

	// Only drop the session file once nothing is alive.
	if portOrProfileAlive(info.Port, profile) {
		return fmt.Errorf("Chrome may still be running for this profile after stop attempts\n"+
			"  look for processes started with --user-data-dir=%s and stop those", profile)
	}
	if hasSession {
		os.Remove(browser.SessionFilePath(sightmapDir))
	}
	if !acted {
		fmt.Fprintln(os.Stderr, "no active session")
		return nil
	}
	fmt.Fprintln(os.Stderr, "stopped")
	return nil
}

// ── status ────────────────────────────────────────────────────────────────────

func runStatus(args []string) error {
	sightmapDir, args := resolveSightmapDir(args)
	tabID, _ := resolveTab(args)

	info, err := browser.ReadSessionInfo(sightmapDir)
	if err != nil {
		// A session file that exists but doesn't parse is a different situation
		// from no session at all: report it loudly with the expected shape so a
		// hand-written or corrupted file is a one-step fix, not a red herring.
		if _, statErr := os.Stat(browser.SessionFilePath(sightmapDir)); statErr == nil {
			fmt.Printf("✗ unreadable session file: %v\n"+
				"  expected shape: {\"port\":N,\"pid\":N,...}\n"+
				"  delete it and run 'browser start' to launch a fresh session.\n", err)
			return nil
		}
		// No session file — but an orphan Chrome for this profile may still be alive
		// (e.g. a prior stop dropped the file without reaping the process).
		if profile := defaultProfileDir(sightmapDir); profileProcessAlive(profile) {
			fmt.Printf("⚠ orphan  Chrome is running for this profile but there is no session file\n"+
				"  profile: %s\n  run 'browser stop' to reap it.\n", profile)
			return nil
		}
		fmt.Println("○ no session")
		return nil
	}

	if !isPortAlive(info.Port) {
		// The recorded port is not answering as a Chrome DevTools endpoint. This
		// covers both a fully-dead session and the case where the sightmap
		// HTTP server occupied the CDP port (so /json/version 404s). Either way the
		// session is unusable — clear it and tell the user how to recover.
		fmt.Printf("✗ unreachable  cdp=%d pid=%d  (CDP not responding; removing stale session file)\n",
			info.Port, info.PID)
		if info.ServerPort > 0 && info.ServerPort == info.Port {
			fmt.Printf("  the sightmap server and CDP were assigned the same port (%d) — a known startup collision\n", info.Port)
		}
		if profileProcessAlive(info.Profile) {
			fmt.Println("  a Chrome process for this profile is still alive — run 'browser stop' to reap it.")
		}
		fmt.Println("  run 'browser start' to launch a fresh session.")
		os.Remove(browser.SessionFilePath(sightmapDir))
		return nil
	}

	addr := fmt.Sprintf("localhost:%d", info.Port)
	if info.ServerPort > 0 && !serverAlive(info.ServerPort) {
		// CDP is up but the sightmap HTTP server is gone — typically a reaped
		// daemon (Chrome is launched detached and outlives its launcher). A
		// CDP-only probe would call this "running", but console/network and live
		// corpus reload are dead, so report the true, degraded state.
		fmt.Printf("⚠ degraded  cdp=%d up, but the sightmap server (:%d) is not responding  pid=%d\n",
			info.Port, info.ServerPort, info.PID)
		fmt.Printf("  console/network + live corpus reload are unavailable (the daemon was likely reaped).\n")
		fmt.Printf("  recover: 'browser stop' then 'browser start' — use --detach in scripts so the daemon survives.\n")
		fmt.Printf("  profile: %s\n", info.Profile)
	} else if info.ServerPort > 0 {
		fmt.Printf("● running  cdp=%d  server=%d  pid=%d\n", info.Port, info.ServerPort, info.PID)
		fmt.Printf("  profile: %s\n", info.Profile)
	} else {
		fmt.Printf("● running  cdp=%d  pid=%d\n", info.Port, info.PID)
		fmt.Printf("  profile: %s\n", info.Profile)
	}

	// Enumerate CONTENT tabs (the extension side panel is excluded) so an agent
	// can see exactly which tab IDs to pass via --tab. Page-affecting commands
	// require --tab whenever more than one is open.
	tabs, listErr := browser.ListTabs(context.Background(), addr)
	if listErr != nil || len(tabs) == 0 {
		fmt.Println("  tabs: (none)")
		return nil
	}
	fmt.Printf("  tabs (%d):\n", len(tabs))
	for _, t := range tabs {
		marker := "  "
		if tabID != "" && t.TargetID == tabID {
			marker = "→ "
		}
		url := t.URL
		if len(url) > 70 {
			url = url[:67] + "..."
		}
		fmt.Printf("  %s--tab %s  %s\n", marker, t.TargetID, url)
	}
	if len(tabs) > 1 {
		fmt.Println("  multiple tabs open — pass --tab <ID> on page commands to avoid crosstalk.")
	}
	return nil
}

// ── navigate / eval ───────────────────────────────────────────────────────────

// resolveSightmapDir extracts the --sightmap-dir flag value from args if
// present (defaulting to ".sightmap"), returning it and the remaining args. It
// keys session-file lookup so concurrent sessions for different corpora stay
// isolated.
func resolveSightmapDir(args []string) (dir string, rest []string) {
	for i, a := range args {
		if a == "--sightmap-dir" && i+1 < len(args) {
			return args[i+1], append(args[:i:i], args[i+2:]...)
		}
	}
	return ".sightmap", args
}

// resolveAddr extracts the --addr flag value from args if present, returning the
// address and the remaining args. When --addr is absent it resolves the CDP
// address via resolveCDPAddr, which warns on stderr when it has to fall back to
// the default CDP port because no usable session file exists for the corpus at
// sightmapDir — so navigate/eval surface a missing session file rather than
// silently attaching to a foreign session on the default port.
func resolveAddr(args []string, sightmapDir string) (addr string, rest []string) {
	for i, a := range args {
		if a == "--addr" && i+1 < len(args) {
			return args[i+1], append(args[:i:i], args[i+2:]...)
		}
	}
	return resolveCDPAddr("", sightmapDir), args
}

// resolveTab extracts the --tab flag value from args, returning the tabID and
// remaining args. Returns ("", args) if --tab is absent.
func resolveTab(args []string) (tabID string, rest []string) {
	for i, a := range args {
		if a == "--tab" && i+1 < len(args) {
			return args[i+1], append(args[:i:i], args[i+2:]...)
		}
	}
	return "", args
}

// resolveTimeoutMs extracts the --timeout-ms flag (in milliseconds) from args,
// returning the duration and the remaining args; absent or unparseable falls
// back to def. It mirrors the other resolve* helpers so `browser eval` can take
// the flag WITHOUT a FlagSet, whose parser would choke on a script positional
// that itself contains flag-like tokens. Raising it is the right lever when an
// awaited action (e.g. an execActions list with waitFor steps) runs past the 30s
// default — preferable to decoupling into fire-and-forget + heap-polling, which
// is only needed for genuinely open-ended or progress-observed work.
func resolveTimeoutMs(args []string, def time.Duration) (timeout time.Duration, rest []string) {
	for i, a := range args {
		if a == "--timeout-ms" && i+1 < len(args) {
			if ms, err := strconv.Atoi(args[i+1]); err == nil && ms > 0 {
				return time.Duration(ms) * time.Millisecond, append(args[:i:i], args[i+2:]...)
			}
		}
	}
	return def, args
}

func dial(addr string) (*browser.CDPConn, error) {
	ctx := context.Background()
	conn, err := browser.DialCDP(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to Chrome at %s\n"+
			"Start a session first:\n"+
			"  sightmap browser start\n"+
			"  sightmap browser start --url https://...\n", addr)
	}
	return conn, nil
}

// crashUnresponsiveHint is appended when a tab is diagnosed unresponsive.
const crashUnresponsiveHint = "\n  the tab is UNRESPONSIVE — a trivial follow-up probe also timed out, so the " +
	"renderer has likely CRASHED (e.g. RESULT_CODE_KILLED_BAD_MESSAGE from a bad Mojo message) " +
	"or its main thread is wedged. Browser-level CDP still answers; the page does not. " +
	"Recover: reload it ('browser navigate <url>') or restart ('browser stop' then 'browser start')."

// crashAnnotated turns an opaque CDP deadline into an actionable renderer-crash /
// wedge diagnosis. A killed renderer leaves browser-level CDP answering while
// Runtime.evaluate / Page.captureScreenshot on that tab hang to their deadline,
// so the bare error is an indistinguishable "context deadline exceeded". On a
// deadline we RE-PROBE the same tab with a trivial, short eval: if that also
// times out (or a fresh connection can't reach a live content tab at all), the
// tab is unresponsive rather than merely slow, and we say so. A probe that
// answers means the original op was genuinely slow, so the error passes through
// unchanged — as do non-deadline errors. This measures the symptom directly and
// needs no CDP crash-event plumbing (Target.targetCrashed is unreliable: it
// requires auto-attach and does not fire for every renderer-kill path).
func crashAnnotated(addr, tabID string, err error) error {
	if err == nil || !isDeadlineErr(err) {
		return err
	}
	conn, derr := browser.Connect(addr, tabID)
	if derr != nil {
		// A fresh connection finds no live content tab — gone or crashed hard.
		return fmt.Errorf("%w%s", err, crashUnresponsiveHint)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, perr := browser.EvalJSON(ctx, conn, "1"); perr != nil && isDeadlineErr(perr) {
		return fmt.Errorf("%w%s", err, crashUnresponsiveHint)
	}
	return err
}

// isDeadlineErr reports whether err is (or wraps) a context deadline — the shape
// a CDP call takes when the renderer never answers.
func isDeadlineErr(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "context deadline exceeded")
}

func runNavigate(args []string) error {
	settle, args := takeSettle(args)
	loadTimeout, args := resolveTimeoutMs(args, browser.NavLoadTimeout)
	sightmapDir, args := resolveSightmapDir(args)
	addr, args := resolveAddr(args, sightmapDir)
	tabID, args := resolveTab(args)
	if len(args) == 0 {
		return fmt.Errorf("usage: browser navigate <url> [--timeout-ms N]")
	}
	url := args[0]

	conn, err := browser.Connect(addr, tabID)
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx := context.Background()
	loaded, err := browser.NavigateAndWaitLoad(ctx, conn, url, loadTimeout)
	if err != nil {
		return err
	}
	if !loaded {
		fmt.Fprintf(os.Stderr, "navigate: the page's load event did not fire within %s; going on with the page as parsed (some of its resources are still loading)\n", loadTimeout)
	}
	// The URL right after load reflects server-side (HTTP) redirects — e.g. HD
	// silently redirects some category URLs, and a caller needs to know where it
	// actually landed.
	finalURL, _ := browser.GetURL(ctx, conn)
	// A client-side (SPA) redirect fires AFTER the load event (an auth guard
	// bouncing /login → /, or / → /last-workspace). GetURL alone misses it, so
	// watch for a follow-up navigation until the app has shown its first screen:
	// with a corpus, until the page shows a component the corpus knows and then
	// goes quiet (a redirect happens while the app boots, so once it has rendered
	// and settled none is coming). Without a corpus match, the old fixed 2 s.
	// The fixed wait was most of every navigate's time on a fast app, and too
	// short for a slow one (an app that boots in 2.5 s was reported early).
	//
	// The watch never ends before redirectFloor after load, however soon the page
	// goes quiet: a redirect from a short timer (an auth bounce deferred a tick, a
	// brief interstitial) fires after the app first renders.
	shown := make(chan struct{})
	var quiet browser.SettleResult // written before shown closes
	floor := time.After(redirectFloor)
	go func() {
		// A page the corpus doesn't recognise within 2 s (another site, an error
		// page) gets the old fixed 2 s watch, no longer.
		if awaitRecognised(ctx, conn, sightmapDir, 2*time.Second) {
			quiet, _ = browser.WaitSettled(ctx, conn, settleQuiet, settleMax)
		}
		<-floor
		close(shown)
	}()
	clientURL, moved := browser.AwaitNavigationUntil(ctx, conn, settleMax, shownOr(shown, 2*time.Second, sightmapDir))
	// One settle at a time per document: WaitSettled's shadow-root hook is a
	// single page global, so a second wait started while this one runs would
	// take the hook from it. Let it finish (it is bounded by settleMax, and on a
	// redirected page it ends as soon as the new route goes quiet) before any
	// settle below.
	<-shown
	if moved && clientURL != "" {
		finalURL = clientURL
	}
	if finalURL != "" && finalURL != url {
		fmt.Fprintf(os.Stderr, "navigated to %s\n  (redirected to %s)\n", url, finalURL)
	} else {
		fmt.Fprintf(os.Stderr, "navigated to %s\n", url)
	}
	// The watch ended because the page showed and went quiet with no redirect:
	// that is the settle --settle asks for, so don't wait for a second one.
	if settle && !moved && quiet.Quiet {
		fmt.Fprintf(os.Stderr, "settled in %dms\n", quiet.Elapsed.Milliseconds())
		return nil
	}
	return settleAfter(ctx, conn, settle)
}

// runHistory is `back` and `forward`: one step through the tab's session
// history, waiting for the page to arrive, as navigate waits for load. It fails
// when there is no entry that way, so a script that expects to go back says it
// could not.
func runHistory(name string, delta int, args []string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir")
	settle := addSettleFlag(fs)
	rest, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	if len(rest) > 0 {
		return fmt.Errorf("usage: browser %s [--settle]  (one step through the tab's history)", name)
	}
	conn, err := browser.Connect(resolveCDPAddr(*addrFlag, *sightmapDirFlag), *tabFlag)
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	from, _ := browser.GetURL(ctx, conn)
	if err := armSettle(ctx, conn, *settle); err != nil {
		return err
	}
	to, err := browser.HistoryGo(ctx, conn, delta)
	if errors.Is(err, browser.ErrNoHistoryEntry) {
		side := "after"
		if delta < 0 {
			side = "before"
		}
		return fmt.Errorf("%s: nothing to go %s to (the history has no entry %s %s)", name, name, side, from)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "went %s to %s\n", name, to)
	return settleAfter(ctx, conn, *settle)
}

// awaitRecognised polls until the corpus at sightmapDir matches at least one
// component on the page, or max passes. It reports whether it did. A missing or
// empty corpus never matches.
func awaitRecognised(ctx context.Context, conn *browser.CDPConn, sightmapDir string, max time.Duration) bool {
	deadline := time.Now().Add(max)
	for time.Now().Before(deadline) {
		if _, matches, _, err := extractMatchedComponents(ctx, conn, sightmapDir); err == nil && len(matches) > 0 {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(100 * time.Millisecond):
		}
	}
	return false
}

// shownOr is the channel that ends navigate's redirect watch: shown when the
// corpus has components to recognise the page by, otherwise a plain timer of
// fallback (the behaviour before the corpus was consulted).
func shownOr(shown chan struct{}, fallback time.Duration, sightmapDir string) <-chan struct{} {
	if c, err := sightmap.Load(sightmapDir); err == nil && (len(c.GlobalComponents) > 0 || len(c.Views) > 0) {
		return shown
	}
	t := make(chan struct{})
	time.AfterFunc(fallback, func() { close(t) })
	return t
}

// evalTimeout bounds a single `browser eval`, so an awaited promise that never
// settles fails cleanly instead of hanging the CLI.
const evalTimeout = 30 * time.Second

// runFront foregrounds the target tab. A detached/backgrounded tab is throttled
// to visibilityState "hidden", where Chrome starves requestAnimationFrame; any
// frame-dependent interaction (scrollIntoView, coordinate hit-testing, a
// widget's own open/commit animation) then degrades. Bringing it to front
// restores a live frame clock — the general fix for that class of flake.
func runFront(args []string) error {
	sightmapDir, args := resolveSightmapDir(args)
	addr, args := resolveAddr(args, sightmapDir)
	tabID, _ := resolveTab(args)

	conn, err := browser.Connect(addr, tabID)
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := browser.BringToFront(ctx, conn); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "brought tab to front")
	return nil
}

func runEval(args []string) error {
	sightmapDir, args := resolveSightmapDir(args)
	addr, args := resolveAddr(args, sightmapDir)
	tabID, args := resolveTab(args)
	timeout, args := resolveTimeoutMs(args, evalTimeout)
	if len(args) == 0 {
		return fmt.Errorf("usage: browser eval [--timeout-ms N] <script>")
	}
	script := args[0]

	conn, err := browser.Connect(addr, tabID)
	if err != nil {
		return err
	}
	defer conn.Close()

	// EvalJSON awaits a returned Promise; bound it so a never-settling promise
	// can't hang the CLI indefinitely. Default 30s; --timeout-ms raises it for a
	// long awaited action (an execActions list whose waitFor steps run past 30s).
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result, err := browser.EvalJSON(ctx, conn, script)
	if err != nil {
		return crashAnnotated(addr, tabID, err)
	}

	// Pretty-print if valid JSON object/array, otherwise raw.
	var v interface{}
	if jsonErr := json.Unmarshal(result, &v); jsonErr == nil {
		out, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(out))
	} else {
		fmt.Println(string(result))
	}
	if hint := evalHint(script); hint != "" {
		fmt.Fprintln(os.Stderr, hint)
	}
	return nil
}

// evalHint names the verb that does what script does, when it reads component
// state or waits: agents learn the CLI from its output (a delegated subagent
// may never read the skill), so the hint goes where they look. One line on
// stderr; stdout keeps only the result.
func evalHint(script string) string {
	switch {
	case evalReadsStyle.MatchString(script):
		return "hint: `browser get QUERY --props style:color,style:font-weight` reads computed style, and `browser expect QUERY --prop style:color=red` waits for it; colours compare as rgb however they are written"
	case evalReadsStorage.MatchString(script):
		return "hint: `browser storage get KEY[.json.path] [--session]` reads web storage and `browser expect --storage KEY=VALUE` (or --storage-absent KEY) waits for it"
	case evalWaits.MatchString(script):
		return "hint: to wait for a result use `browser expect QUERY --prop k=v` (or --text, --count, --gone, --url); to let the page finish reacting, add --settle to the action"
	case evalReadsComponent.MatchString(script):
		return "hint: `browser get 'Name[prop=v]' [--props a,b]` reads a component's corpus properties and text without eval; a value it lacks is a property to add to the corpus"
	case evalDrivesUI.MatchString(script):
		return "hint: `browser click QUERY`, `browser keys k1 k2 [--type TEXT]` send real input; synthetic events from eval are untrusted and can miss handlers"
	}
	return ""
}

var (
	evalReadsStyle     = regexp.MustCompile(`getComputedStyle`)
	evalReadsStorage   = regexp.MustCompile(`(local|session)Storage`)
	evalWaits          = regexp.MustCompile(`setTimeout|setInterval|new Promise|requestAnimationFrame`)
	evalReadsComponent = regexp.MustCompile(`data-component[\s\S]*(getAttribute|dataset|innerText|textContent|\.length)|(getAttribute|dataset|innerText|textContent)[\s\S]*data-component`)
	evalDrivesUI       = regexp.MustCompile(`\.click\(\)|dispatchEvent\(|new (Keyboard|Mouse|Pointer)Event`)
)
