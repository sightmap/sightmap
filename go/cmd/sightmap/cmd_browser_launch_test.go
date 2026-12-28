package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestFinalChromeArgs(t *testing.T) {
	base := []string{"--remote-debugging-port=9222", "--headless=new"}

	// Non-root: no --no-sandbox; extra flags appended.
	got := finalChromeArgs(base, 1000, []string{"--disable-gpu"})
	if slices.Contains(got, "--no-sandbox") {
		t.Error("non-root must not add --no-sandbox")
	}
	if !slices.Contains(got, "--disable-gpu") {
		t.Error("caller --chrome-flag not appended")
	}

	// Root: --no-sandbox added automatically.
	if got := finalChromeArgs(base, 0, nil); !slices.Contains(got, "--no-sandbox") {
		t.Error("root (euid 0) must add --no-sandbox")
	}

	// Base must not be mutated.
	if len(base) != 2 {
		t.Errorf("base slice was mutated: %v", base)
	}
}

// Chrome keeps only the last --enable-features / --disable-features, so a
// caller's flag must merge with sightmap's own rather than replace it.
func TestFinalChromeArgsMergesFeatureSwitches(t *testing.T) {
	base := []string{"--a", "--disable-features=CalculateNativeWinOcclusion", "--enable-features=WebMCP", "--b"}

	got := finalChromeArgs(base, 1000, []string{"--enable-features=Foo,WebMCP", "--disable-features=Bar"})
	want := []string{"--a", "--disable-features=CalculateNativeWinOcclusion,Bar", "--enable-features=WebMCP,Foo", "--b"}
	if !slices.Equal(got, want) {
		t.Errorf("merge:\n got %q\nwant %q", got, want)
	}

	// Disabling a feature sightmap enables takes it out; an empty enable list is dropped.
	got = finalChromeArgs(base, 1000, []string{"--chrome-flag-ignored", "--disable-features=WebMCP"})
	want = []string{"--a", "--disable-features=CalculateNativeWinOcclusion,WebMCP", "--b", "--chrome-flag-ignored"}
	if !slices.Equal(got, want) {
		t.Errorf("disable wins:\n got %q\nwant %q", got, want)
	}
}

func TestBoundedBufferTruncatesAndReports(t *testing.T) {
	var b boundedBuffer
	b.Write(bytes.Repeat([]byte("x"), chromeStderrCap+512))
	if got := len(b.buf); got != chromeStderrCap {
		t.Errorf("retained %d bytes, want cap %d", got, chromeStderrCap)
	}

	var empty boundedBuffer
	if r := empty.tailReport(); r == "" {
		t.Error("empty tailReport should still say something")
	}

	var withErr boundedBuffer
	withErr.Write([]byte("Running as root without --no-sandbox is not supported\n"))
	if r := withErr.tailReport(); !bytes.Contains([]byte(r), []byte("--no-sandbox")) {
		t.Errorf("tailReport should surface the stderr line, got: %q", r)
	}
}
