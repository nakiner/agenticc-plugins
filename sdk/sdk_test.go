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

// An answer has one end, whatever the plugin's code does and whatever comes in.
func TestWhatGoesWrongIsAnswered(t *testing.T) {
	m := Module{
		Event: func(e Event) []Action {
			if e.Event == "open" {
				panic("no panel")
			}
			if e.Event == "click" {
				return []Action{{Do: "end", Error: "lost"}}
			}
			return []Action{{Do: "end"}, {Do: "done", Text: "ok"}, {Do: "end"}}
		},
		Tool: func(Call) Reply { panic("no tool") },
	}
	const in = `{"event": "command"} {"event": "open"} {"event": "http.done", "status": "bad"} {"tool": "t"} {"tool": "t", "kv": 1} {"event": "click"} {"event": "command"}`
	const ok = `{"do":"done","text":"ok"}` + "\n" + `{"do":"end"}` + "\n"
	var out strings.Builder
	if err := m.Serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{`{"do":"done","error":"panic: no panel"}`, `"error":"end: has no fields; `, `"error":"the event cannot be read: `, `"error":"panic: no tool"`, `"error":"the call cannot be read: `} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s", want)
		}
	}
	if !strings.HasPrefix(got, ok) || !strings.HasSuffix(got, ok) || strings.Count(got, `{"do":"end"}`) != 5 {
		t.Errorf("got %s", got)
	}
}
