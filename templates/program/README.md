# Program plugin template

A connection to an installed program that the plugin's script speaks to and that asks for its tools in lines of its own. It runs outside the sandbox. Read [docs/connections.md](../../docs/connections.md) first: a program that speaks ACP needs no script, and for one that starts MCP servers begin with [templates/message](../message/).

## What to change

1. Copy this folder to `plugins/<your-name>/` and remove `jsconfig.json` (it is only for editor type checking).
2. In `plugin.json`, update `name`, `title`, `about` and `programs`. Keep `id` the same as `name` for the short name `<name>:sdk`.
3. In `main.js`, change the lines to those of your program. It has no tool calls yet, and starts no old chat again.
4. In `store.json`, update `author`, `needs` and `changes`.
5. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users.
6. From the repository root, run `go run ./tools/check plugins/<your-name>`, and play the program:
   `node tools/try.mjs plugins/<your-name> '{"line": {"hello": true}}' '{"turn": {"prompt": [{"text": "Hi"}]}}' '{"line": {"say": "Hi"}}' '{"line": {"end": true}}'`
