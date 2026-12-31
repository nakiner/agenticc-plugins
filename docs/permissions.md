# Permissions

Permissions control what a plugin's `code` may ask agenticc to do. They are declared in `plugin.json` under `"permissions"` (up to 64 unique entries; requires `code`).

Before a plugin is enabled, agenticc says in a few plain sentences what it asks for: permissions, hosts, sign-ins, programs with the variables they get, hooks, what the model is offered, memory above 64 MB, files to download. The exact lines, with every argument, address and text, are behind them (`--details` in the shell). An update that asks for more waits for a yes: see [lifecycle-and-errors.md](lifecycle-and-errors.md).

## Available permissions

| Permission | What the code may do | Requirements and limits |
| --- | --- | --- |
| `kv` | Keep data between runs (`store.get`, `store.set`, or `kv`/`kv_set` in a module). | 1 MiB total per plugin in the profile (`kv.json`). |
| `log` | Write lines to the chat's log (`log` in tool call responses). | Requires `code.wasm`. Tools only. |
| `notify` | Show a short message (`notify` action or `notify` in tool call responses). | Up to 500 characters per notification. |
| `llm` | Ask the helper language model (`need_llm` in tool call responses), which costs money. | Requires `code.wasm`. Tools only. |
| `net:<host>` | Send HTTP requests to `<host>` (exact hostname or IP, no scheme, port or path), and attach secrets to `https://` requests to that host. | Allows private/local hosts when explicitly named. |
| `http` | Send HTTP requests to any public host on the internet. | Never carries secrets. Cannot reach private or loopback addresses. |
| `microphone` | Receive audio recordings made with the dictation button (`audio` event). | Requires `speech` in `plugin.json`. |
| `changes` | Receive changed file names, Git repository metadata (`repo`), line comments (`changes.comment`), `place` action arguments, and show threads in Changes (`changes.threads`). | Read-only view of changes; cannot edit workspace files. |
| `chat.send` | Send a message to the current chat's agent (`chat.send`). | Only once per piece of work started by a person's `click` or `command` in a chat. |

## What needs no permission

These actions are always available to plugin code because the user sees the result and decides what to do:

- Drawing panels (`panel`)
- Putting text into the chat input field without sending (`composer.insert`)
- Showing progress (`progress`)
- Finishing work (`done`)
- Starting a declared `auth` sign-in (`login`), which opens a browser only after a person's `click` or `command`
- Ending a module's answer (`end`)

## What is never possible

No permission grants any of the following to plugin code (`js` or `wasm`):

- Reading arbitrary files on the computer (only files the user explicitly passes to a `file` or `place` argument, audio files in `audio`, or declared `files` under `/files/` for a module)
- Writing files on the computer (only the 1 MiB `kv` store)
- Starting programs or spawning processes from plugin code (external programs can only be declared up front in `mcp`, `hooks`, `connections` or `programs`, where the user sees them before enabling)
- Reading the chat history or other messages (only the single message whose `message` button was clicked). **A script of [`programs`](connections.md#a-program-that-the-script-speaks-to) is the exception:** it gets the whole chats on its connection, with the tool calls and their results. The person is told so, and such a plugin can reach no network. With [`host_tools`](connections.md#a-program-that-starts-mcp-servers) the calls and results go past it
- Reading a secret or login token (agenticc substitutes `${secret.<key>}` on the host and redacts it from responses)
- Approving tool calls or permissions
- Changing agenticc's own settings or other plugins' data
- Sending a chat message on a timer, from a hook, or on behalf of the agent
