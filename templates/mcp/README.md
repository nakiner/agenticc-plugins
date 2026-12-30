# MCP server plugin template

A minimal plugin that connects an external MCP server and bundles one skill.

## What to change

1. Copy this folder to `plugins/<your-name>/`.
2. In `plugin.json`, update `name`, `title`, `about`, `mcp`, and `skills`.
   For a remote server, replace `command`/`args`/`pass_env`/`install` with `url` (and optional `type` and `headers`).
   `pass_env` names variables of the person's environment the program needs; remove it if there are none.
3. Rename `skills/example/` to match the name in `skills` and edit `SKILL.md`.
4. In `store.json`, update `author`, `category`, `needs`, and `changes`.
5. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users.
6. Run `go run ./tools/check plugins/<your-name>` from the repository root.
