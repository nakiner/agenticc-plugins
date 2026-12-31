# Browser sign-in (`auth`)

A plugin with `code` and at least one `net:<host>` permission, or with a [connection that uses the login](connections.md#an-address), can declare `"auth"` in `plugin.json` to sign the user in with OAuth 2.0 (authorization code with PKCE, or device flow).

```json
{
  "api": 2,
  "name": "example-login",
  "version": "1.0.0",
  "code": {"js": "main.js"},
  "permissions": ["net:api.example.org"],
  "auth": {
    "authorize": "https://example.org/oauth/authorize",
    "token": "https://example.org/oauth/token",
    "client_id": "abc",
    "scopes": ["read"],
    "port": 8976
  }
}
```

## Fields of `auth`

| Field | Type | Required | Rules |
| --- | --- | --- | --- |
| `authorize` | string | one of `authorize` or `device` | `https://` authorization endpoint (PKCE is always used; callback is `http://localhost:<port>/auth/callback` on `127.0.0.1:<port>`). |
| `device` | string | one of `authorize` or `device` | `https://` device authorization endpoint (user enters a short code on any browser). |
| `token` | string | yes | `https://` token endpoint. |
| `client_id` | string | yes | Public client identifier, 1–200 characters, one line. |
| `scopes` | string[] | no | Up to 64 scopes; each is 1–200 characters without whitespace, control or invisible characters. |
| `port` | integer | no | Redirect port for `authorize`, `1024`–`65535`. Default `0` picks any free port. Not allowed with `device`. |
| `params` | object | no | Only with `authorize`: up to 16 more parameters of its address, such as `{"audience": "api"}`. Names have 1–64 letters, digits, `-` and `_`; values 1–200 characters, one line. agenticc writes `response_type`, `client_id`, `redirect_uri`, `state`, `code_challenge`, `code_challenge_method` and `scope` itself and refuses them here. |
| `code` | string | no | Only with `authorize`: `https://` address of a service that also signs in by a code in OpenAI's own way, which is not that of `device`. `agenticc auth login <name>`, with the [name of the connection](connections.md#names) before its colon, then uses the code, the window still the browser. |
| `check` | string | no | `https://` address that is asked once whether a new login works. A login that is not confirmed is kept all the same. |

An address in a private network needs a `net:<host>` permission for its host. With `device`, the page for the code (`verification_uri` in the service's answer) has to be an `https://` address without a user name, on the host of `device`; the code and the address have at most 500 characters together, all of them visible. Another page is not opened, and `error` in `login.done` says why.

Until your app is registered with the service, write a placeholder in angle brackets as `client_id`, such as `"<register an app>"`: the login then says that this is missing, and asks nobody.

There is **no `client_secret` field**: plugins are public, so services that require a client secret cannot use `auth`.

## How sign-in works

1. Every event includes `"signed_in": true|false` when `auth` is declared. It reports whether a token is stored locally; only the remote service knows if it is still accepted.
2. To start sign-in, emit `{"do": "login", "with": ...}` in response to a user's `click` or `command` (at most once per piece of work).
3. With `authorize`, agenticc opens the browser on this computer. With `device`, agenticc shows the code and URL via `progress` (and opens the browser if available), so any browser on any device works.
4. When sign-in finishes, agenticc keeps the token in the profile's secret store (one login per plugin per profile) and sends `login.done`:

```json
{"event": "login.done", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "signed_in": true, "with": {"then": "load"}}
```

If sign-in fails or is refused, `login.done` carries `"error": "..."`.

## Using the token

Write `${secret.login}` in an `http` action **header only** (never in `body` or `url`):

```json
{"do": "http", "url": "https://api.example.org/me", "headers": {"Authorization": "Bearer ${secret.login}"}, "with": {"step": "me"}}
```

- It is sent only over `https://` to hosts declared with `net:<host>`.
- Plugin code never sees the token; agenticc redacts it if it appears in responses.
- **Automatic renewal:** if the token has less than 1 minute left, agenticc refreshes it before sending. If a `GET` request gets `401 Unauthorized` (and was not already refreshed), agenticc refreshes once and retries the `GET` once. Non-`GET` requests are not retried. If renewal fails, the plugin receives `401` and should prompt the user to sign in again.

## Consent, updates and signing out

- Before enabling, the user sees the auth URLs and scopes.
- If an update changes the auth URLs, the scopes, `params`, the `client_id` or the port, the person is asked again. One that changes `client_id` or `token`, or drops `auth`, ends the login that is kept.
- Disabling keeps the login; removing the plugin deletes it.
- In the desktop app the settings have "Sign in" and "Sign out" too, without your code. A loaded script then gets `settings` with `login` in `changed`.
- Signing out deletes the local token without notifying the remote service.

## Example: GitHub Device Flow

1. Register an OAuth App or GitHub App on GitHub and enable **Device Flow** in its settings (it is off by default). No client secret is needed.
2. Use these endpoints:

```json
"auth": {
  "device": "https://github.com/login/device/code",
  "token": "https://github.com/login/oauth/access_token",
  "client_id": "Ov23li...",
  "scopes": ["repo"]
}
```

An OAuth App uses `scopes`; a GitHub App configures permissions in its own settings instead, and its tokens expire after 8 hours and renew automatically.
