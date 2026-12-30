# Guide for coding agents

This repository is the public plugin store for agenticc (`https://github.com/nakiner/agenticc-plugins`). Every plugin lives in `plugins/<name>/`; Go WebAssembly module source lives in `src/<module>/`.

## Where the truth stands

- Full contract: [docs/README.md](docs/README.md) (manifest, permissions, events/actions, JavaScript runtime, panels, Changes, settings/secrets, auth, WASM tools, speech/files, data parts, lifecycle, publishing)
- JSON Schemas: `schema/plugin.schema.json` and `schema/store.schema.json`
- Event/action types: `sdk/agenticc.d.ts`
- Starting points: `templates/`
- Publishing rules: `tools/publish/main.go` and `.github/workflows/publish.yml`
- Contribution workflow: [CONTRIBUTING.md](CONTRIBUTING.md)

## Order of work

1. Pick the smallest plugin kind (data-only, JavaScript, or Go WASM) — see [CONTRIBUTING.md](CONTRIBUTING.md).
2. Copy a starter from `templates/` into `plugins/<name>/` (and `src/<module>/` if Go WASM).
3. Write `plugin.json`, code/data, `store.json`, `icon.png` (256×256 PNG, ≤ 256 KiB) and `README.md`.
4. Add Go tests in `src/<module>/` if writing a WASM module. Tests of a script stay outside `plugins/<name>/`.
5. Try a script with `node tools/try.mjs plugins/<name> '<event>'` and a module with `echo '<request>' | go run ./src/<module>`. Then test locally in agenticc (copy into a temporary `AGENTICC_HOME` profile and run `agenticc plugin run --profile <p> <name> ...`).
6. Run every check below, then remove generated files (`dist/`, `index.json`, built `plugin.wasm`).

## Commands to check

```sh
go run ./tools/check plugins/<name>
gofmt -l .
go vet ./...
go test ./...
go run ./tools/publish
```

Each time after `go run ./tools/publish`, delete `dist/` and revert/remove `index.json` (and any built `plugins/<name>/plugin.wasm` when `store.json` has `"build"`).

## Hard rules

- **JavaScript:** single file in `code.js` (≤ 1 MiB), plain JS, no npm, no build step, no `import`/`export`.
- **Go:** standard library only (`go.mod` has no dependencies); compile WASM with `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0`.
- **Strict JSON:** no unknown fields or duplicate keys in `plugin.json` or emitted actions.
- **Least privilege:** declare only required permissions and exact `net:<host>` hosts. Never hardcode secrets or personal URLs.
- **Versions:** never edit a published version in place; raise `version` in `plugin.json` and update `changes` in `store.json`.
- **Never commit** `index.json`, `dist/`, or prebuilt `plugin.wasm` when `store.json` has `"build"`.

## Common mistakes and fixes

| Mistake | Fix |
| --- | --- |
| Calling `fetch`, `URL`, `setTimeout`, `atob`, `TextEncoder` or `console.error` in JS | None exist. Use `emit({do: "http", ...})`, `encodeURIComponent`, and `console.log` only ([docs/javascript.md](docs/javascript.md)). |
| Declaring `tools` in a plugin with only `code.js` | Tools for the model need a module, `code.wasm`; a script can stand beside it for panels and commands ([docs/tools-and-wasm.md](docs/tools-and-wasm.md)). |
| Keeping state in JS top-level variables between events | Scripts can unload after 1 minute or on reload. Pass continuation state in `with` and persist data with `store.set`/`store.get` ([docs/events-and-actions.md](docs/events-and-actions.md)). |
| Putting `${secret.key}` in `http.url`, `mcp.command`, `hooks` or `connections` | Secrets are only allowed in `http` `headers`/`body` (`${secret.login}` in `headers` only) over `https://` to a `net:<host>` host, or in remote `mcp.headers` ([docs/settings-and-secrets.md](docs/settings-and-secrets.md)). |
| Using `"http"` permission with `${secret.key}` | Secrets require an explicit `"net:<host>"` permission ([docs/permissions.md](docs/permissions.md)). |
| Writing `null` in WASM tool `kv_set` expecting key deletion | Tool `kv_set` merges keys as-is; only event `store.set` deletes on `null` ([docs/tools-and-wasm.md](docs/tools-and-wasm.md)). |
| Returning `done` without closing `/in/...` in a `speech` module | Close the audio file before emitting `{"do": "done"}` ([docs/speech-and-files.md](docs/speech-and-files.md)). |
| Changing files of an already-published plugin without bumping `version` | Raise `version` in `plugin.json` and update `changes` in `store.json` ([docs/publishing.md](docs/publishing.md)). |
| Committing `index.json` or `dist/` | Revert `index.json` and delete `dist/`; CI updates them on push to `main`. |
