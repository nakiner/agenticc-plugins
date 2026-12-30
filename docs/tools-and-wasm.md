# Tools and WebAssembly modules

A WebAssembly module declared in `"code": {"wasm": "plugin.wasm"}` (WASI preview 1, up to **32 MiB**) can provide:

- **`tools`** for the language model (always handled by `code.wasm`)
- **`speech`** transcription (always handled by `code.wasm`; see [speech-and-files.md](speech-and-files.md))
- **Events** (`open`, `click`, `command`, etc.) when the plugin has no `code.js`

See [templates/module-go](../templates/module-go/) for a small Go module with a tool and a command, [src/web-search](../src/web-search/) for a complete one with a request, and `sdk/sdk.go` for the types and the loop that reads and writes the lines.

## Building a module

Any language that compiles to `wasip1` works. In Go (standard library only):

```sh
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugins/<name>/plugin.wasm ./src/<module>
```

The same code runs outside the sandbox too, which is the quickest way to try it: `echo '{"tool": "<tool>", "args": {}}' | go run ./src/<module>`.

The module runs inside a WASI sandbox with:

- `stdin`, `stdout`, `stderr` (stderr capped at 1 MiB)
- No environment variables, no sockets, no host filesystem
- Read-only `/in/<n>/<filename>` only when the user passes a `file` argument or an `audio` recording (directory listing is empty)
- Read-only `/files/<name>` for declared `files`, in tool calls and events (directory listing is empty)

## Declaring `tools` in `plugin.json`

Up to **64** tools; requires `code.wasm`.

```json
{
  "api": 2,
  "name": "weather-tool",
  "version": "1.0.0",
  "code": {"wasm": "plugin.wasm"},
  "permissions": ["net:api.open-meteo.com", "kv"],
  "tools": [
    {
      "name": "forecast",
      "description": "Weather forecast for a place. Returns JSON.",
      "readonly": true,
      "parameters": {
        "type": "object",
        "properties": {"place": {"type": "string"}},
        "required": ["place"]
      }
    }
  ]
}
```

| Field | Type | Required | Rules |
| --- | --- | --- | --- |
| `name` | string | yes | 1–64 characters (`A-Z`, `a-z`, `0-9`, `-`, `_`), unique in `tools`. The full name `plugin__<plugin>__<tool>` must be at most **64 characters**. |
| `description` | string | no | Shown to the model, up to **8 KiB**. |
| `parameters` | object | no | A valid JSON Schema with `"type": "object"`. When omitted, any JSON object is accepted. |
| `readonly` | boolean | no | Declares that the tool changes nothing. Counts for auto-approval only when the plugin has no network permission; also blocks `need_http` methods other than `GET` and `HEAD`. |

## Tool call protocol

Tool calls use a **phase loop** (distinct from events). For each phase, agenticc starts a fresh WASM instance, writes one JSON request object to stdin, reads one JSON response object from stdout, and closes the instance. Nothing survives in memory between phases.

### Input (stdin)

```json
{"tool": "forecast", "args": {"place": "Berlin"}, "kv": {"last": "Paris"}}
```

| Field | Type | Presence |
| --- | --- | --- |
| `tool` | string | Tool name from `plugin.json` (without the `plugin__<plugin>__` prefix). |
| `args` | object | Arguments passed by the model. |
| `kv` | object | Present only with the `kv` permission. Holds the plugin's stored key-value map. |
| `phase` | object | Absent on the first step. On continuation steps, holds the host's answer (see below). |

### Output (stdout)

Write one JSON object per step (up to **20 MiB** of stdout):

| Output field | Type | Meaning |
| --- | --- | --- |
| `result` | string | Final text returned to the model. |
| `images` | array | Optional with `result`: `[{"name": "chart.png", "data": "<base64>"}]`. PNG, JPEG, GIF or WebP, up to **3 MiB** each; at most **8** images and **12 MiB** across all tools in one model round. Invalid images are omitted with a note in the text. |
| `error` | string | Final error; fails the tool call. |
| `need_http` | object | `{"method": "GET", "url": "https://...", "body": ""}` — asks agenticc to perform an HTTP request and run the next phase. |
| `need_llm` | object | `{"prompt": "..."}` — asks the helper language model and runs the next phase. Requires `"llm"` permission. |

Optional side-effect fields allowed on **any** step (final or continuation):

| Field | Permission | Meaning |
| --- | --- | --- |
| `kv_set` | `kv` | JSON object merged into `kv.json` (1 MiB total) and reflected in `kv` on the next phase. Note: unlike `store.set`, setting a key to `null` stores JSON `null` rather than deleting it. |
| `log` | `log` | Array of strings written to the chat's log as `[<plugin> log] <line>`. |
| `notify` | `notify` | Short notification string. |

### Continuation phases

**After `need_http`:** agenticc sends the request (requires `net:<host>` or `http`; max 5 redirects, each checked; no custom request headers; `readonly` tools may only send `GET` or `HEAD`). The next step receives:

```json
{"tool": "forecast", "args": {"place": "Berlin"}, "phase": {"http_response": {"status": 200, "body": "..."}}}
```

The response `body` is truncated at **1 MiB**.

**After `need_llm`:** agenticc calls the helper model and runs the next step with:

```json
{"tool": "forecast", "args": {"place": "Berlin"}, "phase": {"llm_response": "Summary text..."}}
```

### Tool call limits

| Limit | Value |
| --- | --- |
| Module file size | 32 MiB |
| Memory per instance | `code.memory_mb` (1–512 MiB, default 64 MiB) |
| Stdout per step | 20 MiB |
| Total wall time per tool call | 10 minutes |
| Total host phases (`need_http` + `need_llm`) | 24 |
| `need_http` calls per tool call | 16 |
| `need_llm` calls per tool call | 16 |
| `need_http` response body | 1 MiB (truncated) |

If a mutating `need_http` request (anything other than `GET`, `HEAD`, `OPTIONS`) was sent and a later phase fails, agenticc marks the outcome as unknown and does not automatically retry the call.

## Handling events in a WASM module (without `code.js`)

If a plugin has `code.wasm` and no `code.js`, agenticc sends events (`open`, `click`, `command`, etc.) to the module:

- One fresh instance per event (except `speech` modules; see [speech-and-files.md](speech-and-files.md)).
- Reads one JSON event line from stdin (with `"kv"` populated if `kv` permission is granted).
- Writes one JSON action per line to stdout, then the line `{"do": "end"}`, then exits. Without that last line the answer counts as cut and is refused. After `end` nothing may follow.
- Does not get `start`, `stop` and `settings`: it holds nothing between events, and each one has the present settings.
- `store.get` is not for a module: what is stored is in `kv`. It writes with `store.set`.
- Limits: `code.memory_mb`, **30 s** per event, **4 MiB** stdout per event, **100** actions per event.

```sh
$ echo '{"event": "command", "action": "echo", "args": {"text": "hi"}}' | go run ./templates/module-go
{"do":"done","text":"hi"}
{"do":"end"}
```

A module may have tools and events. A request has `tool` for a call and `event` for an event; a tool's answer is one object and has no `end`.

## A web search plugin

agenticc's own `web_search` can ask a plugin instead of the built-in search: the person names it in the settings. It fits if it has exactly one tool, `search`, and exactly one permission, `net:<host>` with the host of the search service (`brave`, `exa` or `searxng`).

- The tool gets `{"Provider": "brave", "Endpoint": "https://…", "Query": {"query": "…", "limit": 5}}` as `args`.
- It answers with one `need_http`: the very request that service takes for the query, without a key. agenticc adds the key and refuses any other request, a second one and a redirect.
- Its `result` is a text with `{"results": [{"title": "…", "url": "https://…", "snippet": "…"}]}` and no field besides these.

[src/web-search](../src/web-search/) is one.
