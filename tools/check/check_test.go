package main

import (
	json "encoding/json/v2"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestManifestRules(t *testing.T) {
	hex64 := strings.Repeat("a", 64)
	cases := []struct {
		name string
		raw  string
		want bool
	}{
		// Valid forms
		{"valid minimal script", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, true},
		{"valid wasm with tool and file", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm","memory_mb":128},"permissions":["log","llm"],"tools":[{"name":"t","description":"d","parameters":{"type":"object"}}],"files":[{"name":"m.bin","url":"https://a.example/m","sha256":"` + hex64 + `","size":10}]}`, true},
		{"valid speech", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"permissions":["microphone"],"speech":{},"ui":[{"place":"composer","id":"mic","label":"Mic","action":"speech.toggle"}]}`, true},
		{"valid mcp url with secret", `{"api":2,"name":"demo","version":"1.0.0","settings":[{"key":"k","label":"K","kind":"secret"}],"mcp":[{"name":"s","url":"http://127.0.0.1:8080/mcp","type":"sse","headers":{"X-Key":"${secret.k}"}}]}`, true},
		{"valid hook with matcher and if", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"shell|read_file","if":"tool == \"shell\" && args.command contains \"rm\"","command":"echo 1"}]}`, true},
		{"valid visible_when", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"mode","label":"Mode","kind":"choice","options":["a","b"],"default":"a"},{"key":"sub","label":"Sub","kind":"text","visible_when":{"key":"mode","values":["b"]}}]}`, true},

		{"env twice on Windows, one value", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"x","env":{"Mode":"a","MODE":"a"}}]}`, true},
		{"env twice on Windows, two values", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"x","env":{"Mode":"a","MODE":"b"}}]}`, false},
		{"connection passes a folder agenticc sets", `{"api":2,"name":"demo","version":"1.0.0","connections":[{"id":"a","title":"A","command":"x","pass_env":["LocalAppData"]}]}`, false},

		// API, JSON structure, unknown fields, duplicates, case sensitivity
		{"missing api", `{"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"old api", `{"api":1,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"wrong case api", `{"API":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"wrong case name", `{"api":2,"Name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"unknown field", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"extra":true}`, false},
		{"schema field rejected", `{"$schema":"x","api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"duplicate key top", `{"api":2,"name":"demo","name":"other","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"duplicate key nested", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"a.js","js":"b.js"}}`, false},
		{"not an object", `[]`, false},

		// Names, limits, control chars, URLs, paths
		{"bad name underscore", `{"api":2,"name":"bad_name","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"blank version", `{"api":2,"name":"demo","version":"   ","code":{"js":"main.js"}}`, false},
		{"control char in title", "{\"api\":2,\"name\":\"demo\",\"version\":\"1.0.0\",\"title\":\"a\\nb\",\"code\":{\"js\":\"main.js\"}}", false},
		{"http homepage", `{"api":2,"name":"demo","version":"1.0.0","homepage":"http://example.com","code":{"js":"main.js"}}`, false},
		{"homepage with user", `{"api":2,"name":"demo","version":"1.0.0","homepage":"https://u@example.com","code":{"js":"main.js"}}`, false},
		{"empty plugin", `{"api":2,"name":"demo","version":"1.0.0"}`, false},
		{"path traversal", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"../main.js"}}`, false},
		{"windows reserved path", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"CON.js"}}`, false},
		{"memory without wasm", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js","memory_mb":64}}`, false},
		{"memory over limit", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm","memory_mb":513}}`, false},

		// Permissions, tools, speech, auth, files
		{"tool without wasm", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"tools":[{"name":"t","description":"d"}]}`, false},
		{"tool full name over 64", `{"api":2,"name":"` + strings.Repeat("a", 30) + `","version":"1.0.0","code":{"wasm":"p.wasm"},"tools":[{"name":"` + strings.Repeat("b", 25) + `","description":"d"}]}`, false},
		{"llm without wasm", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["llm"]}`, false},
		{"microphone without speech", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"permissions":["microphone"]}`, false},
		{"speech without microphone", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"speech":{}}`, false},
		{"auth without net perm", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"auth":{"authorize":"https://a.example/auth","token":"https://a.example/tok","client_id":"id"}}`, false},
		{"auth both flows", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["net:a.example"],"auth":{"authorize":"https://a.example/a","device":"https://a.example/d","token":"https://a.example/t","client_id":"id"}}`, false},
		{"file dup case-insensitive", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"files":[{"name":"A.bin","url":"https://a.example/1","sha256":"` + hex64 + `","size":1},{"name":"a.bin","url":"https://a.example/2","sha256":"` + hex64 + `","size":1}]}`, false},

		// Settings & visible_when
		{"visible_when forward ref", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"a","label":"A","kind":"bool","visible_when":{"key":"b","values":["true"]}},{"key":"b","label":"B","kind":"bool"}]}`, false},
		{"visible_when secret ref", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"s","label":"S","kind":"secret"},{"key":"a","label":"A","kind":"bool","visible_when":{"key":"s","values":["x"]}}]}`, false},
		{"secret login reserved", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"login","label":"L","kind":"secret"}]}`, false},
		{"secret default rejected", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"k","label":"K","kind":"secret","default":"x"}]}`, false},
		{"int float default", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"n","label":"N","kind":"integer","default":1.5}]}`, false},
		{"list comma default", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"l","label":"L","kind":"list","default":["a,b"]}]}`, false},

		// Files that a setting asks for, lists with options
		{"file wanted by a list with options", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"list","options":["a","b"],"default":["b"]}],"files":[{"name":"m","url":"https://a.example/m","sha256":"` + hex64 + `","size":1,"when":{"key":"l","values":["a","b"]}}]}`, true},
		{"file wanted by a switch", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"s","label":"S","kind":"bool"}],"files":[{"name":"m","url":"https://a.example/m","sha256":"` + hex64 + `","size":1,"when":{"key":"s","values":["true"]}}]}`, true},
		{"file wanted by a value that is no option", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"list","options":["a","b"],"default":["b"]}],"files":[{"name":"m","url":"https://a.example/m","sha256":"` + hex64 + `","size":1,"when":{"key":"l","values":["c"]}}]}`, false},
		{"file wanted by no value", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"list","options":["a","b"],"default":["b"]}],"files":[{"name":"m","url":"https://a.example/m","sha256":"` + hex64 + `","size":1,"when":{"key":"l","values":[]}}]}`, false},
		{"file wanted by a text", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"t","label":"T","kind":"text"}],"files":[{"name":"m","url":"https://a.example/m","sha256":"` + hex64 + `","size":1,"when":{"key":"t","values":["a"]}}]}`, false},
		{"file wanted by a setting that is not there", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"list","options":["a","b"],"default":["b"]}],"files":[{"name":"m","url":"https://a.example/m","sha256":"` + hex64 + `","size":1,"when":{"key":"x","values":["a"]}}]}`, false},
		{"list default past its options", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"list","options":["a","b"],"default":["c"]}]}`, false},
		{"list option with a comma", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"list","options":["a,b","b"],"default":["b"]}]}`, false},
		{"options of a text", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"settings":[{"key":"l","label":"L","kind":"text","options":["a","b"]}]}`, false},

		// Actions & UI
		{"action help reserved", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"help","about":"h"}]}`, false},
		{"place arg needs changes", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"c","about":"a","args":[{"name":"p","kind":"place"}]}]}`, false},
		{"required after optional arg", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"c","about":"a","args":[{"name":"a","kind":"text","optional":true},{"name":"b","kind":"text"}]}]}`, false},
		{"button missing action", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"ui":[{"place":"composer","id":"b","label":"B"}]}`, false},
		{"button bad icon", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"ui":[{"place":"panel","id":"p","label":"P","icon":"nope"}]}`, false},
		{"panel with action", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"go","about":"g"}],"ui":[{"place":"panel","id":"p","label":"P","action":"go"}]}`, false},

		// Hooks, MCP, connections
		{"hook of tools there may be", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"mcp__a__b|Bash|*","command":"echo 1"},{"event":"PreToolUse","matcher":"plugin__.*","command":"echo 1"}]}`, true},
		{"hook of a tool that is none", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"shell|shel","command":"echo 1"}]}`, false},
		{"hook that matches no tool", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"x.*","command":"echo 1"}]}`, false},
		{"hook empty matcher alt", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"shell|","command":"echo 1"}]}`, false},
		{"hook bad if condition", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","if":"not valid","command":"echo 1"}]}`, false},
		{"hook if without spaces", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","if":"tool==\"shell\"","command":"echo 1"}]}`, false},
		{"hook matcher that is no regular expression", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"**","command":"echo 1"}]}`, false},
		{"hook secret in cmd", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"SessionStart","command":"echo ${secret.k}"}]}`, false},
		{"mcp secret in env", `{"api":2,"name":"demo","version":"1.0.0","settings":[{"key":"k","label":"K","kind":"secret"}],"mcp":[{"name":"s","command":"c","env":{"KEY":"${secret.k}"}}]}`, false},
		{"mcp arg control char", "{\"api\":2,\"name\":\"demo\",\"version\":\"1.0.0\",\"mcp\":[{\"name\":\"s\",\"command\":\"c\",\"args\":[\"a\\nb\"]}]}", false},
		{"auth scope control char", "{\"api\":2,\"name\":\"demo\",\"version\":\"1.0.0\",\"code\":{\"js\":\"main.js\"},\"permissions\":[\"net:a.example\"],\"auth\":{\"authorize\":\"https://a.example/a\",\"token\":\"https://a.example/t\",\"client_id\":\"id\",\"scopes\":[\"read\\u0001write\"]}}", false},
		{"mcp header unknown secret", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","url":"https://a.example","headers":{"X-K":"${secret.nope}"}}]}`, false},
		{"connection digit name", `{"api":2,"name":"1app","version":"1.0.0","connections":[{"id":"a","title":"A","command":"c"}]}`, false},
		{"connection credential env", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","title":"A","command":"c","env":{"OPENAI_API_KEY":"x"}}]}`, false},
		{"web search of a SearxNG", `{"api":2,"agenticc":"0.9.9","name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"web_search":"searxng","permissions":["net:s.example"],"tools":[{"name":"search"}]}`, true},
		{"web search without its tool", `{"api":2,"agenticc":"0.9.9","name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"web_search":"searxng","permissions":["net:s.example"]}`, false},
		// The contract of agenticc 0.9.7
		{"valid new fields", `{"api":2,"agenticc":"0.9.7","name":"app","version":"1.0.0","mcp":[{"name":"s","command":"${plugin}/bin/s","env":{"A":"b"},"pass_env":["DISPLAY"],"platforms":["linux"]}],"connections":[{"id":"a","title":"A","command":"c","pass_env":["LANG"],"platforms":["darwin","linux"]}],"settings":[{"key":"n","label":"N","kind":"number","min":0.5,"max":2,"default":1}]}`, true},
		{"agenticc of two numbers", `{"api":2,"agenticc":"0.9","name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"the program's own name", `{"api":2,"name":"demo","title":"Agenticc","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"connection with the old name", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","name":"A","command":"c"}]}`, false},
		{"speech with languages", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"permissions":["microphone"],"speech":{"languages":["en"]}}`, false},
		{"tool without an object", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"tools":[{"name":"t","parameters":{"properties":{}}}]}`, false},
		{"tool with a wrong schema", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"tools":[{"name":"t","parameters":{"type":"object","properties":{"a":{"type":"text"}}}}]}`, false},
		{"unknown placeholder", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"c","args":["${home}/a"]}]}`, false},
		{"plugin folder in a connection", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","title":"A","command":"${plugin}/bin/a"}]}`, false},
		{"variable in env and pass_env", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"c","env":{"Display":":0"},"pass_env":["DISPLAY"]}]}`, false},
		{"connection sets HOME", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","title":"A","command":"c","env":{"home":"/"}}]}`, false},
		{"connection passes TMPDIR", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","title":"A","command":"c","pass_env":["TMPDIR"]}]}`, false},
		{"pass_env of an address", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","url":"https://a.example","pass_env":["A"]}]}`, false},
		{"unknown platform", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"c","platforms":["macos"]}]}`, false},
		{"half a bound of an integer", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"n","label":"N","kind":"integer","min":0.5}]}`, false},
		{"number default past max", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"n","label":"N","kind":"number","max":1,"default":1.5}]}`, false},
		{"invisible in a command", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"c\u200b"}]}`, false},
		{"the program's own name with what nobody sees", `{"api":2,"name":"demo","title":"agent\u200bicc\ufe0f","version":"1.0.0","code":{"js":"main.js"}}`, false},
		{"another name with what nobody sees", `{"api":2,"name":"demo","title":"agent\u200bicc notes","version":"1.0.0","code":{"js":"main.js"}}`, true},
		{"sign-in with more parameters", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["net:a.example"],"auth":{"authorize":"https://a.example/a","token":"https://a.example/t","client_id":"id","params":{"audience":"api"},"code":"https://a.example","check":"https://a.example/me"}}`, true},
		{"sign-in with a parameter of agenticc", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["net:a.example"],"auth":{"authorize":"https://a.example/a","token":"https://a.example/t","client_id":"id","params":{"state":"x"}}}`, false},
		{"parameters beside device", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["net:a.example"],"auth":{"device":"https://a.example/d","token":"https://a.example/t","client_id":"id","params":{"audience":"api"}}}`, false},
		{"connection npm_config_userconfig", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","title":"A","command":"c","pass_env":["npm_config_userconfig"]}]}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := parseManifest([]byte(tc.raw))
			if got := len(errs) == 0; got != tc.want {
				t.Fatalf("valid=%v, want %v (errs=%v)", got, tc.want, errs)
			}
		})
	}
}

func TestCheckDirImagesAndArchive(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`)
	mustWrite(t, filepath.Join(dir, "main.js"), `on("start", () => {});`)
	mustWrite(t, filepath.Join(dir, "icon.png"), "not a png")
	mustWrite(t, filepath.Join(dir, "extra.txt"), "not allowed")

	probs := checkDir(dir)
	if len(probs) < 2 {
		t.Fatalf("expected problems for bad icon and disallowed file, got %v", probs)
	}
	// What is only for the store is not packed, so the script may not be there.
	if err := os.Mkdir(filepath.Join(dir, "screenshots"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "screenshots/main.js"), "")
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"screenshots/main.js"}}`)
	if probs := strings.Join(checkDir(dir), "\n"); !strings.Contains(probs, "code.js: screenshots/main.js is not packed") {
		t.Errorf("a script that is only for the store: %s", probs)
	}
}

func TestAnIconHasNoColourBehindItsRoundedTile(t *testing.T) {
	draw := func(tile, behind color.Color) image.Image {
		icon := image.NewNRGBA(image.Rect(0, 0, iconSide, iconSide))
		for i := range iconSide * iconSide {
			x, y := i%iconSide, i/iconSide
			if (x < 9 || x > iconSide-10) && (y < 9 || y > iconSide-10) {
				icon.Set(x, y, behind)
			} else {
				icon.Set(x, y, tile)
			}
		}
		return icon
	}
	red, black := color.NRGBA{R: 200, A: 255}, color.NRGBA{A: 255}
	if !filledCorners(draw(red, black)) || filledCorners(draw(red, color.NRGBA{})) || filledCorners(draw(red, red)) {
		t.Error("only a tile on a colour is refused")
	}
}

func TestCheckDirNamesTheFault(t *testing.T) {
	icon, err := os.ReadFile("../../templates/script/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	const agent = "---\nname: helper\ndescription: Helps.\n---\nHelp."
	for _, tc := range []struct{ name, file, text, want string }{
		{"good", "main.js", `on("start", () => {});`, ""},
		{"other folder", "plugin.json", `{"api":2,"name":"other","version":"1.0.0","code":{"js":"main.js"}}`, "must be the folder's name"},
		{"empty store.json", "store.json", `{}`, "store.json: author: is missing"},
		{"export", "main.js", "\nexport const a = 1;", "main.js: syntax error: line 2: Unexpected token 'export'"},
		{"await outside a function", "main.js", "const a = await 1;", "syntax error"},
		{"return outside a function", "main.js", "return;", "syntax error"},
		{"file of an MCP server that is not there", "plugin.json", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","command":"sh","args":["${plugin}/bin/none"]}]}`, "plugin.json: mcp[0].args[0]: the plugin has no file bin/none"},
		{"file of a hook that is not there", "plugin.json", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"SessionStart","command":"\"${plugin}\"/bin/none"}]}`, "plugin.json: hooks[0].command: the plugin has no file bin/none"},
		{"script without agenticc", "plugin.json", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, `plugin.json: agenticc: write "0.9.7" or later: an older agenticc runs a plugin with a script wrongly`},
		{"connection of an old agenticc", "plugin.json", `{"api":2,"agenticc":"0.8.12","name":"demo","version":"1.0.0","connections":[{"id":"a","title":"A","command":"a"}]}`, "a plugin with connections wrongly"},
		{"list with options in an old agenticc", "plugin.json", `{"api":2,"agenticc":"0.9.7","name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"l","label":"L","kind":"list","options":["a"]}]}`, `write "0.9.9" or later: an older agenticc does not know options of a list (settings[0])`},
		{"later agenticc", "plugin.json", `{"api":2,"agenticc":"0.10.0","name":"demo","version":"1.0.0","code":{"js":"main.js"}}`, ""},
		{"skill without a header", "skills/write/SKILL.md", "Write.", "skills/write/SKILL.md: must begin with a header"},
		{"agent of another name", "agents/helper.md", strings.Replace(agent, "helper", "other", 1), "must be the file's name"},
		{"author that turns the text round", "store.json", `{"category":"Examples","author":"A\u202e","changes":"First version."}`, "store.json: author: must have no control characters"},
		{"category of two lines", "store.json", `{"category":"Exam\nples","author":"A","changes":"First\nversion."}`, "store.json: category: must have no control characters"},
		{"title too long for the list", "plugin.json", `{"api":2,"name":"demo","version":"1.0.0","title":"` + strings.Repeat("Ж", 70) + `","code":{"js":"main.js"}}`, "plugin.json: title: the store takes up to 120 bytes"},
		{"homepage too long for the list", "plugin.json", `{"api":2,"name":"demo","version":"1.0.0","homepage":"https://a.example/` + strings.Repeat("a", 500) + `","code":{"js":"main.js"}}`, "plugin.json: homepage: the store takes up to 512 bytes"},
		{"platform named twice", "store.json", `{"category":"Examples","author":"A","changes":"First version.","platforms":["linux","linux"]}`, "is there twice"},
		{"folders that differ in case", "Skills/other.md", "x", "only in case"},
		{"agent with a comment", "agents/helper.md", strings.Replace(agent, "---\nHelp", "# why: so\ntools: [inspect, \"edit\"]\nmax_turns: 5\neffort: of-tomorrow\n---\nHelp", 1), ""},
		{"agent with a comment after a number", "agents/helper.md", strings.Replace(agent, "---\nHelp", "max_turns: 5 # few\n---\nHelp", 1), "max_turns must be a whole number"},
		{"agent with a quote in quotes", "agents/helper.md", strings.Replace(agent, "helper", "'''helper'''", 1), `name "'helper'" must be`},
		{"agent with too many tools", "agents/helper.md", strings.Replace(agent, "---\nHelp", "tools: [a"+strings.Repeat(", a", 128)+"]\n---\nHelp", 1), "tools must be a list"},
		{"agent with too long a tool", "agents/helper.md", strings.Replace(agent, "---\nHelp", "tools: ["+strings.Repeat("a", 257)+"]\n---\nHelp", 1), "tools must be a list"},
		{"skill with a zero byte", "skills/write/SKILL.md", "---\nname: write\n---\n\x00", "UTF-8"},
		{"agent with turns below 0", "agents/helper.md", strings.Replace(agent, "---\nHelp", "max_turns: -5\n---\nHelp", 1), "max_turns must be"},
		{"agent with a tool in no list", "agents/helper.md", strings.Replace(agent, "---\nHelp", "tools: inspect\n---\nHelp", 1), "tools must be a list"},
		{"agent with a header that is not closed", "agents/helper.md", strings.Replace(agent, "---\nHelp", "---extra\nHelp", 1), "must begin with a header"},
		{"agent with a zero byte", "agents/helper.md", agent + "\x00", "UTF-8"},
		{"agent with an unknown key", "agents/helper.md", strings.Replace(agent, "---\nHelp", "memory: true\n---\nHelp", 1), "memory is not one of"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := exec.LookPath("node"); err != nil && strings.Contains(tc.want, "syntax") {
				t.Skip("needs node")
			}
			dir := filepath.Join(t.TempDir(), "demo")
			if tc.want == "only in case" {
				// A disk that does not tell case apart makes one folder of the two.
				probe := t.TempDir()
				mustWrite(t, filepath.Join(probe, "a"), "")
				if _, err := os.Stat(filepath.Join(probe, "A")); err == nil {
					t.Skip("the disk does not tell case apart")
				}
			}
			for file, text := range map[string]string{
				"plugin.json":           `{"api":2,"agenticc":"0.9.7","name":"demo","version":"1.0.0","code":{"js":"main.js"},"skills":["write"],"agents":["helper"]}`,
				"store.json":            `{"category":"Examples","author":"A","changes":"First version."}`,
				"icon.png":              string(icon),
				"main.js":               "",
				"skills/write/SKILL.md": "---\nname: write\n---\nWrite.",
				"agents/helper.md":      agent,
				tc.file:                 tc.text,
			} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, file)), 0o755); err != nil {
					t.Fatal(err)
				}
				mustWrite(t, filepath.Join(dir, file), text)
			}
			probs := strings.Join(checkDir(dir), "\n")
			if tc.want == "" && probs != "" || !strings.Contains(probs, tc.want) {
				t.Fatalf("got %q, want %q", probs, tc.want)
			}
		})
	}
}

var docBlock = regexp.MustCompile("(?ms)^```(json|markdown)\n(.*?)^```$")

// The manifests, skills and agents shown in docs/ pass the checks themselves.
func TestDocExamples(t *testing.T) {
	pages, err := filepath.Glob("../../docs/*.md")
	if err != nil || len(pages) == 0 {
		t.Fatalf("no pages: %v", err)
	}
	for _, page := range pages {
		raw, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, found := range docBlock.FindAllStringSubmatch(string(raw), -1) {
			var probs []string
			if found[1] == "markdown" {
				fields, bad := header(found[2])
				if probs = append(bad, skillHeader(found[2])...); fields["permission_mode"] != "" {
					probs = agentHeader(found[2], fields["name"])
				}
			} else if strings.Contains(found[2], `"api"`) {
				_, probs = parseManifest([]byte(found[2]))
			}
			if len(probs) > 0 {
				t.Errorf("%s: %v\n%s", page, probs, found[2])
			}
		}
	}
}

func TestTryRunsAScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	out, err := exec.Command(node, "../try.mjs", "../../templates/script", `{"event":"click","panel":"main","id":"refresh","values":{}}`).Output()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var action struct{ Do, URL string }
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &action, json.MatchCaseInsensitiveNames(true)); err != nil || action.Do != "http" || action.URL != "https://api.example.com/status" {
		t.Fatalf("%v: %s", err, out)
	}
}

// What agenticc refuses, the trial run refuses too, in the same words.
func TestTryRefusesWhatAgenticcRefuses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	for script, want := range map[string]string{
		`on("open", () => emit({do: "panel", id: "p", body: []}))`:                                                                                            `body: there is no such field in "panel", which has: id, title, elements`,
		`on("open", () => emit({do: "panel", id: "p", elements: [{kind: "progress", done: 1}]}))`:                                                             `elements[0].done: there is no such field in "progress", which has: label, share`,
		`on("open", () => emit({do: "diff.threads", view: "chat", threads: []}))`:                                                                             `diff.threads: there is no such action`,
		`on("open", () => emit({do: "http", url: "https://a.example/"}))`:                                                                                     `no permission for a.example`,
		`on("open", async () => { await null; throw new Error("late"); })`:                                                                                    `late`,
		`on("open", () => { for (let i = 0; i < 101; i++) emit({do: "progress"}); })`:                                                                         `more than 100 actions`,
		`on("open", () => emit({do: "changes.threads", view: "chat", base: "main"}))`:                                                                         `base: is for the view branch`,
		`on("open", () => { emit({do: "progress"}); emit({do: "nope"}); })`:                                                                                   `nothing of this answer is shown or sent: progress, nope`,
		`on("open", () => emit({do: "changes.threads", view: "branch", base: 123}))`:                                                                          `base: must be a text`,
		`on("open", () => emit({do: "http", url: "https://a.example/", body: 123}))`:                                                                          `body: must be a text`,
		`on("open", () => emit({do: "changes.threads", view: "chat", threads: [{id: "a", state: "open", notes: [{text: 1}]}]}))`:                              `threads[0].notes[0].text: must be a text`,
		`on("open", () => emit({do: "panel", id: "p", elements: [{kind: "table", columns: ["Day"], rows: [[1]]}]}))`:                                          `elements[0].rows: must hold texts`,
		`on("open", () => emit({do: "panel", id: "p", elements: [{kind: "toggle", id: "t", value: true}, {kind: "field", id: "f", lines: 2, value: null}]}))`: ``,
		`on("open", () => { console.error("a"); emit({do: "progress", share: 0.5, text: "Half"}) })`:                                                          ``,
	} {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["changes"],"ui":[{"place":"panel","id":"p","label":"P"}]}`)
		mustWrite(t, filepath.Join(dir, "main.js"), script)
		out, err := exec.Command(node, "../try.mjs", dir, `{"event":"open","panel":"p"}`).CombinedOutput()
		if (err == nil) != (want == "") || !strings.Contains(string(out), want) {
			t.Errorf("%s: %v\n%s", script, err, out)
		}
	}
}

// node:vm lets a script out of its world; what it finds there is a process without rights.
func TestTryKeepsAScriptFromTheComputer(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	t.Setenv("TRY_TEST_KEY", "sekret")
	dir, other := t.TempDir(), filepath.Join(t.TempDir(), "other.txt")
	mustWrite(t, other, "sekret")
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`)
	for _, way := range []string{`p.env.TRY_TEST_KEY`, `p.getBuiltinModule("fs").readFileSync(` + strconv.Quote(other) + `, "utf8")`, `p.getBuiltinModule("child_process").execFileSync("echo", ["sekret"]).toString()`} {
		mustWrite(t, filepath.Join(dir, "main.js"), `const p = on.constructor("return process")();
on("open", () => { let got; try { got = `+way+` } catch (e) { got = e.code } emit({do: "done", text: "got " + got}) })`)
		out, err := exec.Command(node, "../try.mjs", dir, `{"event":"open"}`).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "got ") || strings.Contains(string(out), "sekret") {
			t.Errorf("%s: %v\n%s", way, err, out)
		}
	}
}

// A message and a login come only after a person's click or command, once.
func TestTryKnowsWhoBeganTheWork(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["chat.send","kv"]}`)
	mustWrite(t, filepath.Join(dir, "main.js"), `on(e => emit({do: "chat.send", text: e.event}))`)
	for _, tc := range []struct {
		events []string
		want   string
	}{
		{[]string{`{"event":"open"}`}, "comes only after a click or a command"},
		{[]string{`{"event":"click"}`, `{"event":"open"}`, `{"event":"store.value"}`}, "comes only after a click or a command"},
		{[]string{`{"event":"click"}`, `{"event":"http.done"}`}, "only one for a click or a command"},
		{[]string{`{"event":"click"}`, `{"event":"command"}`}, ""},
		{[]string{`{"event":"store.value"}`}, ""},
	} {
		out, err := exec.Command(node, append([]string{"../try.mjs", dir}, tc.events...)...).CombinedOutput()
		if (err == nil) != (tc.want == "") || !strings.Contains(string(out), tc.want) {
			t.Errorf("%s: %v\n%s", tc.events, err, out)
		}
	}
}

// An error in done drops what agenticc held back until then, and nothing after done counts.
func TestTryDropsWhatAnErrorDrops(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["kv","changes","notify"],"ui":[{"place":"panel","id":"p","label":"P"}]}`)
	const set, threads = `{"do":"store.set","values":{"a":1}}`, `{"do":"changes.threads","view":"chat"}`
	for done, want := range map[string]string{
		`{"do":"done","error":"no"}`: set + "\n" + threads,
		`{"do":"done"}`:              set + "\n" + `{"do":"panel","id":"p"}` + "\n" + set + "\n" + threads,
	} {
		mustWrite(t, filepath.Join(dir, "main.js"), `on("open", () => [`+set+`, {do: "panel", id: "p"}, `+set+`, `+threads+`, `+done+`, {do: "notify", text: "late"}].forEach(a => emit(a)))`)
		out, err := exec.Command(node, "../try.mjs", dir, `{"event":"open","panel":"p"}`).Output()
		if err != nil || strings.TrimSpace(string(out)) != want+"\n"+done {
			t.Errorf("%s: %v\n%s", done, err, out)
		}
	}
}

// A secret goes where agenticc puts it, and Uint8Array.fromBase64 is there in any Node.js.
func TestTryKnowsSecretsAndBase64(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"permissions":["http","net:a.example"],"settings":[{"key":"tok","label":"T","kind":"secret"}]}`)
	for action, want := range map[string]string{
		`{url: "https://a.example/", headers: {A: "${secret.tok}"}, body: "${secret.tok}", body_secrets: ["tok"]}`: ``,
		`{url: "https://a.example/", body: "see ${secret.login} and ${secret.other}"}`:                             ``,
		`{url: "https://a.example/", body: "${secret.tok} ${secret.tok}", body_secrets: ["tok"]}`:                  `has to stand once`,
		`{url: "https://a.example/${secret.tok}"}`:                                                                 `url: a secret goes into a header or the body`,
		`{url: "https://a.example/", body: "${secret.login}", body_secrets: ["login"]}`:                            `body_secrets: the login goes into a header`,
		`{url: "https://b.example/", headers: {A: "${secret.tok}"}}`:                                               `there is none for b.example`,
		`{url: "http://a.example/", body: "${secret.tok}", body_secrets: ["tok"]}`:                                 `only over https`,
		`{url: "https://a.example/", body: "${secret.other}", body_secrets: ["other"]}`:                            `names no setting of kind secret`,
		`{url: "https://a.example/", headers: {A: "${secret.login}"}}`:                                             `needs auth`,
		`{url: "https://a.example/", headers: {A: 1}}`:                                                             `headers.A: must be a text`,
		`{url: "https://a.example/", body: "", body_base64: "YQ=="}`:                                               `body_base64: is in place of body`,
		`{url: "https://a.example/" + Uint8Array.fromBase64("a")}`:                                                 `SyntaxError`,
		`{url: "https://a.example/" + Uint8Array.fromBase64("YQ=")}`:                                               `SyntaxError`,
		`{url: "https://a.example/" + Uint8Array.fromBase64("", {alphabet: "x"})}`:                                 `TypeError`,
		`{url: "https://b.example/" + Uint8Array.fromBase64("iVBO").toBase64()}`:                                   ``,
	} {
		mustWrite(t, filepath.Join(dir, "main.js"), `on("open", () => emit({do: "http", ...`+action+`}))`)
		out, err := exec.Command(node, "../try.mjs", dir, `{"event":"open","panel":"p"}`).CombinedOutput()
		if (err == nil) != (want == "") || !strings.Contains(string(out), want) {
			t.Errorf("%s: %v\n%s", action, err, out)
		}
	}
}

// A promise that is rejected in a later event ends nothing.
func TestTryTellsOfALateRejection(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "plugin.json"), `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"}}`)
	mustWrite(t, filepath.Join(dir, "main.js"), `let fail; on("open", () => new Promise((_, no) => { fail = no; })); on("click", () => { fail(new Error("late")); emit({do: "done"}); });`)
	out, err := exec.Command(node, "../try.mjs", dir, `{"event":"open"}`, `{"event":"click"}`).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "lost: ") || !strings.Contains(string(out), `{"do":"done"}`) {
		t.Errorf("%v\n%s", err, out)
	}
}

// A review too long for one chat.send goes in parts. The texts grow in the script, for no
// argument of a program may be that long.
func TestAReviewGoesInParts(t *testing.T) {
	if !inThisStore("local-review") {
		t.Skip("another store")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	dir := t.TempDir()
	for _, file := range []string{"plugin.json", "main.js"} {
		raw, err := os.ReadFile("../../plugins/local-review/" + file)
		if err != nil {
			t.Fatal(err)
		}
		if file == "main.js" {
			raw = append([]byte(`on("store.value", e => { for (const key in e.values) if (key.endsWith("/text")) e.values[key] = "x".repeat(60000); });`), raw...)
		}
		mustWrite(t, filepath.Join(dir, file), string(raw))
	}
	const note = `{"state":"open","at":"2026-01-01T00:00:00Z","view":"chat","place":{"file":"a.go","side":"new","start":1,"end":1,"lines":["a"]}}`
	out, err := exec.Command(node, "../try.mjs", dir, `{"event":"store.value","workspace":"w","chat":"c","with":{"then":"submit"},"values":{"w/c/a":`+note+`,"w/c/a/text":"","w/c/b":`+note+`,"w/c/b/text":""}}`).CombinedOutput()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(lines[0]) > 256<<10 || strings.Count(lines[1], `"sent"`) != 1 || lines[len(lines)-1] != `{"do":"done","text":"1 comment handed to the chat; 1 more did not fit into one message, so submit again"}` {
		t.Errorf("%v\n%.300s\n%s", err, out, lines[len(lines)-1])
	}
}

// The patterns of the schema refuse each character that the check calls invisible.
func TestTheSchemaKnowsWhatCannotBeSeen(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	var hidden, skipped, unread []rune // skipped: not read in a title; unread: refused in any
	for r := range rune(0x110000) {
		if invisible(r) {
			hidden = append(hidden, r)
		}
		if unicode.In(r, unicode.Cf, unicode.Variation_Selector) {
			skipped = append(skipped, r)
		}
		if reorders(r) {
			unread = append(unread, r)
		}
	}
	list := func(runes []rune) string {
		raw, err := json.Marshal(runes)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	raw, err := json.Marshal(hidden)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "-e", `
const fs = require("fs"), hidden = new Set(JSON.parse(fs.readFileSync(0)));
const {$defs: defs, properties} = JSON.parse(fs.readFileSync("../../schema/plugin.schema.json"));
const made = new Map(), matches = (p, text) => (made.has(p) || made.set(p, new RegExp(p, "u")), made.get(p).test(text));
const fits = (s, text) => (!s.$ref || fits(defs[s.$ref.split("/").pop()], text)) && (!s.pattern || matches(s.pattern, text)) &&
  (!s.not || !fits(s.not, text)) && (s.allOf ?? []).every(part => fits(part, text));
const skipped = new Set(JSON.parse(process.argv[1])), unread = new Set(JSON.parse(process.argv[2]));
for (let c = 0; c < 0x110000; c++) {
  const at = String.fromCodePoint(c);
  if (fits(properties.title, "agent" + at + "icc") === (skipped.has(c) || unread.has(c))) console.log("title", c.toString(16));
  if (hidden.has(c) && fits(properties.auth.properties.scopes.items, "repo" + at)) console.log("scopes", c.toString(16));
}
if (fits(properties.title, " \ufeffAGENTicc\u200b ") || !fits(properties.title, "agent icc")) console.log("title with spaces");
if (!fits(properties.auth.properties.scopes.items, "repo:read") || fits(properties.auth.properties.scopes.items, "a b")) console.log("scopes of words");
for (const [name, before] of [["exactLine", "a"], ["plainArg", "a"], ["relPath", "a"], ["httpsUrl", "https://a.example/"]]) {
  const pattern = new RegExp(defs[name].pattern, "u");
  if (!pattern.test(before + "b")) console.log(name, "takes nothing");
  for (let c = 0; c < 0x110000; c++) {
    const taken = pattern.test(before + String.fromCodePoint(c) + "b");
    if (taken && hidden.has(c) || !taken && !hidden.has(c) && ["exactLine", "plainArg"].includes(name)) console.log(name, c.toString(16), taken);
  }
}`, list(skipped), list(unread))
	cmd.Stdin = strings.NewReader(string(raw))
	if out, err := cmd.CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("%v\n%.1000s", err, out)
	}
}

// What went wrong in the scripts of this store.
func TestPluginsOfTheStoreGoOn(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	const repo = `"repo":{"host":"github.com","path":"a/b","branch":"x"}`
	const updated = `{"event":"changes.updated","view":"branch","files":[],"threads":[],` + repo + `}`
	answer := func(step, body string) string {
		return `{"event":"http.done","status":200,"headers":{},"body":` + strconv.Quote(body) + `,"with":{"kept":1,"id":"q","repo":"a/b","number":1,"base":"main","page":1,"step":"` + step + `"},` + repo + `}`
	}
	const unreadable = `{"do":"done","error":"GitHub sent an unreadable answer; try again later"}`
	note := func(file string) string {
		return `{"state":"open","at":"2026-01-01T00:00:00Z","view":"chat","place":{"file":"` + file + `","side":"new","start":1,"end":1,"lines":["x"]}}`
	}
	long := strings.Repeat("Ж", 33<<10)
	for _, tc := range []struct {
		plugin, last string
		events       []string
	}{
		{"weather", `{"do":"done","error":"open-meteo.com gave an unreadable answer"}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"{\"error\":true}","with":{"step":"forecast","city":"Berlin","action":"show"}}`}},
		{"weather", `{"do":"done","error":"open-meteo.com knows no city Berlin"}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"null","with":{"step":"place","city":"Berlin","action":"show"}}`}},
		{"weather", `{"do":"done","error":"open-meteo.com gave an unreadable answer"}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"{\"results\":[null]}","with":{"step":"place","city":"Berlin","action":"show"}}`}},
		{"weather", `{"do":"done","error":"open-meteo.com gave an unreadable answer"}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"{\"current\":{\"temperature_2m\":\"bad\"},\"daily\":{\"time\":[],\"temperature_2m_min\":[],\"temperature_2m_max\":[],\"precipitation_probability_max\":[]}}","with":{"step":"forecast","city":"Berlin","action":"show"}}`}},
		{"weather", `{"do":"done","error":"open-meteo.com gave an unreadable answer"}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"{\"current\":{\"temperature_2m\":5},\"daily\":{\"time\":[123],\"temperature_2m_min\":[5],\"temperature_2m_max\":[9],\"precipitation_probability_max\":[0]}}","with":{"step":"forecast","city":"Berlin","action":"show"}}`}},
		{"weather", `{"do":"http","url":"https://api.open-meteo.com/v1/forecast?forecast_days=3&timezone=auto&current=temperature_2m&daily=temperature_2m_min,temperature_2m_max,precipitation_probability_max&latitude=52.5&longitude=13.4","with":{"step":"forecast","city":"Berlin","action":"show"}}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"{\"results\":[{\"name\":123,\"latitude\":52.5,\"longitude\":13.4}]}","with":{"step":"place","city":"Berlin","action":"show"}}`}},
		{"github-review", unreadable, []string{answer("fork", `{"fork":true,"parent":{}}`)}},
		{"github-review", unreadable, []string{answer("pulls", `[{"number":1,"base":{"ref":123}}]`)}},
		{"github-review", unreadable, []string{answer("comments", `[{"id":1,"path":"a.go","line":1,"diff_hunk":123}]`)}},
		{"github-review", unreadable, []string{answer("comments", `[{"id":1,"path":"a.go","line":"1","diff_hunk":"@@\n+a"}]`)}},
		{"github-review", unreadable, []string{answer("comments", `[{"id":1,"path":"a.go","body":123,"subject_type":"file"}]`)}},
		{"github-review", unreadable, []string{answer("comments", `[{"id":1,"path":"a.go","user":{"login":5},"subject_type":"file"}]`)}},
		{"github-review", `{"do":"done","error":"GitHub sent an unreadable answer; try again later"}`, []string{answer("fork", `[]`)}},
		{"github-review", `{"do":"done","error":"GitHub sent an unreadable answer; try again later"}`, []string{answer("pulls", `[null]`)}},
		// A comment on a whole file is never in changes.updated, so its absence says nothing.
		{"github-review", `{"do":"done","text":"1 comment of pull request 1"}`, []string{updated,
			answer("pulls", `[{"number":1,"base":{"ref":"main"}}]`), answer("comments", `[{"id":5,"path":"a.go","subject_type":"file"}]`), updated}},
		// Threads that agenticc forgot are read again.
		{"github-review", `{"do":"store.get","keys":["w5f1c2a9b3d8e4f01/pull"],"with":{"quiet":true}}`, []string{updated,
			answer("pulls", `[{"number":1,"base":{"ref":"main"}}]`), answer("comments", `[{"id":5,"path":"a.go","line":1,"side":"RIGHT","diff_hunk":"@@\n+a"}]`), updated}},
		{"github-review", `{"do":"store.get","keys":["w5f1c2a9b3d8e4f01/pull"],"with":{"quiet":true}}`, []string{updated,
			`{"event":"http.done","error":"offline","with":{"quiet":true,"kept":1,"id":"q","repo":"a/b","step":"pulls"},` + repo + `}`, updated}},
		// GitHub is not asked at each change for what it refuses, but again after another token.
		{"github-review", `{"do":"done"}`, []string{updated,
			`{"event":"http.done","status":401,"headers":{},"body":"{}","with":{"quiet":true,"kept":1,"id":"q","repo":"a/b","step":"pulls"},` + repo + `}`, updated}},
		{"github-review", `{"do":"store.get","keys":["w5f1c2a9b3d8e4f01/pull"],"with":{"quiet":true}}`, []string{updated, `{"event":"settings","changed":["token"]}`, updated}},
		{"github-review", `{"do":"done","error":"GitHub sent an unreadable answer; try again later"}`, []string{
			`{"event":"http.done","status":200,"headers":{},"body":"null","with":{"id":"q","repo":"a/b","step":"pulls"},` + repo + `}`}},
		{"local-review", `{"do":"done","error":"a comment holds up to 64 KiB of text; shorten it"}`, []string{
			`{"event":"command","action":"comment","args":{"place":{"file":"a.go","side":"new","start":1,"end":1,"lines":["a"]},"text":"` + long + `"}}`}},
		// Two comments of one moment keep their order, whatever that of the store.
		{"local-review", `{"do":"done","text":"a a.go:1\n    x\nA\n\nb a.go:1\n    x\nB"}`, []string{
			`{"event":"store.value","workspace":"w","chat":"c","with":{"then":"list"},"values":{"w/c/b":` + note("a.go") + `,"w/c/b/text":"B","w/c/a":` + note("a.go") + `,"w/c/a/text":"A"}}`}},
		{"local-review", `{"do":"done","error":"comment a is too long for one message; shorten or delete it"}`, []string{
			`{"event":"store.value","workspace":"w","chat":"c","with":{"then":"submit"},"values":{"w/c/a":` + note(strings.Repeat("a/", 14000)+"a.go") + `,"w/c/a/text":"` + strings.Repeat("x", 60000) + `"}}`}},
		{"local-review", `{"do":"done","error":"a comment holds up to 64 KiB of text; shorten it"}`, []string{
			`{"event":"command","action":"edit","args":{"id":"a","text":"` + long + `"}}`}},
	} {
		if !inThisStore(tc.plugin) {
			continue
		}
		out, err := exec.Command(node, append([]string{"../try.mjs", "../../plugins/" + tc.plugin}, tc.events...)...).Output()
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if err != nil || lines[len(lines)-1] != tc.last || tc.plugin == "local-review" && len(lines) != 1 {
			t.Errorf("%s: %v\n%.500s\nwant %s", tc.plugin, err, out, tc.last)
		}
	}
}

func TestRepoPluginsAndTemplates(t *testing.T) {
	for _, pattern := range []string{"../../plugins/*", "../../templates/*"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, dir := range matches {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				if probs := checkDir(dir); len(probs) > 0 {
					t.Errorf("%s: %v", dir, probs)
				}
			}
		}
	}
}

// inThisStore is false in a store begun from a copy of this repository without its plugins.
func inThisStore(plugin string) bool {
	_, err := os.Stat("../../plugins/" + plugin)
	return err == nil
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
