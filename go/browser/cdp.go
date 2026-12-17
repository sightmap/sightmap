package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gorilla/websocket"

	"github.com/sightmap/sightmap/go/extract"
	"github.com/sightmap/sightmap/go/probe"
)

// CDPConn is a connection to a Chrome remote debugging endpoint.
// It manages the WebSocket message loop and dispatches responses to callers.
type CDPConn struct {
	ws        *websocket.Conn
	writeMu   sync.Mutex // serialises ws writes
	nextID    atomic.Int64
	pendMu    sync.Mutex
	pending   map[int64]chan cdpResponse
	subMu     sync.RWMutex
	subs      map[string][]chan json.RawMessage
	handlers  map[string][]func(json.RawMessage) // see OnEvent; guarded by subMu
	closeOnce sync.Once
	done      chan struct{}

	// metricsMu guards metrics, the device metrics override this session set
	// through ResizeViewport (nil: none). Chrome drops a session's emulation
	// when it detaches, so it only lives as long as this connection, and a
	// full-page screenshot that pins the viewport re-applies it afterwards.
	metricsMu sync.Mutex
	metrics   map[string]interface{}

	// targetsMu guards the child-frame bookkeeping (see frames.go): the iframe
	// targets Chrome has attached to this connection as flattened sessions, and
	// the sessions whose own auto-attach is already on. Both live as long as the
	// connection, as Chrome's attachments do.
	targetsMu    sync.Mutex
	targets      []*attachedTarget
	autoAttached map[string]bool

	// human, when set (SetHuman), makes pointer, scroll and typing actions on
	// this connection human-like.
	human *Human
	// frameOpts is how this connection's page extractions treat child frames
	// (nil: the defaults). See SetFrameOptions.
	frameOpts *FrameOptions
}

// DialCDP connects to a Chrome remote debugging address (e.g. "localhost:7892")
// and returns a CDPConn ready to use. The first available "page" target is
// selected; call Close when done.
func DialCDP(ctx context.Context, addr string) (*CDPConn, error) {
	// Discover available targets.
	req, err := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/json/list", nil)
	if err != nil {
		return nil, fmt.Errorf("cdp: build targets request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cdp: get targets from %s: %w", addr, err)
	}
	defer resp.Body.Close()

	var targets []struct {
		Type    string `json:"type"`
		WSURL   string `json:"webSocketDebuggerUrl"`
		PageURL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return nil, fmt.Errorf("cdp: decode targets: %w", err)
	}

	// Prefer a real content page over internal surfaces (extension side panel,
	// DevTools), which CDP also reports as type=="page" — picking one of those by
	// default is the silent wrong-tab footgun. Fall back to any page
	// target only if no content tab exists.
	var wsURL, fallbackWS string
	for _, t := range targets {
		if t.Type != "page" {
			continue
		}
		if fallbackWS == "" {
			fallbackWS = t.WSURL
		}
		if IsContentTabURL(t.PageURL) {
			wsURL = t.WSURL
			break
		}
	}
	if wsURL == "" {
		wsURL = fallbackWS
	}
	if wsURL == "" {
		return nil, fmt.Errorf("cdp: no page target found at %s", addr)
	}

	dialer := websocket.Dialer{}
	ws, _, err := dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cdp: websocket dial %s: %w", wsURL, err)
	}

	conn := &CDPConn{
		ws:      ws,
		pending: make(map[int64]chan cdpResponse),
		subs:    make(map[string][]chan json.RawMessage),
		done:    make(chan struct{}),
	}
	go conn.readLoop()
	return conn, nil
}

// DefaultPage returns a Page backed by the CDPConn's connected target.
func (c *CDPConn) DefaultPage() (Page, error) {
	return &cdpPage{conn: c}, nil
}

// Close releases the WebSocket connection and drains pending requests.
func (c *CDPConn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		err = c.ws.Close()
	})
	return err
}

// isClosed reports whether the connection has ended: its read loop returned,
// because the peer closed the socket, the network dropped, or Close was called.
// A closed connection never delivers another event or answers a command.
func (c *CDPConn) isClosed() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// ---- CDP protocol internals -------------------------------------------------

type cdpRequest struct {
	ID     int64       `json:"id"`
	Method string      `json:"method"`
	Params interface{} `json:"params,omitempty"`
	// SessionID addresses a flattened child session (an out-of-process iframe)
	// instead of the connection's own target.
	SessionID string `json:"sessionId,omitempty"`
}

type cdpResponse struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *cdpError       `json:"error,omitempty"`
}

type cdpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *CDPConn) readLoop() {
	defer close(c.done)
	for {
		_, raw, err := c.ws.ReadMessage()
		if err != nil {
			return
		}

		// Unified peek: detect response (has "id") vs event (no "id", has "method").
		var peek struct {
			ID        *int64          `json:"id"`
			Method    string          `json:"method"`
			Params    json.RawMessage `json:"params"`
			Result    json.RawMessage `json:"result"`
			Error     *cdpError       `json:"error"`
			SessionID string          `json:"sessionId"`
		}
		if err := json.Unmarshal(raw, &peek); err != nil {
			continue
		}

		if peek.ID != nil {
			// CDP command response.
			id := *peek.ID
			resp := cdpResponse{ID: id, Result: peek.Result, Error: peek.Error}
			c.pendMu.Lock()
			ch := c.pending[id]
			delete(c.pending, id)
			c.pendMu.Unlock()
			if ch != nil {
				ch <- resp
			}
		} else if peek.Method != "" {
			// Target attach/detach is bookkeeping, applied here rather than through
			// a subscriber so a burst of iframes can never drop one.
			c.noteTargetEvent(peek.SessionID, peek.Method, peek.Params)
			// Subscribers know only the connection's own target: an event from a
			// child session is about another document and must not reach them.
			if peek.SessionID != "" {
				continue
			}
			// CDP event — fan out to subscribers.
			c.subMu.RLock()
			chs := c.subs[peek.Method]
			hs := c.handlers[peek.Method]
			c.subMu.RUnlock()
			for _, h := range hs {
				h(peek.Params)
			}
			for _, ch := range chs {
				select {
				case ch <- peek.Params:
				default: // slow consumer; drop
				}
			}
		}
	}
}

// Subscribe registers a buffered channel (cap=8) to receive CDP events
// for the given method name (e.g. "Page.loadEventFired").
// Slow consumers: events are dropped via non-blocking send.
// Call Unsubscribe when done to avoid leaks.
func (c *CDPConn) Subscribe(method string) <-chan json.RawMessage {
	ch := make(chan json.RawMessage, 8)
	c.subMu.Lock()
	c.subs[method] = append(c.subs[method], ch)
	c.subMu.Unlock()
	return ch
}

// OnEvent registers fn to run for every event of method, on the read loop, so no
// event is dropped however slow the consumer (a Subscribe channel drops events
// when full). Use it where a missed event is a fault: a paused request that is
// never released stalls its page. fn must return quickly and must not call this
// connection: a command's response is delivered by the same loop. Start a
// goroutine for anything slower.
func (c *CDPConn) OnEvent(method string, fn func(json.RawMessage)) {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	if c.handlers == nil {
		c.handlers = make(map[string][]func(json.RawMessage))
	}
	c.handlers[method] = append(c.handlers[method], fn)
}

// Unsubscribe removes ch from the subscribers for method.
func (c *CDPConn) Unsubscribe(method string, ch <-chan json.RawMessage) {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	old := c.subs[method]
	var newSubs []chan json.RawMessage
	for _, s := range old {
		if (<-chan json.RawMessage)(s) != ch {
			newSubs = append(newSubs, s)
		}
	}
	if len(newSubs) == 0 {
		delete(c.subs, method)
	} else {
		c.subs[method] = newSubs
	}
}

// EnableDomain sends the {domain}.enable CDP command
// (e.g. "Page" → sends {"method":"Page.enable"}).
func (c *CDPConn) EnableDomain(ctx context.Context, domain string) error {
	_, err := c.call(ctx, domain+".enable", map[string]interface{}{})
	return err
}

// call sends a CDP command and blocks until the response arrives or ctx is cancelled.
func (c *CDPConn) call(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	return c.callSession(ctx, "", method, params)
}

// callSession is call addressed to a child session ("" is the connection's own
// target).
func (c *CDPConn) callSession(ctx context.Context, session, method string, params interface{}) (json.RawMessage, error) {
	id := c.nextID.Add(1)
	ch := make(chan cdpResponse, 1)

	c.pendMu.Lock()
	c.pending[id] = ch
	c.pendMu.Unlock()

	req := cdpRequest{ID: id, Method: method, Params: params, SessionID: session}
	c.writeMu.Lock()
	err := c.ws.WriteJSON(req)
	c.writeMu.Unlock()
	if err != nil {
		c.pendMu.Lock()
		delete(c.pending, id)
		c.pendMu.Unlock()
		return nil, fmt.Errorf("cdp: write %s: %w", method, err)
	}

	select {
	case <-ctx.Done():
		c.pendMu.Lock()
		delete(c.pending, id)
		c.pendMu.Unlock()
		return nil, fmt.Errorf("cdp: %s: %w", method, ctx.Err())
	case <-c.done:
		return nil, fmt.Errorf("cdp: connection closed while waiting for %s", method)
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("cdp: %s error %d: %s", method, resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	}
}

// ---- cdpPage implements Page ------------------------------------------------

type cdpPage struct {
	conn    *CDPConn
	pageURL string
}

func (p *cdpPage) URL() string { return p.pageURL }

func (p *cdpPage) RunProbe(ctx context.Context, isLogicalRoot, useScrollOffset bool) (*extract.ProbeResult, error) {
	// EvalJSON handles the Runtime.evaluate double-envelope unwrap and JS exception check.
	value, err := EvalJSON(ctx, p.conn, probeScript(isLogicalRoot, useScrollOffset, "", 0))
	if err != nil {
		return nil, fmt.Errorf("runtime.evaluate probe: %w", err)
	}
	return parseProbe(value)
}

// probeScript wraps probe.js in an IIFE that calls computeCompProps with the
// given arguments (see probe.js for idPrefix and maxNodes).
func probeScript(isLogicalRoot, useScrollOffset bool, idPrefix string, maxNodes int) string {
	prefix, _ := json.Marshal(idPrefix)
	return fmt.Sprintf(
		"(function(){\n%s\nreturn computeCompProps(%v,%v,%s,%d);\n})()",
		probe.ProbeJS, isLogicalRoot, useScrollOffset, prefix, maxNodes,
	)
}

func parseProbe(value json.RawMessage) (*extract.ProbeResult, error) {
	var probeResult extract.ProbeResult
	if err := json.Unmarshal(value, &probeResult); err != nil {
		return nil, fmt.Errorf("probe: unmarshal result: %w", err)
	}
	return &probeResult, nil
}

func (p *cdpPage) GetA11YTree(ctx context.Context) ([]extract.A11YNode, error) {
	result, err := p.conn.call(ctx, "Accessibility.getFullAXTree", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("a11y tree: %w", err)
	}

	var resp struct {
		Nodes []extract.A11YNode `json:"nodes"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("a11y tree: unmarshal: %w", err)
	}
	return resp.Nodes, nil
}

func (p *cdpPage) GetDOMTree(ctx context.Context) (*extract.DOMNode, error) {
	result, err := p.conn.call(ctx, "DOM.getDocument", map[string]interface{}{
		"depth":  -1,
		"pierce": true,
	})
	if err != nil {
		return nil, fmt.Errorf("dom tree: %w", err)
	}

	var resp struct {
		Root *extract.DOMNode `json:"root"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("dom tree: unmarshal: %w", err)
	}
	return resp.Root, nil
}
