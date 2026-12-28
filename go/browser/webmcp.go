package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// WebMCP through the browser: Chrome's DevTools protocol has a WebMCP domain
// (experimental) that lists a tab's native tools and invokes them from the
// browser's side, the way a built-in agent does. Unlike a call from page script
// (document.modelContext.executeTool in an eval), a browser-side call outlives
// the document: when a tool's run loads a new same-origin document, Chrome waits
// for it and answers with that page's JSON-LD; a cross-origin load is an error.
// A polyfilled document.modelContext is page script, so its tools are not here.

// ErrNoWebMCPDomain means the browser has no WebMCP DevTools domain (an older
// Chrome, or WebMCP turned off).
var ErrNoWebMCPDomain = errors.New("browser has no WebMCP DevTools domain")

// WebMCPTool is one native tool as the WebMCP domain reports it.
type WebMCPTool struct {
	ToolID      string          `json:"toolId"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	FrameID     string          `json:"frameId"`
}

// WebMCPResponse is how an invocation ended. Status is "Completed" or "Error";
// Output is the tool's result (parsed, when the tool returned JSON) or, after a
// same-origin load, the arrival page's JSON-LD blocks. Navigated lists the
// documents the tab's top frame loaded while the call ran (a same-document
// change, such as pushState, is not one).
type WebMCPResponse struct {
	Status    string          `json:"status"`
	Output    json.RawMessage `json:"output,omitempty"`
	ErrorText string          `json:"errorText,omitempty"`
	Exception *struct {
		Description string `json:"description"`
	} `json:"exception,omitempty"`
	Navigated []string `json:"-"`
}

// Err is the invocation's failure as an error, or nil when it completed.
func (r *WebMCPResponse) Err() error {
	if r.Status == "Completed" {
		return nil
	}
	switch {
	case r.Exception != nil && r.Exception.Description != "":
		return errors.New(r.Exception.Description)
	case r.ErrorText != "":
		return errors.New(r.ErrorText)
	}
	return fmt.Errorf("tool ended with status %q", r.Status)
}

// webmcpSettle is how long WebMCPTools waits for the tool list once the domain
// is enabled: the tools arrive as toolsAdded events after enable returns.
var webmcpSettle = 300 * time.Millisecond

// WebMCPTools enables the WebMCP domain on conn and returns the tab's native
// tools, every frame's. ErrNoWebMCPDomain when the browser has no such domain.
func WebMCPTools(ctx context.Context, conn *CDPConn) ([]WebMCPTool, error) {
	added := conn.Subscribe("WebMCP.toolsAdded")
	defer conn.Unsubscribe("WebMCP.toolsAdded", added)
	removed := conn.Subscribe("WebMCP.toolsRemoved")
	defer conn.Unsubscribe("WebMCP.toolsRemoved", removed)
	// Enabling again replays the current tools, so a connection that had the
	// domain on still gets the full list.
	_, _ = conn.call(ctx, "WebMCP.disable", map[string]any{})
	if _, err := conn.call(ctx, "WebMCP.enable", map[string]any{}); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoWebMCPDomain, err)
	}
	byID := map[string]WebMCPTool{}
	var order []string
	timer := time.NewTimer(webmcpSettle)
	defer timer.Stop()
	for {
		select {
		case raw := <-added:
			var ev struct{ Tools []WebMCPTool }
			if json.Unmarshal(raw, &ev) == nil {
				for _, t := range ev.Tools {
					if _, seen := byID[t.ToolID]; !seen {
						order = append(order, t.ToolID)
					}
					byID[t.ToolID] = t
				}
			}
			timer.Reset(webmcpSettle / 3)
		case raw := <-removed:
			var ev struct{ Tools []WebMCPTool }
			if json.Unmarshal(raw, &ev) == nil {
				for _, t := range ev.Tools {
					delete(byID, t.ToolID)
				}
			}
		case <-timer.C:
			tools := make([]WebMCPTool, 0, len(byID))
			for _, id := range order {
				if t, ok := byID[id]; ok {
					tools = append(tools, t)
				}
			}
			return tools, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// WebMCPInvoke calls tool with input (a JSON object) from the browser's side and
// waits for its first response, or for ctx to end. The connection must have the
// WebMCP domain enabled (WebMCPTools does that).
func WebMCPInvoke(ctx context.Context, conn *CDPConn, tool WebMCPTool, input json.RawMessage) (*WebMCPResponse, error) {
	responded := conn.Subscribe("WebMCP.toolResponded")
	defer conn.Unsubscribe("WebMCP.toolResponded", responded)
	navigated := conn.Subscribe("Page.frameNavigated")
	defer conn.Unsubscribe("Page.frameNavigated", navigated)
	_ = conn.EnableDomain(ctx, "Page")

	if len(input) == 0 {
		input = json.RawMessage("{}")
	}
	// The domain takes exactly one of toolId and toolName; the id names this
	// registration, so a tool re-registered under the same name isn't confused
	// with it.
	params := map[string]any{"frameId": tool.FrameID, "input": input}
	if tool.ToolID != "" {
		params["toolId"] = tool.ToolID
	} else {
		params["toolName"] = tool.Name
	}
	raw, err := conn.call(ctx, "WebMCP.invokeTool", params)
	if err != nil {
		return nil, fmt.Errorf("WebMCP.invokeTool: %w", err)
	}
	var started struct {
		InvocationID string `json:"invocationId"`
	}
	if err := json.Unmarshal(raw, &started); err != nil || started.InvocationID == "" {
		return nil, fmt.Errorf("WebMCP.invokeTool: no invocation id in %s", raw)
	}

	var urls []string
	for {
		select {
		case ev := <-navigated:
			var nav struct {
				Frame struct {
					ParentID string `json:"parentId"`
					URL      string `json:"url"`
				} `json:"frame"`
			}
			if json.Unmarshal(ev, &nav) == nil && nav.Frame.ParentID == "" {
				urls = append(urls, nav.Frame.URL)
			}
		case ev := <-responded:
			var r struct {
				InvocationID string `json:"invocationId"`
				WebMCPResponse
			}
			if json.Unmarshal(ev, &r) != nil || r.InvocationID != started.InvocationID {
				continue
			}
			resp := r.WebMCPResponse
			resp.Navigated = urls
			return &resp, nil
		case <-ctx.Done():
			_, _ = conn.call(context.Background(), "WebMCP.cancelInvocation", map[string]any{"invocationId": started.InvocationID})
			return nil, fmt.Errorf("no answer from tool %q: %w", tool.Name, ctx.Err())
		}
	}
}
