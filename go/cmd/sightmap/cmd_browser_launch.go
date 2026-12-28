package main

import (
	"slices"
	"strings"
	"sync"
)

// stringSliceFlag collects a repeatable string flag (e.g. --chrome-flag).
type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, " ") }

func (s *stringSliceFlag) Set(v string) error {
	*s = append(*s, v)
	return nil
}

// finalChromeArgs appends the root --no-sandbox default (euid 0) and any
// caller-supplied flags to base, without mutating base. Chrome refuses to start
// as root without --no-sandbox, which is the standard agent/CI/container env.
// euid is a parameter (rather than reading os.Geteuid directly) so the root
// behaviour is unit-testable on any host.
//
// Chrome keeps only the last --enable-features and the last --disable-features
// it is given, so a caller's --chrome-flag=--enable-features=X would silently
// drop the features sightmap turns on (and likewise for disable). Each list is
// therefore merged into one switch, in order; a feature the caller disables is
// taken out of the enabled list, so --chrome-flag=--disable-features=WebMCP
// turns WebMCP off.
func finalChromeArgs(base []string, euid int, extra []string) []string {
	out := append([]string(nil), base...)
	if euid == 0 {
		out = append(out, "--no-sandbox")
	}
	out = append(out, extra...)
	return mergeFeatureSwitches(out)
}

const (
	enableFeatures  = "--enable-features="
	disableFeatures = "--disable-features="
)

// mergeFeatureSwitches folds every --enable-features and --disable-features in
// args into one of each, at the place the first one stood.
func mergeFeatureSwitches(args []string) []string {
	var enabled, disabled []string
	add := func(list []string, value string) []string {
		for _, f := range strings.Split(value, ",") {
			if f = strings.TrimSpace(f); f != "" && !slices.Contains(list, f) {
				list = append(list, f)
			}
		}
		return list
	}
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, enableFeatures); ok {
			enabled = add(enabled, v)
		} else if v, ok := strings.CutPrefix(a, disableFeatures); ok {
			disabled = add(disabled, v)
		}
	}
	var kept []string
	for _, f := range enabled {
		if !slices.Contains(disabled, f) {
			kept = append(kept, f)
		}
	}
	out := make([]string, 0, len(args))
	var wroteEnable, wroteDisable bool
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, enableFeatures):
			if !wroteEnable && len(kept) > 0 {
				out = append(out, enableFeatures+strings.Join(kept, ","))
			}
			wroteEnable = true
		case strings.HasPrefix(a, disableFeatures):
			if !wroteDisable {
				out = append(out, disableFeatures+strings.Join(disabled, ","))
			}
			wroteDisable = true
		default:
			out = append(out, a)
		}
	}
	return out
}

// chromeStderrCap bounds how many bytes of Chrome's stderr we retain for the
// failure report — enough for the tail that names the real cause.
const chromeStderrCap = 8 << 10

// boundedBuffer is an io.Writer that retains only the last chromeStderrCap
// bytes, so a chatty child can't grow it without bound. Safe for concurrent
// writes: os/exec copies a process's stderr on its own goroutine.
type boundedBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if len(b.buf) > chromeStderrCap {
		b.buf = b.buf[len(b.buf)-chromeStderrCap:]
	}
	return len(p), nil
}

// tailReport renders the retained stderr as an indented block for the
// "did not become ready" error, so the real cause (e.g. the root/--no-sandbox
// message) is visible in one shot instead of hidden behind a bare CDP timeout.
func (b *boundedBuffer) tailReport() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := strings.TrimSpace(string(b.buf))
	if s == "" {
		return "  (Chrome produced no stderr output)"
	}
	var sb strings.Builder
	sb.WriteString("  chrome stderr (tail):\n")
	for _, line := range strings.Split(s, "\n") {
		sb.WriteString("    ")
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	return strings.TrimRight(sb.String(), "\n")
}
