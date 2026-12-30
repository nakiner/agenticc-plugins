# Comments in Changes

Requires the `"changes"` permission in `plugin.json`.

While a plugin with `"changes"` is enabled, lines of the diff in the desktop app's Changes view can be commented on. Without such a plugin, Changes looks as usual. See [plugins/local-review](../plugins/local-review/) for a complete working example.

## `place`

A `place` describes where a comment belongs in a file:

```json
{
  "file": "cmd/main.go",
  "side": "new",
  "start": 12,
  "end": 13,
  "lines": ["a := 1", "b := 2"],
  "before": ["func f() {"],
  "after": ["}"],
  "unique": true
}
```

| Field | Meaning |
| --- | --- |
| `file` | Relative workspace path with `/`. |
| `side` | `old` (before the change) or `new` (after the change). |
| `start`, `end` | 1-based line numbers (`start >= 1`, `end >= start`). |
| `lines` | Commented lines as they stood, without line endings. |
| `before`, `after` | Up to 3 surrounding context lines each, without line endings. |
| `unique` | `true` when `lines` appeared only once in the file at comment time. |

Keep the `place` object intact and send it back whole in `changes.threads`.

## Receiving comments: `changes.comment`

The user writes in agenticc's own input box. When they save, the plugin receives `changes.comment`:

```json
{"event": "changes.comment", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "view": "workspace", "place": {"file": "cmd/main.go", "side": "new", "start": 12, "end": 12, "lines": ["a := 1"]}, "text": "Why 1?"}
```

Three forms:

- **New comment:** has `place` and `text` (no `thread`).
- **Reply to a thread** (when the thread had `"reply": true`): has `thread` and `text` (no `place`).
- **Edit a note** (when the note had an `id`): has `thread`, `note` and the new `text`.

`text` is at most 64 KiB.

## Showing threads: `changes.threads`

Each `changes.threads` action replaces all threads previously shown by this plugin for that `view`:

```json
{
  "do": "changes.threads",
  "view": "workspace",
  "count": 1,
  "threads": [
    {
      "id": "t1",
      "state": "open",
      "reply": true,
      "place": {"file": "cmd/main.go", "side": "new", "start": 12, "end": 12, "lines": ["a := 1"]},
      "notes": [{"id": "n1", "author": "You", "text": "Why 1?", "at": "2026-12-30T10:00:00Z"}],
      "buttons": [{"id": "resolve", "label": "Resolve"}]
    }
  ]
}
```

| Field | Rules and limits |
| --- | --- |
| `view` | `workspace` (working tree), `chat` (what this chat changed), or `branch` (branch against another). `branch` is offered once a plugin showed threads there; its new side is the committed lines. Where the branch cannot be read (on Windows, in a partial clone, without that base) the view says why, its threads stand above an empty diff, and no `changes.updated` comes for it. `github-review` opens it. |
| `base` | Optional base branch name (for example `"main"`). Allowed only when `view` is `branch`. |
| `count` | Optional non-negative badge number shown on the plugin's first button in `changes`. Omitted or `0` shows no badge. |
| `threads` | Up to **500** threads. |

Each thread:

- `id`: required, unique in `threads`, 1–256 bytes.
- `state`: `"open"` or `"resolved"`.
- `reply`: boolean; when `true`, the user can reply.
- `place`: optional. Without `place`, the thread is shown above the diff.
- `notes`: up to **100** notes. Each has `text` (plain text, up to **64 KiB**), optional `id` (up to 256 bytes; makes the note editable), optional `author` (up to 8 KiB), optional `at` (RFC 3339 timestamp).
- `buttons`: up to **500** buttons (same fields as panel buttons; unique `id` per thread). Clicking one sends a `click` event with `thread` and `id`.
- Do not send `away`: agenticc sets it when presenting threads whose code changed or lies outside the diff.

Total action size limit: **4 MiB**. The threads agenticc keeps for one plugin, of all chats and views, have **8 MiB** together, in up to **32** views. Beyond that the chat that was given threads longest ago is forgotten with all its views, but never the one the plugin is working in. If it went for the 8 MiB, a line in agenticc's log says so. When such a view is opened again, `changes.updated` comes without the threads. **Answer it with the threads**, also if you showed them before. A view `branch` whose threads went for the 8 MiB stays on offer, against the base it had, and shows no number until it is opened.

## Line tracking and `changes.updated`

agenticc tracks threads by their line text so comments stay attached when lines shift. If the text can no longer be found, the thread is marked "code changed" and shown above the diff; it never guesses a line.

`changes.updated` fires when a diff view opens, when its files change, and before a `click`, `command` or `changes.comment` if the diff changed since the last update:

```json
{"event": "changes.updated", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "view": "workspace", "files": [{"path": "cmd/main.go", "status": "changed"}], "threads": [{"id": "t1", "place": {"file": "cmd/main.go", "side": "new", "start": 14, "end": 14, "lines": ["a := 1"]}, "found": true}]}
```

- `files` has up to **1,000** files; `status` is `added`, `changed` or `deleted`.
- `threads` reports the current `place` of each shown thread and `"found": false` when its code changed. A thread on a file that is not in the diff is usually left out: do not take that for a deleted one.
- `changes.updated` finishes before the next user event runs, so your plugin always sees up-to-date line numbers.
- When a script loads fresh and emits its first `changes.threads`, `changes.updated` fires again immediately if any stored thread moved since it was saved.

## Sending a review to the agent: `chat.send`

Requires `"chat.send"` in `permissions`:

```json
{"do": "chat.send", "text": "Review of the current changes:\n\n..."}
```

- Up to **256 KiB** of text.
- Allowed **only once** per piece of work, and only when that work was started by a person's `click` or `command` in a chat (never in the shell, and never from the agent, a hook or a schedule).
- If the agent is busy, the message waits in the chat queue where the user can inspect or remove it.
- **Nothing answers `chat.send`.** The plugin knows that it handed the message to the chat, and no more: not whether the agent got it, and not whether it was removed. Say only that; `local-review` writes "Handed to the chat".
- Resolving threads belongs to the user: change thread `state` in response to `click` or `command`, not from the agent.
