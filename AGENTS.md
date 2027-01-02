# Guide for coding agents

This repository is the public plugin store for agenticc (`https://github.com/nakiner/agenticc-plugins`). Every plugin lives in `plugins/<name>/`; Go WebAssembly module source lives in `src/<module>/`.

## Where the truth stands

- Full contract: [docs/README.md](docs/README.md) (manifest, permissions, events/actions, JavaScript runtime, panels, Changes, settings/secrets, auth, WASM tools, speech/files, data parts, lifecycle, publishing)
- JSON Schemas: `schema/plugin.schema.json` and `schema/store.schema.json`
- Event/action types: `sdk/agenticc.d.ts` (script), `sdk/sdk.go` (Go module, with the loop that reads and writes)
- Connections to a model program or a service: [docs/connections.md](docs/connections.md)
- Starting points: `templates/`
- Publishing rules: `tools/publish/main.go` and `.github/workflows/publish.yml`; plugins that left the store: `retired.json`
- Contribution workflow: [CONTRIBUTING.md](CONTRIBUTING.md)

## Order of work

1. Pick the smallest plugin kind (data-only, JavaScript, or Go WASM) — see [CONTRIBUTING.md](CONTRIBUTING.md).
2. Copy a starter from `templates/` into `plugins/<name>/` (and `src/<module>/` if Go WASM).
3. Write `plugin.json` (with `"agenticc": "0.9.7"`, see [docs/manifest.md](docs/manifest.md#when-to-write-agenticc)), code/data, `store.json`, `icon.png` (256×256 PNG, ≤ 256 KiB) and `README.md`.
4. Add Go tests in `src/<module>/` if writing a WASM module. Tests of a script stay outside `plugins/<name>/`.
5. Try a script with `node tools/try.mjs plugins/<name> '<event>'` ([one of a connection](docs/connections.md#test-it)) and a module with `echo '<request>' | go run ./src/<module>`. Then test it in agenticc with a home folder of its own ([CONTRIBUTING.md](CONTRIBUTING.md#3-try-it-locally)).
6. Run every check below, and remove a `plugin.wasm` you built yourself.

## Commands to check

```sh
go run ./tools/check plugins/<name>
gofmt -l .
go vet ./...
go test ./...
go run ./tools/publish
```

Each time after `go run ./tools/publish`, delete `dist/` and revert `index.json`.

## Hard rules

- **JavaScript:** single file in `code.js` (≤ 1 MiB), plain JS, no npm, no build step, no `import`/`export`.
- **Go:** standard library and this repository's `sdk` only (`go.mod` has no dependencies); compile WASM with `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0`.
- **A module in another language:** pinned `build.sh` in `src/<module>/`, the module committed, no `"build"` ([docs/publishing.md](docs/publishing.md#plugin-folder-in-this-repository)).
- **Strict JSON:** no unknown fields or duplicate keys in `plugin.json`; an action and a panel element have only the fields of their kind.
- **Module answers:** the last line of every answer to an event is `{"do": "end"}` (`sdk` writes it). A tool's answer has none.
- **Named files exist:** everything `plugin.json` names, `${plugin}/…` included, is in the plugin's folder.
- **Least privilege:** declare only required permissions and exact `net:<host>` hosts. Never hardcode secrets or personal URLs.
- **Versions:** never edit a published version in place; raise `version` in `plugin.json` and update `changes` in `store.json`.
- **Taking a plugin out:** delete its folder and give its name a sentence in `retired.json` ([docs/publishing.md](docs/publishing.md#taking-a-plugin-out)). Never use that name again.
- **Never commit** `index.json`, `dist/`, or prebuilt `plugin.wasm` when `store.json` has `"build"`.

## Common mistakes and fixes

| Mistake | Fix |
| --- | --- |
| Calling `fetch`, `URL`, `setTimeout`, `atob` or `TextEncoder` in JS | None exist, and the name stops the script. Use `emit({do: "http", ...})`, `encodeURIComponent`, `Uint8Array.fromBase64` ([docs/javascript.md](docs/javascript.md)). |
| Writing `body` for the elements of a `panel`, `done` for the share of a `progress`, `diff.threads`, `connections[].name` or `speech.languages` | They are `elements`, `share`, `changes.threads`, `connections[].title` and `"speech": {}` ([docs/events-and-actions.md](docs/events-and-actions.md), [docs/connections.md](docs/connections.md)). |
| Reading `e.body` of every `http.done` | Bytes that are no UTF-8 text come as `e.body_base64`, and `e.body` is missing then ([docs/events-and-actions.md](docs/events-and-actions.md)). |
| Answering a `command` with `text`, or sending `body` beside `body_base64` | `text` is only the answer to a recording: use `done`. Give one of the two bodies, not an empty second one ([docs/events-and-actions.md](docs/events-and-actions.md)). |
| Drawing a panel with the error text beside `done` with `error` | The panel is dropped. `error` alone is enough: agenticc shows it at the panel ([docs/lifecycle-and-errors.md](docs/lifecycle-and-errors.md#errors)). |
| Starting a promise in a handler without returning or awaiting it | Its error is lost. Make the handler `async` and `await` it; then the error ends the work and is shown ([docs/javascript.md](docs/javascript.md)). |
| Saying "Sent" after `chat.send` | Nothing answers it, and the message can be removed from the queue. Say that it was handed to the chat ([docs/changes.md](docs/changes.md)). |
| A tool's `parameters` without `"type": "object"` | It has to be a valid JSON Schema of an object ([docs/tools-and-wasm.md](docs/tools-and-wasm.md)). |
| The same variable in `env` and `pass_env`, or `HOME`, `APPDATA`, `TMPDIR`, `BROWSER` in a connection | One of the two; those agenticc sets itself ([docs/connections.md](docs/connections.md#all-programs)). |
| Starting the program of a connection, or signing in to it, to test a plugin | Ask the person first: it is their account. `node tools/try.mjs` plays the program ([docs/connections.md](docs/connections.md#test-it)). |
| Writing `print` in a connection, or `AGENTICC_ACP_UNCONFINED` in a text | A second way to run a program is one of `programs` with `when`; the variable is `AGENTICC_PROGRAM_UNCONFINED` ([docs/connections.md](docs/connections.md#a-second-way-to-run-a-connection)). |
| Repeating `title`, `home` or `host_tools` of the connection in a program with `when` | It takes them from the connection. Write what differs; `null`, `""` or `[]` says none ([docs/connections.md](docs/connections.md#a-second-way-to-run-a-connection)). |
| Sending the message at a line of the program with `per_message` | The program gets it before it starts: call `program.send` in `turn` ([docs/connections.md](docs/connections.md#a-program-that-is-started-for-each-message)). |
| Changing the `id` of a connection, or what makes its kind | Profiles and chats name it. Keep it ([docs/connections.md](docs/connections.md#names)). |
| Declaring `tools` in a plugin with only `code.js` | Tools for the model need a module, `code.wasm`; a script can stand beside it for panels and commands ([docs/tools-and-wasm.md](docs/tools-and-wasm.md)). |
| Keeping state in JS top-level variables between events | Scripts can unload after 1 minute or on reload. Pass continuation state in `with` and persist data with `store.set`/`store.get` ([docs/events-and-actions.md](docs/events-and-actions.md)). |
| Putting `${secret.key}` in `http.url`, `mcp.command`, `hooks`, `connections` or `programs` | Secrets are only allowed in `http` `headers`, or in `body` with the key in `body_secrets` (`${secret.login}` in `headers` only), over `https://` to a `net:<host>` host, or in remote `mcp.headers`. A connection with `url` names the key in `secret` ([docs/settings-and-secrets.md](docs/settings-and-secrets.md)). |
| Using `"http"` permission with `${secret.key}` | Secrets require an explicit `"net:<host>"` permission ([docs/permissions.md](docs/permissions.md)). |
| Writing `null` in WASM tool `kv_set` expecting key deletion | Tool `kv_set` merges keys as-is; only event `store.set` deletes on `null` ([docs/tools-and-wasm.md](docs/tools-and-wasm.md)). |
| Answering `start` or `audio` of a `speech` module with `done`, or leaving `/in/...` open | End with `{"do": "end"}`; `done` ends the work and loses the recording that waits. Close the audio file first ([docs/speech-and-files.md](docs/speech-and-files.md)). |
