# Design Tool

A desktop tool for designing interfaces, written in Go with the [Giode](https://github.com/xmhrnx/giode)
UI library. It covers pages, frames, auto layout, components with variants, variables with
modes, a wireframe kit, prototyping with a play mode, whiteboarding (sticky notes, connectors), version history, import
from SVG, Figma and Sketch, and export to HTML/CSS, React, Giode Go code, SVG, PNG, PDF and design
tokens. AI agents can drive all of it over MCP, in
the open app or headless.

![icon](assets/icon/icon-128.png)

The full feature list, with what works today, is in [docs/FEATURES.md](docs/FEATURES.md).
The AI guide is in [docs/AI.md](docs/AI.md).

## Run

Go 1.26.6 or later and the matching Giode v2 CLI. On Linux, Gio needs a C compiler and the Wayland/X11 headers:

```bash
sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev libxcursor-dev libvulkan-dev
```

```bash
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.23-alpha.1
giode run
giode run -- drawing.svg
```

Packages for Windows, macOS and Linux build with the Giode CLI, which reads `giode.toml`:

```bash
giode build desktop
```

`giode build windows-installer` and `giode build dmg` make the installers, styled in
`giode.toml` with the pictures in `assets/installer/`.

Use the Giode CLI for builds and tests. It translates the `.gox` views through a temporary
Go compiler overlay. Plain `go run` and `go test` skip those views. Use `giode dev` for live reload.
Ctrl/⌘+scroll zooms everywhere. Giode also enables trackpad pinches on macOS and Linux.

## Desktop releases

Push a version tag such as `v1.0.2` to run the [desktop release workflow](.github/workflows/release.yml).
It tests the tagged commit and builds Linux x86-64 DEB and RPM packages, a Windows x64
installer and a universal macOS DMG. The packages are unsigned. After both jobs succeed,
the workflow creates the GitHub release or updates its matching assets on a rerun.

## Working together

**Share** (top bar) hosts the open file: other people join with the address and token it shows
(Share ▸ Join a session, or `designtool join -token TOKEN host:7700`), and AI agents connect to
`http://host:7700/mcp?name=Claude` with `Authorization: Bearer TOKEN`. Everyone sees each other's
cursors and selections; edits and comments arrive live. For a server that stays up without a
window, run `designtool serve -token TOKEN file.dtool` (it saves to the file as people work;
`-tls-cert`/`-tls-key` serve HTTPS).

**Comments**: press C and click the canvas, write in the Chat tab, @mention people or `@ai`.
Agents read and answer them; the [AI guide](docs/AI.md) shows the teammate loop.

## Command line

```bash
designtool                      # the app
designtool file.dtool           # the app, with a file
designtool mcp --stdio file.dtool   # headless MCP server for agents
designtool export -format react -out ./out file.dtool
designtool export -format png -scale 2 -out shot.png file.dtool
designtool export -format pdf -out screens.pdf file.dtool
designtool serve -addr 0.0.0.0:7700 -token TOKEN file.dtool   # shared session, headless
designtool join -name Grace -token TOKEN 192.168.1.20:7700     # the app, joined to a session
```

## Using it

| Do | How |
| --- | --- |
| Tools | V move, F frame, Shift+S section, R rectangle, O ellipse, L line, Shift+P polygon, Shift+X star, P pen, T text, S sticky note, X connector, C comment, H hand |
| Navigate | scroll to pan, space+drag or middle drag, Ctrl/⌘+scroll to zoom, Shift+1 fit, Shift+2 selection, Ctrl/⌘+0 100 % |
| Select | click, Shift+click, drag a marquee, double click to go inside groups or edit text, Ctrl/⌘+click to pick the innermost layer, Esc to go back out |
| Edit | drag to move (into frames too), Alt+drag duplicates, handles resize (Shift keeps ratio, Alt from center), drag just outside a corner to rotate, arrows nudge |
| Find layers | Ctrl/⌘+F searches the page by name or text, with a layer type filter. Use ↑/↓ to preview and Enter to reveal. |
| Match styles | Ctrl/⌘+Shift+C copies one layer’s style. Ctrl/⌘+Shift+V applies it to the selection. |
| Sample color | I then click to apply a color to selected layers or copy its hex value with no selection. |
| Structure | Ctrl/⌘+G group, Ctrl/⌘+Alt+G frame, Shift+A auto layout, Ctrl/⌘+Alt+K component, Alt+Shift+U/S/I/X boolean union/subtract/intersect/exclude |
| Vectors | Enter edits points, Ctrl/⌘+E flattens a shape to a vector |
| View | Ctrl+⌘+F (macOS) or F11 full screen, Ctrl/⌘+Alt+O outline, Shift+M minimap, Shift+R rulers (drag guides out of them), Ctrl/⌘+Alt+Enter present |
| Versions | Ctrl/⌘+Alt+Shift+S saves a version; File ▸ Version history restores one |
| Comments | C to place one, Shift+C to show or hide pins, Ctrl/⌘+Alt+C for the Chat tab |
| Share | Ctrl/⌘+Alt+S to host or join a live session |
| Everything else | Ctrl/⌘+K command palette, Ctrl/⌘+/ shortcut list, right click on the canvas |

The left panel has the pages and layers, the Assets tab (components and styles) and the Kit tab
(wireframe blocks, screen templates, device frames). The right panel has the Design inspector,
Prototype interactions and live Code for the selection.

## Layout of the code

```
main.go                 entry point → internal/cli
assets/                 app icon (SVG + PNGs on a white tile), UI icon set (SVG)
docs/                   feature list, AI guide
internal/               no UI imports; unit tested
  geom/                 vectors, rectangles, affine transforms, SVG path parsing, flattening, dashes,
                        boolean operations, path point editing
  model/                the document: pages, nodes, paints, effects, text, auto layout, components, variables, styles
  editor/               every change: transactions, undo/redo, structure, components, variables, styles, clipboard
  autolayout/           auto layout engine, group fitting, constraints, text measuring interface
  spec/                 the compact layer spec agents and templates build with
  hittest/              picking layers under the pointer and in marquees
  wireframe/            wireframe blocks, screen templates, device presets
  codegen/              HTML/CSS, React, Giode, SVG, PDF, tokens generators (+ shared helpers)
  importer/             SVG, Figma JSON and Sketch importers
  raster/               headless renderer for PNG export and agents
  ingest/               opening files and importing them into a document
  agent/                MCP tools over the editor, with per-agent identity
  activity/             the feed of comments and edits agents read and wait on
  team/                 who is in a session: people and agents, presence
  collab/               live sessions: server (HTTP + server-sent events + /mcp) and client
  fileio/ prefs/ cli/   file format, recent files and autosave, command line
ui/                     GOX views alongside Go state, event handling and canvas rendering
  canvas/               canvas element; render/ (cached scene), overlay/ (selection, guides, rulers), tools/, viewport/
  panels/left, right/   side panels, with the Design tab sections in right/inspector/
  shell/                menu bar, tool strip, zoom menu, status bar, canvas menu
  commands/             every command with its shortcut (menus, shortcuts and palette use it)
  dialogs/ widgets/     modal windows; small controls
  session/ theme/       shared app state; light and dark palettes
```

## Tests

```bash
giode fmt -check .
giode test -vet=all ./...
giode test -race -short ./...
```

The full suite checks geometry performance. The race run uses short mode to skip timing checks.

See the [design app comparison and stress tests](docs/DESIGN_REVIEW.md) for benchmark results and reproduction steps.
