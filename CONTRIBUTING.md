# Contributing a plugin

This guide walks from an idea to a merged plugin in this repository.

## 1. Choose the kind of plugin

| What your plugin needs | Choose | Example |
| --- | --- | --- |
| Skills, prompt commands, custom agents, hooks or MCP servers only | **No code** (`plugin.json` + data files) | [plugins/cua-driver](plugins/cua-driver/) |
| A connection to a model program or a service | **No code**, or a script for a program that does not speak ACP: [docs/connections.md](docs/connections.md) | [plugins/gemini](plugins/gemini/), [plugins/muse](plugins/muse/), [plugins/openai](plugins/openai/), [plugins/claude](plugins/claude/) |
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
| [templates/connection](templates/connection/) | a connection to a program that speaks ACP | |
| [templates/message](templates/message/) | a connection to a program that answers one message and ends, and starts MCP servers | remove `jsconfig.json` from the copy |
| [templates/program](templates/program/) | a connection to a program that asks for its tools in lines of its own | remove `jsconfig.json` from the copy |
| [templates/address](templates/address/) | a connection to a service | |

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

The script of a connection is tried by [playing its program](docs/connections.md#test-it). A plugin of data alone has nothing to run: `go run ./tools/check plugins/<name>` checks it.

Then in agenticc. It has to be version 0.9.7 or later (`agenticc --version`): older ones know another form of these plugins.

Give it a home folder for tests, so your own profiles stay as they are. All that you start in this shell uses it:

```sh
export AGENTICC_HOME="$(mktemp -d)"
agenticc plugin install --details ./plugins/<name>   # copies it and shows what it asks for
agenticc plugin enable <name>                        # if you were not asked whether to switch it on
```

Do not copy the folder by hand: it would be on at once, and you would not see what a person is asked. After a change run `agenticc plugin remove <name>` and install it again.

If your plugin uses Go WASM, build the module before you install it, and remove it from `plugins/<name>/` afterwards:

```sh
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" \
  -o plugins/<name>/plugin.wasm ./src/<module>
```

Then test on every surface your plugin supports:

- **Desktop app**, started from this shell: open **Settings → Plugins → Plugins**, choose the folder with **Folder…** at the end of the page unless it is installed already, switch the plugin on, check its settings, panels, buttons and Changes threads.
- **Terminal chat:** run `/plugins` to verify it is listed and enabled, `/<name>` to open its panel, `/<name> <action>` for commands, and `/config` for settings.
- **Shell:**
  ```sh
  agenticc <name>                                # print panel or list actions
  agenticc <name> <action> [args...]             # run an action
  agenticc plugin run --json <name> <action>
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
- To take a plugin out, delete its folder and say in `retired.json` what takes its place ([docs/publishing.md](docs/publishing.md#taking-a-plugin-out)).
- Do not commit `index.json` or `dist/`. CI publishes new releases and updates `index.json` automatically after merge.

## 6. What reviewers look at

**An update that asks for nothing new is installed by itself, and nobody is asked.** agenticc compares what `plugin.json` asks for, not the files. If a script changes while the manifest stays, you are the only one who sees it before it runs on every computer that has the plugin. So read the whole difference of:

- `main.js`, the source of a module and what it imports, the programs of hooks (`bin/`, `hooks/`), and the text of skills, commands and agents;
- a script of `programs` above all: it sees every chat on its connection and tells agenticc what the model said, which tool calls it made and what they cost. Without `host_tools` its program also runs outside the sandbox. It has to have no way out: no `http` and no `net:<host>`, and nothing from the chat in a line that does not need it;
- in `plugin.json` what [no question names](docs/connections.md#what-the-person-is-asked), and the texts in `files`, `meta` and `opening` of a connection: they can tell the program to start another one, and a person reads them only in the exact lines.

Also:

- **Least privilege:** request only the permissions and hosts the plugin needs. Prefer `net:<host>` over `http`. Explain why `chat.send`, `llm`, `changes`, external programs or hooks are needed.
- **No secrets:** no API keys, tokens, personal URLs or machine-specific paths anywhere in the repo.
- **Clear texts:** short, plain English in `title`, `about`, setting labels, action descriptions, `README.md` and `store.json` `changes`. No marketing claims.
- **Icon and screenshots:** `icon.png` is crisp at small sizes (256×256 PNG, ≤ 256 KiB); optional screenshots (≤ 4 PNGs, ≤ 256 KiB each) show real usage.
- **Simple, self-contained code:** Go standard library and `sdk` only; plain JavaScript without npm or a build step. A module in another language only where Go cannot do it: rebuild it and compare ([docs/publishing.md](docs/publishing.md#plugin-folder-in-this-repository)).
