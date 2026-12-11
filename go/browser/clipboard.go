package browser

import (
	"context"
	"encoding/json"
	"fmt"
)

// ReadClipboard returns the text on the system clipboard as the page sees it
// (navigator.clipboard.readText), after granting the page's origin the
// clipboard permissions a read needs, so no permission prompt blocks it. The
// tab is given focus emulation first: the Clipboard API refuses an unfocused
// document, which a driven tab rarely is.
//
// What it reads is the browser's clipboard, written by the page's own copy
// handler (navigator.clipboard.writeText, a copy event) or by anything else.
func ReadClipboard(ctx context.Context, conn *CDPConn) (string, error) {
	origin, err := pageOrigin(ctx, conn)
	if err != nil {
		return "", fmt.Errorf("clipboard: %w", err)
	}
	if origin == "null" || origin == "" {
		return "", fmt.Errorf("clipboard: the page has no origin to grant clipboard access to (a data: or about: page)")
	}
	if _, err := conn.call(ctx, "Browser.grantPermissions", map[string]interface{}{
		"origin":      origin,
		"permissions": []string{"clipboardReadWrite", "clipboardSanitizedWrite"},
	}); err != nil {
		return "", fmt.Errorf("clipboard: grant read access to %s: %w", origin, err)
	}
	if _, err := conn.call(ctx, "Emulation.setFocusEmulationEnabled", map[string]interface{}{"enabled": true}); err != nil {
		return "", fmt.Errorf("clipboard: focus the page: %w", err)
	}
	raw, err := EvalJSON(ctx, conn, `navigator.clipboard.readText().then(t => ({text: t}), e => ({error: String(e)}))`)
	if err != nil {
		return "", fmt.Errorf("clipboard: %w", err)
	}
	var res struct {
		Text  string `json:"text"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return "", fmt.Errorf("clipboard: %w", err)
	}
	if res.Error != "" {
		return "", fmt.Errorf("clipboard: the page could not read it: %s", res.Error)
	}
	return res.Text, nil
}

// pageOrigin is the tab's location.origin.
func pageOrigin(ctx context.Context, conn *CDPConn) (string, error) {
	raw, err := EvalJSON(ctx, conn, `location.origin`)
	if err != nil {
		return "", err
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return s, nil
}
