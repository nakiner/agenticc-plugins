# Panels

A panel is declared in `plugin.json` under `ui` with `"place": "panel"` (tab on the right) or `"place": "settings"` (under the plugin's settings in the desktop app).

When a panel comes into view, agenticc sends an `open` event. The plugin draws the entire panel anew by emitting a `panel` action:

```json
{
  "do": "panel",
  "id": "today",
  "title": "Berlin",
  "elements": [
    {"kind": "text", "text": "**12 °C**, light rain"},
    {"kind": "table", "columns": ["Day", "°C"], "rows": [["Mon", "12"], ["Tue", "9"]]},
    {"kind": "list", "items": [{"id": "n1", "label": "Umbrella", "detail": "from 15:00", "buttons": [{"id": "drop", "label": "Remove"}]}]},
    {"kind": "field", "id": "city", "label": "City", "value": "Berlin", "placeholder": "Name", "lines": 1},
    {"kind": "choice", "id": "unit", "label": "Unit", "options": ["C", "F"], "value": "C"},
    {"kind": "toggle", "id": "wind", "label": "Show wind", "value": true},
    {"kind": "progress", "label": "Loading", "share": 0.4},
    {"kind": "image", "data": "iVBORw0...", "alt": "Radar"},
    {"kind": "button", "id": "refresh", "label": "Refresh", "icon": "refresh", "style": "main", "off": false}
  ]
}
```

## Element kinds

An element has `kind` and the fields of its row, and no other: `elements[0].done: there is no such field in "progress", which has: label, share`.

| `kind` | Fields | Notes |
| --- | --- | --- |
| `text` | `text` (≤ 64 KiB) | Markdown without HTML and without images. Only `https://` links without a username or password are clickable. If a link's label names a different host than its URL, agenticc shows the real host beside it. |
| `table` | `columns` (1–12 strings), `rows` (0–500 rows, each ≤ `columns.length` cells) | Each column header and cell is at most 8 KiB. |
| `list` | `items` (0–500 objects) | Each item has `id` (required, unique in the list, ≤ 256 B), `label` (≤ 8 KiB), optional `detail` (≤ 8 KiB), optional `buttons` (up to 500, unique `id` per item). Clicking an item's button sends `click` with `id` (the button's) and `item` (the list item's `id`). |
| `field` | `id` (required), `label`, `value` (string ≤ 64 KiB), `placeholder`, `lines` (integer height) | Text input. Does not fire events while typing. |
| `choice` | `id` (required), `label`, `options` (1–500 strings, ≤ 8 KiB each), `value` (one of `options`) | Single-choice picker. |
| `toggle` | `id` (required), `label`, `value` (boolean) | On/off switch. |
| `progress` | `label`, `share` (number `0`–`1`, optional) | Without `share`, shows indeterminate activity while work is running. |
| `image` | `data` (a PNG, JPEG or WebP in base64; ≤ 1 MiB of bytes, before base64), `alt` (required, 1 B–8 KiB) | Never a URL: fetch the picture with `http` and give the `body_base64` of `http.done` as `data`. |
| `button` | `id` (required), `label` (required, 1 B–8 KiB), `icon` (one of the 28 icons in [manifest.md](manifest.md)), `style` (`plain` default, `main`, `danger`), `off` (boolean, greys out the button) | Same fields are used for `buttons` inside `list` items and Changes `threads`. |

## Limits

- Total `panel` action size: **4 MiB** (shared with all actions of one event)
- `title`: up to **8 KiB**
- `elements`: up to **200**
- `id`: 1–256 bytes; unique across all interactive elements (`field`, `choice`, `toggle`, `button`) in the panel
- `label`, `placeholder`, `detail`, `alt`, table cells, `choice` options: up to **8 KiB** each
- `text` and `field.value`: up to **64 KiB** each

## Interaction behavior

- **Fields do not send events.** Every `field`, `choice` and `toggle` value is sent together in `values` on the next `click` event in that panel.
- **Preserving typing:** when a panel is redrawn, what the user is currently typing in a `field` is kept unless the new `value` differs from the last `value` the plugin sent.
- **Opening the tab:** in the desktop app and web view, when a `command` event draws a `panel`, its tab opens automatically.
- **Newest work wins:** a panel drawn by an older piece of work does not overwrite one drawn by a newer click or command.

## How panels and UI appear on each surface

| Element | Window and web view | Terminal | Shell |
| --- | --- | --- | --- |
| `ui` button | Button | `/<plugin> <action>` | `agenticc <plugin> <action>` |
| `ui` panel | Tab on the right, or under settings | `/<plugin>`: interactive list (Enter clicks buttons or edits fields) | `agenticc <plugin>` prints it as text |
| `image` | Image | Its `alt` text | Its `alt` text |
| Changes thread | Inline on its diff line | Through `/<plugin>` commands | Through `agenticc <plugin>` commands |

The app on a phone shows only the plugin's `settings`. The web view in a phone's browser has the buttons, the panels (each as a sheet over the page) and dictation, and no settings of plugins.
