# Connection plugin template

A minimal plugin that registers an external agent speaking ACP.

## What to change

1. Copy this folder to `plugins/<your-name>/`.
2. In `plugin.json`, update `name` (must start with a letter), `title`, `about`, and `connections`.
   The full connection name `<name>_<id>` must be at most 64 characters.
   Its `title` is what people see. `env` gives the program a value, `pass_env` names variables of the person's environment
   that it gets too; one variable stands in one of them. `platforms` limits it to `darwin`, `linux` or `windows`.
3. In `store.json`, update `author`, `category`, `needs`, and `changes`.
4. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and this `README.md` with one for the users.
5. Run `go run ./tools/check plugins/<your-name>` from the repository root.
