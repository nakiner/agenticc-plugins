package sdk

import (
	"strings"
	"testing"
)

// A module with speech gets several events in one process; each answer has its own end.
func TestEveryAnswerToAnEventEnds(t *testing.T) {
	m := Module{Event: func(e Event) []Action {
		switch e.Event {
		case "command":
			var file File
			if err := e.Arg("file", &file); err != nil {
				return Fail(err.Error())
			}
			return []Action{{Do: "progress", Text: "<" + file.Path + ">", Share: new(0.0)}, {Do: "store.set", Values: map[string]any{"a": nil}}}
		case "http.done":
			return []Action{{Do: "done", Text: string(e.BodyData), Data: func() {}}}
		}
		return nil
	}}
	const in = `{"event": "start"}
{"event": "command", "args": {"file": {"name": "a", "size": 1, "path": "/in/1/a"}}}
{"event": "command", "args": {}}
{"event": "http.done", "body_base64": "aGk="}
{"tool": "none", "args": {}}`
	const want = `{"do":"end"}
{"do":"progress","text":"</in/1/a>","share":0}
{"do":"store.set","values":{"a":null}}
{"do":"end"}
{"do":"done","error":"file is missing"}
{"do":"end"}
{"do":"done","error":"done: json: unsupported type: func()"}
{"do":"end"}
{"result":"","error":"this module has no tools"}
`
	var out strings.Builder
	if err := m.Serve(strings.NewReader(in), &out); err != nil || out.String() != want {
		t.Errorf("%v\n%s", err, out.String())
	}
	if err := m.Serve(strings.NewReader("{}"), &out); err == nil {
		t.Error("a request of no kind was answered")
	}
}
