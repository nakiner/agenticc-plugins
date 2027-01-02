# Life of a plugin, updates and errors

## Lifecycle

1. **Install.** agenticc downloads the `.tar.gz` archive (at most 40 MiB, within 3 minutes), checks its SHA-256 digest against the index, checks the archive layout, the manifest and that every file it names is there, and unpacks it into `<profile>/plugins/<name>/`. Nothing runs. The plugin is **disabled** (`disabled_plugins`). One from the built-in store is noted as **Verified**, any other, also from a folder or an archive, as **Unverified** ([what that means](publishing.md#what-the-signature-protects)).
   - An archive in Claude Code plugin format is converted into agenticc's format in memory during install or update; anything that could not be converted is listed before enabling.
   - Installing a folder by hand (copying it into `<profile>/plugins/<name>/`) leaves it enabled immediately unless listed in `disabled_plugins`.
   - With **Folder…** in the desktop app, links, hidden files and all that [an archive may not hold](publishing.md#what-an-archive-may-hold) are left behind, so your sources may lie beside the plugin.
2. **Enable.** The user sees what the plugin asks for, [in sentences and exactly](permissions.md): permissions, hosts, login addresses and scopes, MCP programs or URLs, [connections](connections.md#what-the-person-is-asked), hooks, `code.memory_mb` above 64, and `files` to download. After confirmation the plugin is on; declared `files` are downloaded only when the person asks for them in its settings. If the program of an MCP server or a connection is missing, agenticc shows its `install` text and still enables the plugin. A part for other `platforms` is left out with the reason. With `--window` a plugin is on only in the window: a terminal chat then gives the model none of its tools, skills and MCP servers, and the rest works there as before.
3. **First use.** Code is loaded only when the first event or tool call arrives. An enabled plugin that is not used holds no memory.
   - Compiled WASM modules are cached under `<profile>/cache/plugins/<module sha256>/` so later calls start in ~0.1 s instead of ~2 s. The cache is pruned when new modules are added (unused for 30 days, then oldest above 400 MB) and unused entries are cleaned after `install`, `update` and `remove`.
4. **Idle.**
   - A script that answers events is unloaded after **1 minute** without one, or earlier: see [javascript.md](javascript.md#unloading-and-state). One that speaks to a program lives as long as its process.
   - A compiled WASM module in memory is unloaded after **1 minute** without a call (or sooner when unused modules exceed 30 MB together).
   - A `speech` WASM process is stopped after **5 minutes** without use.
5. **Update.** By itself within about an hour while agenticc is open (once a day before agenticc 0.9.9), or `agenticc plugin update <name>`; `<name>@<version>` goes to one version, also back. The store (`kv.json`), settings and secrets are kept; a secret whose setting the new version has not is deleted. A new version that asks for more than the old one (permissions, hosts, login changes, programs with their arguments and variables, [connections](connections.md#what-the-person-is-asked), higher `memory_mb` above 64, files, a tool, skill, agent, command or hook the old one had not, a program that leaves the sandbox, or a tool that became `readonly`) is installed only after the user says yes to it; until then the old one stays. Nobody is asked about a change in the files alone, such as another script or skill of the same name: such a version is installed by itself. A version that needs a later agenticc (`agenticc`) or another platform is not offered; the latest one that runs is (from agenticc 0.9.9). Only a later version is an update: numbers are compared one by one, see [publishing.md](publishing.md#versions-and-immutability). An update comes only from the source the plugin came from. A plugin that [left its source](publishing.md#taking-a-plugin-out) stays and works on, without updates, and is shown as no longer in its source. A chat turn that is already running finishes with the old version.
6. **Disable.** `agenticc plugin disable <name>`. Everything the plugin added disappears at once: buttons, tabs, settings section, tools, MCP servers, skills, commands, agents, hooks, and connections, in this profile only: another one that has the plugin on goes on with its own version. Running work is stopped; what serves a turn ends with it. Settings, secrets, login, `kv.json` and downloaded files stay.
7. **Remove.** `agenticc plugin remove <name>`. The plugin folder, `kv.json`, settings, secrets, login, downloaded files, and connection login folders are deleted. The private folder of a connection's program, with the sign-in in it, is shared by all profiles and goes with the last one that has the connection.

Calling a disabled plugin returns a message telling the user how to enable it.

In **plan** and **review** modes, plugin tools are not started.

## Replacing files during development

If you edit a script (`code.js`) or `plugin.json` in place, agenticc detects the change on the next event and reloads the script. If you replace a WASM module (`plugin.wasm`) while a chat already called it, start a new chat to load the new binary.

## Errors

- A plugin error never breaks the chat. The user sees the plugin's name and one sentence.
- A script that throws an uncaught error, runs past 0.5 s, or exceeds 64 MiB is stopped along with its current piece of work. The next event starts a fresh VM.
- An invalid or forbidden action ends the current piece of work with an error naming the plugin, action and field, for example: `weather: http: the plugin has no permission for example.org`.
- **Of a failed answer nothing is shown, inserted or sent to the chat:** no panel, notice, inserted text or message, also none that stood before the error. An answer fails with a wrong action, with `done` and an `error`, and when the person has stopped the work before it came. Threads stay.
- **Effects keep your order.** A `store.set` after a panel, a notice, an inserted text or a message waits with it, and is written or dropped with it. One before all of these is written at once and stays. So emit `chat.send` first and then the `store.set` that notes it.
- After a request that changed something, the error of work that then fails says that the request was already carried out.
- A plugin reports its own error with `{"do": "done", "error": "…"}` (or `{"error": "…"}` in a tool call). agenticc shows it, above the panel if the work began there: draw no panel for it. In the shell this prints to stderr and exits with code `1`.
- **Shell streams and exit codes:**
  - `stdout`: only the final result (`done.text`, or `done.data` with `--json`, or rendered panel text).
  - `stderr`: messages, progress and errors.
  - Exit code: `0` on success, `1` on plugin error, `2` on CLI usage error.
  - Without a terminal, nothing interactive is asked; actions that need a person fail and say so. `Ctrl+C` stops running work.
- **No automatic retry of side effects:** if an HTTP request that may change remote state (anything other than `GET`, `HEAD`, `OPTIONS`) was sent and the plugin or connection fails afterwards, agenticc records the outcome as unknown and does not retry it.
