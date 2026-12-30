# Script plugin template

A minimal JavaScript plugin with a panel, a command, a setting, an HTTP request, and KV storage.

## What to change

1. Copy this folder to `plugins/<your-name>/` and remove `jsconfig.json` before publishing (it is only for editor type checking).
2. In `plugin.json`, update `name`, `title`, `about`, and the `net:<host>` permission.
3. In `store.json`, update `author`, `category`, and `changes`.
4. In `main.js`, update `BASE_URL`, the event handlers, and the panel elements.
5. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users.
6. From the repository root, run `go run ./tools/check plugins/<your-name>`, and see what the script answers
   (an action or a field that agenticc would refuse ends it with the reason):
   `node tools/try.mjs plugins/<your-name> '{"event": "open", "panel": "main"}'`
