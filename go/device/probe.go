package device

import (
	"bufio"
	"cmp"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The probe is an optional dylib that `device start --probe` loads into the app
// with DYLD_INSERT_LIBRARIES. It serves the in-process accessibility tree, the
// UIView tree and SwiftUI's view debug graph over a Unix socket, which the
// session merges onto the out-of-process tree. Like the helper, it ships as
// source and is compiled with the local Xcode, then cached by content hash.
//
// probe.m serves the trees; graph.swift reads SwiftUI's view graph with
// Mirror, since SwiftUI's own JSON encoding of it traps on some values.
//
//go:embed probe/probe.m
var probeSource []byte

//go:embed probe/graph.swift
var probeGraphSource []byte

// BuildProbe returns the path of the probe dylib, compiling it on first use.
// $SIGHTMAP_DEVICE_PROBE names a prebuilt dylib to use instead.
func BuildProbe(ctx context.Context) (string, error) {
	if path := os.Getenv("SIGHTMAP_DEVICE_PROBE"); path != "" {
		if _, err := os.Stat(path); err != nil {
			return "", errorf("probe_build_failed", "SIGHTMAP_DEVICE_PROBE=%s: %v", path, err)
		}
		return path, nil
	}
	sum := sha256.Sum256(append(append([]byte(nil), probeSource...), probeGraphSource...))
	dir := filepath.Join(CacheDir(), "probe", hex.EncodeToString(sum[:])[:16])
	dylib := filepath.Join(dir, "sightmap-probe.dylib")
	if _, err := os.Stat(dylib); err == nil {
		return dylib, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// Two starts may build at once; each builds in its own directory and the
	// rename is atomic.
	work, err := os.MkdirTemp(dir, "build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	srcM, srcSwift, obj := filepath.Join(work, "probe.m"), filepath.Join(work, "graph.swift"), filepath.Join(work, "probe.o")
	if err := os.WriteFile(srcM, probeSource, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(srcSwift, probeGraphSource, 0o644); err != nil {
		return "", err
	}
	tmp := filepath.Join(work, "sightmap-probe.dylib")
	fail := func(err error, out []byte) error {
		return withHint("probe_build_failed", "check that Xcode's iOS Simulator SDK is installed (`xcrun -sdk iphonesimulator --show-sdk-path`)",
			"probe build failed: %v\n%s", err, tail(string(out), 15))
	}
	if out, err := exec.CommandContext(ctx, "xcrun", "-sdk", "iphonesimulator", "clang", "-arch", "arm64",
		"-mios-simulator-version-min=17.0", "-fobjc-arc", "-c", "-o", obj, srcM).CombinedOutput(); err != nil {
		return "", fail(err, out)
	}
	// swiftc compiles graph.swift and links both into the dylib, with the Swift
	// runtime. The linker's ad-hoc signature is enough for dyld in the
	// simulator; no codesign step, and the app itself is never re-signed.
	if out, err := exec.CommandContext(ctx, "xcrun", "-sdk", "iphonesimulator", "swiftc", "-target", "arm64-apple-ios17.0-simulator",
		"-parse-as-library", "-module-name", "SightmapProbe", "-O", "-emit-library", "-o", tmp, srcSwift, obj,
		"-framework", "UIKit", "-framework", "CoreGraphics", "-framework", "Foundation").CombinedOutput(); err != nil {
		return "", fail(err, out)
	}
	return dylib, os.Rename(tmp, dylib)
}

// ProbeSocketPath is where the probe in udid's app listens.
func ProbeSocketPath(udid string) string {
	sum := sha256.Sum256([]byte("probe\x00" + udid))
	name := "sightmap-probe-" + hex.EncodeToString(sum[:])[:12] + ".sock"
	if p := filepath.Join(os.TempDir(), name); len(p) <= maxSocketPath {
		return p
	}
	return filepath.Join("/tmp", name)
}

// ProbeLaunchEnv is the launch environment that loads the probe. SwiftUI
// builds its view debug graph only when SWIFTUI_VIEW_DEBUG is set at launch.
//
// SIGHTMAP_PROBE_GRAPH in sightmap's own environment is passed on: =json makes
// the probe read the graph through SwiftUI's encoder, the fallback for an iOS
// whose graph layout the Mirror reader no longer knows.
func ProbeLaunchEnv(dylib, socket string) []string {
	env := []string{"DYLD_INSERT_LIBRARIES=" + dylib, "SWIFTUI_VIEW_DEBUG=" + swiftUIDebugMask, "SIGHTMAP_PROBE_SOCKET=" + socket}
	if g := os.Getenv("SIGHTMAP_PROBE_GRAPH"); g != "" {
		env = append(env, "SIGHTMAP_PROBE_GRAPH="+g)
	}
	return env
}

// SWIFTUI_VIEW_DEBUG is a bit mask of what the graph records. Type and value
// come with any non-zero mask; 8 adds position and 16 size.
const swiftUIDebugMask = "27"

// ProbeFieldsNone is Config.ProbeFields to leave app views' stored fields out.
const ProbeFieldsNone = "none"

// ProbeDump is the probe's dump result.
type ProbeDump struct {
	Meta struct {
		Screen Size               `json:"screen"`
		Timing map[string]float64 `json:"timing"`
		// OS is the simulator runtime, e.g. "iOS 26.2".
		OS string `json:"os"`
		// Skipped counts hosting views left out of an onScreen dump.
		Skipped int          `json:"skipped"`
		AX      []*ProbeAX   `json:"ax"`
		Views   []*ProbeView `json:"views"`
	} `json:"meta"`
	Hosts []ProbeHost `json:"hosts"`
}

// ProbeAX is one in-process accessibility node; F is its screen frame.
type ProbeAX struct {
	Class  string     `json:"cls"`
	El     bool       `json:"el"`
	F      [4]float64 `json:"f"`
	ID     string     `json:"id"`
	Label  string     `json:"label"`
	Value  string     `json:"value"`
	Traits uint64     `json:"traits"`
	Ptr    string     `json:"ptr"`
	// Secure is set on a password field.
	Secure bool       `json:"secure"`
	Kids   []*ProbeAX `json:"kids"`
}

// ProbeView is one UIView; F is its frame in its window.
type ProbeView struct {
	Class string       `json:"cls"`
	Ptr   string       `json:"ptr"`
	F     [4]float64   `json:"f"`
	ID    string       `json:"id"`
	Kids  []*ProbeView `json:"kids"`
}

// ProbeHost is one SwiftUI hosting view and its debug graph.
type ProbeHost struct {
	Info struct {
		Class string     `json:"cls"`
		Ptr   string     `json:"ptr"`
		F     [4]float64 `json:"f"`
		MS    float64    `json:"ms"`
		Bytes int        `json:"bytes"`
		// GraphError says why the probe could not read this host's view graph:
		// which assumption about SwiftUI's private layout failed.
		GraphError string `json:"graphError"`
		// Truncated is set when the graph hit a size limit, so some values (an app
		// view's fields) were left out.
		Truncated bool `json:"truncated"`
	} `json:"info"`
	Graph json.RawMessage `json:"graph"`
}

// ProbeCrash is a dump that ended with the app gone while SwiftUI serialized
// the graph of a hosting view of Class.
type ProbeCrash struct {
	Class string
	Err   error
}

func (e *ProbeCrash) Error() string {
	return fmt.Sprintf("the app exited while SwiftUI serialized the view graph of a %s (%v)", e.Class, e.Err)
}

// ProbeRequest sends one command to the probe at socket. A dump's progress
// lines are read past; if the connection drops after one, the error is a
// *ProbeCrash naming the host being serialized.
func ProbeRequest(ctx context.Context, socket, cmd string, args map[string]any, out any) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", socket)
	if err != nil {
		return withHint("probe_unreachable", "start the session with --probe, or relaunch the app", "cannot reach the in-app probe at %s (%v)", socket, err)
	}
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		conn.SetDeadline(dl)
	} else {
		conn.SetDeadline(time.Now().Add(30 * time.Second))
	}
	line, _ := json.Marshal(map[string]any{"id": 1, "cmd": cmd, "args": args})
	if _, err := conn.Write(append(line, '\n')); err != nil {
		return errorf("probe_unreachable", "in-app probe: %v", err)
	}
	r := bufio.NewReaderSize(conn, 1<<20)
	var data []byte
	last := ""
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return withHint("probe_timeout", "the app may be busy or stalled; snapshot again",
					"the in-app probe did not finish the dump in time (last host: %s)", cmp.Or(last, "none"))
			}
			if last != "" {
				return &ProbeCrash{Class: last, Err: err}
			}
			return errorf("probe_unreachable", "in-app probe closed the connection: %v", err)
		}
		var progress struct {
			Progress *struct {
				Class string `json:"cls"`
			} `json:"progress"`
		}
		if len(line) < 512 && json.Unmarshal(line, &progress) == nil && progress.Progress != nil {
			last = progress.Progress.Class
			continue
		}
		data = line
		break
	}
	var rep struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  *Error          `json:"error"`
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		return fmt.Errorf("in-app probe: %w", err)
	}
	if !rep.OK {
		if rep.Error == nil {
			rep.Error = &Error{Code: "probe_failed", Message: strings.TrimSpace(string(data))}
		}
		return rep.Error
	}
	if out != nil {
		return json.Unmarshal(rep.Result, out)
	}
	return nil
}
