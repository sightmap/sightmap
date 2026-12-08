package device

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeProbe serves ping and dump on the probe socket for udid, like the dylib.
type fakeProbe struct {
	pid   int
	dump  []byte
	dumps atomic.Int32
	ln    net.Listener
	// crash, when set, makes a dump end like an app that died while
	// serializing a host of that class.
	crash    atomic.Value
	lastArgs atomic.Value
	// hang makes a dump send its progress line and then never finish.
	hang atomic.Bool
}

func startFakeProbe(t *testing.T, udid string, pid int) *fakeProbe {
	t.Helper()
	f, err := os.Open("testdata/probe-catalog.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	dump, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	path := ProbeSocketPath(udid)
	os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	p := &fakeProbe{pid: pid, dump: dump, ln: ln}
	t.Cleanup(func() { ln.Close(); os.Remove(path) })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go p.serve(conn)
		}
	}()
	return p
}

func (p *fakeProbe) serve(conn net.Conn) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		var req struct {
			ID   int            `json:"id"`
			Cmd  string         `json:"cmd"`
			Args map[string]any `json:"args"`
		}
		json.Unmarshal(sc.Bytes(), &req)
		switch req.Cmd {
		case "ping":
			fmt.Fprintf(conn, `{"id":%d,"ok":true,"result":{"pid":%d}}`+"\n", req.ID, p.pid)
		case "dump":
			p.dumps.Add(1)
			p.lastArgs.Store(req.Args)
			if p.hang.Load() {
				fmt.Fprintf(conn, `{"progress":{"cls":"SlowHostingView"}}`+"\n")
				time.Sleep(2 * time.Second)
				return
			}
			if c, _ := p.crash.Load().(string); c != "" {
				fmt.Fprintf(conn, `{"progress":{"cls":%q}}`+"\n", c)
				return
			}
			fmt.Fprintf(conn, `{"id":%d,"ok":true,"result":%s}`+"\n", req.ID, p.dump)
		}
	}
}

func newProbeSession(t *testing.T) (*Session, *fakeHelper) {
	t.Helper()
	s, h := newTestSession(t, "describe-simple")
	h.describe = catalogDescribe()
	data, err := os.ReadFile("testdata/SampleApp/.sightmap/views/catalog.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.SightmapDir, "views", "catalog.yaml"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	// Socket paths are derived from the UDID; keep tests apart.
	s.UDID = fmt.Sprintf("probe-%d-%s", os.Getpid(), t.Name())
	s.Probe = "/nonexistent/probe.dylib"
	return s, h
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !cond(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// A dump with no SwiftUI items (a UIKit-only screen) is still cached: its
// accessibility tree is what the snapshot was built from, and the reads behind
// a click must see the same tree rather than fall back to the plain one.
func TestProbeCachesADumpWithoutSwiftUIItems(t *testing.T) {
	s, _ := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	var dump map[string]any
	if err := json.Unmarshal(p.dump, &dump); err != nil {
		t.Fatal(err)
	}
	dump["hosts"] = []any{}
	p.dump, _ = json.Marshal(dump)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	waitFor(t, "the warm-up dump", func() bool { return p.dumps.Load() == 1 })
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	hits := s.ProbeStatus().CacheHits
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	if n := p.dumps.Load(); n != 2 {
		t.Errorf("dumps = %d, want 2 (warm-up + first snapshot): the second read should hit the cache", n)
	}
	if st := s.ProbeStatus(); st.CacheHits <= hits {
		t.Errorf("no cache hit on an unchanged screen: %+v", st)
	}
}

// The settle loops behind scroll and fill read only the cached dump. Once the
// screen has moved and holds still, the settled read fetches a new dump, so a
// target only the probe shows still resolves.
func TestProbeSettledReadRefetchesAfterTheScreenMoves(t *testing.T) {
	s, h := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	waitFor(t, "the warm-up dump", func() bool { return p.dumps.Load() == 1 })
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	h.describe.Root.Children[3].Label = "Mug, Large, Kiln, $11.00"
	snap, err := s.settled(context.Background(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !snap.ProbeMerged {
		t.Errorf("settled read after the screen changed has no probe structure")
	}
	if n := p.dumps.Load(); n != 3 {
		t.Errorf("dumps = %d, want 3 (warm-up, snapshot, settled read)", n)
	}
}

func TestProbeSessionWarmsUpCachesAndRefetchesOnChange(t *testing.T) {
	s, h := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	if st := s.probeWait(5 * time.Second); st.State != "loaded" {
		t.Fatalf("probe state = %+v", st)
	}
	waitFor(t, "the warm-up dump", func() bool { return p.dumps.Load() == 1 && s.ProbeStatus().WarmupMS >= 0 })

	r, err := handle(t, s, "snapshot", SnapshotArgs{})
	if err != nil {
		t.Fatal(err)
	}
	text := r["text"].(string)
	if !strings.Contains(text, `[CatalogRow maker="Acme, Inc." price="9.99"`) || strings.Contains(text, "[Probe]") {
		t.Fatalf("snapshot:\n%s", text)
	}
	if n := p.dumps.Load(); n != 2 {
		t.Fatalf("dumps after the first snapshot = %d, want 2 (warm-up + snapshot)", n)
	}

	// Same layout: snapshot and the settle reads behind a click reuse the dump.
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	if _, err := handle(t, s, "click", TargetArgs{Target: "catalog-row-2"}); err != nil {
		t.Fatal(err)
	}
	if n := p.dumps.Load(); n != 2 {
		t.Fatalf("dumps with an unchanged layout = %d, want 2", n)
	}
	if st := s.ProbeStatus(); st.CacheHits < 2 || st.Dumps != 1 || st.LastDump == nil || st.LastDump.Hosts != 3 {
		t.Fatalf("status = %+v", st)
	}

	// A changed label is a changed screen.
	h.describe.Root.Children[3].Label = "Mug, Large, Kiln, $11.00"
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	if n := p.dumps.Load(); n != 3 {
		t.Fatalf("dumps after the layout changed = %d, want 3", n)
	}

	// So is a state change that moves nothing: the cached dump's tree carries
	// enabled and Selected, so reusing it would show the old state.
	off := false
	h.describe.Root.Children[3].Enabled = &off
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	if n := p.dumps.Load(); n != 4 {
		t.Fatalf("dumps after a row was disabled = %d, want 4", n)
	}
}

func TestProbeTargetOnlyTheProbeShowsIsResolvedAndKeptOutOfTheRunLog(t *testing.T) {
	s, h := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	waitFor(t, "the warm-up dump", func() bool { return p.dumps.Load() == 1 })
	// No snapshot first: the click's plain read can't see the Text, so it
	// fetches once.
	if _, err := handle(t, s, "click", TargetArgs{Target: `text[text="Kiln"]`, Settle: "2s"}); err != nil {
		t.Fatal(err)
	}
	if len(h.inputs) != 1 || !strings.HasPrefix(h.inputs[0], "tap ") {
		t.Fatalf("inputs = %v", h.inputs)
	}
	entries, err := ReadRun(s.RunLog.Current().Path, 0)
	if err != nil || len(entries) == 0 {
		t.Fatalf("run log = %v, %v", entries, err)
	}
	if tg := entries[len(entries)-1].Target; tg == nil || tg.Role != "text" || tg.Text != "" {
		t.Fatalf("run log target = %+v; a probe node's text stays out of the run log", tg)
	}
}

func TestProbeThatNeverAnswersFallsBackToThePlainTree(t *testing.T) {
	s, _ := newProbeSession(t)
	s.Timing.ProbeStart = 300 * time.Millisecond
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	st := s.probeWait(5 * time.Second)
	if st.State != "unavailable" || !strings.Contains(st.Reason, "did not load the probe") {
		t.Fatalf("status = %+v", st)
	}
	r, err := handle(t, s, "snapshot", SnapshotArgs{})
	if err != nil {
		t.Fatal(err)
	}
	text := r["text"].(string)
	if !strings.Contains(text, `[CatalogRow summary="Socks, Wool, Pair of 2, Acme, Inc., $9.99"]`) || strings.Contains(text, "[Maker") ||
		!strings.Contains(text, "[Probe] not loaded") || strings.Contains(text, "view[type=") {
		t.Fatalf("snapshot:\n%s", text)
	}
	ready := s.WaitReady(context.Background())
	if p, ok := ready["probe"].(*ProbeStatus); !ok || p.State != "unavailable" {
		t.Fatalf("ready = %v", ready)
	}
}

func TestProbeSocketOfAnotherProcessIsNotTrusted(t *testing.T) {
	s, _ := newProbeSession(t)
	s.Timing.ProbeStart = 300 * time.Millisecond
	startFakeProbe(t, s.UDID, 7)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	if st := s.probeWait(5 * time.Second); st.State != "unavailable" || !strings.Contains(st.Reason, "pid 7") {
		t.Fatalf("status = %+v", st)
	}
}

func TestBuildProbeCompilesAndLinks(t *testing.T) {
	if _, err := exec.LookPath("xcrun"); err != nil || runtime.GOOS != "darwin" {
		t.Skip("needs Xcode")
	}
	if out, err := exec.Command("xcrun", "-sdk", "iphonesimulator", "--show-sdk-path").CombinedOutput(); err != nil {
		t.Skipf("no iOS Simulator SDK: %s", out)
	}
	t.Setenv("SIGHTMAP_DEVICE_CACHE", t.TempDir())
	t.Setenv("SIGHTMAP_DEVICE_PROBE", "")
	path, err := BuildProbe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if again, err := BuildProbe(context.Background()); err != nil || again != path {
		t.Fatalf("second build = %s, %v; want the cached %s", again, err, path)
	}
}

// TestProbeReadableTypeNames checks graph.swift's readable() against the
// readableType SwiftUI's own encoder wrote for the same types (from a Burrito
// dump taken with SIGHTMAP_PROBE_GRAPH=json, testdata/readable-types.json), so
// the Mirror path names types as the JSON path did. It compiles readable()
// from the embedded source with the local swiftc.
func TestProbeReadableTypeNames(t *testing.T) {
	if _, err := exec.LookPath("swiftc"); err != nil || runtime.GOOS != "darwin" {
		t.Skip("needs swiftc")
	}
	src := string(probeGraphSource)
	start := strings.Index(src, "  static func readable(")
	if start < 0 {
		t.Fatal("graph.swift has no readable()")
	}
	// The function ends at the first line that closes it at its own indentation.
	end := strings.Index(src[start:], "\n  }\n")
	if end < 0 {
		t.Fatal("readable() has no end")
	}
	fn := src[start : start+end+len("\n  }\n")]
	dir := t.TempDir()
	main := "import Foundation\nenum G {\n" + fn + `}
let d = try! JSONSerialization.jsonObject(with: FileManager.default.contents(atPath: CommandLine.arguments[1])!) as! [String: String]
var bad = 0
for (k, v) in d.sorted(by: { $0.key < $1.key }) where G.readable(k) != v {
  bad += 1
  print("readable(\(k))\n  = \(G.readable(k))\n  want \(v)")
}
exit(bad == 0 ? 0 : 1)
`
	if err := os.WriteFile(filepath.Join(dir, "main.swift"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "readable")
	if out, err := exec.Command("swiftc", "-o", bin, filepath.Join(dir, "main.swift")).CombinedOutput(); err != nil {
		t.Fatalf("swiftc: %v\n%s", err, out)
	}
	golden, _ := filepath.Abs("testdata/readable-types.json")
	if out, err := exec.Command(bin, golden).CombinedOutput(); err != nil {
		t.Errorf("readable() differs from SwiftUI's readableType:\n%s", out)
	}
}

func TestProbeDumpThatTakesTheAppDownExcludesThatHostClass(t *testing.T) {
	s, _ := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	waitFor(t, "the warm-up dump", func() bool { return p.dumps.Load() == 1 })
	p.crash.Store("DetailHostingView")
	r, err := handle(t, s, "snapshot", SnapshotArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if text := r["text"].(string); !strings.Contains(text, "[Probe] not loaded") || !strings.Contains(text, "DetailHostingView") {
		t.Fatalf("snapshot:\n%s", text)
	}
	if st := s.ProbeStatus(); st.State != "unavailable" || len(st.Excluded) != 1 {
		t.Fatalf("status = %+v", st)
	}

	p.crash.Store("")
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	waitFor(t, "the warm-up dump", func() bool { return p.dumps.Load() == 3 })
	args, _ := p.lastArgs.Load().(map[string]any)
	if skip, _ := args["skipClasses"].([]any); len(skip) != 1 || skip[0] != "DetailHostingView" {
		t.Fatalf("dump args after relaunch = %v", args)
	}
	if st := s.ProbeStatus(); st.State != "loaded" || len(st.Excluded) != 1 {
		t.Fatalf("status after relaunch = %+v", st)
	}
}

func TestProbeDumpThatTimesOutIsNotACrash(t *testing.T) {
	udid := fmt.Sprintf("probe-%d-%s", os.Getpid(), t.Name())
	p := startFakeProbe(t, udid, 42)
	p.hang.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	err := ProbeRequest(ctx, ProbeSocketPath(udid), "dump", nil, nil)
	var crash *ProbeCrash
	if errors.As(err, &crash) || Code(err) != "probe_timeout" {
		t.Fatalf("err = %v (%T); want probe_timeout", err, err)
	}
}

func TestProbeCrashFromAnEarlierLaunchIsIgnored(t *testing.T) {
	s, _ := newProbeSession(t)
	s.Timing.ProbeStart = 100 * time.Millisecond
	s.probeLaunched(42)
	s.probe.mu.Lock()
	old := s.probe.gen
	s.probe.mu.Unlock()
	s.probeLaunched(43)
	s.probeFailed(old, &ProbeCrash{Class: "OldHostingView", Err: io.EOF})
	if st := s.ProbeStatus(); len(st.Excluded) != 0 || strings.Contains(st.Reason, "OldHostingView") {
		t.Fatalf("a stale dump's crash reached the new launch: %+v", st)
	}
}

func TestProbeGraphLayoutChangeIsReportedWithAWorkaround(t *testing.T) {
	s, _ := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	// A new iOS whose view graph the Mirror reader no longer knows: the host
	// comes back without a graph and says why.
	var dump map[string]any
	if err := json.Unmarshal(p.dump, &dump); err != nil {
		t.Fatal(err)
	}
	dump["meta"].(map[string]any)["os"] = "iOS 27.0"
	for _, h := range dump["hosts"].([]any) {
		host := h.(map[string]any)
		host["graph"] = []any{}
		host["info"].(map[string]any)["graphError"] = "SwiftUI's view debug data no longer has the layout the probe reads"
	}
	p.dump, _ = json.Marshal(dump)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	r, err := handle(t, s, "snapshot", SnapshotArgs{})
	if err != nil {
		t.Fatal(err)
	}
	text := r["text"].(string)
	for _, want := range []string{"[Probe]", "iOS 27.0", "no longer has the layout", "SIGHTMAP_PROBE_GRAPH=json"} {
		if !strings.Contains(text, want) {
			t.Errorf("snapshot does not say %q:\n%s", want, text)
		}
	}
	if st := s.ProbeStatus(); !strings.Contains(st.GraphError, "iOS 27.0") {
		t.Errorf("status GraphError = %q", st.GraphError)
	}
}

// The warning describes the latest dump: the warm-up sets it on its own, and a
// dump that reads cleanly clears it.
func TestProbeGraphErrorFollowsTheLatestDump(t *testing.T) {
	s, h := newProbeSession(t)
	p := startFakeProbe(t, s.UDID, 42)
	clean := p.dump
	var dump map[string]any
	if err := json.Unmarshal(p.dump, &dump); err != nil {
		t.Fatal(err)
	}
	for _, hh := range dump["hosts"].([]any) {
		host := hh.(map[string]any)
		host["graph"] = []any{}
		host["info"].(map[string]any)["graphError"] = "no longer has the layout"
	}
	p.dump, _ = json.Marshal(dump)
	if _, err := handle(t, s, "launch", nil); err != nil {
		t.Fatal(err)
	}
	s.probeWait(5 * time.Second)
	waitFor(t, "the warm-up's graph error", func() bool { return s.ProbeStatus().GraphError != "" })

	p.dump = clean
	h.describe.Root.Children[0].Label += " changed" // a new layout, so the next read dumps
	if _, err := handle(t, s, "snapshot", SnapshotArgs{}); err != nil {
		t.Fatal(err)
	}
	if st := s.ProbeStatus(); st.GraphError != "" {
		t.Errorf("a clean dump left the warning: %q", st.GraphError)
	}
}

func TestProbeLaunchEnvPassesTheGraphFallbackOn(t *testing.T) {
	t.Setenv("SIGHTMAP_PROBE_GRAPH", "json")
	env := strings.Join(ProbeLaunchEnv("/p.dylib", "/p.sock"), " ")
	if !strings.Contains(env, "SIGHTMAP_PROBE_GRAPH=json") {
		t.Errorf("launch env %q does not carry SIGHTMAP_PROBE_GRAPH", env)
	}
}
