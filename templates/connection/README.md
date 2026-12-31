# Connection plugin template

A connection to a program that speaks ACP. No code. [docs/connections.md](../../docs/connections.md) has the fields, also for a program that uses the person's own sign-in (`home`) or is only the model of agenticc's loop (`host_tools`), and for [a second way](../../docs/connections.md#a-second-way-to-run-a-connection) to run it.

## What to change

1. Copy this folder to `plugins/<your-name>/`.
2. In `plugin.json`, update `name`, `title`, `about` and `connections`. The person picks it as `<name>_<id>:acp`, or `:sdk` with `host_tools`: do not change that later.
3. In `store.json`, update `author`, `category`, `needs`, and `changes`.
4. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users.
5. Run `go run ./tools/check plugins/<your-name>` from the repository root.
