# Address plugin template

A connection to a service that speaks OpenAI's chat completions or responses, with an API key. No code. [docs/connections.md](../../docs/connections.md) has the fields, also for a login.

## What to change

1. Copy this folder to `plugins/<your-name>/`.
2. In `plugin.json`, update `name`, `title`, `about`, `settings` and `connections`. Keep `id` the same as `name` for the short name `<name>:key`.
3. In `store.json`, update `author`, `needs` and `changes`.
4. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users. Tell them to enter the key in the plugin's settings or with `agenticc plugin secret <name> key`.
5. Run `go run ./tools/check plugins/<your-name>` from the repository root.
