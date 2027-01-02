# Speech and large files

## Speech (`speech`)

A plugin with `"speech"` turns microphone recordings into text. It requires `code.wasm` and the `"microphone"` permission.

```json
{
  "api": 2,
  "agenticc": "0.9.7",
  "name": "example-speech",
  "version": "1.0.0",
  "code": {"wasm": "asr.wasm", "memory_mb": 256},
  "permissions": ["microphone"],
  "speech": {},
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
- It has no fields: write `{}`.
- A `composer` UI button may use `"action": "speech.toggle"` to start and stop dictation.

### How a speech module runs

Unlike ordinary event modules, a plugin with `speech` keeps its WASM module running in a dedicated child process so the speech model is loaded once:

1. **Startup:** agenticc sends one `start` event line on stdin. The module loads its model from `/files/<name>` (up to **60 s**) and writes `{"do": "end"}`. If it cannot, it says so, and the work and the process end:
   ```json
   {"do": "done", "error": "the model cannot be read; delete and download it again"}
   {"do": "end"}
   ```
   A module that does not start is started again on the next request. The error says so by itself.
   `done` without an error ends the work too, and the recording that waits is lost: a module that is ready answers `start` with `end` alone.
2. **Recording:** when the user finishes dictating, agenticc copies the WAV recording (16 kHz, mono, 16-bit, up to 10 minutes) into `/in` and sends an `audio` event line:
   ```json
   {"event": "audio", "surface": "window", "locale": "en", "workspace": "w5f1c2a9b3d8e4f01", "chat": "main", "settings": {}, "file": "/in/1/audio.wav", "seconds": 4.2, "language": "auto"}
   ```
   `language` is a code such as `en`, or `"auto"`, which the dictation button sends.
3. **Answer:** the module reads the WAV file, closes it, writes one or more action lines (typically `{"do": "text", "text": "..."}`), and finishes with `{"do": "end"}`. It may use `http` like any module; the answer comes as one more event. It may not use `login`: that begins only after a `click` or a `command`, or in the plugin's settings.
   - It has up to **5 minutes** for one event. Without `{"do": "end"}` by then it is stopped, and the next event starts it again.
   - Total output for one event (and any single line) is capped at **4 MiB**.
   - Close `/in/...` before writing `{"do": "end"}`: agenticc deletes the recording right after each event.
   - After `{"do": "end"}` write nothing until the next input line arrives: it would be an error of the next event. Only blank lines are ignored.
   - Write nothing but actions to stdout. Any other line in an answer, also one that is only a zero byte, is an invalid action.
4. **Idle and shutdown:** after **5 minutes** without use, agenticc closes stdin. **0.2 s** later the process is ended, whatever the module does.

A module that reads JSON lines in a loop until stdin reaches EOF works for both persistent speech modules and one-shot event modules. `sdk.Module.Main` in `sdk/sdk.go` is that loop. One that ends earlier, without its `{"do": "end"}`, fails the event:

```go
var model *recognizer // your own

func event(e sdk.Event) []sdk.Action {
	switch e.Event {
	case "start":
		var err error
		if model, err = load("/files/model.bin"); err != nil {
			return sdk.Fail("the model cannot be read; delete and download it again")
		}
	case "audio":
		wav, err := os.ReadFile(e.File)
		if err != nil {
			return sdk.Fail("the recording cannot be read")
		}
		return []sdk.Action{{Do: "text", Text: model.recognize(wav)}}
	}
	return nil
}
```

With a script beside the module, the script gets every `command`. A plugin that turns recordings a person **names** into text (an action with a `file` argument) therefore has a module alone. Such a file is not converted: say in `done` what you need, `"error": "the recording has 44100 Hz; give a WAV of 16000 Hz"`.

## Large files (`files`)

Up to **64** large files (such as ML models; 16 before agenticc 0.9.9) that agenticc downloads when the user asks for it: in the plugin's settings, or with `agenticc plugin files <name> --download`. Requires `code.wasm`.

| Field | Type | Required | Rules |
| --- | --- | --- | --- |
| `name` | string | yes | 1–128 characters (`A-Z`, `a-z`, `0-9`, `.`, `-`, `_`, starting with a letter or digit), valid path, unique ignoring case. |
| `url` | string | yes | `https://` URL, up to 2,048 bytes, no credentials. |
| `size` | integer | yes | Exact byte length, `1` byte to **4 GiB**. |
| `sha256` | string | yes | 64 lower-case hex digits. |
| `when` | object | no | `{"key": "<setting>", "values": ["..."]}`, from agenticc 0.9.9 on. The file is wanted only while that setting of kind `bool` (`"true"`, `"false"`) or `choice` has one of `values`, or that `list` contains one. Without it the file is always wanted. |

### Download and access

- Only wanted files are downloaded and counted in the size that is shown. So a person gets the model of a language by ticking the language:
  ```json
  "settings": [{"key": "languages", "label": "Languages", "kind": "list", "options": ["English", "German"], "default": ["English"]}],
  "files": [{"name": "de.bin", "url": "https://example.org/de.bin", "size": 1, "sha256": "…", "when": {"key": "languages", "values": ["German"]}}]
  ```
- Files are shown to the user (name, size, URL) before enabling.
- The download shows its progress, can be stopped and goes on after a cut. An address in a private network is refused, unless it is on the host of an index the person added.
- Any file whose size or SHA-256 does not match is discarded.
- Inside the WASM module, files are mounted read-only at `/files/<name>`, for events and for tool calls. While one without `when` is not downloaded, the module is not started, and the error says how to get it. One with `when` may be missing while the module runs: look for it, and say in the error what to download. Listing `/files` returns an empty directory, so open each file by its declared name.
- Files stay when the plugin is disabled and are deleted when the plugin is removed.
