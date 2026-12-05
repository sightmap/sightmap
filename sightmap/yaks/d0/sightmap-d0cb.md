---
id: sightmap-d0cb
title: 'browser start: --extensions should be additive to the overlay + per-path Abs'
status: hairy
type: bug
priority: 2
created: '2026-09-02T12:59:17Z'
parent: sightmap-5a89
tags:
- browser
- dx
---

Two coupled footguns in cmd_browser_start.go extension handling, hit loading multiple extensions into a CfT instance (sightmap overlay + sightkick + a Web Store tool):

1. REPLACES the overlay: the built-in overlay is auto-extracted/loaded ONLY in the 'extPath == ""' branch, so passing --extensions <x> silently DROPS the sightmap overlay, and --disable-extensions-except=<x> disables everything else. Users must know to re-add ~/.sightmap/extension by hand. Fix: always ensureExtension() and PREPEND the overlay to the load list (append --extensions to it), with an opt-out (--no-overlay) for the rare case.

2. Whole-string filepath.Abs: --extensions is comma-separated, but filepath.Abs() runs on the ENTIRE string, so any RELATIVE path in the list gets cwd prepended to the whole comma-joined string (mangled). Fix: split on comma, Abs each entry, rejoin — then it works with relative paths too.

Net desired: 'browser start --extensions A,B' loads overlay+A+B (all allowed by --disable-extensions-except), abs-or-rel. Surfaced installing overlay + sightkick dist + the WebMCP store extension (unpacked) together.
