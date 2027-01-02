# `plugin.json` manifest reference

A plugin is a folder whose name matches `"name"` in `plugin.json`. Some parts are data (skills, commands, agents, hooks, MCP servers, most connections), and some need code (a JavaScript script, a WebAssembly module, or both).

agenticc draws every button, panel and setting itself. One manifest works in the desktop app, the web view, the terminal chat and the shell. A plugin has no HTML of its own.

## Folder layout

```text
<profile>/plugins/<name>/
├── plugin.json               manifest (required)
├── main.js                   script, if declared in code.js
├── plugin.wasm               WebAssembly module, if declared in code.wasm
├── skills/<skill>/SKILL.md   and the skill's own files
├── commands/<command>.md     ready prompts
├── agents/<agent>.md         custom agents
├── bin/…                     programs that hooks or MCP servers run
├── hooks/…                   hook scripts
├── data/…                    data files for MCP servers or hooks
└── kv.json                   written by agenticc for the kv store
```

## Parsing rules

- **Maximum size:** 64 KiB.
- **Strict JSON:** unknown fields, duplicate keys, wrong types or values past their limit refuse the plugin. Errors name the field, for example: `plugin.json: settings[0].kind: "colour" is not one of bool, choice, integer, number, text, list, secret`.
- **Part names:** 1–64 lower-case ASCII letters, digits and hyphens, beginning with a letter or digit (`^[a-z0-9][a-z0-9-]{0,63}$`), unique in their list, unless stated otherwise.
- **Readable text:** one line, no control characters but a tab, and none that change the direction of text (`U+202E` and the like).
- **What runs or is reached** (commands, arguments, `env` and header values, addresses, paths, `version`, `client_id`, scopes): no invisible characters at all, such as a zero-width space.
- **Placeholders:** `${plugin}` is the plugin's folder in `command`, `args` and `env` of an MCP server and in a hook's command. `${secret.<key>}` belongs in headers and bodies (see [settings-and-secrets.md](settings-and-secrets.md)). A connection has [others](connections.md). Any other `${…}` in an MCP server or a connection is an error.
- **Named files have to be there:** the files of `code`, `skills`, `commands` and `agents`, and what `${plugin}/…` names in a hook or an MCP server. Otherwise the plugin is not installed, and the error names the field: `plugin.json: skills[0]: the plugin has no file skills/plan/SKILL.md`.
- **Relative paths:** plain paths with `/`, up to 255 bytes, no `..`, none of `\ : * ? " < > |`, no segment starting with `.` or ending with `.` or a space, and no Windows reserved device names (`CON`, `PRN`, `AUX`, `NUL`, `COM1`–`COM9`, `LPT1`–`LPT9`).
- **Addresses (`https://`):** up to 2,048 bytes, no username or password, no spaces or control characters, valid port if present; the host in ASCII, another alphabet written `xn--…`. (`mcp[].url` also allows `http://localhost` and loopback IPs.)

The JSON Schema lives in `schema/`.

## Top-level fields

A plugin must have `code` or at least one part (`tools`, `settings`, `actions`, `ui`, `speech`, `auth`, `files`, `mcp`, `skills`, `commands`, `agents`, `hooks`, `connections`, `programs`).

| Field | Type | Required | Limits and default |
| --- | --- | --- | --- |
| `api` | integer | yes | `2`. Older versions are refused; newer ones ask the user to update agenticc. It gets a new number only when something that exists would mean something else, and from agenticc 1.0.0 on agenticc goes on running plugins of every `api` since 2. What is only new comes with a version of `agenticc`, the next field. |
| `agenticc` | string | no | The least version of agenticc that runs the plugin, three numbers: `"0.9.7"`. It is read before the other fields, so an older agenticc asks for an update instead of complaining about a field. See below. |
| `name` | string | yes | Part name (`a-z`, `0-9`, `-`, 1–64 chars), not `agenticc`. Must match the folder name. With `connections` or `programs` it begins with a letter and is not `custom`. |
| `version` | string | yes | Free text, 1–64 characters, one line. (Publishing in this repository requires `X.Y.Z` or `X.Y.Z-prerelease`; see [publishing.md](publishing.md).) |
| `title` | string | no | Display name, up to 100 characters, one line, not `agenticc`, also not with invisible characters in it. |
| `about` | string | no | Short summary, up to 500 characters, one line. |
| `license` | string | no | Licence identifier or short text, up to 100 characters, one line. |
| `homepage` | string | no | `https://` address, up to 2,048 bytes. |
| `web_search` | string | no | Only for a web search plugin: the service it asks, `searxng` (or `brave`, `exa`, which are known by their host without it). From agenticc 0.9.9. See [tools-and-wasm.md](tools-and-wasm.md). |
| `code` | object | no | Programs to run (see below). |
| `permissions` | string[] | no | Up to 64 entries. Requires `code`. See [permissions.md](permissions.md). |
| `tools` | object[] | no | Up to 64 tools for the model. Requires `code.wasm`. See [tools-and-wasm.md](tools-and-wasm.md). |
| `settings` | object[] | no | Up to 64 settings. See [settings-and-secrets.md](settings-and-secrets.md). |
| `actions` | object[] | no | Up to 64 commands. Requires `code`. See below. |
| `ui` | object[] | no | Up to 16 buttons and panels. Requires `code`. See below. |
| `speech` | object | no | `{}`: the module turns recordings into text. Requires `code.wasm` and `microphone` permission. See [speech-and-files.md](speech-and-files.md). |
| `auth` | object | no | Browser OAuth/device login. Requires `code` and at least one `net:<host>` permission, or a connection that uses it. See [auth.md](auth.md). |
| `files` | object[] | no | Up to 64 large files (16 before agenticc 0.9.9), downloaded when the person asks. Requires `code.wasm`. See [speech-and-files.md](speech-and-files.md). |
| `mcp` | object[] | no | Up to 16 MCP servers. See [parts.md](parts.md). |
| `skills` | string[] | no | Up to 200 part names (`skills/<name>/SKILL.md`). See [parts.md](parts.md). |
| `commands` | string[] | no | Up to 200 part names (`commands/<name>.md`). See [parts.md](parts.md). |
| `agents` | string[] | no | Up to 200 part names (`agents/<name>.md`). See [parts.md](parts.md). |
| `hooks` | object[] | no | Up to 64 command hooks. See [parts.md](parts.md). |
| `connections` | object[] | no | Up to 16 connections: programs that speak ACP, and addresses. See [connections.md](connections.md). |
| `programs` | object[] | no | Up to 16 connections to programs that the script speaks to. Requires `code.js`. See [connections.md](connections.md). |

### When to write `agenticc`

This documentation describes the format of agenticc **0.9.7**. An older version takes many of these manifests too and then fails while the plugin works, because it knows other names of actions and elements. So write `"agenticc": "0.9.7"`, which `tools/check` holds you to, whenever the plugin

- has a script, or a module that answers events,
- has `speech`, `connections`, `programs`, `pass_env`, `platforms`, or `min`/`max` of a `number`.

Write `"agenticc": "0.9.9"`, which is checked too, for `when` in `files`, `options` of a `list`, more than 16 `files`, `web_search`, or `body_secrets` of an `http` action, which the check does not see.

A module with tools alone, and plain skills, commands, agents, hooks and MCP servers without those fields need none.

## `code`

| Field | Type | Limits and default |
| --- | --- | --- |
| `js` | string | Relative path to one JavaScript file, up to 1 MiB. |
| `wasm` | string | Relative path to one WASI preview 1 WebAssembly module, up to 32 MiB. |
| `memory_mb` | integer | Module memory limit, 1–512. Default: `64`. Requires `code.wasm`. |

A plugin may have both `js` and `wasm`. Routing is fixed:

- `tools` and `speech` always go to `code.wasm`.
- Events (`open`, `click`, `command`, `settings`, `http.done`, `login.done`, `store.value`, `changes.updated`, `changes.comment`) go to `code.js`. Only a plugin without `code.js` receives events in `code.wasm`. `audio` and what follows from it always go to the module of a `speech` plugin.

## `actions`

Commands the plugin exposes. Each action works in three places: a UI button, `/<plugin> <action> …` in a chat, and `agenticc <plugin> <action> …` (or `agenticc plugin run <plugin> <action> …`) in a shell. Up to 64 actions; requires `code`.

```json
{
  "api": 2,
  "name": "example",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "actions": [
    {
      "name": "add",
      "about": "Add a note",
      "args": [
        {"name": "kind", "kind": "choice", "options": ["idea", "bug"]},
        {"name": "text", "kind": "text", "optional": true}
      ]
    }
  ]
}
```

| Field | Type | Required | Limits and rules |
| --- | --- | --- | --- |
| `name` | string | yes | Part name, unique in `actions`. `help` is reserved by agenticc. |
| `about` | string | yes | Up to 200 characters, one line. |
| `args` | object[] | no | Up to 16 positional arguments. An optional argument may only be followed by optional arguments. |

Each entry in `args`:

| Field | Type | Required | Limits and rules |
| --- | --- | --- | --- |
| `name` | string | yes | Part name, unique in the action's `args`. |
| `kind` | string | yes | One of `text`, `integer`, `choice`, `file`, `place`. |
| `about` | string | no | Up to 200 characters, one line. |
| `options` | string[] | for `choice` | 1–100 unique non-empty one-line strings, each up to 100 characters. Allowed only when `kind` is `choice`. |
| `optional` | boolean | no | Default: `false`. |

How arguments reach the code in the `command` event's `args` object:

| `kind` | Value in `event.args[name]` | Notes |
| --- | --- | --- |
| `text` | string | If this is the last argument, it receives the rest of the line (spaces included). |
| `integer` | number (64-bit integer) | Parsed in base 10. |
| `choice` | string | Must match one of `options`. |
| `file` | object | User-named regular file, up to 512 MiB (not available in the web view). For a script: `{"name": "a.txt", "size": 5, "text": "…"}` (UTF-8, up to 1 MiB). For a module: `{"name": "a.wav", "size": 12345, "path": "/in/1/a.wav"}` (read-only under `/in`). A plugin with both gets the file in the script. |
| `place` | object | Parsed from `file:line` or `file:first-last` inside the workspace (UTF-8 text file up to 16 MiB). Delivered as a `place` object (see [changes.md](changes.md)). Requires the `changes` permission. |

## `ui`

Buttons and panels drawn by agenticc. Up to 16 entries; requires `code`.

```json
{
  "api": 2,
  "name": "example",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "actions": [{"name": "refresh", "about": "Read again"}],
  "ui": [
    {"place": "composer", "id": "again", "label": "Refresh", "icon": "refresh", "action": "refresh"},
    {"place": "panel", "id": "main", "label": "Example", "icon": "info"}
  ]
}
```

| Field | Type | Required | Limits and rules |
| --- | --- | --- | --- |
| `place` | string | yes | Button places: `composer`, `message`, `changes`. Panel places: `panel`, `settings`. |
| `id` | string | yes | Part name, unique across all entries in `ui`. |
| `label` | string | yes | Up to 40 characters, one line. |
| `icon` | string | no | One of the 28 built-in icon names below. |
| `action` | string | for buttons | Must be absent on panels. For buttons: the name of an action in `actions` that has no required arguments, or `speech.toggle` (only on a `composer` button when `speech` is declared). |

Where each `place` appears:

| `place` | Kind | Where it appears |
| --- | --- | --- |
| `composer` | button | Row under the chat input field |
| `message` | button | Action row under a chat message; the `command` event adds `message: {"role", "text"}` |
| `changes` | button | Above the diff in Changes |
| `panel` | panel | A tab on the right side |
| `settings` | panel | Under the plugin's settings section (desktop app) |

Built-in `icon` names (28):

`activity`, `archive`, `branch`, `chat`, `check`, `clock`, `code`, `copy`, `diff`, `file`, `folder`, `info`, `key`, `microphone`, `monitor`, `moon`, `palette`, `pencil`, `phone`, `plug`, `refresh`, `search`, `settings`, `shield`, `sparkles`, `sun`, `terminal`, `warning`.

## Full names and collisions

agenticc prefixes every part with the plugin's name so plugins cannot take built-in names or clash with each other:

| Part | Full name | Extra limit |
| --- | --- | --- |
| tool | `plugin__<plugin>__<tool>` | Full name at most 64 characters |
| MCP server | `<plugin>_<server>` | |
| MCP tool | `mcp__<plugin>_<server>__<tool>` | |
| skill, prompt command, agent | `<plugin>:<name>` (typed `/<plugin>:<name>` for commands) | |
| connection | `<plugin>_<id>:<kind>`, or `<plugin>:<kind>` | See [connections.md](connections.md#names) |
| action | `/<plugin> <action>` in chat, `agenticc <plugin> <action>` in shell | |

The plugin's own name stands alone only for `actions`, `panel` UI entries and a connection whose `id` it is. A plugin that declares `actions` or a `panel` cannot be installed if its `name` matches a built-in command. If agenticc adds a built-in command with that name later, the built-in command wins and the plugin remains reachable through `agenticc plugin run <plugin> <action>`.
