# Go WASM module template

A minimal Go plugin compiled to WebAssembly (`wasip1/wasm`) that registers one tool.

## What to change

1. Copy the manifest files to `plugins/<your-name>/` and move `main.go` to `src/<your-name>/main.go`.
2. In `plugin.json`, update `name`, `title`, `about`, and `tools`.
3. In `store.json`, set `build` to `"src/<your-name>"` and update `author`, `category`, and `changes`.
4. Build `plugin.wasm` with:
   `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugins/<your-name>/plugin.wasm ./src/<your-name>`
5. Replace `icon.png` with your own PNG icon (256×256, at most 256 KiB).
6. From the repository root, run `go run ./tools/check plugins/<your-name>`, and see what the module answers:
   `echo '{"tool": "echo", "args": {"text": "hi"}}' | go run ./src/<your-name>`
