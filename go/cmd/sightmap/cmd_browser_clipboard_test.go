package main

import (
	"os"
	"strings"
	"testing"
)

// writeFile writes a `run` script for the tests that feed one to runRun.
func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }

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
	// The copy lands after the check starts: expect waits for it.
	click("CopyLink")
	if _, _, err := s.run(runExpect, "--clipboard", "https://app.test/issue/WEB-1", "--timeout-ms", "3000"); err != nil {
		t.Errorf("expect --clipboard: %v", err)
	}
	click("CopyId")
	out, _, err := s.run(runGet, "clipboard")
	if err != nil || strings.TrimSpace(out) != `{"text":"WEB-1"}` {
		t.Errorf("get clipboard = %q, %v", out, err)
	}
	// A wrong text fails with what the clipboard held.
	_, _, err = s.run(runExpect, "--clipboard", "WEB-2", "--timeout-ms", "300")
	if err == nil || !strings.Contains(err.Error(), `want clipboard "WEB-2"; saw clipboard "WEB-1"`) {
		t.Errorf("failure = %v", err)
	}
	// An empty clipboard is a check of its own.
	click("Clear")
	if _, _, err := s.run(runExpect, "--clipboard", "", "--timeout-ms", "2000"); err != nil {
		t.Errorf("empty clipboard: %v", err)
	}
	// It combines with other conditions, in a run script.
	f := t.TempDir() + "/j.steps"
	if err := writeFile(f, "click CopyId\nexpect CopyId --text 'Copy ID' --clipboard WEB-1\n"); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := s.run(runRun, f); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr)
	}
	// get clipboard --as keeps the text for later steps.
	f = t.TempDir() + "/as.steps"
	if err := writeFile(f, "click CopyId\nget clipboard --as COPIED\nexpect --clipboard $COPIED\n"); err != nil {
		t.Fatal(err)
	}
	if out, stderr, err := s.run(runRun, f); err != nil || !strings.Contains(out+stderr, "COPIED=WEB-1") {
		t.Fatalf("run with get clipboard --as: %v\n%s%s", err, out, stderr)
	}
}
