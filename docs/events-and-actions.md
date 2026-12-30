# Events and actions

Plugin code communicates with agenticc by receiving **events** and emitting **actions**. Both are JSON objects: every event has `"event"`, and every action has `"do"`.

Types for every event and action: `sdk/agenticc.d.ts` for a script, `sdk/sdk.go` for a Go module.

## How code runs

- **JavaScript (`code.js`):** registers handlers with `on(...)` and replies with `emit(...)`. See [javascript.md](javascript.md).
- **WebAssembly (`code.wasm`) without a script:** started fresh for each event, reads one JSON line from stdin, writes one JSON action per line to stdout, **ends every answer with the line `{"do": "end"}`**, an empty one too, and exits. It does not receive `start`, `stop` or `settings`. With the `kv` permission, the event includes `"kv"` with the whole store. Limits: `code.memory_mb`, 30 s per event, 100 actions and 4 MiB stdout per event.
- **WebAssembly (`code.wasm`) with `speech`:** stays running in one process across events; reads one line, writes action lines, and ends each answer with `{"do": "end"}`. See [speech-and-files.md](speech-and-files.md).
- **WebAssembly (`code.wasm`) `tools`:** uses the tool call protocol instead of events. See [tools-and-wasm.md](tools-and-wasm.md).

### `end` and `done`

`end` closes a module's answer to **one event**; `done` ends the **whole work**. A module that asks for something writes `end` without `done` and is started again with the answer:

```json
{"do": "http", "url": "https://api.example.org/notes", "with": {"then": "show"}}
{"do": "end"}
```

The next start gets `http.done` and says the result:

```json
{"do": "done", "text": "3 notes"}
{"do": "end"}
```

`sdk/sdk.go` writes `end` for you. A script never emits it: its answer ends when its handlers have returned.

## One piece of work

Everything that follows from one user click, command or other trigger is one **piece of work**. For example: `click` → `http` → `http.done` → `panel`.

Rules:

- Actions belong to the work of the event that emitted them and go to the window, terminal or shell that started it. For `settings` and `changes.updated` (which no window started), panels and threads update wherever they are shown.
- Async actions (`http`, `login`, `store.get`) accept an optional `"with"` field containing any JSON up to **64 KiB**. The answering event returns it unchanged. Use `with` instead of in-memory variables.
- Work ends when the plugin has handled its last event and no async answer is pending, or when it emits `{"do": "done", ...}`.
- The user can cancel work at any time. agenticc also stops work after **10 minutes**, **64 `http` actions**, or **256 events**.
- Only one event of a plugin runs at a time. From an event to the `store.value` it asks for and the `store.set` a script answers with, no other event of the plugin comes, so read, change and write needs no lock. While `http` or `login` is outstanding, events of other work do come: read the store again after it. Another running agenticc, such as a terminal beside the window, may write at any time.
- If the plugin is updated or reinstalled while it works, the work ends with an error.
- One event may emit at most **100 actions** and **4 MiB** of JSON in total. The 101st `emit` of a script throws.

## Common fields on every event

Every event carries these fields:

```json
{"event": "click", "agenticc": "0.9.7", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {"city": "Berlin"}, "signed_in": true, "panel": "today", "id": "show", "values": {}}
```

| Field | Type | Presence and meaning |
| --- | --- | --- |
| `event` | string | Event name. |
| `agenticc` | string | The version of agenticc, empty in a build that has none. |
| `surface` | string | `window`, `web`, `terminal` or `shell`. |
| `locale` | string | User's language code, for example `en`. |
| `workspace` | string | Opaque stable id for the workspace folder (same across surfaces). Prefix `kv` keys with it for per-project data, because `kv` is shared across the profile. |
| `chat` | string | Opaque id of the current chat. Absent in `shell` and in `start`/`stop`. |
| `settings` | object | All non-secret settings with defaults filled in. |
| `signed_in` | boolean | Present only when `auth` is declared. `true` if a token is stored locally (only the remote service knows if it is still valid). |
| `repo` | object | Present only with the `changes` permission inside a readable Git repository (read once per piece of work). Absent outside Git or in clones agenticc does not read (such as partial clones). |
| `kv` | object | Present only for WASM modules with the `kv` permission. Holds the entire `kv.json` object. |

`repo` fields (any may be omitted, for example `branch` on a detached HEAD or `host` for a local remote):

```json
{"repo": {"host": "github.com", "path": "acme/app", "branch": "feature", "head": "3a4fe40...", "base": "main"}}
```

`host` and `path` come from remote `origin` (or the first remote if there is no `origin`), without credentials.

## Every event

| Event | Extra fields | When it fires |
| --- | --- | --- |
| `start` | *(none)* | Script loaded, before its first event (also sent to a `speech` module on process start; there it belongs to the work that needs the module). For scripts it belongs to no work: only `store.set` counts. |
| `stop` | *(none)* | Before a script is unloaded. Same rule as `start` (1 s budget). |
| `open` | `panel` | A panel declared in `ui` comes into view, when the chat changes, or when a setting changed while the script was unloaded. Reply with `panel`. |
| `click` (panel) | `panel`, `id`, `item` (in a list), `values` (all panel fields by id) | User clicked a button in a panel or list item. |
| `click` (thread) | `thread`, `id` | User clicked a button on a Changes thread. |
| `command` | `action`, `args`, `message` (only from a `message` UI button: `{"role", "text"}`) | User clicked a UI button, typed `/<plugin> <action>`, or ran `agenticc <plugin> <action>`. |
| `settings` | `changed` (array of setting keys, including secrets, and `login`) | A setting changed, or the person signed in or out in the settings, while the script is loaded. |
| `store.value` | `values` (object), `with` | Answer to `store.get`. |
| `http.done` (ok) | `status`, `headers` (lower-case names), `body` (string), `with` | Answer to `http`: a text in UTF-8. |
| `http.done` (bytes) | `status`, `headers`, `body_base64` (string), `with` | The same when the answer is no such text: a picture, a sound, a page in another encoding. There is no `body` then. |
| `http.done` (error) | `error` (string), `with` | `http` failed (timeout, network error, body over 4 MiB). |
| `login.done` | `with`, optional `error` | Answer to `login`. |
| `audio` | `file` (`/in/1/<name>`), `seconds`, `language` (a code such as `en`, or `auto`; the dictation button sends `auto`) | Recording ready for a `speech` module (WAV, 16 kHz, mono, 16-bit, up to 10 minutes). |
| `changes.updated` | `view`, `files` (`[{path, status}]`), `threads` (`[{id, place, found}]`) | Diff view opened or changed. See [changes.md](changes.md). |
| `changes.comment` | `view`, `text`, plus either `place` (new) or `thread` (reply) or `thread` + `note` (edit) | User submitted a comment in Changes. See [changes.md](changes.md). |

### Example event lines

Every one has `agenticc` too; it is left out here.

```json
{"event": "open", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {"city": "Berlin"}, "panel": "today"}
{"event": "click", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {"city": "Berlin"}, "panel": "today", "id": "show", "values": {"city": "Paris"}}
{"event": "click", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "thread": "t1", "id": "resolve"}
{"event": "command", "surface": "shell", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "settings": {"city": "Berlin"}, "action": "show", "args": {"city": "Paris"}}
{"event": "settings", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {"city": "Rome"}, "changed": ["city"]}
{"event": "store.value", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "values": {"k1": 1}, "with": {"step": "load"}}
{"event": "http.done", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "status": 200, "headers": {"content-type": "application/json"}, "body": "{\"ok\":true}", "with": {"step": "fetch"}}
{"event": "http.done", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "status": 200, "headers": {"content-type": "image/png"}, "body_base64": "iVBORw0…", "with": {"step": "picture"}}
{"event": "http.done", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "error": "the host did not answer within 30s", "with": {"step": "fetch"}}
{"event": "login.done", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "signed_in": true, "with": {"step": "signin"}}
{"event": "audio", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "file": "/in/1/audio.wav", "seconds": 4.2, "language": "auto"}
```

## Every action

**An action has only the fields of its row, and an element of a panel only those of its kind** ([panels.md](panels.md)). Another one ends the work with an error that names it:
`done: url: there is no such field in "done", which has: text, data, error`. `node tools/try.mjs` says the same before you start agenticc.

| Action (`do`) | Fields | Permission | Effect and limits |
| --- | --- | --- | --- |
| `panel` | `id` (required), `title` (≤ 8 KiB), `elements` (list, ≤ 200) | *(none)* | Redraws a declared panel in full. See [panels.md](panels.md). |
| `composer.insert` | `text` (1 B–64 KiB) | *(none)* | Inserts text at the chat input cursor without sending. Fails in `shell` (no chat). |
| `notify` | `text` (1–500 chars), `level` (`info` default, or `error`) | `notify` | Shows a short notification. |
| `progress` | `text` (≤ 8 KiB), `share` (number `0`–`1`, optional) | *(none)* | Shows what is going on and how much of it is done; disappears when work ends. |
| `http` | `url` (required), `method` (default `GET`, 1–16 ASCII letters), `headers` (object), `body` (string ≤ 1 MiB) or `body_base64` (bytes, ≤ 1 MiB before base64), `with` (≤ 64 KiB) | `net:<host>` or `http` | Sends an HTTP request. No secret is put into `body_base64`. Up to 8 in flight, 64 per work, 30 s timeout, 4 MiB max response body (larger is an error, not truncated). |
| `login` | `with` (≤ 64 KiB) | *(needs `auth`)* | Starts browser login. Only in work begun by a person's `click` or `command`, at most once per work. |
| `store.get` | `keys` (string[]), `prefix` (string), `with` (≤ 64 KiB) | `kv` | Reads matching keys, keys with `prefix`, or both. At least one of `keys` or `prefix` is required. Scripts only (modules receive `kv`). |
| `store.set` | `values` (non-empty object; `null` deletes a key) | `kv` | Writes atomically to `kv.json` (1 MiB total). Each key is 1–256 bytes. Nothing answers it: a `store.get` emitted after it reads the new values. |
| `text` | `text` (1 B–64 KiB) | *(needs `speech`)* | Recognized speech text in reply to `audio`; inserted at the cursor. |
| `changes.threads` | `view`, `base` (only with `branch`), `threads`, `count` (≥ 0) | `changes` | Replaces all threads for `view`. See [changes.md](changes.md). |
| `chat.send` | `text` (1 B–256 KiB) | `chat.send` | Sends one message to the current chat's agent. Only once per work begun by a person's `click` or `command` in a chat. Nothing answers it: whether the message went to the agent or was removed from the queue, the plugin is not told. |
| `done` | `text`, `data` (any JSON), or `error` | *(none)* | Ends the work immediately. In `shell`, `text` goes to stdout (or `data` with `--json`); in chat, `text` is shown. `error` fails the work (shell exits `1`). |
| `end` | *(none)* | *(module only)* | The last line of a module's answer to one event. |

### Example action lines

```json
{"do": "panel", "id": "today", "title": "Berlin", "elements": [{"kind": "text", "text": "**12 °C**"}]}
{"do": "composer.insert", "text": "It is 12 °C in Berlin."}
{"do": "notify", "text": "Saved.", "level": "info"}
{"do": "progress", "text": "Loading…", "share": 0.5}
{"do": "http", "method": "POST", "url": "https://api.example.org/notes", "headers": {"Authorization": "Bearer ${secret.token}", "Content-Type": "application/json"}, "body": "{\"title\":\"Hi\"}", "with": {"step": "create"}}
{"do": "http", "method": "PUT", "url": "https://api.example.org/icon", "headers": {"Content-Type": "image/png"}, "body_base64": "iVBORw0…"}
{"do": "login", "with": {"then": "retry"}}
{"do": "store.get", "keys": ["last"], "prefix": "w5f1c/", "with": {"step": "load"}}
{"do": "store.set", "values": {"w5f1c/n1": {"ok": true}, "w5f1c/old": null}}
{"do": "text", "text": "Hello world"}
{"do": "changes.threads", "view": "workspace", "count": 1, "threads": [{"id": "t1", "state": "open", "notes": [{"author": "You", "text": "Check this"}]}]}
{"do": "chat.send", "text": "Please fix the null check in main.go:12."}
{"do": "done", "text": "3 items found", "data": {"count": 3}}
{"do": "done", "error": "City not found"}
{"do": "end"}
```

## HTTP rules and redirects

- Redirects are followed at most **5 times**.
- Every redirect target is checked against the plugin's permissions.
- If the request carried a secret (`${secret.<key>}` or `${secret.login}`), a redirect that leaves `https` or changes the host is **not** followed; the redirect response is returned to the plugin instead.
- Addresses in the computer's own network require an explicit `net:<host>` permission; the blanket `http` permission only reaches public addresses. A name other than `localhost` never leads to this computer itself: a loopback, link-local or unspecified address is refused.
- Secrets in response bodies, headers or error messages are redacted back to `${secret.<key>}`.
