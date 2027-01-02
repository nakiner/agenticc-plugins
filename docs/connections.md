# Connections: add a model program or a service

A plugin can give agenticc a connection to a model. This page is for whoever writes one. The checks refuse what agenticc refuses, and say what to do; `schema/plugin.schema.json` has every field for an editor.

## Which kind

| You have | Write | Needs code | Real one |
| --- | --- | --- | --- |
| a program that speaks ACP, the Agent Client Protocol | [`connections` with `command`](#a-program-that-speaks-acp) | no | [plugins/gemini](../plugins/gemini/) with its own loop, [plugins/agy](../plugins/agy/) as the model |
| a program that answers one message and ends (`tool exec`, `tool -p`) and starts MCP servers | [`programs` with `host_tools` and `per_message`](#a-program-that-is-started-for-each-message) | a script | [plugins/muse](../plugins/muse/) |
| a program that reads messages as lines of JSON until its input ends, and starts MCP servers | [`programs` with `host_tools`](#a-program-that-starts-mcp-servers) | a script | [plugins/agy](../plugins/agy/), its second way |
| a program that asks for its tools in lines of JSON of its own | [`programs`](#a-program-that-asks-for-its-tools) | a script | [plugins/claude](../plugins/claude/) |
| an address that speaks OpenAI's chat completions or responses | [`connections` with `url`](#an-address) | no | [plugins/openai](../plugins/openai/) |

Take the first that fits. One plugin can give a program in two ways and let a setting choose: [a second way](#a-second-way-to-run-a-connection). A plugin cannot connect an address with another format, or a program that has only a screen. An address with a key for yourself alone needs no plugin: `/connections add`.

**Find out first**, from the program's help and documents. The answers are the fields below:

1. Which command makes it speak ACP, or read a message and print JSON lines? (`args`)
2. Where does it keep its sign-in and its conversations below the home folder? (`home.folders`) Which variable stops its updates? (`env`)
3. Can its own tools, skills, memory and rules of the repository be switched off? (`args`, `files`) If not, let it run its own loop: ACP without `host_tools`.
4. How is it told of an MCP server: in ACP's `session/new`, in a file, in an argument? By which name does its model then call the tool `read` of the server `ag`? What stands before `read` is `host_tools.prefix`, such as `mcp__ag__`.
5. Where does it take a system text: in `_meta` of `session/new`, a file, an argument, nowhere?
6. Without ACP: which line names the conversation, and which argument goes on with it in a new process? Which lines hold the text, the begin and end of a tool, the tokens, the end and an error?

## Names

A person picks a connection by its full name, `<plugin>_<id>:<kind>`. If `id` is the plugin's name it is `<plugin>:<kind>`: the plugin `agy` with the id `agy` gives `agy:sdk`.

| Kind | When |
| --- | --- |
| `acp` | A program that speaks ACP and runs its own loop and tools |
| `sdk` | A program that is only the model of agenticc's loop: ACP with `host_tools`, or one of `programs` |
| `oauth`, `borrowed`, `key` | An address with the login of `auth`, with `login_file`, with another secret |

- The plugin's name begins with a letter and is not `custom`. The part before the colon has at most 64 characters. No full name is there twice, unless a setting chooses between the two ([`when`](#a-second-way-to-run-a-connection)), and no `id` twice among programs that speak ACP, also where their kinds differ.
- **Keep the `id` and what makes the kind.** Profiles and chats hold the full name: under another one their turns are refused, and never run on another connection.
- A connection may not have the name of one built into agenticc: `openai:key`, `anthropic:key`, `gemini:key`, `gemini:oauth`, `copilot:oauth`. A program that speaks ACP and has `host_tools` may not have the name of a provider before the colon either: `openai`, `anthropic`, `gemini`, `copilot`, `bedrock`, `vertex`. One with its own loop may: `gemini:acp` stands beside `gemini:key`, and nothing of the provider is taken for it.
- **It counts in the profile that has the plugin on**, in the version this profile has, and in no other. So do the yes to run the program or to send chats to the address, the login, the secrets and the settings. Two profiles with two versions each run their own.
- It is there from the next turn, without a restart, and gone when the plugin is off.

## All programs

Both kinds of program have `id`, `title` (what people see, up to 100 characters), `command`, `install` and `platforms` as [an MCP server has them](parts.md#mcp), and:

| Field | Rules |
| --- | --- |
| `command` | A name, not a path. (Only one that speaks ACP may give a whole path, with the `platforms` that have it.) A person can name a file with `AGENTICC_<NAME>_BINARY`: `AGENTICC_MY_TOOL_A_BINARY` for `my-tool_a:sdk`. |
| `find` | Up to 16 folders below the home folder, without `~/`, looked at after `PATH`. Without it `.local/bin`, `.npm-global/bin` and `.bun/bin`. |
| `version_args` | Up to 8 arguments that make it print its version. Without them agenticc never asks for it. |
| `env`, `pass_env` | [As for an MCP server](parts.md#what-a-program-gets-of-the-environment). Neither may name what agenticc sets itself: `HOME`, `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`, `TMPDIR`, `TEMP`, `TMP`, `BROWSER`; `env` not `PATH` either. In `env` of a program that speaks ACP `${private}` is its private folder. A variable that says where sign-ins are kept, such as `CODEX_HOME` or `GEMINI_CLI_HOME`, may have only that value: `{"GEMINI_CLI_HOME": "${private}"}`. |
| `home.folders` | The program's own folders below the home folder, such as `.tool` or `.config/tool`. Refused: a folder of many programs (`.config`), a person's own (`Documents`), one with sign-ins of other programs (`.aws`), a `~` in the name, one that lies in another of the list. |
| `result_bytes` | How much of one tool result the program shows its model, 1,000 to 10,000,000. Without it, all. With ACP it stands in `host_tools`. |

**The sandbox.** A program that speaks ACP, and one of `programs` with `host_tools`, runs in agenticc's sandbox: it reaches the network, its private folder and the folders of `home`, and with `host_tools` no workspace. Linux and macOS have it. On Windows such a program starts only if the person sets `AGENTICC_PROGRAM_UNCONFINED=1`, and they are told so when the plugin is switched on. One of `programs` without `host_tools` runs outside the sandbox, as the person.

## A program that speaks ACP

The program speaks ACP on its standard input and output. The least is a command. The program then signs in and keeps its state in a private folder, which is also its `HOME`, and runs its own tools, asking first. A person signs in with `agenticc auth login <full name>`:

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

With more fields it uses the person's own sign-in (`home`) or becomes the model of agenticc's loop (`host_tools`). If its own tools can be switched off by arguments, and it takes MCP servers from `session/new`, this is all; it is `solo:sdk`:

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "solo",
  "version": "1.0.0",
  "connections": [
    {
      "id": "solo",
      "title": "Solo",
      "command": "solo",
      "args": ["acp", "--no-own-tools"],
      "env": {"SOLO_NO_UPDATE": "1"},
      "install": "Install Solo, run solo once in a terminal and sign in.",
      "home": {"folders": [".config/solo", ".local/share/solo"]},
      "sign_in": {"hint": "sign in with `solo` in a terminal"},
      "host_tools": {"prefix": "mcp__ag__"}
    }
  ]
}
```

One that needs a file for its agent and its servers, and shows in a log that it took them, is `demo:sdk`:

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
| `home` | The program runs with the person's home folder and sign-in and reads and writes its `folders`, one to four. `keychain_without`: the macOS keychain is open while this file in one of them is missing or empty. `keychain`: `true` if the program keeps its sign-in in the macOS keychain and only a note of it in a file: the keychain is then always open to it (from agenticc 0.9.9). Give one of the two. |
| `sign_in` | `hint` says what to do, and is required with `home`. `link_after` stands before a link the program prints. In its log: `log_missing` means no sign-in, `log_done` signed in after all, lines with `log_show` (small letters) are shown. |
| `files` | Up to 16 texts of at most 32 KiB, written before each start into a folder the program can read and not write. What is not listed is removed from it. |
| `host_tools` | The program has no tools of its own: its model gets agenticc's over MCP. See [below](#how-the-program-gets-agenticcs-tools). `prefix`, required, is what the program puts before their names. `conversation_key` is the `_meta` entry of `tools/call` that names the session; required if one of `files` has `${relay}`. Optional: `list_meta` (the `_meta` of each tool, up to 4 KiB), `call_seconds` (10 to 3,600, how long the program waits for a call; 170), `extra_args` (up to 16 arguments the program adds by itself). |
| `session` | `mode` to hold sessions in, `meta` (up to 4 KiB) as `_meta` of `session/new`, `titles`: `true` if the program names its conversations, `commands`: its slash commands that it does not advertise. `counts`: `true` only if the program tells every request to its model with `usage_update`: a text for which it told none is then its own message, such as that of a used-up quota, and the turn fails with it. |
| `check` | The log must say `each_session` once for every session, and nothing of `never`; else the program is not used. With `host_tools` write one if the program has such a log: it is the proof that its own tools are off. Without one the person is asked to trust the program. |
| `history` | agenticc deletes the conversations it opened and no others, in the first of `folders`: with the program's `delete` arguments and the ids for which `file` exists, then the folder `rest`. `file` and `rest` have `${session}` in their last part. Needs `home`. |

| Placeholder | Where | What |
| --- | --- | --- |
| `${files}`, `${files/<path>}`, `${name}` | `args`, `files` | The folder of `files`; one of them or a folder they lie in; a random name made once for this computer |
| `${private}` | values of `env` | The program's private folder |
| `${log}` | `args` | A new log for each start, kept for seven days. `check`, `log_missing` and `log_show` need it |
| `${relay}`, `${relay_arg}` | text of `files` | The program and its argument that serve agenticc's tools; needs `host_tools` |
| `${name}`, `${system}`, `${session}` | `check`, `session.meta`, `history` | The same name, agenticc's instructions, a conversation |

`${…:json}` is the value as it stands inside a JSON string: use it wherever a path may have a backslash.

### How the program gets agenticc's tools

agenticc serves its tools as one MCP server that speaks over standard input and output: the program `${relay}` with the one argument `${relay_arg}`. The program starts it, in one of two ways:

- **From one of `files`** that names `${relay}`, or, with `programs`, from an argument. In a file you choose the server's name. With ACP all sessions then share this server, so the program has to say in each `tools/call` which session it is for: `conversation_key`.
- **As ACP tells it.** If no file names `${relay}`, agenticc gives the server, called `ag`, in `mcpServers` of `session/new` and `session/load`, one for each session. Nothing else is needed.

agenticc runs each call with its own approvals. If the model answers before the program has listed the tools, the program is refused.

**agenticc's instructions**, and what was said before in the chat, go where `session.meta` has `${system}` in one of its texts. A program that takes no such text gets both at the beginning of the first message of a session, each marked as agenticc's and not the person's; the person is told so. If the program has a system text of its own, set it to one sentence that says so, as [plugins/muse](../plugins/muse/plugin.json) does. A chat whose instructions change goes on in a new session.

**Where it is kept.** Nothing is written for the connection: it is read from `plugin.json`. The program's private folder is `acp/<name>/` in the agenticc home, where `<name>` is the full name before the colon. All profiles share it, with the sign-in in it. It goes when no profile has the connection any more. A file `acp/<name>.json` that the person wrote counts first, and the plugin is then not switched on.

## A program that the script speaks to

agenticc starts the program, keeps the processes and the history, runs the tools and hides credentials. `plugin.json` says what is started and touched, the script how the program is spoken to. The program must print what its model says in lines of JSON, and its own tools must be off. How it takes agenticc's makes the difference:

| | It asks for its tools in its own lines | It starts the MCP servers it is told of: `host_tools` |
| --- | --- | --- |
| Tool calls | come in lines, the script tells them with `program.reply` and writes the results | go to agenticc over MCP; the script only says when one begins and ends |
| Conversation | the script writes a transcript that the program resumes from, or sends what was said before as text | the program keeps it and goes on by an id it prints: `${session}` |
| Where it runs | outside the sandbox, as the person, in a folder of agenticc's | in the sandbox, with the folders of `home` and no workspace |
| Processes | one for each chat | one for each chat, or with `per_message` one for each message |

### A program that asks for its tools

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

These fields are for both:

| Field | Meaning and limits |
| --- | --- |
| `args`, `env` | Lists, for what is started depends on the round: groups `{"when", "args"}` and variables `{"when", "name", "value"}`, up to 64 each. One is there if the value `when` is there, or with `"!name"` if it is not. |
| `pass_env` | Here also no name with `TOKEN`, `SECRET`, `PASSWORD`, `API_KEY` or `CREDENTIAL` in it. |
| `opening` | Up to 16 JSON objects, the lines the program is sent first. |
| `says` | What the script may write; required without `per_message`. For each member of a line, a path with dots, its allowed texts. One without a dot has to be in every line; what a path leads through is an object or not there. |
| `versions` | `min` and `tested` as up to 8 numbers with dots, and up to 64 `broken` ones as the program prints them. An older or broken program is refused. Needs `version_args`. |
| `home` | `folders` has one, and `env` names the variable that puts another in its place; it is passed by itself. `transcripts` with `suffix` is where its sessions lie in it. The path needs the folder `${work}`, which only agenticc's own chats have, for old ones are deleted there. `leftovers` has files that begin with the number of a process. |
| `label`, `provider` | What begins its errors, without it the title. Whose models it runs, such as `anthropic`: their prices and levels apply. |
| `shared_system` | `true`: the part of the system text that is the workspace's own opens the chat instead, so that the program can cache the rest. |
| `efforts` | The levels it takes, the least first. |
| `when` (of the program itself) | `{"key", "values"}`: a setting that puts this program in place of the connection of its name, [see below](#a-second-way-to-run-a-connection). |

Without `host_tools`, values for `when` and `${…}`: `system_file`, `model`, `tools` (names with commas), `session`, `effort`, `max_output`, `touch`, `touch_at`. Only for `when`: `resume` (the session has a transcript), `thinking_off`, `alone` (no sub-agents), `list` (only the models are asked for), `short_cache`.

### A program that starts MCP servers

With `host_tools` a program also has these fields of [one that speaks ACP](#a-program-that-speaks-acp), with the same meaning, and other values:

| Field | Meaning and limits |
| --- | --- |
| `host_tools` | `prefix`, required, `call_seconds`, `list_meta` and `extra_args`. No `conversation_key`, for each process has a server of its own. `result_bytes` stands beside it, not in it. |
| `files` | A file with `${system}` in its text, where agenticc's instructions go and what was said before, is written once for each chat into the folder `${chat}`, and deleted with it. The others are in `${files}`, for all chats. The program can only read both. One with `${system}` is required, unless an argument has `${system:json}`. |
| `home` | `folders`, up to four, required, `keychain_without` and `keychain`. `journal` is the program's own record of a conversation, a JSON object a line, in the first folder, which `program.added` reads: `${session}` is a folder of its own in it. No `env`, `transcripts` or `leftovers`. |
| `sign_in`, `check`, `history` | `sign_in.hint` is required. A turn that fails while the log says `log_missing` fails with `hint`. `check` and `log_missing` need `${log}` in arguments that are always there. `history` deletes a conversation when its chat ends. |

Values for `when` and `${…}` are then `model`, `effort`, `tools`, `session`, `name`, `log`, `files` and `chat`, and in arguments also `${relay}` and `${relay_arg}`, each as `${…:json}` too.

- **Required:** a group `{"when": "session", …}` with `${session}`, with which the next process goes on with the conversation, and, for a file with `${system}`, `${chat}` in a group without `when`.
- The relay reads two variables that agenticc gives the program, `AGENTICC_ACP_TOOLS_ADDR` and `AGENTICC_ACP_TOOLS_TOKEN`. If the program gives its MCP servers only the variables it is told of, name them as it does. `${AGENTICC_ACP_TOOLS_ADDR}` and `${AGENTICC_ACP_TOOLS_TOKEN}` stay as they are written, for the program to fill in, so no command line shows the token.
- agenticc takes the calls that come within 50 ms as one round. One that takes longer than `call_seconds` is answered with "still running", and its result is the next message. Pictures of a message go with the result of the next call.
- The program has 30 seconds to name its conversation. A chat that waits for the next message keeps its process for an hour, at most 8 of one model.
- The program is not asked for its models: a person types one or leaves `default`. If a connection that speaks ACP has the same name, that one lists them.

A whole one. Its program starts the servers of a file, names its conversation `thread` and counts what each request to the model cost:

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "tally",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "programs": [
    {
      "id": "tally",
      "title": "Tally",
      "command": "tally",
      "install": "Install Tally and run tally once to sign in.",
      "args": [
        {"args": ["run", "--no-own-tools", "--rules", "${chat}/rules.txt", "--servers", "${files}/servers.json"]},
        {"when": "model", "args": ["--pick", "${model}"]},
        {"when": "effort", "args": ["--push", "${effort}"]},
        {"when": "session", "args": ["--thread", "${session}"]}
      ],
      "efforts": ["low", "high"],
      "says": {"op": ["tell"]},
      "home": {"folders": [".tally"]},
      "sign_in": {"hint": "run `tally` in a terminal"},
      "files": [
        {"path": "rules.txt", "text": "${system}"},
        {"path": "servers.json", "text": "{\"ag\": [\"${relay:json}\", \"${relay_arg}\"]}"}
      ],
      "host_tools": {"prefix": "ag_"},
      "history": {"file": "threads/${session}", "delete": ["drop"]}
    }
  ]
}
```

```js
on("turn", step => program.send(JSON.stringify({op: "tell", parts: JSON.parse(step).prompt.map(m => m.text)})));
on("line", line => {
  const m = JSON.parse(line);
  switch (m.op) {
    case "open": program.own(m.thread); return program.ready("{}"); // which conversation it has
    case "hear": return program.taken();                            // the turn of our message began
    case "word": return program.text(m.w);
    case "do": return program.tool(m.n, m.what, false);             // it is about to run a tool
    case "did": return program.tool(m.n, m.what, true);
    case "bill": return program.used(JSON.stringify({input: m.cost[0], output: m.cost[1], read: m.cost[2]}));
    case "stop": return m.ok ? program.reply("{}") : program.fail(JSON.stringify({kind: "ended", message: m.why}));
  }
});
```

### A program that is started for each message

Many programs have a way to answer one message and end, such as `muse exec`. With `"per_message": true`, which needs `host_tools`, such a one is started anew for each message and goes on with `${session}`. Nothing runs between two messages, neither the program nor the script.

- The script writes the message in `turn` with `program.send`, **before** the program starts. The program gets it on its standard input, which then ends. If an argument that is always there has `${message}`, it gets the message as that file instead, `message.txt` in the folder of the chat, which it can only read.
- Without `says` the message is plain text, as the script wrote it. With `says` it is lines of JSON.
- `program.own(id)` is called while the program answers, in each process, before `reply`. `ready` is not waited for.
- `program.reply("{}")` is the end of the answer: nothing after it is read, and the program has 2 seconds to end by itself. A program that ends before that has failed, with what it wrote to stderr.
- A stop ends the program. The next message goes on with the conversation if the script had called `program.taken()`.
- An argument that is always there may have `${system:json}`: agenticc's instructions inside a JSON string. No file with `${system}` is needed then, and what was said before opens the first message. They may be 28,000 bytes long there; longer ones are refused, not cut. Other programs on the computer may be able to read an argument, and the person is told so: prefer a file if the program takes one.
- `opening` and `check` do not go with it.

A whole one:

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "quill",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "programs": [
    {
      "id": "quill",
      "title": "Quill",
      "command": "quill",
      "install": "Install Quill and run quill once to sign in.",
      "per_message": true,
      "args": [
        {"args": ["write", "--no-own-tools", "--rules", "{\"text\": \"${system:json}\"}", "--server", "{\"run\": [\"${relay:json}\", \"${relay_arg}\"]}"]},
        {"when": "model", "args": ["--nib", "${model}"]},
        {"when": "session", "args": ["--page", "${session}"]}
      ],
      "home": {"folders": [".quill", ".config/quill"]},
      "sign_in": {"hint": "run `quill` in a terminal"},
      "host_tools": {"prefix": "ag_"},
      "history": {"file": "pages/${session}", "delete": ["burn"]}
    }
  ]
}
```

```js
on("turn", step => program.send(JSON.parse(step).prompt.map(m => m.text).join("\n\n"))); // the whole message, before it starts
on("line", line => {
  const m = JSON.parse(line);
  switch (m.is) {
    case "page": program.own(m.page); return program.taken(); // which conversation it has; the message is in it
    case "ink": return program.text(m.text);
    case "cost": return program.used(JSON.stringify({input: m.cost[0], output: m.cost[1], read: m.cost[2], requests: m.requests}));
    case "dry": return program.reply("{}");                   // the answer is whole: it ends by itself
  }
});
```

### A second way to run a connection

A program with `when` is used in place of the connection or program of the same full name that has no `when`, while a setting of kind `bool` or `choice` has one of `values`. The person picks the connection once, and the way it runs in the setting, which is each profile's own. It counts from the next message: an open chat goes on, and the other program is told all of it.

Where it stands in for a connection that speaks ACP and has `host_tools`, it says only what differs. **What it does not say itself is the connection's:** `title`, `command`, `find`, `install`, `platforms`, `env`, `pass_env`, `home`, `sign_in`, `files`, `host_tools` with its `result_bytes`, `check` and `history`. It is checked, and the person is asked, as if all were written out.

- `args` are always its own, and so is `version_args`: without it the program is not asked for its version a second time. `session` and `conversation_key` are only for ACP.
- `home`, `sign_in`, `host_tools`, `check` and `history` are filled in field by field: `"home": {"journal": "…"}` keeps the `folders`. A list and `list_meta` are taken whole or given whole.
- **An empty value says "none":** `""`, `0`, `[]`, for `list_meta` `{}`, and `null` for a whole object. If the connection has a `check`, a program with `per_message` needs `"check": null`, for it can have none.
- If the connection has no file with `${system}`, the program needs one, or `${system:json}` in an argument.

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "duet",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "settings": [
    {"key": "runs", "label": "How Duet runs", "kind": "choice", "options": ["One for all chats", "One for each message"]}
  ],
  "connections": [
    {
      "id": "duet",
      "title": "Duet",
      "command": "duet",
      "args": ["acp", "--log", "${log}"],
      "env": {"DUET_NO_UPDATE": "1"},
      "install": "Install Duet and run duet once to sign in.",
      "home": {"folders": [".duet"]},
      "sign_in": {"hint": "run `duet` in a terminal"},
      "host_tools": {"prefix": "ag_"},
      "check": {"each_session": "own tools off"}
    }
  ],
  "programs": [
    {
      "id": "duet",
      "when": {"key": "runs", "values": ["One for each message"]},
      "per_message": true,
      "check": null,
      "args": [
        {"args": ["run", "--rules", "${system:json}", "--server", "${relay}", "${relay_arg}"]},
        {"when": "session", "args": ["--thread", "${session}"]}
      ]
    }
  ]
}
```

The script speaks only to the program of `programs`; the one that speaks ACP needs none.

### The script

It gets no events and has no `emit`. agenticc calls the functions it registered with `on`, and the script calls `program.*`. `ProgramCalls` and `program` in [sdk/agenticc.d.ts](../sdk/agenticc.d.ts) list them all with what they take. None may be `async`. A call may take 20 s and 256 MB. Each process has an instance of its own. The script is not told which of several `programs` it speaks to: give each a plugin of its own.

- **Without `host_tools`** `turn`, `line` and `cut` are needed. The rest adds listing models, going on with an old chat, tool calls, limits and prices.
- **With `host_tools`** only `turn` and `line` are needed. `turn` comes with a `prompt` alone, and `restore`, `cut`, `stop`, `rest` and `resume_at` do not come.
- **What the person writes during a turn** starts the program anew, with the whole chat. If the program takes a message while it waits for the results of its calls, and gives it to the model behind them, call `program.steers?.()` in `begin` (agenticc 0.9.9; older ones have no such function). The messages then come as `words` beside `results`: send them as the person's message, before the results. See in the program that the reply knew them, and else call `program.fail` with the kind `restart`.
- **A chat's name.** If the program can name a chat beside its turn, call `program.titles?.()` in `begin` (agenticc 0.9.9; older ones have no such function). The first step of a new chat then has `title` with `id` and `text`. Ask the program without delaying the turn, and give `program.title(name)` the answer, `""` for none. The line of the answer must carry the id, for agenticc also reads it after the turn. `program.title_used(use)` tells what it cost, when the program does. Without this the chat keeps the first line of its first message.
- Before `turn` agenticc waits for `program.ready`, but for `per_message`.
- A picture and a long text of an earlier turn may be a name in the script; agenticc puts them in when the line is written. Pass them on whole.
- The plugin may not have `http` or `net:<host>`: what the script reads must have no way out.
- `AGENTICC_<NAME>_TRACE` names a file for notes of `program.trace`.

With `host_tools` these are there or mean something else:

| `program.*` | What it is for |
| --- | --- |
| `own(id)` | Names the conversation, 8 to 64 letters, digits and `-`, before `ready`. If it is another one than `session` of `begin`, the process ends unused. |
| `taken()` | The program began the turn of the message. Only then a stop keeps the conversation: before, it may lack the message. |
| `tool(id, name, over)` | It is about to run a tool, or with `true` that is over. The name is as the program writes it, with the prefix. |
| `used(json)` | A request to the model ended: `input`, `output`, `read`, `write` and `reasoning` tokens. `input` is without `read`. With `requests` they are the sum of so many. |
| `thinking(text, true)` | All that the model thought in one step, for a program that tells it whole. |
| `reply("{}")` | The turn is over. Its text is what `text` said. |
| `fail(json)` | The turn failed: `message` and `kind`, which is `ended` (it is tried again in a new conversation), `limit` (a used-up quota, a fallback can take over; `resets_at` in seconds since 1970), `login` or `plain`. |
| `window(model, window)` | How many tokens the model takes. It also bounds how much of a chat a new conversation is told. |
| `added()` | The next line of `home.journal`, each once; `null` for none yet, `false` where there is no such file. |
| `errors()` | The end of what the program wrote to stderr, without credentials. |
| `pause(ms)` | Waits, 50 ms at most, for what comes in another stream or file. |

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
| every one | the full name |
| both programs | the command line with `find`, the variables, `version_args`, `platforms` |
| ACP | the folders of `home`, the sign-in and the keychain; path and text of `files`; that the model gets agenticc's tools, and `list_meta`; `mode` and `meta` of `session`, or that the first message has agenticc's instructions; `check`, also that there is none; what `history` deletes |
| script | each `when`, the lines of `opening`, what `says` allows or that it is plain text, `per_message`, instructions in an argument; without `host_tools` that it runs outside the sandbox, and the sessions and leftovers that are written and deleted; with it what is asked for ACP, and `journal` |
| address | the addresses, which login is read from where and renewed as which app, headers, `format`, `chatgpt`, `account`, `version`, of each addition `body`, `when` and `offered`, and a `default` that switches one on |

**Nobody is asked** about the script itself, titles and other words for people, `versions`, `efforts`, `provider`, `shared_system`, or how an answer, a log or a tool call is read: `sign_in`, the rest of `host_tools` and `session`, `history.file`, the places in a list of models, `applied` and `refused`. [Reviewers](../CONTRIBUTING.md#6-what-reviewers-look-at) read those.

A program that is not installed is named with its `install` text, and the plugin is still enabled.

## Test it

1. `go run ./tools/check plugins/<name>` names every field that agenticc would refuse. A line with `note:` is about something that agenticc takes and that is hardly meant, such as a `${files/…}` that is not in `files`.
2. A script: play the program with [`tools/try.mjs`](../tools/try.mjs). It prints the command line, what the script sends and what it tells, and stops at what agenticc refuses of these. No program is started, and it does not look at time, sizes and the order in which agenticc reads. For the example `echo` above:

   ```sh
   node tools/try.mjs plugins/echo '{"begin": {"model": "small"}}' '{"line": {"hello": true}}' \
     '{"turn": {"prompt": [{"text": "Hi"}]}}' '{"line": {"say": "Hi"}}' '{"cut": null}' '{"line": {"end": true, "input": 3, "output": 2}}'
   ```

   With `per_message` `turn` comes first, and a second message is a second run with the `session` that the first one named. For `quill`:

   ```sh
   node tools/try.mjs plugins/quill '{"turn": {"prompt": [{"text": "Hi"}]}}' '{"line": {"is": "page", "page": "page-0001"}}' '{"line": {"is": "ink", "text": "Hi"}}' '{"line": {"is": "dry"}}'
   node tools/try.mjs plugins/quill '{"begin": {"session": "page-0001"}}' '{"turn": {"prompt": [{"text": "More"}]}}' '{"line": {"is": "page", "page": "page-0001"}}' '{"line": {"is": "dry"}}'
   ```

   `"journal"` gives the lines that `program.added` reads, `"errors"` the text of `program.errors`: `'{"journal": [{"type": "x"}], "errors": "quota"}'`.

3. Then in agenticc, installed and switched on in a home folder for tests ([CONTRIBUTING.md](../CONTRIBUTING.md#3-try-it-locally)): a folder that is only copied is asked about nothing and is not what a person gets. This starts the real program or asks the real service, and may use up what the account allows; an agent asks the person first.

   ```sh
   agenticc connections                             # is it there, under the right name?
   agenticc run --provider <full name> 'Say hi'
   ```

   Try a chat with a tool call, a stop in the middle of a reply, a chat that goes on after a restart, and the same without a sign-in and without the program.
4. Say in `store.json` what was not tried with the live program or service.

Start from [templates/connection](../templates/connection/) (ACP), [templates/message](../templates/message/) (a program for each message), [templates/program](../templates/program/) (a program that asks for its tools in lines) or [templates/address](../templates/address/).
