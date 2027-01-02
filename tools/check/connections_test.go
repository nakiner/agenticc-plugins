package main

import (
	json "encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	agentManifest = `{"api":2,"name":"demo","version":"1","connections":[{"id":"demo","title":"D","command":"demo","args":["--log","${log}","${files/agents:json}"],
 "find":[".demo/bin"],"version_args":["--version"],"home":{"folders":[".demo"],"keychain_without":".demo/login"},"sign_in":{"hint":"h","log_missing":"none"},
 "files":[{"path":"agents/${name}.md","text":"${name} ${relay:json}"}],"host_tools":{"prefix":"p_","conversation_key":"k","result_bytes":9500},
 "session":{"meta":{"demo":"${system}"}},"check":{"each_session":"${name} is there"},"history":{"file":"c/${session}.db","delete":["rm"],"rest":"r/${session}"}}]}`
	programManifest = `{"api":2,"name":"tool","version":"1","code":{"js":"main.js"},"permissions":["kv"],"programs":[{"id":"tool","title":"Tool","command":"tool","find":[".tool/bin"],
 "version_args":["-v"],"versions":{"min":"1.2","tested":"1.3.4","broken":["1.3"]},"args":[{"args":["chat","${system_file}"]},{"when":"!model","args":["-m","${model}"]}],
 "env":[{"name":"QUIET","value":"1"}],"pass_env":["TOOL_MODE"],"opening":[{"hello": {"plugins": []}}],"says":{"type":["user"],"request.kind":["stop"]},
 "home":{"folders":[".tool"],"env":"TOOL_HOME","transcripts":"chats/${work}","suffix":".jsonl","leftovers":"runs"}}]}`
	addressManifest = `{"api":2,"name":"acme","version":"1",
 "code":{"js":"main.js"},"permissions":["net:login.example"],
 "auth":{"authorize":"https://login.example/a","token":"https://login.example/t","client_id":"c","params":{"a":"b"},"code":"https://login.example","check":"https://login.example/me"},
 "settings":[{"key":"token","label":"Key","kind":"secret"},{"key":"careful","label":"Careful","kind":"bool"}],
 "connections":[{"id":"acme","title":"Acme","url":"https://llm.example/v1","format":"responses","chatgpt":true,"secret":"login","headers":{"X-Team":"a"},
  "version":{"min":"1.0.0","file":"~/.tool/version.json","at":"/v"},"models":{"url":"https://llm.example/list?v=${version}","list":["/data","/models"],"id":["/id"],"window":"/w","window_percent":95,"entries":{"/data":{"id":["/name"],"hidden":{"at":"/v","values":["no"]}}}},
  "additions":[{"when":{"key":"careful","values":["true"]},"body":{"safety":"high"},"offered":{"at":"/safety","values":["high"]},"applied":"/safety","refused":["no_safety"]}]}]}`
	loginFile = `"login_file":{"program":"Tool","path":"~/.tool/auth.json","access_token":"/a","refresh_token":"/r","token":"https://login.example/t","client_id":"c"}`
)

// What agenticc refuses of a connection the check refuses, and says so. Of what the check
// takes the schema refuses nothing, and it sees what one can see without other parts.
func TestConnections(t *testing.T) {
	file := func(path string) string { return strings.Replace(loginFile, "~/.tool/auth.json", path, 1) }
	folder := func(name string) [2]string {
		return [2]string{`"folders":[".demo"],"keychain_without":".demo/login"`, `"folders":["` + name + `"]`}
	}
	const seen, unseen = true, false // by the schema
	type wrong struct {
		change [2]string
		want   string // "" is right
		schema bool
	}
	cases := map[string][]wrong{
		agentManifest: {
			{[2]string{`"find":[".demo/bin"]`, `"find":["../bin"]`}, "find[0]: \"../bin\" must be a plain path", seen},
			{[2]string{`"find":[".demo/bin"]`, `"find":["~/bin"]`}, "without ~/", seen},
			{[2]string{`"find":[".demo/bin"]`, `"find":["~"]`}, "without ~/", seen},
			{[2]string{`"${files/agents:json}"`, `"${files/missing.json}"`}, "", seen},
			{[2]string{`"${name} ${relay:json}"`, `"${files/agent}"`}, "", seen},
			{[2]string{`"session":{"meta":{"demo":"${system}"}},`, ``}, "", seen},
			{[2]string{`"conversation_key":"k",`, ``}, "conversation_key: is missing", seen},
			{[2]string{`${name} ${relay:json}`, `${name}`}, "", seen},
			{[2]string{`"text":"${name} ${relay:json}"}],"host_tools":{"prefix":"p_","conversation_key":"k",`, `"text":"${name}"}],"host_tools":{"prefix":"p_",`}, "", seen},
			{[2]string{`"check":{`, `"print":{"args":[]},"check":{`}, "print: unknown field", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"DEMO_HOME":"${private}/x"}`}, "", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"GEMINI_CLI_HOME":"${private}"}`}, "", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"GEMINI_CLI_HOME":"${private}/x"}`}, "may be ${private}", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"OPENAI_API_KEY":"${private}"}`}, "credential variable", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"A":"${files}"}`}, "it is one of ${private}", seen},
			{[2]string{`"command":"demo"`, `"command":"${private}"`}, "nothing agenticc fills in", seen},
			{[2]string{`{"demo":"${system}"}`, `{"demo":["${system}"]}`}, "", seen},
			{[2]string{`"session":{`, `"session":{"counts":true,`}, "", seen},
			{[2]string{`["--version"]`, `["a\u200b"]`}, "invisible", seen},
			{[2]string{`"command":"demo"`, `"command":"bin/demo"`}, "never a path", seen},
			{[2]string{`"command":"demo"`, `"command":"/opt/demo"`}, "not one on every system", unseen},
			{[2]string{`"command":"demo"`, `"command":"/opt/demo","platforms":["darwin","linux"]`}, "", seen},
			{[2]string{`"command":"demo"`, `"command":"C:/demo.exe","platforms":["linux","windows"]`}, "not one on every system", unseen},
			{[2]string{`"command":"demo"`, `"command":"C:/demo.exe","platforms":["windows"]`}, "", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"PATH":"/x"}`}, "env.PATH: is set by agenticc or is the person's own", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","env":{"GEMINI_CLI_HOME":"/x"}`}, "credential variable", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","pass_env":["Home"]`}, "Home is set by agenticc", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","platforms":["linux","amiga"]`}, "is not one of", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","format":"openai"`}, "url: is missing", seen},
			{[2]string{`"command":"demo"`, `"command":"demo","url":"https://a.example"`}, "keep one of the two", seen},
			{[2]string{`"${log}"`, `"${home}"`}, "${home} is nothing agenticc fills in here; it is one of ${files}, ${name}, ${log}", seen},
			{[2]string{`"${log}"`, `"${log"`}, "${log is nothing", seen},
			{[2]string{`"${log}"`, `"log"`}, "add the argument that names the program's log file", seen},
			{[2]string{`"sign_in":{"hint":"h","log_missing":"none"},`, ``}, "say in hint how a person signs in", seen},
			{[2]string{`"hint":"h",`, ``}, "sign_in.hint: is missing", seen},
			{[2]string{`".demo/login"`, `".other/login"`}, "is in none of the folders", unseen},
			{[2]string{`"path":"agents/${name}.md"`, `"path":"../x"`}, "must be a plain path", seen},
			{[2]string{`"files":[`, `"files":[{"path":"a","text":"1"},{"path":"A/b","text":"2"},`}, "which is a file", unseen},
			{[2]string{`"files":[`, `"files":[{"path":"a","text":"1"},{"path":"A","text":"2"},`}, "declared twice", unseen},
			{[2]string{`"${name} ${relay:json}"`, `"${secret}"`}, "nothing agenticc fills in", seen},
			{[2]string{`"host_tools":{"prefix":"p_","conversation_key":"k","result_bytes":9500},`, ``}, "needs host_tools", unseen},
			{[2]string{`9500`, `950`}, "from 1000 to 10000000", seen},
			{[2]string{`"r/${session}"`, `"brain"`}, "${session} in its last part", seen},
			{[2]string{`"delete":["rm"]`, `"delete":[]`}, "names no arguments", seen},
			{[2]string{`"home":{"folders":[".demo"],"keychain_without":".demo/login"},`, ``}, "needs home", seen},
			{[2]string{`"name":"demo"`, `"name":"custom"`}, "choose another", seen},
			{[2]string{`"name":"demo"`, `"name":"9lives"`}, "must begin with a letter", seen},
			{[2]string{`"name":"demo","version":"1","connections":[{"id":"demo"`, `"name":"gemini","version":"1","connections":[{"id":"gemini"`}, "choose another id", unseen},
			{[2]string{`"name":"demo","version":"1","connections":[{"id":"demo"`, `"name":"claude","version":"1","connections":[{"id":"claude"`}, "", seen},
			{[2]string{`"name":"demo","version":"1","connections":[{"id":"demo"`, `"name":"agy","version":"1","connections":[{"id":"agy"`}, "", seen},
			{[2]string{`"connections":[`, `"connections":[{"id":"demo","title":"E","command":"e"},`}, "declared twice", unseen},
			{[2]string{`"connections":[`, `"code":{"js":"a.js"},"programs":[{"id":"demo","title":"E","command":"e","says":{"a":["b"]}}],"connections":[`}, `"demo:sdk" is declared twice`, unseen},
			{folder(".config/demo"), "", seen}, {folder(".gemini/demo-cli"), "", seen}, {folder("Library/Application Support/Demo"), "", seen},
			{folder("."), "", seen}, {folder(""), "", seen}, {folder("/etc"), "", seen}, {folder("~/.demo"), "", seen}, {folder(".demo/../.ssh"), "", seen},
			{folder(".config"), "many programs", seen}, {folder(".local/share"), "many programs", seen}, {folder("Library"), "many programs", seen},
			{folder("Documents"), "a person's own", seen}, {folder("Documents/demo"), "a person's own", seen},
			{folder(".config/GITHUB~1"), "has a ~", seen}, {folder(`.demo",".Demo/x`), "lies in another one", unseen},
			{folder(".SSH"), "sign-ins of other programs", unseen}, {folder(".aws/sso"), "sign-ins", unseen}, {folder(".gemini"), "sign-ins", unseen},
			{folder(".claude"), "sign-ins", unseen}, {folder(".agenticc/profiles"), "sign-ins", unseen}, {folder("Library/Keychains"), "a person's own", seen},
		},
		programManifest: {
			{[2]string{`["kv"]`, `["kv","net:example.org"]`}, "no way out", seen},
			{[2]string{`{"js":"main.js"}`, `{"wasm":"a.wasm"}`}, "code.js is missing", seen},
			{[2]string{`"command":"tool"`, `"command":"/bin/tool"`}, "never a path", seen},
			{[2]string{`"-m","${model}"`, `"-m","${home}"`}, "nothing agenticc fills in", seen},
			{[2]string{`"when":"!model"`, `"when":"modle"`}, "is not one of", seen},
			{[2]string{`["TOOL_MODE"]`, `["ANTHROPIC_API_KEY"]`}, "credential", seen},
			{[2]string{`["TOOL_MODE"]`, `["TOOL_TOKEN"]`}, "names a credential", seen},
			{[2]string{`"env":"TOOL_HOME"`, `"env":"TOOL_TOKEN"`}, "names a credential", seen},
			{[2]string{`"name":"QUIET"`, `"name":"HOME"`}, "the person's own", seen},
			{[2]string{`"name":"QUIET"`, `"name":"TOOL_HOME"`}, "home.env names it", unseen},
			{[2]string{`"folders":[".tool"]`, `"folders":[".claude"]`}, "", seen},
			{[2]string{`"folders":[".tool"]`, `"folders":[".tool",".other"]`}, "the limit is 1", seen},
			{[2]string{`"folders":[".tool"]`, `"folders":[".ssh"]`}, "sign-ins", unseen},
			{[2]string{`"folders":[".tool"],`, ``}, "names no folder", seen},
			{[2]string{`"chats/${work}"`, `"chats"`}, "needs ${work}", seen},
			{[2]string{`"chats/${work}"`, `"../${work}"`}, "plain path", seen},
			{[2]string{`"suffix":".jsonl"`, `"suffix":"*"`}, "the end of a file's name", seen},
			{[2]string{`{"type":["user"],"request.kind":["stop"]}`, `{}`}, "says: is missing", seen},
			{[2]string{`{"type":["user"],"request.kind":["stop"]}`, `{"request.kind":["stop"]}`}, "without a dot", seen},
			{[2]string{`"type":["user"]`, `"type":[]`}, "", seen},
			{[2]string{`"title":"Tool",`, ``}, "title: is missing", seen},
			{[2]string{`"id":"tool","title"`, `"id":"tool","per_message":true,"title"`}, "needs host_tools", seen},
			{[2]string{`"id":"tool","title"`, `"id":"tool","files":[{"path":"a","text":"b"}],"title"`}, "which need host_tools", seen},
			{[2]string{`"id":"tool","title"`, `"id":"tool","when":{"key":"a","values":["b"]},"title"`}, "nothing without a when is tool:sdk", unseen},
			{[2]string{`"version_args":["-v"],`, ``}, "need version_args", seen},
			{[2]string{`"broken":["1.3"]`, `"broken":["1.3 or so"]`}, "one version as the program prints it", seen},
			{[2]string{`"min":"1.2"`, `"min":"1.2.3.4.5.6.7.8.9"`}, "numbers with dots", seen},
			{[2]string{`{"hello": {"plugins": []}}`, `"hello"`}, "must be a JSON object", seen},
			{[2]string{`"min":"1.2"`, `"min":"v1"`}, "numbers with dots", seen},
			{[2]string{`"id":"tool","title"`, `"id":"tool","extra":1,"title"`}, "unknown field", seen},
		},
		addressManifest: {
			{[2]string{`"secret":"login"`, loginFile}, "", seen},
			{[2]string{`"secret":"login"`, file("~/.config/tool/auth.json")}, "", seen},
			{[2]string{`"secret":"login"`, file("~/.claude/auth.json")}, "no plugin reads", seen},
			{[2]string{`"secret":"login"`, file("~/.config/AGENTICC/auth.json")}, "no plugin reads", seen},
			{[2]string{`"secret":"login"`, file("~/.config/auth.json")}, "a folder of its own program", seen},
			{[2]string{`"secret":"login"`, file("~/auth.json")}, "a folder of its own program", seen},
			{[2]string{`"secret":"login"`, file("~/Documents/a/auth.json")}, "a folder of its own program", seen},
			{[2]string{`"secret":"login"`, file("~/.tool/../auth.json")}, "home folder", seen},
			{[2]string{`"secret":"login"`, file("/etc/auth.json")}, "home folder", seen},
			{[2]string{`"secret":"login"`, `"secret":"login",` + loginFile}, "either secret or login_file", seen},
			{[2]string{`"secret":"login"`, `"secret":"careful"`}, "no setting of kind secret", unseen},
			{[2]string{`"code":{"js":"main.js"},"permissions":["net:login.example"],`, ``}, "", seen},
			{[2]string{`"chatgpt":true,"secret":"login"`, `"secret":"token"`}, "", seen},
			{[2]string{`"format":"responses","chatgpt":true`, `"format":"openai","chatgpt":true`}, "for the format responses", seen},
			{[2]string{`"format":"responses","chatgpt":true`, `"format":"openai"`}, "must be responses with a login", seen},
			{[2]string{`"url":"https://llm.example/v1"`, `"url":"http://llm.example/v1"`}, "https://", seen},
			{[2]string{`"url":"https://llm.example/v1"`, `"url":"http://127.0.0.1:8080/v1"`}, "", seen},
			{[2]string{`"url":"https://llm.example/v1"`, `"url":"https://llm.example/v1?x="`}, "no ?", seen},
			{[2]string{`"X-Team"`, `"authorization"`}, "written by agenticc", seen},
			{[2]string{`"X-Team":"a"`, `"X-Team":"${secret.token}"`}, "nothing agenticc fills in", seen},
			{[2]string{`"X-Team":"a"`, `"X-Team":"${account}"`}, "nothing agenticc fills in", unseen},
			{[2]string{`"min":"1.0.0"`, `"min":"1.0"`}, "a version such as", seen},
			{[2]string{`["/data","/models"]`, `["data"]`}, "list[0]: \"data\" must be a JSON pointer", seen},
			{[2]string{`["/data","/models"]`, `"/data"`}, "wrong value type", seen},
			{[2]string{`["/id"]`, `[]`}, "models.id: is missing", seen},
			{[2]string{`"window":"/w",`, ``}, "is for window", seen},
			{[2]string{`"entries":{"/data"`, `"entries":{"/other"`}, `"/other" is not in list`, unseen},
			{[2]string{`{"/data":{"id":["/name"],`, `{"/data":{`}, "models.entries./data.id: is missing", seen},
			{[2]string{`{"safety":"high"}`, `{"safety":"high","input":[]}`}, "changes none", seen},
			{[2]string{`{"safety":"high"}`, `{"safety":"high","reasoning":{}}`}, "changes none", seen},
			{[2]string{`{"safety":"high"}`, `{"safety":"` + strings.Repeat("x", 1000) + `"}`}, "at most 1000 bytes", unseen},
			{[2]string{`"key":"careful","values"`, `"key":"token","values"`}, "bool or choice", unseen},
			{[2]string{`"applied":"/safety"`, `"applied":"/other"`}, "what was asked for", unseen},
			{[2]string{`"additions":[`, `"additions":[{"body":{"safety":"low"}},`}, "another addition", unseen},
			{[2]string{`"additions":[`, `"additions":[{"when":{"key":"careful","values":["true"]},"body":{"safety":"a"}},{"when":{"key":"careful","values":["false"]},"body":{"safety":"b"}},`}, "additions[2].body.safety: is given by another addition", unseen},
			{[2]string{`"additions":[`, `"additions":[{"when":{"key":"careful","values":["false"]},"body":{"safety":"b"}},`}, "", seen},
			{[2]string{`"refused":["no_safety"]`, `"refused":["no safety"]`}, "an error code", seen},
			{[2]string{`"code":"https://login.example"`, `"code":"http://login.example"`}, "auth.code", seen},
			{[2]string{`"params":{"a":"b"}`, `"params":{"state":"b"}`}, "auth.params.state", seen},
		},
	}
	for name, changes := range map[string][]wrong{
		"tally": {
			{[2]string{`"prefix": "ag_"`, `"prefix": "ag_", "conversation_key": "k"`}, "nor has it conversation_key", seen},
			{[2]string{`"prefix": "ag_"`, `"prefix": "ag_", "result_bytes": 5000`}, "result_bytes stands beside", seen},
			{[2]string{`"home": {`, `"result_bytes": 5000, "home": {`}, "", seen},
			{[2]string{`{"folders": [".tally"]}`, `{}`}, "home.folders: is missing", seen},
			{[2]string{`{"folders": [".tally"]}`, `{"folders": [".tally", ".config/tally"], "journal": "logs/${session}/log"}`}, "", seen},
			{[2]string{`{"folders": [".tally"]}`, `{"folders": [".tally"], "journal": "logs/${session}.log"}`}, "a folder of its own", seen},
			{[2]string{`{"folders": [".tally"]}`, `{"folders": [".tally"], "env": "TALLY_HOME"}`}, "does not go with home.env", seen},
			{[2]string{`"${chat}/rules.txt"`, `"rules.txt"`}, "that has ${chat}", unseen},
			{[2]string{`"text": "${system}"`, `"text": "rules"`}, "need one with ${system}", unseen},
			{[2]string{`"--thread", "${session}"`, `"--go-on"`}, `need a group {"when": "session"`, seen},
			{[2]string{`"--no-own-tools"`, `"${system_file}"`}, "${system_file} is nothing", seen},
			{[2]string{`"--no-own-tools"`, `"${message}"`}, "${message} is nothing", seen},
			{[2]string{`"--no-own-tools"`, `"${relay:json} ${AGENTICC_ACP_TOOLS_ADDR}"`}, "", seen},
			{[2]string{`"when": "model"`, `"when": "resume"`}, "is not one of", seen},
			{[2]string{`"says": {"op": ["tell"]},`, ``}, "says: is missing", seen},
			{[2]string{`"says": {`, `"check": {"each_session": "ok"}, "says": {`}, "has ${log}", unseen},
		},
		"quill": {
			{[2]string{`"--no-own-tools"`, `"--in", "${message}"`}, "", seen},
			{[2]string{`"--page", "${session}"`, `"--page", "${session}", "${message}"`}, "need ${message} in a group without when", unseen},
			{[2]string{`${system:json}`, `${system}`}, "in an argument it is ${system:json}", seen},
			{[2]string{`${system:json}`, ``}, "need one with ${system}", unseen},
			{[2]string{`"per_message": true,`, `"per_message": true, "opening": [{}],`}, "does not go with opening or check", seen},
			{[2]string{`"per_message": true,`, `"per_message": true, "says": {"a": ["b"]},`}, "", seen},
			{[2]string{`"per_message": true,`, `"per_message": true, "files": [{"path": "Message.txt", "text": "${system}"}],`}, "choose another path", unseen},
		},
		"duet": {
			{[2]string{`"check": null,`, ``}, `write "check": null`, unseen},
			{[2]string{`"check": null,`, `"check": null, "home": {"journal": "a/${session}/b"}, "env": [], "install": "",`}, "", seen},
			{[2]string{`"check": null,`, `"check": null, "history": null, "home": null,`}, "home.folders: is missing", unseen},
			{[2]string{`"check": null,`, `"check": null, "title": "",`}, "title: is missing", seen},
			{[2]string{`"per_message": true,`, `"per_message": true, "command": "other", "find": [".other/bin"],`}, "", seen},
			{[2]string{`{"key": "runs", "values"`, `{"key": "other", "values"`}, "when: must name a setting", unseen},
			{[2]string{"\"id\": \"duet\",\n      \"when\"", `"id": "solo", "when"`}, "nothing without a when is duet_solo:sdk", unseen},
		},
	} {
		cases[docManifest(t, name)] = changes
	}
	// Those of the folders and paths that are refused with a sentence of the path itself.
	plain := map[string]bool{`"folders":["."]`: true, `"folders":[""]`: true, `"folders":["/etc"]`: true, `"folders":["~/.demo"]`: true, `"folders":[".demo/../.ssh"]`: true}
	var texts []string
	var fits []func(string)
	for base, changes := range cases {
		for _, c := range append(changes, wrong{schema: seen}) {
			if c.change[0] != "" && strings.Count(base, c.change[0]) != 1 {
				t.Fatalf("%s is there %d times", c.change[0], strings.Count(base, c.change[0]))
			}
			text := strings.Replace(base, c.change[0], c.change[1], 1)
			_, probs := parseManifest([]byte(text))
			all := strings.Join(probs, "\n")
			refused := c.want != "" || plain[c.change[1]]
			if (all != "") != refused || !strings.Contains(all, c.want) {
				t.Errorf("%s: %q, want %q", c.change[1], all, c.want)
			}
			texts, fits = append(texts, text), append(fits, func(fault string) {
				if fault != "" && !refused {
					t.Errorf("the schema refuses %s: %s", c.change[1], fault)
				} else if fault == "" && refused && c.schema {
					t.Errorf("the schema takes %s", c.change[1])
				}
			})
		}
	}
	for i, fault := range schemaFaults(t, texts) {
		fits[i](fault)
	}
}

// docManifest is the example of docs/connections.md with this name.
func docManifest(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../docs/connections.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, found := range docBlock.FindAllStringSubmatch(string(raw), -1) {
		if strings.Contains(found[2], `"name": "`+name+`"`) {
			return found[2]
		}
	}
	t.Fatalf("docs/connections.md has no example %s", name)
	return ""
}

// What a program that stands in for a connection does not say it takes from there; an empty
// value is one too.
func TestASecondWayTakesTheRest(t *testing.T) {
	base := docManifest(t, "duet")
	for own, want := range map[string]string{
		``: `{"Title":"Duet","Install":"Install Duet and run duet once to sign in.","Env":[{"when":"","name":"DUET_NO_UPDATE","value":"1"}],"Folders":[".duet"],"Prefix":"ag_","Seconds":0}`,
		`"title": "Two", "install": "", "env": [], "home": {"journal": "a/${session}/b"}, "host_tools": {"call_seconds": 60}, `: `{"Title":"Two","Install":"","Env":[],"Folders":[".duet"],"Prefix":"ag_","Seconds":60}`,
	} {
		m, probs := parseManifest([]byte(strings.Replace(base, `"check": null,`, `"check": null, `+own, 1)))
		if len(probs) > 0 {
			t.Errorf("%s: %v", own, probs)
			continue
		}
		p := m.Programs[0]
		got, err := json.Marshal(struct {
			Title, Install string
			Env            []programEnv
			Folders        []string
			Prefix         string
			Seconds        int
		}{p.Title, p.Install, p.Env, p.Home.Folders, p.Tools.Prefix, p.Tools.CallSeconds})
		if err != nil || string(got) != want || p.Check != nil || len(p.VersionArgs) > 0 || m.Connections[0].Check == nil {
			t.Errorf("%s: %v\n%s, want\n%s", own, err, got, want)
		}
	}
}

// What agenticc takes and is hardly meant is a note, not a fault.
func TestNotes(t *testing.T) {
	text := strings.NewReplacer("${files/agents:json}", "${files/missing.json}").Replace(agentManifest)
	m, probs := parseManifest([]byte(text))
	if notes := m.notes(); len(probs) > 0 || len(notes) != 1 || !strings.Contains(notes[0], "connections[0].args[2]: ${files/missing.json} is not in files") {
		t.Errorf("%q, %q", probs, notes)
	}
	if m, _ := parseManifest([]byte(agentManifest)); len(m.notes()) > 0 {
		t.Errorf("%q", m.notes())
	}
}

// Names that macOS or Windows takes for one are one.
func TestFold(t *testing.T) {
	for _, same := range [][2]string{{"Agents/É.md", "agents/e\u0301.md"}, {"straße", "STRASSE"}, {"\uac01", "\u1100\u1161\u11a8"}, {".ſsh", ".SSH"}} {
		if fold(same[0]) != fold(same[1]) {
			t.Errorf("%+q and %+q: %+q, %+q", same[0], same[1], fold(same[0]), fold(same[1]))
		}
	}
	if fold("e.md") == fold("é.md") {
		t.Error("an accent is dropped")
	}
}

// schemaFaults holds each text to the schema.
func schemaFaults(t *testing.T, texts []string) (faults []string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	raw, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "testdata/fits.mjs")
	cmd.Stdin, cmd.Stderr = strings.NewReader(string(raw)), os.Stderr
	out, err := cmd.Output()
	if err == nil {
		err = json.Unmarshal(out, &faults)
	}
	if err != nil || len(faults) != len(texts) {
		t.Fatalf("%v: %d of %d", err, len(faults), len(texts))
	}
	return faults
}

// Whatever is shown in docs/ or lies in this repository fits the schema too.
func TestTheSchemaTakesThePlugins(t *testing.T) {
	var from, texts []string
	for _, pattern := range []string{"../../plugins/*/plugin.json", "../../templates/*/plugin.json", "../../templates/*/*/plugin.json"} {
		files, _ := filepath.Glob(pattern)
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			from, texts = append(from, file), append(texts, string(raw))
		}
	}
	pages, _ := filepath.Glob("../../docs/*.md")
	for _, page := range pages {
		raw, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, found := range docBlock.FindAllStringSubmatch(string(raw), -1) {
			if found[1] == "json" && strings.Contains(found[2], `"api": 2`) {
				from, texts = append(from, page), append(texts, found[2])
			}
		}
	}
	for i, fault := range schemaFaults(t, texts) {
		if fault != "" {
			t.Errorf("%s: %s\n%.200s", from[i], fault, texts[i])
		}
	}
}
