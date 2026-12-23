package browser

import (
	"encoding/json"
	"testing"
)

// A toolResponded event's outcome reads as an error only when the tool didn't
// complete, preferring the exception's description to the bare error text.
func TestWebMCPResponseErr(t *testing.T) {
	cases := []struct {
		event string
		want  string
	}{
		{`{"status":"Completed","output":{"ok":true}}`, ""},
		{`{"status":"Error","errorText":"Cannot return tool results after a cross-origin navigation"}`, "Cannot return tool results after a cross-origin navigation"},
		{`{"status":"Error","errorText":"","exception":{"description":"InvalidStateError: Failed to create continuation token."}}`, "InvalidStateError: Failed to create continuation token."},
		{`{"status":"Canceled"}`, `tool ended with status "Canceled"`},
	}
	for _, c := range cases {
		var r WebMCPResponse
		if err := json.Unmarshal([]byte(c.event), &r); err != nil {
			t.Fatal(err)
		}
		got := ""
		if err := r.Err(); err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.event, got, c.want)
		}
	}
}
