# Design Tool — Feature List

The full scope of what a professional interface design tool needs, with what this codebase
does today.

Legend: **[x]** working · **[~]** partial (see note) · **[ ]** planned

## 1. Documents and files
- [x] Native `.dtool` format: indented JSON (gzip also read), versioned schema, readable by people and agents
- [x] New, open, save, save as; atomic writes (a crash mid-save keeps the old file)
- [x] Multiple pages: add, rename, duplicate, reorder, delete
- [x] Per-page canvas color
- [x] Autosave of unsaved work every 45 s, offered back on the next start
- [x] Recent files (File ▸ Open recent)
- [x] "Open with" file association through `giode.toml`
- [x] Version history: named versions saved inside the file (File ▸ Save version, Version history); restoring is one undoable change that reaches collaborators, and saves the current state first
- [ ] Several documents open in tabs
- [x] Live collaboration: host the open file from the app (Share) or headless (`designtool serve`); others join with an address and token, from the app or `designtool join`
- [x] Changes stream to everyone as they're committed; concurrent edits merge per layer (last writer wins), new layers and comment replies from different people never get lost
- [x] Presence: everyone's cursor, selection and name on the canvas; avatars of who's here in the top bar; AI agents show what they last did
- [x] Token-protected HTTP with optional TLS; reconnects and catches up after drops
- [~] Undo is per person, but undoing a layer someone else changed since restores your version of it
- [x] Comments pinned to layers (they move with them) or canvas points, with replies, @mentions, resolve/reopen, delete; saved in the file
- [ ] Shared team libraries (publish and consume components, variables, styles)

## 2. Canvas and navigation
- [x] Infinite GPU canvas (Gio): pan with scroll, space+drag, middle drag or the hand tool; zoom with Ctrl/⌘+scroll or a trackpad pinch (pinch on macOS and Linux needs a build made with `giode build`)
- [x] Zoom in/out steps, 100 %, zoom to fit, zoom to selection; camera remembered per page
- [x] Rulers (Shift+R) that mark the selection's extent
- [x] Pixel grid from 800 % up
- [x] Snapping to the edges and centers of siblings and the parent, with guides; whole-pixel positions
- [x] Frame names above top-level frames, sections and components
- [x] Viewport culling and cached layer recordings, with [large-document benchmarks](DESIGN_REVIEW.md#stress-results)
- [x] Hit testing that follows rotation, flips, clipping, locked and hidden layers
- [x] Guides dragged out of the rulers; layers snap to them
- [x] Outline view mode (Ctrl/⌘+Alt+O)
- [x] Minimap (Shift+M)

## 3. Layers and objects
- [x] Frames with device presets (phones, tablets, desktops, watch, social, paper, slides)
- [x] Sections, groups, ungroup, frame selection
- [x] Rectangles with per-corner radii, ellipses, lines, polygons, stars
- [x] Vector paths (any SVG path data); pen tool with curves (drag to pull handles; Shift constrains to 45°); Enter edits the points of any vector, Ctrl/⌘+E flattens shapes to vectors
- [x] Text: family, size, weight, italic, line height, alignment, decoration, case, auto width / auto height / fixed
- [x] Letter spacing, drawn on the canvas and exported
- [x] Images as image fills (fill, fit, crop, tile, stretch), from file import, paste or drag and drop
- [x] Layers panel: virtualized tree, rename (double click), show/hide, lock, select, reveal the canvas selection
- [x] Find layers (Ctrl/⌘+F) searches names and text on the current page, filters by type and reveals nested results
- [x] Reordering and reparenting on the canvas (drag into frames, auto-layout reordering), with the Arrange commands, and by drag and drop in the layers tree
- [x] Copy, cut, paste (layers travel as JSON on the system clipboard; pasted SVG markup imports), duplicate, delete
- [x] Bring forward / backward / to front / to back
- [x] Align (6 ways) and distribute (2 ways)
- [x] Flip, rotate (handle or field; Shift snaps to 15°)
- [x] Opacity
- [~] Blend modes are stored, exported and used by the PNG renderer; the live canvas draws them as normal
- [x] Clip content (frame masks)
- [x] Boolean operations: union, subtract, intersect, exclude (Arrange menu, Alt+Shift+U/S/I/X)
- [x] Bézier point and handle editing
- [ ] Arbitrary masks, rich text with mixed styles

## 4. Styling
- [x] Several fills per layer: solid, linear gradient (any number of stops), radial gradient, image
- [x] Several strokes: weight, inside / center / outside, dashes
- [~] Stroke caps and joins are stored and exported; the canvas uses Gio's defaults
- [x] Drop shadows and inner shadows
- [~] On the canvas, shadows are approximated with layered shapes and blurs are not drawn; PNG export renders true Gaussian shadows and layer/background blurs
- [x] Color picker (saturation/brightness, hue, presets), hex and opacity fields
- [x] Shared fill, text and effect styles: create and apply from the inspector or the Assets tab (and the AI tools); edits update every layer using them
- [x] Document colors in the color picker
- [x] Eyedropper (I) samples a rendered color for fills or open-path strokes and copies hex when nothing is selected
- [x] Copy style (Ctrl/⌘+Shift+C) and paste style (Ctrl/⌘+Shift+V) across multiple layers in one undo step

## 5. Auto layout and constraints
- [x] Auto layout: vertical or horizontal, gap, padding, main- and cross-axis alignment, space between, wrap (rows)
- [x] Child sizing: fixed, hug contents, fill container; min/max sizes in the engine
- [x] Absolutely positioned children inside auto layout
- [x] Dragging layers into an auto-layout frame inserts them where they are dropped, with an insertion line
- [x] Constraints: left, right, left & right, center, scale (and the vertical counterparts), applied on resize; groups scale their content
- [x] Layout grids (columns, rows, square) with inspector controls
- [x] Grid frames: columns, rows, column and row gaps; exported as CSS grid and `giode.Grid`

## 6. Components and design systems
- [x] Create component from a frame or any selection (Ctrl/⌘+Alt+K)
- [x] Instances follow their main component; local overrides survive later component edits
- [x] Detach, reset overrides, go to main component
- [x] Component sets with variants; variant pickers on instances
- [x] Component properties: text (one click turns the texts inside a component into properties), boolean visibility and instance swap in the engine and the AI tools
- [x] Assets tab: search components, click to place an instance
- [x] Variables: collections, modes (e.g. Light/Dark), color, number, string and boolean values, aliases
- [x] Bind variables to fill, stroke, corner radius, gap, padding, opacity, size, text, visibility, font size, stroke weight
- [x] Pick a variable mode per frame to preview themes in place
- [x] Variables dialog to edit collections, modes and values

## 7. Wireframing
- [x] Grayscale wireframe kit: navbar, tabs, sidebar, footer, breadcrumbs, buttons, text field, checkbox, toggle, search, sign-in form, card, image placeholder, avatar, list, table, hero, stat tile, paragraph, modal, toast
- [x] Screen templates: landing page, dashboard, mobile sign in, settings
- [x] Everything in the kit is built with auto layout, so it resizes properly
- [x] Sticky notes (S) in seven colors and connectors (X; Shift for elbow routes) that attach to layers and follow them, with arrowheads

## 8. Prototyping
- [x] Interactions per layer: on click / hover / press / drag / after delay → navigate, open overlay, back, close, open link
- [x] Transitions stored per interaction: instant, dissolve, slide in, push, smart animate
- [x] Flow starting points
- [x] Presentation (play) mode with flows, transitions, back and restart (Ctrl/⌘+Alt+Enter)
- [ ] Scroll behavior, fixed elements

## 9. Import
- [x] SVG: paths, shapes, groups, transforms, text, fills and strokes, gradients, `<use>`, CSS `<style>` rules, embedded images
- [x] Figma REST API JSON (`GET /v1/files/:key` or `/nodes`): pages, frames, shapes, vectors, text, fills, strokes, effects, auto layout, constraints, components, instances, component properties, interactions, styles
- [~] Figma image fills arrive as placeholders (the API doesn't include image bytes)
- [x] `.dtool` files into the current document, and pasted layer JSON
- [x] PNG and JPEG images, by dialog, paste or drag and drop
- [x] Sketch (`.sketch`): pages, layers, symbols and instances with text overrides, shared styles, images, smart layout
- [ ] Penpot, Adobe XD

## 10. Export and code generation
- [x] HTML + CSS: flexbox for auto layout, absolute positioning elsewhere, variables as CSS custom properties with `[data-mode]` blocks
- [x] React (TSX): components become React components with props for their text and boolean properties; instances render as `<Component …/>`
- [x] Giode (Go): `giode.Box/Row/Stack/Text` with `giode.Styles`, shapes on `giode.Canvas`; components become Go functions
- [x] SVG of any selection
- [x] PNG at 1×–4× through the headless renderer
- [x] Design tokens JSON (W3C draft format) from variables and styles
- [x] Code tab with live code for the selection and a copy button
- [x] Vector PDF export (one page per frame, real text with embedded fonts)

## 11. AI and automation
- [x] MCP server inside the app (`http://127.0.0.1:7600/mcp`): agents create and edit designs live while you watch
- [x] Headless MCP server (`designtool mcp --stdio` or `-addr`) for agents without a display
- [x] Compact layer spec: one `build` call creates a whole screen; `get_tree` reads it back in the same form
- [x] 60+ tools: document info, pages, tree, find, build, update, patch, bounds, delete, move, nudge, rotate, duplicate, group, align, reorder, boolean, flatten, sticky notes, connectors, versions, PDF export, components, instances, variants, properties, variables, modes, styles, wireframe kit, templates, device frames, import, code export, PNG render, undo/redo, selection, zoom, save, open
- [x] Giode's built-in tools as well: UI snapshot, screenshots, clicks, typing, theme switching, frame stats
- [x] Command-line export: `designtool export -format html|react|giode|svg|png|pdf|tokens file.dtool`
- [x] Agents as teammates: comments are readable and writable by agents (`list_comments`, `add_comment`, `reply_comment`, `resolve_comment`); `wait_for_activity` lets an agent wait for requests (@its name, @ai, @all) and keep working in a loop
- [x] Every agent has its own name (`?name=` on the MCP URL, its MCP client name, or `set_agent_name`); its comments and edits are credited to it
- [x] Remote agents connect to the shared session's `/mcp` with the session token, from anywhere the server is reachable
- [ ] In-app AI chat panel

## 12. Editing ergonomics
- [x] Undo/redo of every change; each gesture (drag, resize, typing a text) is one step
- [x] Keyboard shortcuts for every tool and command, shown in menus, the palette and a shortcuts sheet
- [x] Right-click menu on the canvas
- [x] Right-click menu in the layers tree
- [x] Multi-select, marquee, Shift-click, select all, double click to enter groups and edit text, Ctrl/⌘-click to pick deep
- [x] Resize handles (Shift keeps the ratio, Alt resizes from the center); edges resize along their whole length; rotation zone outside corners
- [x] Alt-drag duplicates
- [x] Nudge with the arrow keys (Shift for 10)
- [x] Inspector number fields with math (`120+16`, `*2`) and drag-to-scrub labels
- [x] Command palette (Ctrl/⌘+K)
- [ ] Plugin API

## 13. App
- [x] White light theme by default, dark theme (Ctrl/⌘+Shift+D or View ▸ Theme)
- [x] Following the system theme (View ▸ Theme ▸ System)
- [x] The system's own window frame, colored like the app (light or dark with the theme); on macOS the top bar runs under the title bar beside the traffic lights; the window title follows the document
- [x] Installers in the app's look: a Windows setup with its own pictures, texts, shortcut choices and a firewall rule for sharing; a macOS disk image with a background
- [x] App icon on a white tile (SVG source and PNGs from 16 to 1024 px)
- [~] Desktop packages through the Giode CLI (`giode build desktop`); built and run on Linux here, not yet packaged for Windows/macOS
- [ ] Web build
