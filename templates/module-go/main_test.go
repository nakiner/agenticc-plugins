package main

import (
	"strings"
	"testing"
)

func TestEcho(t *testing.T) {
	for request, want := range map[string]string{
		`{"tool": "echo", "args": {"text": "hi"}}`:                         `{"result":"hi"}`,
		`{"event": "command", "action": "echo", "args": {"text": "hi"}}`:   `{"do":"done","text":"hi"}` + "\n" + `{"do":"end"}`,
		`{"event": "open", "panel": "one that plugin.json does not have"}`: `{"do":"end"}`,
	} {
		var out strings.Builder
		if err := module.Serve(strings.NewReader(request), &out); err != nil || strings.TrimSpace(out.String()) != want {
			t.Errorf("%s: %s %v", request, out.String(), err)
		}
	}
}
