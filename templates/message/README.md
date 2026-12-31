# Message plugin template

A connection to an installed program that answers one message and ends, such as `tool exec` or `tool -p`, and starts the MCP servers it is told of. agenticc's own loop and tools run, with the program as the model. Read [docs/connections.md](../../docs/connections.md#a-program-that-is-started-for-each-message) first: a program that speaks ACP needs no script.

## What to change

1. Copy this folder to `plugins/<your-name>/` and remove `jsconfig.json` (it is only for editor type checking).
2. In `plugin.json`, update `name`, `title`, `about` and `programs`. Keep `id` the same as `name` for the short name `<name>:sdk`. In `args` name the switches that turn the program's own tools off, print JSON lines and go on with a conversation; in `files` write its file of MCP servers in its own form; `prefix` is what its model sees before the name of a tool of the server `ag`.
3. If the program takes the system text only as an argument, remove `rules.md` from `files` and write `${system:json}` in that argument, inside a JSON string.
4. In `main.js`, change the lines to those of your program.
5. In `store.json`, update `author`, `needs` and `changes`.
6. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users.
7. From the repository root, run `go run ./tools/check plugins/<your-name>`, and play the program:
   `node tools/try.mjs plugins/<your-name> '{"turn": {"prompt": [{"text": "Hi"}]}}' '{"line": {"session": "0a1b2c3d"}}' '{"line": {"say": "Hi"}}' '{"line": {"end": true}}'`
