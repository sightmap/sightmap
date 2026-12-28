// WebMCP tooling: `browser mcp list` / `browser mcp call`. A growing number of
// pages expose callable actions to an in-browser agent via WebMCP —
// `document.modelContext` with getTools() / executeTool(). These commands
// enumerate and invoke those tools through the standard surface (over the same
// awaited-eval path as `browser eval`), so an agent can call a named action
// instead of driving the page blind, and get a loud, actionable message when a
// page has no WebMCP at all.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/sightmap/sightmap/go/browser"
)

func runMCP(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: browser mcp <list|call> [flags]")
	}
	switch args[0] {
	case "list":
		return runMCPList(args[1:])
	case "call":
		return runMCPCall(args[1:])
	default:
		return fmt.Errorf("browser mcp: unknown subcommand %q (want list|call)", args[0])
	}
}

// ── shared ──────────────────────────────────────────────────────────────────

type mcpToolInfo struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// mcpParam is one top-level property of a tool's input schema, as `mcp list`
// prints it: `name?: type — description`.
type mcpParam struct {
	Name        string
	Type        string
	Required    bool
	Description string
}

// schemaParams reads a tool's input schema's top-level properties, in the order
// the schema declares them. A native surface hands the schema over as a JSON
// string, a polyfill as an object; both are read. A schema it can't read has no
// parameters to show (--json still prints it as it is).
func schemaParams(raw json.RawMessage) []mcpParam {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		raw = json.RawMessage(s)
	}
	var schema struct {
		Properties json.RawMessage `json:"properties"`
		Required   []string        `json:"required"`
	}
	if json.Unmarshal(raw, &schema) != nil || len(schema.Properties) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(schema.Properties))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil
	}
	var params []mcpParam
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return params
		}
		name, _ := tok.(string)
		var rawProp json.RawMessage
		if err := dec.Decode(&rawProp); err != nil {
			return params
		}
		// A property schema may be `true` or `false`, and `items` a tuple array
		// (older drafts). Neither fits this struct, so read it best effort: the
		// parameter still lists, its type "any" where unreadable.
		var prop struct {
			Type        any    `json:"type"`
			Enum        []any  `json:"enum"`
			Items       any    `json:"items"`
			Description string `json:"description"`
		}
		_ = json.Unmarshal(rawProp, &prop)
		params = append(params, mcpParam{
			Name:        name,
			Type:        paramType(prop.Type, prop.Enum, prop.Items),
			Required:    slices.Contains(schema.Required, name),
			Description: prop.Description,
		})
	}
	return params
}

// paramType is a property's type as one short word: an enum lists its values
// (`"asc"|"desc"`), an array names its item type (`string[]`), a union of
// types joins them (`string|null`).
func paramType(typ any, enum []any, items any) string {
	if len(enum) > 0 {
		vals := make([]string, len(enum))
		for i, v := range enum {
			b, _ := json.Marshal(v)
			vals[i] = string(b)
		}
		return strings.Join(vals, "|")
	}
	switch t := typ.(type) {
	case string:
		if t == "array" {
			if m, ok := items.(map[string]any); ok {
				if it, ok := m["type"].(string); ok {
					return it + "[]"
				}
			}
		}
		return t
	case []any:
		names := make([]string, 0, len(t))
		for _, x := range t {
			if s, ok := x.(string); ok {
				names = append(names, s)
			}
		}
		return strings.Join(names, "|")
	}
	return "any"
}

type mcpListResult struct {
	Present bool          `json:"present"`
	Native  bool          `json:"native"`
	Tools   []mcpToolInfo `json:"tools"`
}

type mcpCallResult struct {
	Present bool            `json:"present"`
	Found   bool            `json:"found"`
	Names   []string        `json:"names"`
	Result  json.RawMessage `json:"result"`
	Error   string          `json:"error"`
}

// mcpAbsentError is the loud, actionable message for a page with no WebMCP
// surface — the "absent" arm of the native/polyfilled/absent detection. `browser
// start` launches Chrome with the WebMCP feature on (Google Chrome ships it off;
// Chrome 159 honours --enable-features=WebMCP and ignores the WebMCPTesting name
// upstream documents), so a session without it is an attached Chrome, one
// started with the feature disabled, or a Chrome too old to have it. A page can
// also register tools via its own script.
func mcpAbsentError() error {
	return fmt.Errorf("no WebMCP tools here: document.modelContext is not available on this page.\n" +
		"  'sightmap browser start' turns native WebMCP on (--enable-features=WebMCP); this browser doesn't have it.\n" +
		"  An --attach'ed Google Chrome needs chrome://flags/#enable-webmcp-testing, and Chrome before 150 has none.\n" +
		"  A page can also register tools via its own script; if you expect tools here, confirm it ran.")
}

func mcpConnect(addr, tab, sightmapDir string) (*browser.CDPConn, error) {
	return browser.Connect(resolveCDPAddr(addr, sightmapDir), tab)
}

// ── list ────────────────────────────────────────────────────────────────────

// mcpListScript enumerates the page's WebMCP tools. It distinguishes absent
// (no modelContext) from present, and reports whether the implementation looks
// native (a UA-provided getTools reads as "[native code]") vs a JS polyfill.
const mcpListScript = `(async () => {
  const mc = document.modelContext;
  if (!mc || typeof mc.getTools !== 'function') return { present: false };
  const native = /\[native code\]/.test(Function.prototype.toString.call(mc.getTools));
  const tools = (await mc.getTools()) || [];
  return {
    present: true,
    native: native,
    tools: tools.map(t => ({ name: t && t.name, description: t && t.description, inputSchema: t && t.inputSchema }))
  };
})()`

func runMCPList(args []string) error {
	fs := flag.NewFlagSet("mcp list", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir (keys session lookup)")
	jsonFlag := fs.Bool("json", false, "Emit the full tool list (with input schemas) as JSON")
	if err := parseFlagsInterspersed(fs, args); err != nil {
		return err
	}

	conn, err := mcpConnect(*addrFlag, *tabFlag, *sightmapDirFlag)
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), evalTimeout)
	defer cancel()

	raw, err := browser.EvalJSON(ctx, conn, mcpListScript)
	if err != nil {
		return err
	}
	var res mcpListResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return fmt.Errorf("mcp list: parse page response: %w", err)
	}
	if !res.Present {
		return mcpAbsentError()
	}

	if *jsonFlag {
		out, _ := json.MarshalIndent(res.Tools, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	impl := "polyfilled"
	if res.Native {
		impl = "native"
	}
	if len(res.Tools) == 0 {
		fmt.Fprintf(os.Stderr, "WebMCP present (%s) but no tools registered on this page.\n", impl)
		return nil
	}
	fmt.Fprintf(os.Stderr, "WebMCP (%s) — %d tool(s):\n", impl, len(res.Tools))
	for _, t := range res.Tools {
		fmt.Print(renderToolLine(t))
	}
	fmt.Fprintln(os.Stderr, "(call one with 'browser mcp call <tool> --param name=value ...', or --args '{...}' for nested values; --json for full input schemas)")
	return nil
}

// renderToolLine is one tool as `mcp list` prints it: its name and description,
// then a line per parameter (`name: type — description`, `name?:` when optional).
func renderToolLine(t mcpToolInfo) string {
	var b strings.Builder
	if t.Description != "" {
		fmt.Fprintf(&b, "  %s — %s\n", t.Name, t.Description)
	} else {
		fmt.Fprintf(&b, "  %s\n", t.Name)
	}
	for _, p := range schemaParams(t.InputSchema) {
		opt := ""
		if !p.Required {
			opt = "?"
		}
		if p.Description != "" {
			fmt.Fprintf(&b, "      %s%s: %s — %s\n", p.Name, opt, p.Type, p.Description)
		} else {
			fmt.Fprintf(&b, "      %s%s: %s\n", p.Name, opt, p.Type)
		}
	}
	return b.String()
}

// ── call ────────────────────────────────────────────────────────────────────

// mcpCallScript resolves a tool by name and invokes it: through the tool's own
// execute(args) when it has one (what the WebMCP explainer now specifies), else
// through document.modelContext.executeTool(tool, args) (what browsers ship). It
// reports absent / not-found (with the available names) / a thrown error
// distinctly, so the CLI can fail loudly rather than returning a bare {}.
func mcpCallScript(name, argsJSON string) string {
	nameLit, _ := json.Marshal(name) // safe JS string literal
	return fmt.Sprintf(`(async () => {
  const mc = document.modelContext;
  if (!mc || typeof mc.getTools !== 'function') return { present: false };
  const tools = (await mc.getTools()) || [];
  const name = %s;
  const tool = tools.find(t => t && t.name === name);
  if (!tool) return { present: true, found: false, names: tools.map(t => t && t.name).filter(Boolean) };
  const args = %s;
  // The surface says which argument shape it takes by how it hands over the
  // schema: Chrome before 159 gives inputSchema as a JSON string and wants the
  // arguments as one (refusing an object: "Failed to parse input arguments");
  // Chrome 159 and polyfills give an object and want an object (159 refuses a
  // string). Choosing before the call means a tool never runs twice.
  const input = typeof tool.inputSchema === 'string' ? JSON.stringify(args) : args;
  try {
    let result = await (typeof tool.execute === 'function' ? tool.execute(input) : mc.executeTool(tool, input));
    // Normalize a JSON-string result (native surfaces return one) to an object so the CLI sees one shape.
    if (typeof result === 'string') { try { result = JSON.parse(result); } catch (_) {} }
    return { present: true, found: true, result: result };
  } catch (e) {
    return { present: true, found: true, error: String((e && e.message) || e) };
  }
})()`, nameLit, argsJSON)
}

// kvList collects repeatable --param key=value flags.
type kvList []string

func (l *kvList) String() string { return strings.Join(*l, ",") }
func (l *kvList) Set(v string) error {
	*l = append(*l, v)
	return nil
}

// buildMCPArgs assembles the tool argument object from --args (a JSON object,
// the base) and any --param key=value overrides layered on top. WebMCP tool
// arguments are a JSON object, so a non-object --args is rejected up front with
// an actionable message rather than failing in the page. Each --param value is
// parsed as JSON when possible (so count=3 / watched=true become a number/bool)
// and falls back to a raw string, matching the ergonomics of a hand-driven call.
func buildMCPArgs(argsFlag string, params []string) (string, error) {
	obj := map[string]any{}
	if strings.TrimSpace(argsFlag) != "" {
		if err := json.Unmarshal([]byte(argsFlag), &obj); err != nil {
			return "", fmt.Errorf("--args must be a JSON object (e.g. '{\"query\":\"ATL to LHR\"}'): %w", err)
		}
	}
	for _, p := range params {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			return "", fmt.Errorf("--param %q is not in key=value form", p)
		}
		var decoded any
		if json.Unmarshal([]byte(v), &decoded) == nil {
			obj[k] = decoded
		} else {
			obj[k] = v
		}
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func runMCPCall(args []string) error {
	fs := flag.NewFlagSet("mcp call", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir (keys session lookup)")
	argsFlag := fs.String("args", "", "Tool arguments as a JSON object (default: {})")
	var params kvList
	fs.Var(&params, "param", "Tool arg as key=value (repeatable; value parses as JSON when possible, else string). Merged over --args.")
	jsonFlag := fs.Bool("json", false, "Emit the raw result value as compact JSON")
	if err := parseFlagsInterspersed(fs, args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) != 1 {
		return fmt.Errorf("usage: browser mcp call <tool> [--args JSON] [--param k=v ...]")
	}
	toolName := rest[0]
	argsJSON, err := buildMCPArgs(*argsFlag, params)
	if err != nil {
		return err
	}

	conn, err := mcpConnect(*addrFlag, *tabFlag, *sightmapDirFlag)
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), evalTimeout)
	defer cancel()

	// A native tool is called from the browser's side, as a built-in agent calls
	// it, so the call outlives a document load the tool causes. A tool the browser
	// doesn't list (a polyfilled document.modelContext, or a Chrome without the
	// WebMCP DevTools domain) is called from page script instead.
	if tools, terr := browser.WebMCPTools(ctx, conn); terr == nil {
		for _, t := range tools {
			if t.Name == toolName {
				return mcpCallNative(ctx, conn, t, argsJSON, *jsonFlag)
			}
		}
	}

	raw, err := browser.EvalJSON(ctx, conn, mcpCallScript(toolName, argsJSON))
	if err != nil {
		return err
	}
	var res mcpCallResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return fmt.Errorf("mcp call: parse page response: %w", err)
	}
	if !res.Present {
		return mcpAbsentError()
	}
	if !res.Found {
		if len(res.Names) == 0 {
			return fmt.Errorf("mcp call: tool %q not found (no tools registered on this page)", toolName)
		}
		return fmt.Errorf("mcp call: tool %q not found. Available: %s", toolName, strings.Join(res.Names, ", "))
	}
	if res.Error != "" {
		return fmt.Errorf("mcp call: tool %q threw: %s (args: %s)", toolName, res.Error, argsJSON)
	}

	if len(res.Result) == 0 {
		res.Result = json.RawMessage("null")
	}
	out, failed := renderCallResult(res.Result, *jsonFlag)
	fmt.Println(out)
	// A tool that ran but reported failure (WebMCP isError) is a non-zero exit, so
	// the command is scriptable — the result (with its error content) is still
	// printed above.
	if failed {
		return fmt.Errorf("mcp call: tool %q reported an error (isError)", toolName)
	}
	return nil
}

// mcpCallNative invokes a native tool through the browser's WebMCP domain and
// prints its answer like a page-script call's, plus any document the call loaded
// (to stderr). After a same-origin load the answer is the arrival page's JSON-LD.
func mcpCallNative(ctx context.Context, conn *browser.CDPConn, tool browser.WebMCPTool, argsJSON string, asJSON bool) error {
	resp, err := browser.WebMCPInvoke(ctx, conn, tool, json.RawMessage(argsJSON))
	if err != nil {
		return fmt.Errorf("mcp call: %w", err)
	}
	for _, u := range resp.Navigated {
		fmt.Fprintf(os.Stderr, "(the call loaded %s)\n", u)
	}
	if cerr := resp.Err(); cerr != nil {
		return fmt.Errorf("mcp call: tool %q failed: %v (args: %s)", tool.Name, cerr, argsJSON)
	}
	result := resp.Output
	if len(result) == 0 {
		result = json.RawMessage("null")
	}
	out, failed := renderCallResult(result, asJSON)
	fmt.Println(out)
	if failed {
		return fmt.Errorf("mcp call: tool %q reported an error (isError)", tool.Name)
	}
	return nil
}

// renderCallResult formats executeTool's return value and reports whether the
// tool signalled failure. WebMCP tools return a CallToolResult envelope —
// { content: [{type,text}], isError?, structuredContent? } — which is what both
// native Chrome and sightkick's polyfill produce (sightkick JSON-stringifies its
// own ToolResult, with ok/guidance, into content[0].text). We unwrap that so the
// text/guidance render as themselves rather than a stringified blob, and treat
// isError as failure. A plain (non-envelope) value is printed as-is. --json
// always emits the raw value verbatim.
func renderCallResult(raw json.RawMessage, asJSON bool) (out string, failed bool) {
	// Native Chrome returns the CallToolResult as a JSON *string*; the polyfill
	// returns an object. The call script normalizes this in-page, but if a
	// string-wrapped envelope still arrives, unwrap one JSON-string layer so both
	// shapes render identically. A JSON string literal starts with a quote; a
	// plain-text string result whose contents aren't JSON is printed as-is.
	if len(raw) > 0 && raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if t := strings.TrimSpace(s); json.Valid([]byte(t)) {
				raw = json.RawMessage(t)
			} else {
				if asJSON {
					return string(raw), false
				}
				return s, false
			}
		}
	}

	var top map[string]json.RawMessage
	isEnvelope := json.Unmarshal(raw, &top) == nil && top["content"] != nil

	if asJSON {
		if isEnvelope {
			return string(raw), envelopeIsError(top)
		}
		return string(raw), false
	}

	if !isEnvelope {
		return prettyJSON(raw), false
	}

	var env struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StructuredContent json.RawMessage `json:"structuredContent"`
	}
	_ = json.Unmarshal(raw, &env)

	var b strings.Builder
	for _, part := range env.Content {
		if part.Type != "" && part.Type != "text" {
			continue // only text parts are human-renderable here
		}
		b.WriteString(prettyJSON(json.RawMessage(part.Text)))
		b.WriteByte('\n')
	}
	if len(env.StructuredContent) > 0 {
		b.WriteString(prettyJSON(env.StructuredContent))
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n"), envelopeIsError(top)
}

// envelopeIsError reports whether a CallToolResult envelope's isError is true.
func envelopeIsError(top map[string]json.RawMessage) bool {
	var isErr bool
	if v, ok := top["isError"]; ok {
		_ = json.Unmarshal(v, &isErr)
	}
	return isErr
}

// prettyJSON indents s when it is valid JSON, otherwise returns it unchanged
// (e.g. a plain-text content part that isn't itself JSON).
func prettyJSON(s json.RawMessage) string {
	var v any
	if json.Unmarshal(s, &v) != nil {
		return string(s)
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return string(s)
	}
	return string(out)
}
