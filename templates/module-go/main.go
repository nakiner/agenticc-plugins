// Starter Go module for agenticc: one tool for the model and one command for a person.
// Package sdk reads the requests from stdin and writes the answers to stdout, with the
// line {"do": "end"} that has to end every answer to an event.
//
// Build from the repository root with:
//
//	GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugins/<your-name>/plugin.wasm ./src/<your-name>
//
// Change:
// - tool: the names and arguments of `tools` in plugin.json. Without tools, leave Tool out.
// - event: the names and arguments of `actions`. Without `actions` and `ui`, or with a script beside it, leave Event out.
package main

import (
	"encoding/json"

	"github.com/nakiner/agenticc-plugins/sdk"
)

var module = sdk.Module{Tool: tool, Event: event}

func main() { module.Main() }

func tool(call sdk.Call) sdk.Reply {
	switch call.Tool {
	case "echo":
		var args struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(call.Args, &args); err != nil {
			return sdk.Reply{Error: "text must be a text"}
		}
		return sdk.Reply{Result: args.Text}
	}
	return sdk.Reply{Error: "unknown tool: " + call.Tool}
}

// event answers one event. The module holds nothing between two of them.
func event(e sdk.Event) []sdk.Action {
	switch e.Event {
	case "command":
		text, _ := e.Args["text"].(string)
		return []sdk.Action{{Do: "done", Text: text}}
	}
	return nil
}
