# Contributing a plugin

This guide walks from an idea to a merged plugin in this repository.

## 1. Choose the kind of plugin

| What your plugin needs | Choose | Example |
| --- | --- | --- |
| Skills, prompt commands, custom agents, hooks, MCP servers or ACP connections only | **No code** (`plugin.json` + data files) | [plugins/cua-driver](plugins/cua-driver/), [plugins/muse-code](plugins/muse-code/) |
| Panels, buttons, shell/chat commands, HTTP calls, OAuth login, settings, `kv` store, or Changes comments | **JavaScript** (`code.js`, single file, no npm) | [plugins/weather](plugins/weather/), [plugins/local-review](plugins/local-review/) |
| Tools for the language model, speech-to-text, or reading large downloaded `files` | **WebAssembly** (`code.wasm`, Go in `src/` with this repository's `sdk`); a script cannot do these | [templates/module-go](templates/module-go/), [plugins/web-search-brave](plugins/web-search-brave/) + [src/web-search](src/web-search/) |
| Model tools **and** interactive panels/commands | **Both** (`code.js` + `code.wasm`) | `tools`/`speech` go to WASM, events go to JS |

Pick the smallest kind that does the job. See [docs/README.md](docs/README.md) for the full contract.

## 2. Start from a template

You need Git, the Go version named in `go.mod` (Go 1.21 or later fetches it by itself) and, for scripts, Node.js.

Copy a starting point from `templates/` into `plugins/<name>/`, where `<name>` is lower-case letters, digits and hyphens (`a-z`, `0-9`, `-`):

| Template | For | Then |
| --- | --- | --- |
| [templates/script](templates/script/) | a script with a panel, a command, a setting and a request | remove `jsconfig.json` from the copy |
| [templates/module-go](templates/module-go/) | a Go module with a tool and a command | `main.go` and `main_test.go` go to `src/<name>/`, the rest to `plugins/<name>/` |
| [templates/mcp](templates/mcp/) | an MCP server and a skill | for skills, commands, agents or hooks alone, remove `mcp` and see [docs/parts.md](docs/parts.md) |
| [templates/connection](templates/connection/) | an agent that speaks ACP | |

Each has a README with the steps. Replace that README with one for your users.

Fill in:

- `plugins/<name>/plugin.json` — manifest; its `name` is the folder's, and `"agenticc": "0.9.7"` keeps it from older versions that would run it wrongly ([when](docs/manifest.md#when-to-write-agenticc)) (`schema/` has the JSON Schema; [docs/manifest.md](docs/manifest.md) lists every field).
- `plugins/<name>/store.json` — store metadata (`category`, `author`, `changes`, optional `needs`, `platforms`, `build`; see [docs/publishing.md](docs/publishing.md)).
- `plugins/<name>/icon.png` — 256×256 PNG, at most 256 KiB.
- `plugins/<name>/README.md` — short, plain instructions for users.
- Your code (`main.js`, or Go source in `src/<module>/` with `"build": "src/<module>"` in `store.json`) and any data folders (`skills/`, `commands/`, `agents/`, `bin/`, `hooks/`, `data/`).

`sdk/agenticc.d.ts` has the types of all events and actions for an editor of JavaScript, `sdk/sdk.go` for Go. An action, and an element of a panel, takes only the fields listed for it.

Keep tests out of `plugins/<name>/`: an archive may not hold them. Go tests stand beside the code in `src/<module>/`.

## 3. Try it locally

First without agenticc, from the repository root. Each prints the answer to one event or tool call; the first one also stops where agenticc would refuse an action:

```sh
node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'
echo '{"tool": "<tool>", "args": {}}' | go run ./src/<module>
echo '{"event": "command", "action": "<action>", "args": {}}' | go run ./src/<module>   # ends with {"do":"end"}
```

A plugin of data alone has nothing to run: `go run ./tools/check plugins/<name>` checks it.

Then in agenticc. It has to be version 0.9.7 or later (`agenticc --version`): older ones know another form of these plugins.

Copy your plugin folder into a profile's plugins directory (or use a temporary profile with `AGENTICC_HOME` so you do not touch your main setup):

```sh
# Copy into a profile (replace <profile> with your profile name, e.g. default):
mkdir -p ~/.agenticc/profiles/<profile>/plugins/<name>
cp -r plugins/<name>/. ~/.agenticc/profiles/<profile>/plugins/<name>/
```

If your plugin uses Go WASM, build `plugin.wasm` into the copied folder:

```sh
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" \
  -o ~/.agenticc/profiles/<profile>/plugins/<name>/plugin.wasm ./src/<module>
```

Then test on every surface your plugin supports:

- **Desktop app:** open **Settings → Plugins → Plugins**, choose the folder with **Folder…** at the end of the page (or copy it as above), switch the plugin on, check its settings, panels, buttons and Changes threads.
- **Terminal chat:** run `/plugins` to verify it is listed and enabled, `/<name>` to open its panel, `/<name> <action>` for commands, and `/config` for settings.
- **Shell:**
  ```sh
  agenticc <name>                                # print panel or list actions
  agenticc <name> <action> [args...]             # run an action
  agenticc plugin run --profile <profile> --json <name> <action>
  agenticc plugin secret <name> <key>            # test a secret setting
  ```

Test error paths too: missing secret, unreachable host, invalid arguments, and reloading after idle.

## 4. Run the checks

Before opening a pull request, run all checks from the repository root:

```sh
go run ./tools/check plugins/<name>
gofmt -l .
go vet ./...
go test ./...
go run ./tools/publish
```

The first three print nothing when all is well. `go run ./tools/publish` verifies packing and builds any Go WASM modules, measures the archives in `dist/` against the limits of agenticc and updates `index.json`. It removes `plugin.wasm` again. **Remove `dist/` and revert `index.json` before committing:**

```sh
rm -rf dist
git checkout -- index.json 2>/dev/null || rm -f index.json
```

Do the same before you run `./tools/publish` again: it takes every version in `index.json` for a published one.

## 5. Open a pull request

- Commit `plugins/<name>/` and, for a module, `src/<module>/` on a branch of your fork.
- Keep each pull request focused on one plugin or one clear change.
- When updating an already-published plugin, raise `"version"` in `plugin.json` and describe the change in `store.json`'s `"changes"`.
- Do not commit `index.json` or `dist/`. CI publishes new releases and updates `index.json` automatically after merge.

## 6. What reviewers look at

- **Least privilege:** request only the permissions and hosts the plugin needs. Prefer `net:<host>` over `http`. Explain why `chat.send`, `llm`, `changes`, external programs or hooks are needed.
- **No secrets:** no API keys, tokens, personal URLs or machine-specific paths anywhere in the repo.
- **Clear texts:** short, plain English in `title`, `about`, setting labels, action descriptions, `README.md` and `store.json` `changes`. No marketing claims.
- **Icon and screenshots:** `icon.png` is crisp at small sizes (256×256 PNG, ≤ 256 KiB); optional screenshots (≤ 4 PNGs, ≤ 256 KiB each) show real usage.
- **Simple, self-contained code:** Go standard library and `sdk` only; plain JavaScript without npm or a build step.
