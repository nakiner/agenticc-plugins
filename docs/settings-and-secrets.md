# Settings and secrets

A plugin can declare up to **64** settings in `plugin.json` under `"settings"`. agenticc draws the settings form, validates values and saves them for the user.

```json
{
  "api": 2,
  "name": "example",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "permissions": ["net:api.example.org"],
  "settings": [
    {"key": "language", "label": "Language", "kind": "choice", "options": ["auto", "en", "de"], "default": "auto"},
    {"key": "limit", "label": "Lines", "about": "How many to show.", "kind": "integer", "min": 1, "max": 100, "default": 20},
    {"key": "notes", "label": "Notes", "kind": "text", "multiline": true, "visible_when": {"key": "language", "values": ["de"]}},
    {"key": "token", "label": "Access token", "kind": "secret"}
  ]
}
```

## Fields of a setting

| Field | Type | Required | Rules and defaults |
| --- | --- | --- | --- |
| `key` | string | yes | 1–64 lower-case ASCII letters, digits and `_`, starting with a letter (`^[a-z][a-z0-9_]{0,63}$`). Unique in `settings`. For `secret`, `"login"` is reserved by `auth`. |
| `label` | string | yes | Up to 100 characters, one line. |
| `about` | string | no | Help text, up to 500 characters, one line. |
| `kind` | string | yes | One of `bool`, `choice`, `integer`, `number`, `text`, `list`, `secret`. |
| `default` | varies | no | Value matching `kind`. Forbidden when `kind` is `secret`. Defaults when omitted: `false` (`bool`), first entry of `options` (`choice`), `0` brought into `min`..`max` (`integer`, `number`), `""` (`text`), `[]` (`list`). |
| `options` | string[] | for `choice` | 1–100 unique non-empty one-line strings, each up to 100 characters. Only for `choice` and, from agenticc 0.9.9 on, for `list`: it is then drawn as checkboxes and holds only these, none of which may have a comma. `default` is some of them. |
| `min`, `max` | number | no | For `integer` and `number`. Whole for an `integer`, at most 9007199254740991 above or below zero, and `max` not below `min`. An absent bound sets no limit. |
| `unit` | string | no | Short unit label (for example `ms` or `%`), up to 20 characters, one line. |
| `placeholder` | string | no | Input placeholder, up to 200 characters, one line. |
| `multiline` | boolean | no | For `text`: allows line breaks. Without it, text must be one line. |
| `visible_when` | object | no | `{"key": "<earlier-key>", "values": ["..."]}`. Shows this setting only while a non-secret setting declared earlier has one of `values` (written as strings, for example `"true"`). |

## Value limits

- `text`: up to **10,000 bytes**; one line unless `"multiline": true`.
- `list`: up to **100** entries, each up to **1,000 bytes**, without commas or line breaks.
- `integer`: 64-bit signed integer within `min`..`max`.
- `number`: floating-point number within `min`..`max`.

## Where settings are stored and read

Non-secret values are saved in the profile's `config.json`:

```json
{
  "plugins": {
    "example": {
      "language": "de",
      "limit": 50
    }
  }
}
```

Every event delivered to plugin code includes `event.settings` with all non-secret settings (with defaults filled in). If a saved value no longer matches the schema (for example after an update), agenticc uses the default and shows a notice in settings.

When a user changes a setting or secret while a chat is open:

- A loaded script immediately receives a `settings` event with `changed` naming the changed keys (including secret keys).
- If the script is not loaded, the next `open` event delivers the new values.
- Remote MCP servers pick up the new value on the next chat message.

## Secrets

A setting with `"kind": "secret"` is stored in the profile's secret store, never in `config.json`. Users set it in the desktop app, in `/config`, or in the shell:

```sh
agenticc plugin secret <plugin> <key>          # hidden prompt, or read from stdin
agenticc plugin secret <plugin> <key> --clear  # delete the secret
```

The secret value is never passed as a command-line argument and **plugin code never sees it**.

### How to use a secret

Write `${secret.<key>}` as a placeholder:

- **In an `http` action:** inside `headers`, or inside `body` with the key in `body_secrets` (never in `url`, and not in `body_base64`). agenticc substitutes the value only when the request uses `https://` to a host explicitly declared with `net:<host>` in `permissions`. Any other destination refuses the action.
  ```json
  {"do": "http", "method": "POST", "url": "https://api.example.org/notes", "headers": {"Authorization": "Bearer ${secret.token}"}, "body": "{\"title\":\"Hi\"}", "with": {"step": "create"}}
  ```
- **In a body:** from agenticc 0.9.9 on, `"body_secrets": ["token"]` in the action says that `${secret.token}` is to be filled in, and it has to stand in `body` exactly once. Without that it is text like any other, for what you send there may quote somebody else. An older agenticc does not know the field and fills in every `${secret.<key>}` of a body: if the plugin is for that too, put other people's text there only with `${` escaped, as [github-review](../plugins/github-review/main.js) does.
- **In a remote `mcp` server:** inside `mcp[].headers`. agenticc sends it only to that server.
- **For a connection that is an address:** name the key in its [`secret`](connections.md#an-address), without `${…}`.
- **Never in programs:** `${secret.<key>}` is refused in `mcp[].command`/`args`/`env`, `connections`, `programs` and `hooks`.
- **Redaction:** if a remote server echoes a secret back in a response body, header or error, agenticc replaces it with `${secret.<key>}` before the plugin sees it.

`${secret.login}` is reserved for browser sign-in (`auth`); see [auth.md](auth.md).
