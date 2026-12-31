# Connections: add a model program or a service

A plugin can give agenticc a connection to a model. This page is for whoever writes one. The checks refuse what agenticc refuses, and say what to do; `schema/plugin.schema.json` has every field for an editor.

## Which kind

| You have | Write | Needs code | Real one |
| --- | --- | --- | --- |
| a program that speaks ACP | `connections` with `command` | no | [plugins/muse-code](../plugins/muse-code/), [plugins/agy](../plugins/agy/) |
| a program that keeps the conversation and speaks lines of JSON of its own | `programs` | a script | [plugins/claude](../plugins/claude/) |
| an address that speaks OpenAI's chat completions or responses | `connections` with `url` | no | [plugins/openai](../plugins/openai/) |

Take the first that fits. A plugin cannot connect an address with another format, or a program that has only a screen. An address with a key for yourself alone needs no plugin: `/connections add`.

## Names

A person picks a connection by its full name, `<plugin>_<id>:<kind>`. If `id` is the plugin's name it is `<plugin>:<kind>`: the plugin `agy` with the id `agy` gives `agy:sdk`.

| Kind | When |
| --- | --- |
| `acp` | A program that speaks ACP and runs its own loop and tools |
| `sdk` | A program that is only the model of agenticc's loop: ACP with `host_tools`, or one of `programs` |
| `oauth`, `borrowed`, `key` | An address with the login of `auth`, with `login_file`, with another secret |

- The plugin's name begins with a letter and is not `custom`. The part before the colon has at most 64 characters. No full name is there twice, and no `id` twice among programs that speak ACP.
- **Keep the `id` and what makes the kind.** Profiles and chats hold the full name: under another one their turns are refused.
- A connection may not have the name of one built into agenticc, such as `openai:key` or `gemini:acp`. For ACP the ids `openai`, `anthropic`, `claude`, `gemini`, `gemini-cli`, `copilot`, `bedrock` and `vertex` are refused.
- Once the plugin is on in one profile, its program is there in every profile of that agenticc home that has not switched the plugin off. An address is there only in the profile that has the plugin on.

## All programs

Both kinds of program have `id`, `title` (what people see, up to 100 characters), `command`, `install` and `platforms` as [an MCP server has them](parts.md#mcp), and:

| Field | Rules |
| --- | --- |
| `command` | A name, not a path. (Only one that speaks ACP may give a whole path.) A person can name a file with `AGENTICC_<NAME>_BINARY`: `AGENTICC_MY_TOOL_A_BINARY` for `my-tool_a:sdk`. |
| `find` | Up to 16 folders below the home folder, without `~/`, looked at after `PATH`. Without it `.local/bin`, `.npm-global/bin` and `.bun/bin`. |
| `version_args` | Up to 8 arguments that make it print its version. Without them agenticc never asks for it. |
| `env`, `pass_env` | [As for an MCP server](parts.md#what-a-program-gets-of-the-environment). Neither may name what agenticc sets itself: `HOME`, `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`, `TMPDIR`, `TEMP`, `TMP`, `BROWSER`; `env` not `PATH` either. |
| `home.folders` | The program's own folders below the home folder, such as `.tool` or `.config/tool`. Refused: a folder of many programs (`.config`), a person's own (`Documents`), one with sign-ins of other programs (`.aws`), a `~` in the name. |
| `result_bytes` | How much of one tool result the program shows its model, 1,000 to 10,000,000. Without it, all. With ACP it stands in `host_tools`. |

## A program that speaks ACP

The least is a command. The program then signs in and keeps its state in a private folder, and runs its own tools, asking first:

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "demo-code",
  "version": "1.0.0",
  "connections": [
    {
      "id": "cli",
      "title": "Demo Code",
      "command": "demo",
      "args": ["acp"],
      "install": "Install Demo Code and run agenticc auth login demo-code_cli:acp."
    }
  ]
}
```

With more fields it uses the person's own sign-in (`home`) or becomes the model of agenticc's loop (`host_tools`). This one is `demo:sdk`:

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "demo",
  "version": "1.0.0",
  "connections": [
    {
      "id": "demo",
      "title": "Demo",
      "command": "demo",
      "args": ["acp", "--agent", "${name}", "--add-dir", "${files}", "--log-file", "${log}"],
      "install": "Install Demo and run demo once to sign in.",
      "version_args": ["--version"],
      "home": {"folders": [".demo"], "keychain_without": ".demo/login"},
      "sign_in": {"hint": "sign in with `demo` in a terminal", "log_missing": "not signed in"},
      "files": [
        {"path": "agents/${name}.md", "text": "---\nname: ${name}\ntools: []\n---\n"},
        {"path": "mcp.json", "text": "{\"mcpServers\":{\"ag\":{\"command\":\"${relay:json}\",\"args\":[\"${relay_arg}\"]}}}\n"}
      ],
      "host_tools": {"prefix": "mcp_ag_", "conversation_key": "demo/session"},
      "session": {"meta": {"demo": {"system": "${system}"}}},
      "check": {"each_session": "agent ${name} loaded", "never": ["agent ${name} not found"]},
      "history": {"file": "chats/${session}.db", "delete": ["chats", "delete"]}
    }
  ]
}
```

| Field | Meaning and limits |
| --- | --- |
| `home` | The program runs with the person's home folder and sign-in and reads and writes its `folders`, one to four. `keychain_without`: the macOS keychain is open while this file in one of them is missing or empty. |
| `sign_in` | `hint` says what to do, and is required with `home`. `link_after` stands before a link the program prints. In its log: `log_missing` means no sign-in, `log_done` signed in after all, lines with `log_show` (small letters) are shown. |
| `files` | Up to 16 texts of at most 32 KiB, written before each start into a folder the program can read and not write. |
| `host_tools` | The program has no tools of its own: its model gets agenticc's over MCP. `prefix` is what the program puts before their names, `conversation_key` the `_meta` entry of `tools/call` that names the session. Optional: `list_meta` (the `_meta` of each tool, up to 4 KiB), `call_seconds` (10 to 3,600, how long the program waits for a call; 170), `extra_args` (up to 16 arguments the program adds by itself). |
| `session` | `mode` to hold sessions in, `meta` (up to 4 KiB) as `_meta` of `session/new`, `titles`: `true` if the program names its conversations, `commands`: its slash commands that it does not advertise. With `host_tools`, `meta` needs `${system}` in one of its texts. `counts`: `true` only if the program tells every request to its model with `usage_update`: a text for which it told none is then its own message, such as that of a used-up quota, and the turn fails with it. |
| `check` | The log must say `each_session` once for every session, and nothing of `never`; else the program is not used. With `host_tools` write one: it is the proof that the program's own tools are off. |
| `history` | agenticc deletes the conversations it opened and no others, in the first of `folders`: with the program's `delete` arguments and the ids for which `file` exists, then the folder `rest`. `file` and `rest` have `${session}` in their last part. Needs `home`. |
| `print` | A second way to run a program with `host_tools`, see below. |

| Placeholder | Where | What |
| --- | --- | --- |
| `${files}`, `${files/<path>}`, `${name}` | `args`, `files` | The folder of `files`; one of them or a folder they lie in; a random name made once for this computer |
| `${log}` | `args` | A new log for each start. `check`, `log_missing` and `log_show` need it |
| `${relay}`, `${relay_arg}` | text of `files` | The program and its argument that serve agenticc's tools; needs `host_tools` |
| `${name}`, `${system}`, `${session}` | `check`, `session.meta`, `history` | The same name, agenticc's instructions, a conversation |

`${…:json}` is the value as it stands inside a JSON string.

**`print`** starts a process for each chat instead of one that speaks ACP for all. agenticc knows the events that `agy --print` prints, and no others. A setting of the plugin chooses it; [plugins/agy](../plugins/agy/plugin.json) shows it whole.

| Field | Meaning and limits |
| --- | --- |
| `when` | `{"key", "values"}`: a setting of kind `bool` or `choice`, and the values that choose this way. |
| `args` | Groups `{"when", "args"}`, up to 64; `when` is `model`, `effort` or `session`. They may hold these three, `${name}`, `${log}` and `${chat}`, a folder of the chat's own that the program can only read. `${chat}`, and with `check` also `${log}`, has to be in a group without `when`. |
| `agent` | The `path` of one of `files`. Each chat gets it in `${chat}`, with agenticc's instructions and what was said before after its text. |
| `efforts` | The levels it takes, the least first. |
| `thinking` | The program's record of a conversation in the first folder of `home`, where agenticc reads what the model thought. `${session}` is a folder of its own in it. |

Windows has no sandbox for such a program: it starts there only with `AGENTICC_ACP_UNCONFINED=1`, and the person is told so.

## A program that the script speaks to

agenticc starts the program, keeps the processes and the history, runs the tools and hides credentials. `plugin.json` says what is started and touched, the script how the program is spoken to.

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "echo",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "programs": [
    {
      "id": "echo",
      "title": "Echo",
      "command": "echo-model",
      "install": "Install echo-model and sign in with it.",
      "args": [
        {"args": ["chat", "--system-file", "${system_file}"]},
        {"when": "model", "args": ["--model", "${model}"]}
      ],
      "says": {"kind": ["ask"]}
    }
  ]
}
```

```js
let text = "";
on("turn", step => {                                     // what the round brings
  text = "";
  const {prompt} = JSON.parse(step);                     // one message or more
  program.send(JSON.stringify({kind: "ask", text: prompt.map(p => p.text).join("\n\n")}));
});
on("line", line => {                                     // one line of the program
  const m = JSON.parse(line);
  if (m.hello) program.ready("{}");
  if (m.say) { text += m.say; program.text(m.say); }     // a piece of the reply
  if (m.end) program.reply(JSON.stringify({text, usage: {input: m.input, output: m.output}}));
});
on("cut", () => JSON.stringify({text, partial: true}));  // the reply broke off: what there is of it
```

| Field | Meaning and limits |
| --- | --- |
| `args`, `env` | Lists, for what is started depends on the round: groups `{"when", "args"}` and variables `{"when", "name", "value"}`, up to 64 each. One is there if the value `when` is there, or with `"!name"` if it is not. |
| `pass_env` | Here also no name with `TOKEN`, `SECRET`, `PASSWORD`, `API_KEY` or `CREDENTIAL` in it. |
| `opening` | Up to 16 JSON objects, the lines the program is sent first. |
| `says` | Required: what the script may write. For each member of a line, a path with dots, its allowed texts. One without a dot has to be in every line; what a path leads through is an object or not there. |
| `versions` | `min` and `tested` as up to 8 numbers with dots, and up to 64 `broken` ones as the program prints them. An older or broken program is refused. Needs `version_args`. |
| `home` | `folders` has one, and `env` names the variable that puts another in its place; it is passed by itself. `transcripts` with `suffix` is where its sessions lie in it. The path needs the folder `${work}`, which only agenticc's own chats have, for old ones are deleted there. `leftovers` has files that begin with the number of a process. |
| `label`, `provider` | What begins its errors, without it the title. Whose models it runs, such as `anthropic`: their prices and levels apply. |
| `shared_system` | `true`: the part of the system text that is the workspace's own opens the chat instead, so that the program can cache the rest. |
| `efforts` | The levels it takes, the least first. |

Values for `when` and `${…}`: `system_file`, `model`, `tools` (names with commas), `session`, `effort`, `max_output`, `touch`, `touch_at`. Only for `when`: `resume` (the session has a transcript), `thinking_off`, `alone` (no sub-agents), `list` (only the models are asked for), `short_cache`.

**The script** gets no events and has no `emit`. agenticc calls the functions it registered with `on`, and the script calls `program.*`. `turn`, `line` and `cut` are needed; the rest adds listing models, going on with an old chat, tool calls, limits and prices. `ProgramCalls` and `program` in [sdk/agenticc.d.ts](../sdk/agenticc.d.ts) list them all with what they take. None may be `async`. A call may take 20 s and 256 MB. Each process has an instance of its own. The script is not told which of several `programs` it speaks to: give each a plugin of its own.

- Before `turn` agenticc waits for `program.ready`.
- A picture and a long text of an earlier turn may be a name in the script; agenticc puts them in when the line is written. Pass them on whole.
- The plugin may not have `http` or `net:<host>`: what the script reads must have no way out.
- `AGENTICC_<NAME>_TRACE` names a file for notes of `program.trace`.

## An address

agenticc runs its own loop, tools and prompts and talks to the address itself. The example is the gateway of a company with its own login:

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "acme",
  "version": "1.0.0",
  "auth": {
    "device": "https://login.example.org/device",
    "token": "https://login.example.org/token",
    "client_id": "agenticc"
  },
  "settings": [{"key": "careful", "label": "Careful mode", "kind": "bool"}],
  "connections": [
    {
      "id": "acme",
      "title": "Acme gateway",
      "url": "https://llm.example.org/v1",
      "format": "responses",
      "secret": "login",
      "headers": {"X-Team": "tools"},
      "additions": [
        {"when": {"key": "careful", "values": ["true"]}, "body": {"safety": {"level": "high"}}, "applied": "/safety/level"}
      ]
    }
  ]
}
```

| Field | Meaning and limits |
| --- | --- |
| `url` | Where `/responses` or `/chat/completions` follows, without `?` and `#`. `https`, or `http` to this computer. |
| `format` | `openai` (chat completions) or `responses`. A login, of `auth` or of a file, needs `responses`. |
| `chatgpt` | `true`: `responses` in the way of the ChatGPT backend. |
| `secret` | `"login"` for the login of [`auth`](auth.md), or the `key` of a setting of kind `secret`. Sent as `Authorization: Bearer …`. Give this or `login_file`. |
| `login_file` | The login another program keeps: `program` (its name), `path`, where in it `access_token`, `refresh_token` and, if there, `id_token` and `account` are, and `token` (address) and `client_id` to renew it. agenticc writes the renewed login back. |
| `headers` | Up to 32 more headers. Those agenticc writes itself, such as `Authorization` and `Content-Type`, are refused. |
| `account` | Where the claims of the login's token hold what `${account}` stands for. |
| `version` | What `${version}` stands for: `min`, three numbers, or a later one that another program noted `at` a place of its `file`. |
| `models` | Where the models are listed: `url`, `headers`; in the answer the `list`, in an entry the `id`, both as up to 8 places (the entries of all lists count, and the first id), the `window` in tokens, `window_percent` of it to use, and `hidden`. If one of the lists has entries of another form, `entries` says for its place how these are read, instead of the fields beside it: `{"/data": {"id": ["/id"]}}`. Without `models`, `<url>/models` as OpenAI lists them. |
| `additions` | Up to 16 things a request gets besides, see below. |

- **A place in JSON** is a pointer: `/tokens/access_token`. `hidden` and `offered` are `{"at": "/visibility", "values": ["hide"]}`: an entry fits if it has one of the values there, as a text or in a list.
- **Headers** and the address of `models` may hold `${version}`, `${os}` and `${arch}`, a header `${account}` too.
- **A file of another program** (`login_file.path`, `version.file`) is a `.json` file in the folder of that program: `~/.tool/…`, or `~/.config/tool/…` and the like in `~/.cache`, `~/.local`, `~/.local/share`, `~/.local/state`, `~/Library/Application Support`, `~/AppData/Roaming` and `~/AppData/Local`. A file that lies loose there is refused, and so are the folders of agenticc and of Claude Code.
- **An addition** has a `body` of at most 1,000 bytes. It adds fields and never changes one that agenticc writes, such as `model`, `input`, `tools` or `reasoning`. Two may give one field only for different values of one setting. With `when` it is sent only while a setting of kind `bool` or `choice` has one of `values`; with `offered` only to models whose entry in the list fits, which needs `models`. For `responses` alone: `applied` is where the response says what the service did, and names a text of `body`; `refused` lists error codes after which agenticc does not send the request again.

## What the person is asked

Before the plugin is on, and again at an update that changes one of these. agenticc writes a few plain sentences, and behind them the exact lines: folded in the window, with `--details` in the shell (`agenticc plugin list --details`).

| Kind | Asked about |
| --- | --- |
| every one | the full name, and that it takes the place of agenticc's own of that name |
| both programs | the command line with `find`, the variables, `version_args`, `platforms` |
| ACP | the folders of `home`, the sign-in and the keychain; path and text of `files`; that the model gets agenticc's tools, and `list_meta`; `mode` and `meta` of `session`; `check`, also that there is none; what `history` deletes; of `print` all but `efforts` |
| script | each `when`, the lines of `opening`, what `says` allows, the sessions and leftovers that are written and deleted |
| address | the addresses, which login is read from where and renewed as which app, headers, `format`, `chatgpt`, `account`, `version`, of each addition `body`, `when` and `offered`, and a `default` that switches one on |

**Nobody is asked** about the script itself, titles and other words for people, `versions`, `efforts`, `provider`, `shared_system`, or how an answer, a log or a tool call is read: `sign_in`, the rest of `host_tools` and `session`, `history.file`, the places in a list of models, `applied` and `refused`. [Reviewers](../CONTRIBUTING.md#6-what-reviewers-look-at) read those.

A program that is not installed is named with its `install` text, and the plugin is still enabled.

## Test it

1. `go run ./tools/check plugins/<name>` names every field that agenticc would refuse.
2. A script: play the program with [`tools/try.mjs`](../tools/try.mjs). It prints the command line, what the script sends and what it tells, and stops at what agenticc refuses of these. No program is started, and it does not look at time, sizes and the order in which agenticc reads. For the example above:

   ```sh
   node tools/try.mjs plugins/echo '{"begin": {"model": "small"}}' '{"line": {"hello": true}}' \
     '{"turn": {"prompt": [{"text": "Hi"}]}}' '{"line": {"say": "Hi"}}' '{"cut": null}' '{"line": {"end": true, "input": 3, "output": 2}}'
   ```

3. Then in agenticc, installed and switched on in a home folder for tests ([CONTRIBUTING.md](../CONTRIBUTING.md#3-try-it-locally)): a folder that is only copied gives no connection that speaks ACP, and a built-in one of the same name would answer. This starts the real program or asks the real service, and may use up what the account allows; an agent asks the person first.

   ```sh
   agenticc connections                             # is it there, under the right name?
   agenticc run --provider <full name> 'Say hi'
   ```

   Try a chat with a tool call, a stop in the middle of a reply, a chat that goes on after a restart, and the same without a sign-in and without the program.
4. Say in `store.json` what was not tried with the live program or service.

Start from [templates/connection](../templates/connection/) (ACP), [templates/program](../templates/program/) (script) or [templates/address](../templates/address/).
