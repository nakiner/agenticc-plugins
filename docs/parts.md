# Data parts: MCP, skills, commands, agents, hooks and connections

A plugin needs no `code` to ship any of these parts. See [plugins/cua-driver](../plugins/cua-driver/) and [plugins/muse-code](../plugins/muse-code/) for examples.

## `mcp`

Up to **16** MCP servers. Each entry is either a local program (`command`) or a remote endpoint (`url`).

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "example-mcp",
  "version": "1.0.0",
  "settings": [{"key": "token", "label": "Token", "kind": "secret"}],
  "mcp": [
    {
      "name": "local",
      "command": "example-server",
      "args": ["mcp", "--quiet"],
      "env": {"MODE": "quiet"},
      "pass_env": ["DISPLAY"],
      "platforms": ["darwin", "linux"],
      "install": "brew install example-server"
    },
    {
      "name": "remote",
      "url": "https://mcp.example.org",
      "type": "http",
      "headers": {"X-Key": "${secret.token}"}
    }
  ]
}
```

| Field | Applies to | Rules |
| --- | --- | --- |
| `name` | both | Part name, unique in `mcp`. Exposed as `<plugin>_<name>`; its tools appear as `mcp__<plugin>_<name>__<tool>`. |
| `command` | local | Required for local servers, 1–1,000 characters, one line. `${plugin}` expands to the plugin folder, as in `args` and `env`: `"${plugin}/data/rules.json"`. That file has to be in the plugin. Any other `${…}` is an error. Windows starts only an `.exe`, `.cmd` or `.bat` by itself, and gives a `.cmd` or `.bat` no argument in which `cmd.exe` would read a command (`&`, `%NAME%`). |
| `args` | local | Up to 64 strings, ≤ 4,096 bytes each, no control or invisible characters. |
| `env` | local | Up to 64 entries. Keys match `^[A-Za-z_][A-Za-z0-9_]{0,127}$`; values ≤ 4,096 bytes. Two names that differ only in case are one variable on Windows, so they need the same value. |
| `pass_env` | local | Up to 64 names of variables of the person's own environment that the program gets as well, if they are set. The person is asked about them. See below. |
| `install` | local | Up to 500 characters, one line. Shown when `command` is missing from `PATH`. |
| `platforms` | both | List of `darwin`, `linux`, `windows`. Without it, everywhere. Elsewhere this one part is left out and asks for nothing, and the person is told once. |
| `url` | remote | `https://` address (or `http://` to `localhost` or a loopback IP), ≤ 2,048 bytes, no credentials. |
| `type` | remote | `http` (default) or `sse`. |
| `headers` | remote | Up to 32 entries. Header names match `^[A-Za-z0-9-]{1,128}$`; values 1–4,096 characters, one line. May reference `${secret.<key>}` for any declared `secret` setting. |

### What a program gets of the environment

A program of an MCP server or a connection starts with few variables: `PATH`, `HOME`, the language, the proxy, and for an MCP server `XDG_…`. What else it needs you name:

- `env` gives a variable a **value of yours**: `{"MODE": "quiet"}`.
- `pass_env` passes the **person's own value**: `["DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY"]` for a program that opens windows or looks at the screen on Linux.
- A variable stands in one of them, not in both; upper and lower case count as the same.
- Neither names a credential, such as `OPENAI_API_KEY`, or a variable `AGENTICC_…`.

A remote MCP server that uses OAuth is signed in to with `agenticc mcp login <plugin>_<server>`.

A chat waits at most **5 s** for the tools of plugins' servers. A slower server gives its tools to a later turn, and is not waited for again for 5 minutes, or until the person opens the plugins or switches one on or off. One that is down costs only its own tools, and the chat says so.

## `skills`

Up to **200** part names. Each `<name>` points to `skills/<name>/SKILL.md` (and any supporting files under `skills/<name>/`, such as `references/`, `scripts/`, `templates/`). Exposed to the model as `<plugin>:<name>`.

Format of `SKILL.md`:

```markdown
---
name: release-notes
description: Write release notes from commits since the last tag.
tags: [release, changelog]
---

1. List commits since the last tag.
2. Group changes and write short notes.
```

- The header starts and ends with `---` and uses simple `key: value` lines (plain or quoted strings, `[a, b]` lists, `true`/`false`); nested YAML is not supported.
- `name` (required) and `description` (shown up front in the model's catalog; body is loaded on demand).
- The file is text in UTF-8.
- Optional `tags` (`[a, b]`). `pinned` has no effect: agenticc pins no skill of a plugin.

## `commands`

Up to **200** part names. Each `<name>` points to `commands/<name>.md` (up to **64 KiB**). Invoked in chat as `/<plugin>:<name>`.

The file is a prompt template: `$1` through `$9` expand to positional arguments typed after the command, and `$@` expands to all arguments.

## `agents`

Up to **200** part names. Each `<name>` points to `agents/<name>.md` (up to **64 KiB**). Exposed as `<plugin>:<name>`.

```markdown
---
name: code-reviewer
description: Reviews a diff for bugs and missing tests.
tools: [inspect]
disallowed_tools: [browser_fetch]
permission_mode: review
max_turns: 15
---

Review the changes carefully. Report only concrete bugs and missing tests.
```

Header rules (strict: closed by a line that is only `---`; one `key: value` per line, no indentation, no duplicate or unknown keys; lists as `[a, b]`; a text with one of `[]{}&*!|>` or ` #` in quotes; a line that begins with `#` is a comment):

| Field | Rules |
| --- | --- |
| `name` | Required. Lower-case letters, digits, `-`, `_`, ≤ 64 characters; must match the file name. Built-in names (`reader`, `verifier`, `worker`, `sidekick`, `reviewer`, `pair-sidekick`, `pair-reviewer`) are reserved. |
| `description` | Required, up to 1,024 bytes. Read by the model to decide when to delegate. |
| `tools` | Optional allow-list (for example `[inspect, edit, exec]`): up to 128 whole names, each up to 256 bytes. |
| `disallowed_tools` | Optional deny-list, in the same form. |
| `model` | Optional model override, one word. |
| `effort` | Optional effort override. agenticc 0.9.7 knows `auto`, `instant`, `low`, `medium`, `high`, `xhigh` and `max`. |
| `permission_mode` | `inherit` (default), `plan` or `review` (can only narrow permissions). |
| `max_turns` | Optional maximum model rounds: a whole number above 0, not in quotes and with no comment after it. |

Plugin agents **cannot** use `memory`.

## `hooks`

Up to **64** command hooks. A hook runs a shell command when a session event occurs and can block an action, never allow one.

```json
"hooks": [
  {
    "event": "PreToolUse",
    "matcher": "exec",
    "if": "args.command contains \"rm -rf\"",
    "command": "${plugin}/bin/check-rm",
    "timeout_ms": 5000
  }
]
```

### Fields allowed in plugin hooks

| Field | Rules |
| --- | --- |
| `event` | Required. One of: `SessionStart`, `SessionEnd`, `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `PermissionRequest`, `PreCompact`, `PostCompact`, `Stop`, `SubagentStart`, `SubagentStop`, `Notification`. |
| `matcher` | For tool events: a tool name, `\|`-separated names (`write_file\|edit_file`), `*` or empty for all tools, or a regular expression for the full name. It must match at least one tool agenticc has, unless it **begins with** `mcp__` or `plugin__` (`mcp__.*`): those tools are known only in a chat. The names of Claude Code work too: `Bash`, `Read`, `Write`, `Edit`, `MultiEdit`, `Grep`, `Glob`, `NotebookEdit`, `WebFetch`, `WebSearch`. The model reads with `inspect` and writes with `edit`; hooks see the steps these take, such as `read_file`, `write_file` and `edit_file`. |
| `type` | Absent or `"command"`. |
| `command` | Required, up to 4,096 bytes, no control characters, no `${secret.*}`. Run with `sh -c <command>`, on Windows with the `sh` on `PATH` or that of Git for Windows. Where there is none the hooks are left out, and the person is told so when the plugin is enabled. |
| `if` | Optional condition over `tool`, `event`, `prompt`, `args.<name>` using `==`, `!=`, `contains`, `matches` (regex), `&&` (tighter) and `\|\|` (no parentheses). Spaces stand around an operator: `tool == "shell"`. |
| `timeout_ms` | Optional non-negative integer (default 10 s, with `async` 10 minutes; `SessionEnd` defaults to 1.5 s and is capped at 3 s). |
| `async` | Optional boolean; `true` runs in the background (at most 8 at once) and never blocks. |

**Not allowed in plugin hooks:** `url`, `prompt`, `role`, `preset`, `enabled`, `keep_background`.

### Hook input and output

- **Input:** one JSON object on stdin (`event`, plus `tool`, `args`, `result`, `prompt`, `session_id` as applicable), plus environment variables `AI_AGENT=agenticc` and `AGENTICC_HOOK_EVENT`.
- **Pass:** exit `0` (optional JSON output on stdout).
- **Block:** exit `2` (stderr is the reason), or exit `0` with `{"decision": "block", "reason": "..."}`. Blocking applies to `PreToolUse`, `UserPromptSubmit`, `PreCompact`, `SessionEnd`, `PermissionRequest` (refuses without asking) and `Stop` (sends the model back to work, up to 3 times per turn).
- **Failure:** a hook that fails or runs out of time is told in the chat and stops nothing. Only a `PreToolUse` hook that fails refuses the call it was to judge.
- **Add context:** exit `0` with `{"additionalContext": "..."}` (up to 16 KiB) on `SessionStart`, `UserPromptSubmit`, `PostToolUse`, `PostToolUseFailure`.
- **Limits:** stdout and stderr are capped at **64 KiB** each. Command hooks are refused in `plan` and `review` modes.

## `connections`

Up to **16** agents that speak ACP. When `connections` is present, the plugin's `name` must start with a letter.

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "muse-code",
  "version": "1.0.0",
  "connections": [
    {
      "id": "muse",
      "title": "Muse Code",
      "command": "muse",
      "args": ["acp"],
      "env": {"MUSE_EXPERIMENTAL_ACP": "on"},
      "pass_env": ["MUSE_REGION"],
      "install": "Install Muse Code and run agenticc auth login muse-code_muse:acp."
    }
  ]
}
```

| Field | Required | Rules |
| --- | --- | --- |
| `id` | yes | Part name, unique in `connections`. `<plugin>_<id>` must be at most **64 characters**. Exposed as `<plugin>_<id>:acp`. |
| `title` | yes | What people see, 1–100 characters, one line. |
| `command` | yes | Program to run, 1–1,000 characters, one line. Every `${…}` is an error, also in `args` and `env`. |
| `args` | no | Up to 64 strings, ≤ 4,096 bytes each. |
| `env` | no | As for an MCP server, also for names that differ only in case; no credential, and none that agenticc sets itself: `HOME`, `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`, `TMPDIR`, `TEMP`, `TMP`, `BROWSER`. |
| `pass_env` | no | Up to 64 variable names copied from the user's environment, if they are set; the same names are forbidden as in `env`, and none may be in both. |
| `install` | no | Up to 500 characters, one line. Shown when `command` is not found on `PATH`, and in the store before the plugin is installed. |
| `platforms` | no | As for an MCP server. |

Windows has no sandbox for an agent: there a connection starts only with `AGENTICC_ACP_UNCONFINED=1` in the environment, and the person is told so when the plugin is enabled.

Keep the `id` in later versions: a profile that uses a connection you drop or rename stays readable, but its turns are refused.

Enabling writes `acp/<plugin>_<id>.json` in the agenticc home (marked with `"plugin": "<name>"`), making the connection visible in every profile of that home. Disabling, updating (if the new version drops the connection) or removing deletes that file once no other profile has the plugin enabled. The agent's private folder `acp/<plugin>_<id>/` goes when no profile has the connection any more.
