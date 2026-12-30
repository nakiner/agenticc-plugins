# Go WASM module template

A minimal Go plugin compiled to WebAssembly (`wasip1/wasm`) with one tool for the model and one command for a person.
[sdk](../../sdk/) has the types and reads and writes the lines, so `main.go` holds only what your plugin does.

## What to change

1. Copy `plugin.json`, `store.json` and `icon.png` to `plugins/<your-name>/`, and `main.go` and `main_test.go` to `src/<your-name>/`.
2. In `plugin.json`, update `name`, `title`, `about`, `tools` and `actions`. `parameters` of a tool is a JSON Schema with
   `"type": "object"`. A plugin without commands has no `actions`, and one without tools no `tools`.
3. In `store.json`, set `build` to `"src/<your-name>"` and update `author`, `category`, and `changes`.
4. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB), and write a `README.md` for the users.
5. From the repository root, run `go run ./tools/check plugins/<your-name>` and `go test ./src/<your-name>`, and see what the module answers:

   ```sh
   echo '{"tool": "echo", "args": {"text": "hi"}}' | go run ./src/<your-name>
   echo '{"event": "command", "action": "echo", "args": {"text": "hi"}}' | go run ./src/<your-name>
   ```

6. To try it in agenticc, build `plugin.wasm`; do not commit it:
   `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugins/<your-name>/plugin.wasm ./src/<your-name>`
