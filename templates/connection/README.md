# Connection plugin template

A minimal plugin that registers an external agent speaking ACP.

## What to change

1. Copy this folder to `plugins/<your-name>/`.
2. In `plugin.json`, update `name` (must start with a letter), `title`, `about`, and `connections`.
   The full connection name `<name>_<id>` must be at most 64 characters.
3. In `store.json`, update `author`, `category`, `needs`, and `changes`.
4. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB).
5. Run `go run ./tools/check plugins/<your-name>` from the repository root.
