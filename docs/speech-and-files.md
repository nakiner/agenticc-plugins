# Speech and large files

## Speech (`speech`)

A plugin with `"speech"` turns microphone recordings into text. It requires `code.wasm` and the `"microphone"` permission.

```json
{
  "api": 2,
  "name": "example-speech",
  "version": "1.0.0",
  "code": {"wasm": "asr.wasm", "memory_mb": 256},
  "permissions": ["microphone"],
  "speech": {"languages": ["en", "de", "pt-BR"]},
  "ui": [
    {"place": "composer", "id": "dictate", "label": "Dictate", "icon": "microphone", "action": "speech.toggle"}
  ],
  "files": [
    {
      "name": "model.bin",
      "url": "https://example.org/model.bin",
      "size": 44040192,
      "sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
    }
  ]
}
```

### Manifest rules for `speech`

- Requires `code.wasm` and `"microphone"` in `permissions`.
- `languages`: 1–200 language codes matching `^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$` (for example `en`, `ru`, `pt-BR`).
- A `composer` UI button may use `"action": "speech.toggle"` to start and stop dictation.

### How a speech module runs

Unlike ordinary event modules, a plugin with `speech` keeps its WASM module running in a dedicated child process so the speech model is loaded once:

1. **Startup:** agenticc sends one `start` event line on stdin. The module loads its model from `/files/<name>` (up to **60 s**) and writes `{"do": "done"}` on stdout.
2. **Recording:** when the user finishes dictating, agenticc copies the WAV recording (16 kHz, mono, 16-bit, up to 10 minutes) into `/in` and sends an `audio` event line:
   ```json
   {"event": "audio", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "file": "/in/1/audio.wav", "seconds": 4.2, "language": "auto"}
   ```
   `language` is `"auto"` or one of `speech.languages`.
3. **Answer:** the module reads the WAV file, closes it, writes one or more action lines (typically `{"do": "text", "text": "..."}`), and finishes with `{"do": "done"}`.
   - Total output for one event (and any single line) is capped at **4 MiB**.
   - Close `/in/...` before writing `{"do": "done"}`: agenticc deletes the recording right after each event.
   - Do not write anything to stdout after `{"do": "done"}` until the next input line arrives.
4. **Idle and shutdown:** after **5 minutes** without use, agenticc closes stdin. The module has **0.5 s** to exit cleanly before its process group is terminated.

A module that reads JSON lines in a loop until stdin reaches EOF works for both persistent speech modules and one-shot event modules.

## Large files (`files`)

Up to **16** large files (such as ML models) that agenticc downloads when the user enables the plugin. Requires `code.wasm`.

| Field | Type | Required | Rules |
| --- | --- | --- | --- |
| `name` | string | yes | 1–128 characters (`A-Z`, `a-z`, `0-9`, `.`, `-`, `_`, starting with a letter or digit), valid path, unique ignoring case. |
| `url` | string | yes | `https://` URL, up to 2,048 bytes, no credentials. |
| `size` | integer | yes | Exact byte length, `1` byte to **4 GiB**. |
| `sha256` | string | yes | 64 lower-case hex digits. |

### Download and access

- Files are shown to the user (name, size, URL) before enabling.
- After confirmation, agenticc downloads them with progress and cancellation (stalled connections time out after 1 minute).
- Any file whose size or SHA-256 does not match is discarded.
- Inside the WASM module, files are mounted read-only at `/files/<name>`. Listing `/files` returns an empty directory, so open each file by its declared name.
- Files stay when the plugin is disabled and are deleted when the plugin is removed.
