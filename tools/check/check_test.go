package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
		{"valid speech", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"permissions":["microphone"],"speech":{"languages":["en","pt-BR"]},"ui":[{"place":"composer","id":"mic","label":"Mic","action":"speech.toggle"}]}`, true},
		{"valid mcp url with secret", `{"api":2,"name":"demo","version":"1.0.0","settings":[{"key":"k","label":"K","kind":"secret"}],"mcp":[{"name":"s","url":"http://127.0.0.1:8080/mcp","type":"sse","headers":{"X-Key":"${secret.k}"}}]}`, true},
		{"valid hook with matcher and if", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"shell|read_file","if":"tool == \"shell\" && args.command contains \"rm\"","command":"echo 1"}]}`, true},
		{"valid visible_when", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"settings":[{"key":"mode","label":"Mode","kind":"choice","options":["a","b"],"default":"a"},{"key":"sub","label":"Sub","kind":"text","visible_when":{"key":"mode","values":["b"]}}]}`, true},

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
		{"speech without microphone", `{"api":2,"name":"demo","version":"1.0.0","code":{"wasm":"p.wasm"},"speech":{"languages":["en"]}}`, false},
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

		// Actions & UI
		{"action help reserved", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"help","about":"h"}]}`, false},
		{"place arg needs changes", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"c","about":"a","args":[{"name":"p","kind":"place"}]}]}`, false},
		{"required after optional arg", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"c","about":"a","args":[{"name":"a","kind":"text","optional":true},{"name":"b","kind":"text"}]}]}`, false},
		{"button missing action", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"ui":[{"place":"composer","id":"b","label":"B"}]}`, false},
		{"button bad icon", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"ui":[{"place":"panel","id":"p","label":"P","icon":"nope"}]}`, false},
		{"panel with action", `{"api":2,"name":"demo","version":"1.0.0","code":{"js":"main.js"},"actions":[{"name":"go","about":"g"}],"ui":[{"place":"panel","id":"p","label":"P","action":"go"}]}`, false},

		// Hooks, MCP, connections
		{"hook empty matcher alt", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","matcher":"shell|","command":"echo 1"}]}`, false},
		{"hook bad if condition", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"PreToolUse","if":"not valid","command":"echo 1"}]}`, false},
		{"hook secret in cmd", `{"api":2,"name":"demo","version":"1.0.0","hooks":[{"event":"SessionStart","command":"echo ${secret.k}"}]}`, false},
		{"mcp secret in env", `{"api":2,"name":"demo","version":"1.0.0","settings":[{"key":"k","label":"K","kind":"secret"}],"mcp":[{"name":"s","command":"c","env":{"KEY":"${secret.k}"}}]}`, false},
		{"mcp arg control char", "{\"api\":2,\"name\":\"demo\",\"version\":\"1.0.0\",\"mcp\":[{\"name\":\"s\",\"command\":\"c\",\"args\":[\"a\\nb\"]}]}", false},
		{"auth scope control char", "{\"api\":2,\"name\":\"demo\",\"version\":\"1.0.0\",\"code\":{\"js\":\"main.js\"},\"permissions\":[\"net:a.example\"],\"auth\":{\"authorize\":\"https://a.example/a\",\"token\":\"https://a.example/t\",\"client_id\":\"id\",\"scopes\":[\"read\\u0001write\"]}}", false},
		{"mcp header unknown secret", `{"api":2,"name":"demo","version":"1.0.0","mcp":[{"name":"s","url":"https://a.example","headers":{"X-K":"${secret.nope}"}}]}`, false},
		{"connection digit name", `{"api":2,"name":"1app","version":"1.0.0","connections":[{"id":"a","name":"A","command":"c"}]}`, false},
		{"connection credential env", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","name":"A","command":"c","env":{"OPENAI_API_KEY":"x"}}]}`, false},
		{"connection npm_config_userconfig", `{"api":2,"name":"app","version":"1.0.0","connections":[{"id":"a","name":"A","command":"c","pass_env":["npm_config_userconfig"]}]}`, false},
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

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
