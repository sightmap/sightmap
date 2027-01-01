// Devtools query surface hosted by the `browser start` daemon. These endpoints
// are the first slice of the daemon protocol: the collector (a session-lifetime
// CDP client) buffers console/network, and per-command CLI queries read it here
// rather than re-attaching to Chrome. Filters and pagination run daemon-side; the
// CLI console/network commands are thin clients.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/sightmap"
)

// maxInjectBytes caps a persisted script's size. Generous enough for a bundled
// runtime while refusing a pathological upload.
const maxInjectBytes = 16 << 20 // 16 MiB

// maxInterceptBytes caps a rule's JSON, which carries its stub body.
const maxInterceptBytes = 8 << 20 // 8 MiB

// networkFilterFromQuery reads /devtools/network's query parameters: type, url
// (substring), filter (regular expression), tab, method, limit, static=1 to
// include successful static requests, since=navigate (only requests since the
// tab's page load) and since_ts=MS (only requests observed at or after that
// unix-millisecond time).
func networkFilterFromQuery(q url.Values) (browser.NetworkFilter, error) {
	f := browser.NetworkFilter{
		ResourceType:  q.Get("type"),
		URLSubstr:     q.Get("url"),
		Tab:           q.Get("tab"),
		Method:        q.Get("method"),
		Limit:         atoiDefault(q.Get("limit"), 0),
		IncludeStatic: q.Get("static") == "1",
		SinceTs:       int64(atoiDefault(q.Get("since_ts"), 0)),
	}
	switch since := q.Get("since"); since {
	case "":
	case "navigate":
		f.SinceNavigation = true
	default:
		return f, fmt.Errorf("invalid since %q (want navigate)", since)
	}
	if expr := q.Get("filter"); expr != "" {
		re, err := regexp.Compile(expr)
		if err != nil {
			return f, fmt.Errorf("invalid filter: %w", err)
		}
		f.URLPattern = re
	}
	return f, nil
}

// navigationFilterFromQuery reads /devtools/navigations's query parameters: tab,
// limit (the most recent N entries, or with after the first N after it),
// after=SEQ (only entries numbered above it), since=navigate (only entries since
// the tab's last document load) and since_ts=MS (only entries at or after that
// unix-millisecond time).
func navigationFilterFromQuery(q url.Values) (browser.NavigationFilter, error) {
	f := browser.NavigationFilter{
		Tab:     q.Get("tab"),
		Limit:   atoiDefault(q.Get("limit"), 0),
		SinceTs: int64(atoiDefault(q.Get("since_ts"), 0)),
	}
	if raw, ok := q["after"]; ok {
		after, err := strconv.Atoi(raw[0])
		if err != nil || after < 0 {
			return f, fmt.Errorf("invalid after %q (want a sequence number)", raw[0])
		}
		f.After = &after
	}
	switch since := q.Get("since"); since {
	case "":
	case "navigate":
		f.SinceNavigation = true
	default:
		return f, fmt.Errorf("invalid since %q (want navigate)", since)
	}
	return f, nil
}

// registerDevtoolsHandlers wires the /devtools/* endpoints onto mux. The
// collector is supplied via ptr because it is created only after Chrome is
// ready, whereas handlers must be registered before the server starts serving.
// Until the collector exists the endpoints return 503.
//
// sightmapDir is the corpus location. The console/network handlers annotate each
// observed record with the corpus defs that classify it, loading the corpus
// fresh per request so on-disk edits are reflected the same way the component
// CLI's per-invocation sightmap.Load() is (corpora are tiny; the I/O is
// negligible). A missing or malformed corpus degrades to no annotations rather
// than failing the query.
func registerDevtoolsHandlers(mux *http.ServeMux, ptr *atomic.Pointer[browser.Collector], sightmapDir string) {
	load := func(w http.ResponseWriter) (*browser.Collector, bool) {
		if c := ptr.Load(); c != nil {
			return c, true
		}
		http.Error(w, "collector not ready", http.StatusServiceUnavailable)
		return nil, false
	}

	// corpusNow loads the corpus fresh, returning nil on any error so the
	// handler degrades to un-annotated entries.
	corpusNow := func() *sightmap.Corpus {
		c, err := sightmap.Load(sightmapDir)
		if err != nil {
			return nil
		}
		return c
	}

	mux.HandleFunc("/devtools/console", func(w http.ResponseWriter, r *http.Request) {
		c, ok := load(w)
		if !ok {
			return
		}
		q := r.URL.Query()
		entries, drops := c.ConsoleRead(browser.ConsoleFilter{
			Level:           q.Get("level"),
			Tab:             q.Get("tab"),
			Limit:           atoiDefault(q.Get("limit"), 0),
			Errors:          q.Get("errors") == "1",
			SinceNavigation: q.Get("since") == "navigate",
			SinceTs:         int64(atoiDefault(q.Get("since_ts"), 0)),
		})
		writeJSON(w, map[string]any{"entries": annotateConsole(corpusNow(), entries), "dropped": drops.Total, "droppedInWindow": drops.InWindow})
	})

	mux.HandleFunc("/devtools/network", func(w http.ResponseWriter, r *http.Request) {
		c, ok := load(w)
		if !ok {
			return
		}
		q := r.URL.Query()
		f, err := networkFilterFromQuery(q)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		entries, drops := c.Network(f)
		writeJSON(w, map[string]any{"entries": annotateNetwork(corpusNow(), entries), "dropped": drops.Main, "droppedStatic": drops.Static, "droppedInWindow": drops.InWindow})
	})

	mux.HandleFunc("/devtools/navigations", func(w http.ResponseWriter, r *http.Request) {
		c, ok := load(w)
		if !ok {
			return
		}
		f, err := navigationFilterFromQuery(r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		entries, drops := c.Navigations(f)
		writeJSON(w, map[string]any{"entries": entries, "dropped": drops.Total, "droppedInWindow": drops.InWindow})
	})

	// Persistent script injection. POST registers a script (raw body) and returns
	// its id; DELETE?id= removes one; GET lists them. The collector holds the
	// registry because it is the session-lifetime CDP client — a script must
	// outlive any single per-command connection.
	mux.HandleFunc("/inject", func(w http.ResponseWriter, r *http.Request) {
		c, ok := load(w)
		if !ok {
			return
		}
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"scripts": c.PersistentScripts()})
		case http.MethodPost:
			src, err := io.ReadAll(io.LimitReader(r.Body, maxInjectBytes))
			if err != nil {
				http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
				return
			}
			if len(src) == 0 {
				http.Error(w, "empty script", http.StatusBadRequest)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			id, err := c.AddPersistentScript(ctx, string(src))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, map[string]any{"id": id, "bytes": len(src)})
		case http.MethodDelete:
			id := r.URL.Query().Get("id")
			if id == "" {
				http.Error(w, "id required", http.StatusBadRequest)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			removed, err := c.RemovePersistentScript(ctx, id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if !removed {
				http.Error(w, "no such script id", http.StatusNotFound)
				return
			}
			writeJSON(w, map[string]any{"removed": id})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Request interception. POST registers a rule (an InterceptSpec as JSON) and
	// returns it with its id; GET lists the rules; DELETE?id= clears one, or all
	// of them with no id. The collector holds the table for the same reason it
	// holds persisted scripts: a rule must outlive any per-command connection.
	// A named request is resolved here against the corpus loaded fresh, the one
	// the network log classifies with, so a rule fires on the traffic the log
	// shows under that name.
	mux.HandleFunc("/intercept", func(w http.ResponseWriter, r *http.Request) {
		// A rule makes the driven app fail or lie, so a page in the browser must not
		// be able to add or clear one: a text/plain POST skips the CORS preflight,
		// but the browser still stamps it with the page's Origin (see fromWebPage).
		if r.Method != http.MethodGet && fromWebPage(r) {
			http.Error(w, "intercept rules are for local tools, not web pages", http.StatusForbidden)
			return
		}
		c, ok := load(w)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"rules": c.Intercepts()})
		case http.MethodPost:
			var spec browser.InterceptSpec
			if err := json.NewDecoder(io.LimitReader(r.Body, maxInterceptBytes)).Decode(&spec); err != nil {
				http.Error(w, "bad rule: "+err.Error(), http.StatusBadRequest)
				return
			}
			rule, err := browser.NewInterceptRule(corpusNow(), spec)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			// A rule that is added but not yet live in every tab is still
			// registered (the tab poll retries), so report it with the rule.
			_, addErr := c.AddIntercept(ctx, rule)
			out := map[string]any{"rule": rule}
			if addErr != nil {
				out["warning"] = addErr.Error()
			}
			writeJSON(w, out)
		case http.MethodDelete:
			n, err := c.ClearIntercepts(ctx, r.URL.Query().Get("id"))
			if n == 0 && r.URL.Query().Get("id") != "" {
				http.Error(w, "no such rule id", http.StatusNotFound)
				return
			}
			out := map[string]any{"removed": n}
			if err != nil {
				out["warning"] = err.Error()
			}
			writeJSON(w, out)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/devtools/network/body", func(w http.ResponseWriter, r *http.Request) {
		c, ok := load(w)
		if !ok {
			return
		}
		index, err := strconv.Atoi(r.URL.Query().Get("index"))
		if err != nil {
			http.Error(w, "index required", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var body []byte
		var found bool
		if r.URL.Query().Get("kind") == "request" {
			body, found, err = c.RequestBody(ctx, index)
		} else {
			body, found, err = c.ResponseBody(ctx, index)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "no such request index", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(body)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}
