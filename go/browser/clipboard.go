package browser

import (
	"context"
	"encoding/json"
	"fmt"
)

// ReadClipboard returns the text on the system clipboard as the page sees it
// (navigator.clipboard.readText): PrepareClipboard, then one read. A command
// that reads it repeatedly prepares once and calls ReadClipboardText per sample.
//
// What it reads is the browser's clipboard, written by the page's own copy
// handler (navigator.clipboard.writeText, a copy event) or by anything else: the
// machine's clipboard, not only what the page copied.
func ReadClipboard(ctx context.Context, conn *CDPConn) (string, error) {
	if err := PrepareClipboard(ctx, conn); err != nil {
		return "", err
	}
	return ReadClipboardText(ctx, conn)
}

// PrepareClipboard lets the tab read the clipboard without a permission prompt:
// it grants the page's origin the clipboard permissions, and gives the tab focus
// emulation, which the Clipboard API needs (it refuses an unfocused document,
// which a driven tab rarely is). Both last for the connection, so a command that
// polls calls it once. A tab that later moves to another origin needs it again.
func PrepareClipboard(ctx context.Context, conn *CDPConn) error {
	origin, err := pageOrigin(ctx, conn)
	if err != nil {
		return fmt.Errorf("clipboard: %w", err)
	}
	if origin == "null" || origin == "" {
		return fmt.Errorf("clipboard: the page has no origin to grant clipboard access to (a data: or about: page)")
	}
	// Browser.setPermission changes only the named permission. Browser.grantPermissions
	// would deny every permission it doesn't list (camera, geolocation, ...) for the origin.
	for _, name := range []string{"clipboard-read", "clipboard-write"} {
		if _, err := conn.call(ctx, "Browser.setPermission", map[string]interface{}{
			"origin":     origin,
			"permission": map[string]interface{}{"name": name},
			"setting":    "granted",
		}); err != nil {
			return fmt.Errorf("clipboard: grant %s to %s: %w", name, origin, err)
		}
	}
	if _, err := conn.call(ctx, "Emulation.setFocusEmulationEnabled", map[string]interface{}{"enabled": true}); err != nil {
		return fmt.Errorf("clipboard: focus the page: %w", err)
	}
	return nil
}

// ReadClipboardText reads navigator.clipboard.readText in the tab, which must
// have been prepared (PrepareClipboard).
func ReadClipboardText(ctx context.Context, conn *CDPConn) (string, error) {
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
