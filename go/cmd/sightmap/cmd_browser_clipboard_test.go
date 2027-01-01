package main

import (
	"strings"
	"testing"
	"time"
)

const clipboardFixture = `<!doctype html><title>t</title><body>
<button data-component="CopyLink" onclick="setTimeout(() => navigator.clipboard.writeText('https://app.test/issue/WEB-1'), 300)">Copy link</button>
<button data-component="CopyId" onclick="navigator.clipboard.writeText('WEB-1')">Copy ID</button>
<button data-component="Clear" onclick="navigator.clipboard.writeText('')">Clear</button>
</body>`

func TestClipboardRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(clipboardFixture), corpusOf("CopyLink", "CopyId", "Clear"))
	click := func(q string) {
		t.Helper()
		if _, _, err := s.run(runClick, q); err != nil {
			t.Fatal(err)
		}
	}
	// `get clipboard` reads the machine's clipboard, so what a Copy button put there.
	click("CopyId")
	out, _, err := s.run(runGet, "clipboard")
	if err != nil || strings.TrimSpace(out) != `{"text":"WEB-1"}` {
		t.Errorf("get clipboard = %q, %v", out, err)
	}
	// The copy of the other button lands after the click returns.
	click("CopyLink")
	deadline := time.Now().Add(3 * time.Second)
	for {
		out, _, err = s.run(runGet, "clipboard")
		if err == nil && strings.TrimSpace(out) == `{"text":"https://app.test/issue/WEB-1"}` {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("get clipboard never showed the copied link: %q, %v", out, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	// An empty clipboard reads as empty text.
	click("Clear")
	deadline = time.Now().Add(2 * time.Second)
	for {
		out, _, err = s.run(runGet, "clipboard")
		if err == nil && strings.TrimSpace(out) == `{"text":""}` {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("get clipboard never read empty: %q, %v", out, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
