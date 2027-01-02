# Plugin documentation

Everything you need to write, test and publish a plugin for agenticc.

## I want to …

| I want to … | Read this |
| --- | --- |
| Decide what kind of plugin to build and send a pull request | [CONTRIBUTING.md](../CONTRIBUTING.md) |
| Write a plugin as a coding agent | [AGENTS.md](../AGENTS.md) |
| See every field, type, limit and default of `plugin.json` | [manifest.md](manifest.md) |
| Know what permissions exist and what a plugin can never do | [permissions.md](permissions.md) |
| Handle events and emit actions | [events-and-actions.md](events-and-actions.md) |
| Write a JavaScript plugin (globals, limits, unloading) | [javascript.md](javascript.md) |
| Draw panels with text, tables, lists, fields and buttons | [panels.md](panels.md) |
| Read diffs and show comment threads in Changes | [changes.md](changes.md) |
| Add settings and store secrets safely | [settings-and-secrets.md](settings-and-secrets.md) |
| Add browser sign-in (OAuth or device flow) | [auth.md](auth.md) |
| Write tools for the model in a WebAssembly module | [tools-and-wasm.md](tools-and-wasm.md) |
| Build a speech-to-text plugin or download large files | [speech-and-files.md](speech-and-files.md) |
| Connect a model program or a service | [connections.md](connections.md) |
| Ship MCP servers, skills, commands, agents or hooks | [parts.md](parts.md) |
| Understand install, enable, idle, update, disable, remove and errors | [lifecycle-and-errors.md](lifecycle-and-errors.md) |
| Pack and publish a plugin to this repository or your own | [publishing.md](publishing.md) |

## Machine-readable files in this repository

- `schema/` — JSON Schemas for `plugin.json` and `store.json`
- `sdk/agenticc.d.ts` — types of events and actions for a script
- `sdk/sdk.go` — the same for a Go module, with the loop that reads requests and ends every answer
- `templates/` — starting points for new plugins
- `tools/check` — local checker (`go run ./tools/check [folder]`): both JSON files, the pictures, the size, that every named file is there, the headers of skills and agents, and the syntax of `main.js` where `node` is installed. It cannot run agenticc's own checks, and leaves out what changes with agenticc or needs its tables: whether a hook's `matcher` names a tool there is, whether an agent's `effort` and `tools` exist, whether the plugin's name is a built-in command, and file names that differ only in how an accent is written. agenticc refuses those when the plugin is installed or used
- `tools/try.mjs` — runs a script without agenticc (`node tools/try.mjs plugins/<name> '<event>'`, Node 20 or later; the script gets no file, variable or program of yours) and prints its actions, or what it says to [a program](connections.md#test-it); it stops at an answer that agenticc would refuse for its form

All of it describes the plugin format of agenticc **0.9.7** (`"api": 2`). See [When to write `agenticc`](manifest.md#when-to-write-agenticc).

## Working examples in this repository

- [plugins/weather](../plugins/weather/) — JavaScript plugin with a panel, settings, actions and HTTP requests
- [plugins/local-review](../plugins/local-review/) — JavaScript plugin with comment threads in Changes and key-value storage
- [plugins/web-search-brave](../plugins/web-search-brave/) and [plugins/web-search-exa](../plugins/web-search-exa/) (built from [src/web-search](../src/web-search/)) — Go WebAssembly module providing a tool
- [plugins/cua-driver](../plugins/cua-driver/) — data-only plugin with an MCP server that gets variables of the screen, and a skill
- [plugins/gemini](../plugins/gemini/) — a connection to a program that speaks ACP and runs its own loop
- [plugins/muse](../plugins/muse/) — a program that is only the model of agenticc's loop, over ACP or started for each message, as a setting says
- [plugins/agy](../plugins/agy/) — the same with files, a log that is checked and conversations that are deleted, over ACP or with a process for each chat
- [plugins/claude](../plugins/claude/) — connection to a program that a script speaks to
- [plugins/openai](../plugins/openai/) — two connections to an address, with a login and with that of another program
