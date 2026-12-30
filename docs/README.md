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
| Ship MCP servers, skills, commands, agents, hooks or connections | [parts.md](parts.md) |
| Understand install, enable, idle, update, disable, remove and errors | [lifecycle-and-errors.md](lifecycle-and-errors.md) |
| Pack and publish a plugin to this repository or your own | [publishing.md](publishing.md) |

## Machine-readable files in this repository

- `schema/` — JSON Schemas for `plugin.json` and `store.json`
- `sdk/agenticc.d.ts` — TypeScript types for events and actions
- `templates/` — starting points for new plugins
- `tools/check` — local checker (`go run ./tools/check [folder]`): both JSON files, the pictures, the size, the headers of skills and agents, and the syntax of `main.js` where `node` is installed
- `tools/try.mjs` — runs a script without agenticc (`node tools/try.mjs plugins/<name> '<event>'`) and prints its actions

## Working examples in this repository

- [plugins/weather](../plugins/weather/) — JavaScript plugin with a panel, settings, actions and HTTP requests
- [plugins/local-review](../plugins/local-review/) — JavaScript plugin with comment threads in Changes and key-value storage
- [plugins/web-search-brave](../plugins/web-search-brave/) and [plugins/web-search-exa](../plugins/web-search-exa/) (built from [src/web-search](../src/web-search/)) — Go WebAssembly module providing a tool
- [plugins/cua-driver](../plugins/cua-driver/) — data-only plugin with an MCP server and a skill
- [plugins/muse-code](../plugins/muse-code/) — data-only plugin with an ACP connection
