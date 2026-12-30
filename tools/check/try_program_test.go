package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The trial run plays the program of a script: the example of docs/connections.md goes
// through, and where agenticc would stop it stops.
func TestTryPlaysTheProgram(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	page, err := os.ReadFile("../../docs/connections.md")
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile("(?s)```json\n([^`]*\"programs\"[^`]*)```\n\n```js\n([^`]*)```").FindSubmatch(page)
	if found == nil {
		t.Fatal("the page has no example")
	}
	manifest, script := string(found[1]), string(found[2])
	const hello, ask, begin = `{"line":{"hello":true}}`, `{"turn":{"prompt":[{"text":"Hi"}]}}`, `{"begin":{"model":"small"}}`
	for _, tc := range []struct {
		script string
		args   []string
		want   string
		ok     bool
	}{
		{script, []string{begin, hello, ask, `{"line":{"say":"Hi"}}`, `{"cut":null}`, `{"line":{"end":true}}`},
			"agenticc would start: echo-model chat --system-file <system_file> --model small\n" + `{"ready":{}}` + "\n" + `{"send":{"kind":"ask","text":"Hi"}}` + "\n" +
				`{"text":"Hi"}` + "\n" + `{"cut":{"text":"Hi","partial":true}}` + "\n" + `{"reply":{"text":"Hi","usage":{"input":1,"output":2}}}`, true},
		{script, []string{ask}, "waits for program.ready", false},
		{script, []string{hello, `{"tick":null}`}, "calls no such function", false},
		{script, []string{hello, `{"event":"open"}`}, "in a run without events", false},
		{strings.Replace(script, `kind: "ask"`, `kind: "tell"`, 1), []string{hello, ask}, `may not write kind "tell"`, false},
		{strings.Replace(script, `on("cut"`, `on("cat"`, 1), []string{hello, `{"cut":null}`}, `has no on("cut", …)`, false},
		{strings.Replace(script, `on("line", line`, `on("line", async line`, 1), []string{hello}, "is async", false},
		{strings.Replace(script, `if (m.hello)`, `if (m.hello) emit({do: "done"}); if (m.hello)`, 1), []string{hello}, "has no actions", false},
		{strings.Replace(script, `usage: {`, `text: 5, usage: {`, 1), []string{hello, ask, `{"line":{"end":true}}`}, "text: must be of the kind string", false},
		{`on("line", l => program.reply(JSON.stringify({text: program.raw("a.0.b") + program.object("[]")})));`, []string{`{"line":{"a":[{"b":{"c":1}}]}}`}, `{"reply":{"text":"{\"c\":1}false"}}`, true},
		{`on("restore", t => t); on("rest", () => "n" + (program.own("x"), program.file()) + program.next() + program.next());`,
			[]string{`{"file":[{"a":1}]}`, `{"restore":{"role":"user"}}`, `{"rest":null}`}, `{"transcript":{"role":"user"}}` + "\n" + "agenticc would start: echo-model chat --system-file <system_file>\n" + `{"own":"x"}` + "\n" + `{"rest":"ntrue{\"a\":1}null"}`, true},
	} {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "plugin.json"), manifest)
		mustWrite(t, filepath.Join(dir, "main.js"), tc.script)
		out, err := exec.Command(node, append([]string{"../try.mjs", dir}, tc.args...)...).CombinedOutput()
		if (err == nil) != tc.ok || !strings.Contains(string(out), tc.want) {
			t.Errorf("%s: %v\n%s\nwant %s", tc.args, err, out, tc.want)
		}
	}
	// The scripts of this repository answer a greeting.
	for dir, lines := range map[string][]string{
		"templates/program": {hello, ask, `{"line":{"say":"Hi"}}`, `{"line":{"end":true}}`},
		"plugins/claude": {`{"line":{"type":"control_response","response":{"subtype":"success","request_id":"req_init","response":{}}}}`, ask,
			`{"line":{"type":"system","subtype":"init","tools":[],"apiKeySource":"none","model":"m","session_id":"s"}}`,
			`{"line":{"type":"stream_event","event":{"type":"message_start","message":{"id":"x"}}}}`,
			`{"line":{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"text","text":"Hi"}}}}`,
			`{"line":{"type":"stream_event","event":{"type":"message_stop"}}}`},
	} {
		out, err := exec.Command(node, append([]string{"../try.mjs", "../../" + dir}, lines...)...).CombinedOutput()
		if err != nil || !strings.Contains(string(out), `{"reply":{"text":"Hi"`) {
			t.Errorf("%s: %v\n%s", dir, err, out)
		}
	}
}
