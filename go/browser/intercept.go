package browser

// Request interception: a test driver makes a request fail, slow down or answer
// with a canned response, with no hook in the app. The rules live on the
// Collector, the session-lifetime CDP owner, so they outlast the per-command
// connections and survive navigation and new tabs, as persistent scripts do.
//
// How it works. While at least one rule exists, every tab runs CDP Fetch with a
// catch-all request-stage pattern, which pauses every request until it is
// released. The paused-request handler (onRequestPaused) decides at once: no
// rule matches, so the request continues; a rule matches, so a goroutine delays,
// fulfills or fails it. With no rules left, Fetch is switched off and the
// requests never pause at all.
//
// Two locks, never nested. interceptTable.mu guards the rule table and is held
// only for table reads and writes. fetchMu serialises enabling and disabling Fetch and IS
// held across CDP calls. The paused-request handler runs on the connection's read
// loop, which is also what delivers a CDP command's response, so it may take
// the table lock but must never wait for fetchMu or make a CDP call itself.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sightmap/sightmap/go/sightmap"
)

// interceptCDPTimeout bounds each CDP call that releases a paused request, so a
// wedged connection cannot hold a request forever.
const interceptCDPTimeout = 10 * time.Second

// InterceptSpec is what a caller asks for. Exactly one of Request (a corpus
// request name) and URL (a route glob) names the traffic; Method narrows URL
// only, since a named request already carries its own method.
//
// The effect is the combination of the rest: Abort fails the request at the
// network level; Status and/or Body answer it without reaching the server; a
// DelayMs alone passes the real request through late. Delay composes with an
// answer (late stub). Times limits the rule to the next N matches (0: no limit).
// Skip lets the first N matches through untouched; Times then counts from the
// match after them.
type InterceptSpec struct {
	Request     string  `json:"request,omitempty"`
	URL         string  `json:"url,omitempty"`
	Method      string  `json:"method,omitempty"`
	Status      int     `json:"status,omitempty"`
	Body        *string `json:"body,omitempty"` // nil: none given (a status alone gets a JSON error body)
	ContentType string  `json:"contentType,omitempty"`
	DelayMs     int     `json:"delayMs,omitempty"`
	Times       int     `json:"times,omitempty"`
	Skip        int     `json:"skip,omitempty"`
	Abort       bool    `json:"abort,omitempty"`
}

// InterceptRule is one registered rule: its resolved effect and, as a snapshot
// from Intercepts, how much of it is left.
type InterceptRule struct {
	ID     string   `json:"id"`
	Target string   `json:"target"` // the corpus name, or the route glob
	Routes []string `json:"routes"` // what it matches, as "METHOD route"

	Status      int    `json:"status,omitempty"` // 0: the real server answers
	Body        string `json:"body,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	DelayMs     int    `json:"delayMs,omitempty"`
	Abort       bool   `json:"abort,omitempty"`
	Times       int    `json:"times,omitempty"`    // as requested; 0: no limit
	Left        int    `json:"left,omitempty"`     // matches remaining when Times > 0
	Skip        int    `json:"skip,omitempty"`     // matches to let through first, as requested
	SkipLeft    int    `json:"skipLeft,omitempty"` // of those, how many are still to come
	Hits        int    `json:"hits"`               // matches acted on so far (skipped ones are not hits)

	defs []sightmap.RequestDef
	// done is closed when the rule is cleared, cutting short the delay of
	// requests it is still holding. A rule that is merely spent leaves it open:
	// its last request keeps its delay.
	done chan struct{}
	// inflight counts requests the rule took that have not been released yet.
	// Guarded by interceptTable.mu.
	inflight int
}

// NewInterceptRule validates spec and resolves what it names against corpus (nil
// is fine for a URL rule). The returned rule has no ID yet; AddIntercept assigns
// one. A named request is resolved through RequestDef matching, the same route
// and method rule the network log's classification uses, so the rule fires on
// exactly the traffic the log shows under that name.
func NewInterceptRule(corpus *sightmap.Corpus, spec InterceptSpec) (*InterceptRule, error) {
	r := &InterceptRule{
		Status: spec.Status, ContentType: spec.ContentType,
		DelayMs: spec.DelayMs, Abort: spec.Abort, Times: spec.Times, Left: spec.Times,
		Skip: spec.Skip, SkipLeft: spec.Skip,
		done: make(chan struct{}),
	}
	if spec.Body != nil {
		r.Body = *spec.Body
	}

	switch {
	case spec.Request != "" && spec.URL != "":
		return nil, fmt.Errorf("name a request or give --url, not both")
	case spec.Request != "":
		if spec.Method != "" {
			return nil, fmt.Errorf("--method only goes with --url: request %q already has its own method", spec.Request)
		}
		if corpus == nil {
			return nil, fmt.Errorf("no corpus loaded to look %q up in: use --url GLOB to name a route directly", spec.Request)
		}
		defs := corpus.RequestsByName(spec.Request)
		if len(defs) == 0 {
			return nil, fmt.Errorf("no request named %q in the corpus%s", spec.Request, knownRequests(corpus))
		}
		r.Target, r.defs = spec.Request, defs
	case spec.URL != "":
		if strings.Contains(spec.URL, "://") {
			return nil, fmt.Errorf("--url takes a route glob such as /api/todos/* (matched against the request's path), not a full URL: %q", spec.URL)
		}
		r.Target = spec.URL
		r.defs = []sightmap.RequestDef{{Route: spec.URL, Method: strings.ToUpper(spec.Method)}}
	default:
		return nil, fmt.Errorf("name a corpus request, or give --url GLOB")
	}
	for _, d := range r.defs {
		if err := sightmap.RouteError(d.Route); err != nil {
			return nil, fmt.Errorf("route %q: %v", d.Route, err)
		}
		r.Routes = append(r.Routes, strings.TrimSpace(d.Method+" "+d.Route))
	}

	if err := r.normalize(spec.Body != nil); err != nil {
		return nil, err
	}
	return r, nil
}

// normalize checks the effect and fills in the answer a bare --status or --body
// implies.
func (r *InterceptRule) normalize(hasBody bool) error {
	switch {
	case r.Times < 0:
		return fmt.Errorf("--times must be 0 (no limit) or more, got %d", r.Times)
	case r.Skip < 0:
		return fmt.Errorf("--skip must be 0 or more, got %d", r.Skip)
	case r.DelayMs < 0:
		return fmt.Errorf("--delay must be 0 or more milliseconds, got %d", r.DelayMs)
	case r.Status != 0 && (r.Status < 200 || r.Status > 599):
		return fmt.Errorf("--status must be 200 to 599, got %d", r.Status)
	case r.Abort && (r.Status != 0 || hasBody):
		return fmt.Errorf("--abort fails the request at the network level, so it has no status or body to give")
	case !r.Abort && r.Status == 0 && !hasBody && r.DelayMs == 0:
		return fmt.Errorf("nothing to do: pass --status, --body, --delay or --abort")
	case !hasBody && r.ContentType != "":
		return fmt.Errorf("--content-type describes a body: pass --body or --body-file with it")
	case strings.ContainsAny(r.ContentType, "\r\n\x00"):
		return fmt.Errorf("--content-type must be a single header line, got %q", r.ContentType)
	}
	if hasBody && r.Status == 0 {
		r.Status = http.StatusOK
	}
	if r.Status != 0 && !hasBody && bodyAllowed(r.Status) {
		// An empty body would break a page that parses every answer as JSON; an
		// error object gives it something to read.
		msg, _ := json.Marshal(map[string]string{"error": statusPhrase(r.Status)})
		r.Body = string(msg)
	}
	if r.Body != "" && r.ContentType == "" {
		if !json.Valid([]byte(r.Body)) {
			return fmt.Errorf("--body is not valid JSON: pass --content-type to send it as another type")
		}
		r.ContentType = "application/json"
	}
	return nil
}

// bodyAllowed reports whether a response with this status may carry a body.
func bodyAllowed(status int) bool { return status != 204 && status != 205 && status != 304 }

// knownRequests lists the corpus's request names for an error message.
func knownRequests(c *sightmap.Corpus) string {
	var names []string
	add := func(defs []sightmap.RequestDef) {
		for _, d := range defs {
			if d.Name != "" && !slices.Contains(names, d.Name) {
				names = append(names, d.Name)
			}
		}
	}
	add(c.Requests)
	for i := range c.Views {
		add(c.Views[i].Requests)
	}
	if len(names) == 0 {
		return " (the corpus declares no requests)"
	}
	slices.Sort(names)
	return " (known: " + strings.Join(names, ", ") + ")"
}

// matches reports whether the rule names the observed request.
func (r *InterceptRule) matches(url, method string) bool {
	for _, d := range r.defs {
		if d.Matches(url, method) {
			return true
		}
	}
	return false
}

// interceptTable is the ordered rule list. A later rule takes precedence over an
// earlier one for the same request, as route handlers do in Playwright or MSW, so
// a check can layer a fault over a standing one and clear it again.
type interceptTable struct {
	mu    sync.Mutex
	rules []*InterceptRule
	// spent are rules whose count ran out while requests they took are still
	// waiting out a delay. They never match again, but clearing still reaches
	// them, so a clear cuts those delays short.
	spent []*InterceptRule
	seq   int
}

func (t *interceptTable) add(r *InterceptRule) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seq++
	r.ID = fmt.Sprintf("icpt-%d", t.seq)
	t.rules = append(t.rules, r)
}

// take finds the rule that acts on a request and counts the match: the newest
// rule that names it. A rule whose count runs out is dropped here, under the
// lock, so two concurrent requests cannot both take the last match.
//
// A rule that still has matches to skip lets this one go through as if it did
// not name it: the skip is used up, but the match is neither a hit nor in
// flight, and an older rule for the same request may still take it.
func (t *interceptTable) take(url, method string) (InterceptRule, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.rules) - 1; i >= 0; i-- {
		r := t.rules[i]
		if !r.matches(url, method) {
			continue
		}
		if r.SkipLeft > 0 {
			r.SkipLeft--
			continue
		}
		r.Hits++
		r.inflight++
		got := *r
		if r.Times > 0 {
			r.Left--
			got.Left = r.Left
			if r.Left == 0 {
				t.rules = slices.Delete(t.rules, i, i+1)
				t.spent = append(t.spent, r)
			}
		}
		return got, true
	}
	return InterceptRule{}, false
}

// settle records that a request the rule took has been released, and forgets a
// spent rule once none of its requests are left.
func (t *interceptTable) settle(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, r := range t.rules {
		if r.ID == id {
			r.inflight--
			return
		}
	}
	for i, r := range t.spent {
		if r.ID == id {
			if r.inflight--; r.inflight <= 0 {
				t.spent = slices.Delete(t.spent, i, i+1)
			}
			return
		}
	}
}

// remove drops the rule with this ID, or every rule for "", and reports how many
// went. Clearing a rule releases the requests it is delaying, including those of
// a rule whose count already ran out.
func (t *interceptTable) remove(id string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	drop := func(rules []*InterceptRule) []*InterceptRule {
		keep := rules[:0]
		for _, r := range rules {
			if id == "" || r.ID == id {
				close(r.done)
				n++
				continue
			}
			keep = append(keep, r)
		}
		clear(rules[len(keep):])
		return keep
	}
	t.rules = drop(t.rules)
	t.spent = drop(t.spent)
	return n
}

func (t *interceptTable) list() []InterceptRule {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]InterceptRule, len(t.rules))
	for i, r := range t.rules {
		out[i] = *r
	}
	return out
}

func (t *interceptTable) empty() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.rules) == 0
}

// interceptState is the collector's interception bookkeeping.
type interceptState struct {
	table interceptTable

	// fetchMu serialises reconcileFetch; fetchOn records the tab connections
	// whose Fetch is on. It is keyed by connection, not tab id: a tab whose
	// connection closed is reattached under the same id (see detachTabs), and the
	// new connection starts with Fetch off. See the lock note at the top of the
	// file.
	fetchMu sync.Mutex
	fetchOn map[*CDPConn]bool

	// held counts paused requests not yet released. Fetch stays on while any is
	// held, because switching it off releases every paused request at once: a
	// spent rule's last request would lose its delay.
	held atomic.Int32
}

// AddIntercept registers rule (from NewInterceptRule) and switches interception
// on in every tab, returning the rule's ID. It applies to requests made after it
// returns, in every tab open at that moment: a tab the collector had not yet
// attached to is attached first, so a rule added right after a start or a new
// tab is not missed by that tab's first requests.
func (c *Collector) AddIntercept(ctx context.Context, rule *InterceptRule) (string, error) {
	c.icpt.table.add(rule)
	err := c.SyncTabs(ctx)
	if rerr := c.reconcileFetch(ctx); err == nil {
		err = rerr
	}
	if err != nil {
		// Not fatal: the tab poll retries every two seconds. But say so, since a
		// rule that is not live yet looks exactly like one that does nothing.
		return rule.ID, fmt.Errorf("rule %s added, but interception is not on in every tab yet: %w", rule.ID, err)
	}
	return rule.ID, nil
}

// ClearIntercepts removes the rule with this ID, or every rule for "", releases
// the requests it was delaying, and switches interception off once no rule is
// left. It reports how many rules went.
func (c *Collector) ClearIntercepts(ctx context.Context, id string) (int, error) {
	n := c.icpt.table.remove(id)
	return n, c.reconcileFetch(ctx)
}

// Intercepts returns a snapshot of the rules, oldest first.
func (c *Collector) Intercepts() []InterceptRule { return c.icpt.table.list() }

// reconcileFetch makes each tab's Fetch state follow the rule table: on while a
// rule exists or a request is held, off otherwise. It is the one place that
// touches Fetch.enable and Fetch.disable, called on add, clear, the release of
// the last held request, a new tab and every tab poll, so a tab that was
// mid-navigation when a rule was added catches up.
func (c *Collector) reconcileFetch(ctx context.Context) error {
	c.icpt.fetchMu.Lock()
	defer c.icpt.fetchMu.Unlock()

	want := !c.icpt.table.empty() || c.icpt.held.Load() > 0
	conns := c.tabConns()
	if c.icpt.fetchOn == nil {
		c.icpt.fetchOn = map[*CDPConn]bool{}
	}
	live := make(map[*CDPConn]bool, len(conns))
	for _, conn := range conns {
		live[conn] = true
	}
	for conn := range c.icpt.fetchOn {
		if !live[conn] {
			delete(c.icpt.fetchOn, conn) // the tab or its connection is gone
		}
	}
	var firstErr error
	for id, conn := range conns {
		if c.icpt.fetchOn[conn] == want {
			continue
		}
		method, params := "Fetch.disable", map[string]any(nil)
		if want {
			method = "Fetch.enable"
			params = map[string]any{"patterns": []map[string]any{{"urlPattern": "*", "requestStage": "Request"}}}
		}
		callCtx, cancel := context.WithTimeout(ctx, interceptCDPTimeout)
		_, err := conn.call(callCtx, method, params)
		cancel()
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("tab %s: %w", id, err)
			}
			continue
		}
		if want {
			c.icpt.fetchOn[conn] = true
		} else {
			delete(c.icpt.fetchOn, conn)
		}
	}
	return firstErr
}

// pausedRequest is the part of CDP's Fetch.requestPaused event interception
// reads.
type pausedRequest struct {
	RequestID string `json:"requestId"` // the Fetch id the release commands take
	NetworkID string `json:"networkId"` // the id the network log knows it by
	Request   struct {
		URL     string            `json:"url"`
		Method  string            `json:"method"`
		Headers map[string]string `json:"headers"`
	} `json:"request"`
	// A request-stage pause carries neither of these. If one appears anyway, the
	// request is already answered and only needs letting through.
	ResponseStatusCode  *int   `json:"responseStatusCode"`
	ResponseErrorReason string `json:"responseErrorReason"`
}

// onRequestPaused handles one Fetch.requestPaused event. It runs on the
// connection's read loop (see the lock note at the top of the file): it parses,
// matches against the rule table and hands the request to a goroutine, which
// makes the CDP call that releases it. Every path ends in a release.
func (c *Collector) onRequestPaused(ctx context.Context, conn *CDPConn, raw json.RawMessage) {
	var ev pausedRequest
	if json.Unmarshal(raw, &ev) != nil || ev.RequestID == "" {
		return // no id, nothing to release
	}
	// Held from here to the release, before the table lookup: a rule that this
	// request spends leaves the table at once, and with nothing counted as held a
	// concurrent reconcile could switch Fetch off under a request still waiting to
	// be answered, which Chrome then lets through untouched.
	c.icpt.held.Add(1)
	rule, ok := InterceptRule{}, false
	if ev.ResponseStatusCode == nil && ev.ResponseErrorReason == "" &&
		!isPreflight(ev) && !c.isOwnRequest(ev.Request.URL) {
		rule, ok = c.icpt.table.take(ev.Request.URL, ev.Request.Method)
	}
	if !ok {
		go func() {
			defer c.unhold(ctx)
			c.release(ctx, conn, "Fetch.continueRequest", map[string]any{"requestId": ev.RequestID})
		}()
		return
	}
	note := ""
	if rule.Abort {
		note = "aborted by intercept"
	}
	c.markIntercepted(ev.NetworkID, note)
	go c.answer(ctx, conn, ev, rule)
}

// unhold ends one request's hold (see onRequestPaused). The last one out of a
// table with no rules switches Fetch off.
func (c *Collector) unhold(ctx context.Context) {
	if c.icpt.held.Add(-1) == 0 && c.icpt.table.empty() {
		_ = c.reconcileFetch(ctx)
	}
}

// isPreflight reports whether the request is a CORS preflight. Those are the
// browser's own, never the page's, and a rule for the call they precede must not
// eat them.
func isPreflight(ev pausedRequest) bool {
	if ev.Request.Method != http.MethodOptions {
		return false
	}
	for k := range ev.Request.Headers {
		if strings.EqualFold(k, "Access-Control-Request-Method") {
			return true
		}
	}
	return false
}

// answer carries out a matched rule on one paused request.
func (c *Collector) answer(ctx context.Context, conn *CDPConn, ev pausedRequest, rule InterceptRule) {
	defer c.unhold(ctx)
	defer c.icpt.table.settle(rule.ID)
	if rule.DelayMs > 0 {
		t := time.NewTimer(time.Duration(rule.DelayMs) * time.Millisecond)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return
		case <-rule.done:
			// Cleared while held: let the real request through now.
			t.Stop()
			c.release(ctx, conn, "Fetch.continueRequest", map[string]any{"requestId": ev.RequestID})
			return
		}
	}
	var err error
	switch {
	case rule.Abort:
		err = c.release(ctx, conn, "Fetch.failRequest", map[string]any{"requestId": ev.RequestID, "errorReason": "Failed"})
	case rule.Status != 0:
		code, headers, body := rule.fulfillment(ev.Request.Headers)
		err = c.release(ctx, conn, "Fetch.fulfillRequest", map[string]any{
			"requestId":       ev.RequestID,
			"responseCode":    code,
			"responsePhrase":  statusPhrase(code),
			"responseHeaders": headers,
			"body":            base64.StdEncoding.EncodeToString(body),
		})
	default:
		err = c.release(ctx, conn, "Fetch.continueRequest", map[string]any{"requestId": ev.RequestID})
	}
	if err != nil && (rule.Abort || rule.Status != 0) {
		// The browser refused the answer. A request left paused hangs for as long
		// as the rule exists, so let the real one through instead.
		fmt.Fprintf(os.Stderr, "[intercept] rule %s: %v; letting the request through\n", rule.ID, err)
		_ = c.release(ctx, conn, "Fetch.continueRequest", map[string]any{"requestId": ev.RequestID})
	}
}

// statusPhrase is the reason phrase for a stubbed response. Chromium rejects an
// empty one, and http.StatusText has none for codes such as 499.
func statusPhrase(code int) string {
	if p := http.StatusText(code); p != "" {
		return p
	}
	return "Intercepted"
}

// release sends the CDP command that frees a paused request and returns its
// error. A caller with a fallback uses it; otherwise it is not recoverable (the
// request is gone, or the connection is).
func (c *Collector) release(ctx context.Context, conn *CDPConn, method string, params map[string]any) error {
	callCtx, cancel := context.WithTimeout(ctx, interceptCDPTimeout)
	defer cancel()
	_, err := conn.call(callCtx, method, params)
	return err
}

type headerEntry struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// fulfillment builds the response a stub rule gives: its status, headers and
// body. A request that carried an Origin gets it echoed in CORS headers, since a
// cross-origin page would otherwise see a blocked response, not the stub's
// status. reqHeaders are the paused request's.
func (r InterceptRule) fulfillment(reqHeaders map[string]string) (code int, headers []headerEntry, body []byte) {
	headers = []headerEntry{
		{"Cache-Control", "no-store"},
		{"X-Sightmap-Intercepted", r.ID},
	}
	if r.Body != "" {
		headers = append(headers, headerEntry{"Content-Type", r.ContentType})
	}
	for k, v := range reqHeaders {
		if strings.EqualFold(k, "Origin") && v != "" {
			headers = append(headers,
				headerEntry{"Access-Control-Allow-Origin", v},
				headerEntry{"Access-Control-Allow-Credentials", "true"},
				headerEntry{"Vary", "Origin"})
			break
		}
	}
	return r.Status, headers, []byte(r.Body)
}

// markIntercepted flags the network-log record for networkID as intercepted. The
// Network event that creates the record and this Fetch event come from separate
// subscriptions, so the record may not exist yet; the mark then waits in
// pendingMarks for addNetwork. note, when set, becomes the status text of a
// request that never gets a response (an abort).
func (c *Collector) markIntercepted(networkID, note string) {
	if networkID == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if static, i, ok := c.recordByReqID(networkID); ok {
		r := c.record(static, i)
		r.Intercepted = true
		if note != "" {
			r.StatusText = note
		}
		return
	}
	// Bounded: a mark for a request the log never records (the tool's own
	// traffic) would otherwise sit here for good.
	if len(c.pendingMarks) >= 1000 {
		clear(c.pendingMarks)
	}
	if c.pendingMarks == nil {
		c.pendingMarks = map[string]string{}
	}
	c.pendingMarks[networkID] = note
}
