// Starter WASM tool plugin for agenticc.
// Reads one JSON request on stdin and writes one JSON response to stdout:
//
//	in:  {"tool": "...", "args": {...}, "kv": {...}, "phase": {...}}
//	out: {"result": "..."} | {"error": "..."} | {"need_http": {...}} | {"need_llm": {...}}
//
// Build with:
//
//	GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugin.wasm .
//
// Change:
// - The tool names and argument structs to match `tools` in plugin.json.
// - The tool logic in main().
package main

import (
	"encoding/json"
	"io"
	"os"
)

type request struct {
	Tool  string          `json:"tool"`
	Args  json.RawMessage `json:"args"`
	KV    map[string]any  `json:"kv"`
	Phase map[string]any  `json:"phase"`
}

type echoArgs struct {
	Text string `json:"text"`
}

func main() {
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 2<<20))
	if err != nil {
		reply(map[string]any{"error": "read request"})
		return
	}
	var req request
	if err := json.Unmarshal(raw, &req); err != nil {
		reply(map[string]any{"error": "invalid request"})
		return
	}
	switch req.Tool {
	case "echo":
		var args echoArgs
		if err := json.Unmarshal(req.Args, &args); err != nil {
			reply(map[string]any{"error": "invalid args"})
			return
		}
		reply(map[string]any{"result": args.Text})
	default:
		reply(map[string]any{"error": "unknown tool: " + req.Tool})
	}
}

func reply(v any) {
	raw, err := json.Marshal(v)
	if err != nil {
		_, _ = os.Stdout.WriteString(`{"error":"encode response"}`)
		return
	}
	_, _ = os.Stdout.Write(raw)
}
