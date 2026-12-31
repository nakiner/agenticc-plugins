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
	const end = `{"line":{"end":true,"input":3,"output":2}}`
	for _, tc := range []struct {
		script string
		args   []string
		want   string
		ok     bool
	}{
		{script, []string{begin, hello, ask, `{"line":{"say":"Hi"}}`, `{"cut":null}`, end},
			"agenticc would start: echo-model chat --system-file <system_file> --model small\n" + `{"ready":{}}` + "\n" + `{"send":{"kind":"ask","text":"Hi"}}` + "\n" +
				`{"text":"Hi"}` + "\n" + `{"cut":{"text":"Hi","partial":true}}` + "\n" + `{"reply":{"text":"Hi","usage":{"input":3,"output":2}}}`, true},
		{script, []string{hello, `{"turn":{"prompt":[{"text":"a"},{"text":"b"}]}}`, `{"line":{"say":"one"}}`, `{"line":{"say":" two"}}`, end},
			`{"send":{"kind":"ask","text":"a\n\nb"}}` + "\n" + `{"text":"one"}` + "\n" + `{"text":" two"}` + "\n" + `{"reply":{"text":"one two","usage":`, true},
		{script, []string{hello, ask, `{"line":{"end":true,"input":"5"}}`}, "reply: usage: input: must be of the kind integer", false},
		{script, []string{`{"program":"other"}`, hello}, `no program with the id "other"; it has: echo`, false},
		{`on("line", l => program.fail('{"kind":"turn"}')); on("cut", () => "{}");`, []string{hello, `{"cut":null}`, hello}, `{"cut":{}}` + "\n" + "agenticc would stop here: line: program.fail has ended the round", false},
		{`on("line", l => { program.ready("{}"); program.input("k", "t", "{"); }); on("turn", () => program.trace("now " + program.input_text("k") + "."));`,
			[]string{hello, ask}, "trace: now .", true},
		{script, []string{ask}, "waits for program.ready", false},
		{script, []string{hello, `{"tick":null}`}, "calls no such function", false},
		{script, []string{hello, `{"event":"open"}`}, "in a run without events", false},
		{strings.Replace(script, `kind: "ask"`, `kind: "tell"`, 1), []string{hello, ask}, `may not write kind "tell"`, false},
		{strings.Replace(script, `on("cut"`, `on("cat"`, 1), []string{hello, `{"cut":null}`}, `has no on("cut", …)`, false},
		{strings.Replace(script, `on("line", line`, `on("line", async line`, 1), []string{hello}, "is async", false},
		{strings.Replace(script, `if (m.hello)`, `if (m.hello) emit({do: "done"}); if (m.hello)`, 1), []string{hello}, "has no actions", false},
		{strings.Replace(script, `usage: {`, `text: 5, usage: {`, 1), []string{hello, ask, end}, "text: must be of the kind string", false},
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
		if name, plugin := strings.CutPrefix(dir, "plugins/"); plugin && !inThisStore(name) {
			continue
		}
		out, err := exec.Command(node, append([]string{"../try.mjs", "../../" + dir}, lines...)...).CombinedOutput()
		if err != nil || !strings.Contains(string(out), `{"reply":{"text":"Hi"`) {
			t.Errorf("%s: %v\n%s", dir, err, out)
		}
	}
}

// The examples of docs/connections.md with host_tools, and what agenticc refuses of such scripts.
func TestTryPlaysAProgramThatKeepsTheConversation(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	page, err := os.ReadFile("../../docs/connections.md")
	if err != nil {
		t.Fatal(err)
	}
	script := func(name string) string {
		_, rest, _ := strings.Cut(string(page), docManifest(t, name))
		_, rest, _ = strings.Cut(rest, "```js\n")
		text, _, _ := strings.Cut(rest, "```")
		return text
	}
	const ask, open, named = `{"turn":{"prompt":[{"text":"Hi"},{"text":"you"}]}}`, `{"line":{"op":"open","thread":"thread-1"}}`, `{"line":{"is":"page","page":"page-0001"}}`
	tally, quill := script("tally"), script("quill")
	for _, tc := range []struct {
		name, script string
		args         []string
		want         string
		ok           bool
	}{
		{"tally", tally, []string{`{"begin":{"model":"m","session":"thread-1"}}`, open, ask, `{"line":{"op":"hear"}}`, `{"line":{"op":"bill","cost":[1,2,3]}}`, `{"line":{"op":"stop","ok":true}}`, ask},
			"agenticc would start: tally run --no-own-tools --rules <chat>/rules.txt --servers <files>/servers.json --pick m --thread thread-1\n" + `{"own":"thread-1"}` + "\n" + `{"ready":{}}` + "\n" +
				`{"send":{"op":"tell","parts":["Hi","you"]}}` + "\n" + `{"taken":true}` + "\n" + `{"used":{"input":1,"output":2,"read":3}}` + "\n" + `{"reply":{}}` + "\n" + `{"send":`, true},
		{"tally", tally, []string{ask}, "waits 30 seconds for program.own", false},
		{"tally", tally, []string{`{"begin":{"session":"thread-2"}}`, open}, "ends it unused", false},
		{"tally", tally, []string{`{"line":{"op":"open","thread":"t"}}`}, "8 to 64 letters", false},
		{"tally", tally, []string{open, `{"cut":null}`}, "calls no such function", false},
		{"tally", `on("turn", t => {}); on("line", l => program.trace(program.added() + program.added() + program.errors()));`, []string{`{"journal":[{"a":1}],"errors":"quota"}`, `{"line":{}}`}, `trace: {"a":1}nullquota`, true},
		{"quill", quill, []string{ask, named, `{"line":{"is":"ink","text":"Hi"}}`, `{"line":{"is":"dry"}}`},
			`{"send":"Hi\n\nyou"}` + "\n" + `agenticc would start: quill write --no-own-tools --rules "{\"text\": \"<system>\"}" --server "{\"run\": [\"<relay>\", \"<relay_arg>\"]}"` + "\n" +
				`{"own":"page-0001"}` + "\n" + `{"taken":true}` + "\n" + `{"text":"Hi"}` + "\n" + `{"reply":{}}`, true},
		{"quill", quill, []string{`{"begin":{"session":"page-0001"}}`, ask, named}, "--page page-0001\n", true},
		{"quill", quill, []string{named}, "give turn first", false},
		{"quill", quill, []string{ask, `{"line":{"is":"dry"}}`}, "program.own has to name", false},
		{"quill", quill, []string{ask, named, `{"line":{"is":"dry"}}`, `{"line":{"is":"ink","text":"x"}}`}, "nothing after program.reply is read", false},
		{"quill", quill, []string{ask, ask}, "run again, with the conversation in begin", false},
		{"quill", `on("turn", t => {}); on("line", l => {});`, []string{ask}, "sent the program no message", false},
		{"quill", `on("turn", t => program.send("a")); on("line", l => program.send("b"));`, []string{ask, named}, "only its message, in turn", false},
		{"duet", quill, []string{ask, named}, `{"send":"Hi\n\nyou"}` + "\nagenticc would start: duet run --rules <system> --server <relay> <relay_arg>\n", true},
	} {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "plugin.json"), docManifest(t, tc.name))
		mustWrite(t, filepath.Join(dir, "main.js"), tc.script)
		out, err := exec.Command(node, append([]string{"../try.mjs", dir}, tc.args...)...).CombinedOutput()
		if (err == nil) != tc.ok || !strings.Contains(string(out), tc.want) {
			t.Errorf("%s %s: %v\n%s\nwant %s", tc.name, tc.args, err, out, tc.want)
		}
	}
}

// What Claude Code sends out of order ends the round as in the connection built into agenticc.
func TestClaudeEndsWhatDoesNotCome(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	if !inThisStore("claude") {
		t.Skip("another store")
	}
	event := func(text string) string { return `{"line":{"type":"stream_event","event":` + text + `}}` }
	block := func(input string) string {
		return `{"line":{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"look"` + input + `}]}}}`
	}
	const other = `{"line":{"type":"system","subtype":"status"}}`
	// The arguments of the call broke off, so the script waits for the program's own reading.
	broken := func(then ...string) []string {
		return append([]string{`{"begin":{"tools":[{"name":"look"}]}}`, `{"line":{"type":"control_response","response":{"subtype":"success","request_id":"req_init"}}}`,
			`{"turn":{"prompt":[{"text":"Hi"}]}}`, `{"line":{"type":"system","subtype":"init","tools":["look"],"apiKeySource":"none","model":"m"}}`,
			event(`{"type":"message_start","message":{"id":"x"}}`), event(`{"type":"content_block_start","content_block":{"type":"tool_use","id":"t1","name":"look"}}`),
			event(`{"type":"content_block_delta","delta":{"type":"input_json_delta","partial_json":"{\"a\":"}}`), event(`{"type":"message_stop"}`)}, then...)
	}
	for name, tc := range map[string]struct {
		lines []string
		want  string
	}{
		"other lines give no more time":     {broken(other, other, other), `{"fail":{"kind":"call"`},
		"its turn ends":                     {broken(`{"line":{"type":"result","result":"no"}}`), `{"fail":{"kind":"call"`},
		"a block without input, then whole": {broken(block(""), block(`,"input":{"a":1}`)), `"calls":[{"id":"t1","tool":"look","args":"{\"a\":1}"}]`},
		"an error before the first round":   {[]string{`{"line":{"type":"result","is_error":true,"api_error_status":401,"result":"Unauthorized"}}`}, `{"fail":{"kind":"login"`},
	} {
		dir := t.TempDir()
		for _, file := range []string{"plugin.json", "main.js"} {
			raw, err := os.ReadFile("../../plugins/claude/" + file)
			if err != nil {
				t.Fatal(err)
			}
			if file == "main.js" { // four seconds pass between two looks at the clock
				raw = append([]byte("let clock = 0; Date.now = () => clock += 4000;"), raw...)
			}
			mustWrite(t, filepath.Join(dir, file), string(raw))
		}
		out, err := exec.Command(node, append([]string{"../try.mjs", dir}, tc.lines...)...).CombinedOutput()
		if err != nil || !strings.Contains(string(out), tc.want) {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}
