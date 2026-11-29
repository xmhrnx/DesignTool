# Designing with AI agents

Design Tool speaks the [Model Context Protocol](https://modelcontextprotocol.io). Any MCP client
(Claude Code, Claude Desktop, other agents) can read and edit designs.

## Connect

**To the open app** (you watch the agent work): the app serves MCP at
`http://127.0.0.1:7600/mcp` while it runs; the "AI ready" badge in the top bar shows it's on.

```bash
claude mcp add --transport http designtool http://127.0.0.1:7600/mcp
```

`DESIGNTOOL_MCP_ADDR=127.0.0.1:7700` moves it; `DESIGNTOOL_MCP=0` turns it off.

**Headless** (no window, for CI or remote agents):

```bash
claude mcp add designtool -- designtool mcp --stdio path/to/file.dtool
```

or over HTTP with `designtool mcp -addr 127.0.0.1:7601 file.dtool`.

**To a shared session** (the agent works with a whole team, possibly remotely): connect to the
host's address, the same one people join with, plus `/mcp`:

```bash
claude mcp add --transport http designtool "http://192.168.1.20:7700/mcp?name=Claude" --header "Authorization: Bearer TOKEN"
```

The Share dialog's "Copy agent setup" button gives this line with the real address and token.
`name` is what people see next to the agent's comments and edits.

## Working as a teammate

People hand work to agents in comments. A comment that says `@Claude`, `@ai` or `@all`
addresses the agent. The loop:

1. `set_agent_name` once (unless the URL already has `?name=`).
2. `wait_for_activity` with `mentionsMe: true`: it returns as soon as someone asks for something
   (or after about 50 s with nothing; call it again with `since` set to the returned `next`).
3. `get_comment` / `get_tree` to understand the request, then edit (`update`, `build`, ...).
4. `render_png` to check the result.
5. `reply_comment` saying what changed, `resolve_comment` when it's done, or ask a question back.

`list_comments` (with `mentionsMe` or `status`) catches up on everything at once;
`get_activity` lists recent comments and edits with their authors; `list_participants` shows
who is online and what each agent last did. Agents can open threads too (`add_comment` on a
layer) to report work or ask for a decision.

## How an agent should work

1. `document_info` — pages, components, variables, selection.
2. `spec_reference` — the layer spec in one page.
3. `build` — create a whole screen in one call from a nested spec.
4. `get_tree` — read layers back with their IDs, in the same spec form.
5. `update` (spec fields) or `patch_node` (raw node JSON) to change things.
6. `render_png` to look at the result (headless and in the app); in the app, `zoom` and the
   built-in `screenshot` show the live canvas.
7. `export_code` for HTML, React, Giode or SVG; `save` to write the `.dtool` file.

Every change is one undo step; `undo` and `redo` work for agents too.

## The layer spec

```json
{
  "type": "frame", "name": "Pricing card", "width": 340,
  "layout": "column", "gap": 16, "padding": 24,
  "fill": "#ffffff", "radius": 16, "shadow": "lg", "stroke": "#e5e7eb",
  "children": [
    {"type": "text", "text": "Pro", "fontSize": 14, "fontWeight": "semibold", "color": "#5546ff"},
    {"type": "text", "text": "Everything you need to ship faster.", "width": "fill", "lineHeight": 1.5},
    {"type": "frame", "name": "CTA", "width": "fill", "layout": "row", "justify": "center",
     "padding": [12, 16], "radius": 10, "fill": "#5546ff",
     "children": [{"type": "text", "text": "Start free trial", "color": "#ffffff", "fontWeight": "semibold"}]}
  ]
}
```

- Sizes are numbers, `"hug"` or `"fill"`; frames with a `layout` hug their content unless sized.
- `fill` is a color, a gradient `{"type": "linear", "angle": 90, "stops": ["#..", "#.."]}`, or a list.
- `shadow` is `sm`, `md`, `lg`, `xl` or `{x, y, blur, spread, color, inner}`.
- `layout` is `row`, `column` or `grid` (with `columns`, `rows`, `rowGap`); `justify` is
  start/center/end/between; `align` is start/center/end/stretch; `gap: "auto"` spaces children apart.
- Instances: `{"type": "instance", "component": "Button", "props": {"Label": "Buy"}}`.
- Variables: `"bind": {"fill": "color/brand"}`.

Errors name the exact spot, e.g. `frame.children[2](blob): unknown layer type "blob"`.

## Tools

Document and pages: `document_info`, `spec_reference`, `add_page`, `set_page`, `rename_page`,
`delete_page`, `duplicate_page`, `set_page_background`.

Layers: `get_tree`, `get_node`, `find_layers`, `build`, `update`, `patch_node`, `set_bounds`,
`delete`, `select`, `get_selection`, `move_layers`, `nudge`, `rotate`, `duplicate`, `group`,
`ungroup`, `align`, `reorder`, `boolean` (union/subtract/intersect/exclude), `flatten`.

Whiteboarding: `add_sticky`, `connect` (connectors follow the layers they join).

Versions: `save_version` (do this before large changes), `list_versions`, `restore_version`.

Components: `create_component`, `create_instance`, `detach_instance`, `reset_instance`,
`add_component_property`, `set_instance_property`, `combine_as_variants`, `set_variant`,
`list_components`.

Variables and styles: `list_variables`, `create_variable_collection`, `add_variable_mode`,
`create_variable`, `set_variable_value`, `bind_variable`, `set_layer_mode`, `delete_variable`,
`list_styles`, `create_style`, `apply_style`.

Comments and team: `list_comments`, `get_comment`, `add_comment`, `reply_comment`,
`resolve_comment`, `get_activity`, `wait_for_activity`, `list_participants`, `whoami`,
`set_agent_name`.

Wireframes: `list_wireframe_kit`, `insert_wireframe`, `insert_template`, `create_frame`.

Files and output: `import` (SVG, PNG, JPEG, Figma JSON, Sketch, `.dtool`, or inline SVG/JSON),
`export_code`, `render_png`, `export_pdf`, `save`, `open`, `undo`, `redo`, `zoom`.

In the app, Giode adds `ui_snapshot`, `screenshot`, `ui_click`, `ui_type`, `ui_pointer`,
`ui_key`, `set_theme`, `window`, `frame_stats` and more, so an agent can also use the
interface itself.
