package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	order := []string{"0.9.0", "1.0.0-beta.1", "1.0.0-beta.2", "1.0.0", "1.2.0", "1.9.0", "1.10.0", "9.0.0", "10.0.0"}
	for i, a := range order {
		for j, b := range order {
			if newer(a, b) != (i > j) {
				t.Errorf("newer(%s, %s) = %v", a, b, i <= j)
			}
		}
	}
}

func TestTheDigestCoversTheWholeSource(t *testing.T) {
	dir, src := t.TempDir(), t.TempDir()
	write := func(file, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "plugin.json"), "{}")
	last := ""
	for _, file := range []string{"main.go", "part/part.go", "part/words.txt"} {
		write(filepath.Join(src, file), "x")
		now, err := digest(dir, "tool.wasm", src)
		if err != nil || now == last {
			t.Errorf("%s: %v, the digest does not see it", file, err)
		}
		last = now
	}
	write(filepath.Join(src, "main_test.go"), "x")
	if now, _ := digest(dir, "tool.wasm", src); now != last {
		t.Error("a test asks for a new version")
	}
	write(filepath.Join(dir, "tool.wasm"), "x")
	if now, _ := digest(dir, "tool.wasm", src); now != last {
		t.Error("the module that build makes asks for a new version")
	}
	if err := os.Chmod(filepath.Join(src, "main.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if now, _ := digest(dir, "tool.wasm", src); now == last {
		t.Error("the digest does not see that a file became one to start")
	}
}

// A list read before an icon changed names the icon it knew.
func TestAPictureIsNamedAtItsCommit(t *testing.T) {
	dir := t.TempDir()
	icon := func(bytes, at string, before entry) entry {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "icon.png"), []byte(bytes), 0o644); err != nil {
			t.Fatal(err)
		}
		*commit = at
		var e entry
		if err := images(&e, before, dir); err != nil {
			t.Fatal(err)
		}
		return e
	}
	first := icon("a", "c1", entry{})
	if same := icon("a", "c2", first); *same.Icon != *first.Icon {
		t.Error("the same picture has another address")
	}
	if other := icon("b", "c3", first); !strings.Contains(other.Icon.URL, "/c3/") {
		t.Error(other.Icon.URL)
	}
}

// The list tells where a plugin works and has its connections whole, but no more of plugin.json.
func TestTheListNamesTheParts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")
	for file, text := range map[string]string{
		"plugin.json": `{"api": 2, "name": "demo", "version": "1.0.0", "speech": {"label": "x"}, "skills": ["use"],
			"ui": [{"place": "panel", "id": "p", "title": "x"}], "tools": [{"name": "t", "description": "x"}], "mcp": [{"name": "s", "command": "x"}],
			"connections": [{"id": "a", "title": "Agent", "command": "agent", "args": ["acp"], "install": "Get it.", "host_tools": {"prefix": "p"}}, {"id": "b", "url": "https://a.example"}],
			"programs": [{"id": "c", "title": "C", "command": "c", "find": [".c/bin"], "args": [{"args": ["x"]}], "says": {"type": ["user"]}, "platforms": ["linux"]},
				{"id": "a", "when": {"key": "how", "values": ["x"]}, "args": [{"args": ["y"]}]}]}`,
		"store.json": "{}", "icon.png": "x",
	} {
		if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	content, err := digest(dir, "", "")
	if err != nil {
		t.Fatal(err)
	}
	e, err := plugin(dir, entry{release: release{Version: "1.0.0", Content: content}})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(e.Parts)
	want := `{"ui":[{"id":"p","place":"panel"}],"speech":{},"tools":[{"name":"t"}],"mcp":[{"name":"s"}],"skills":["use"],"connections":[{"id":"a","title":"Agent","command":"agent","args":["acp"],"install":"Get it.","host_tools":{"prefix":"p"}},{"id":"b","url":"https://a.example"}],` +
		`"programs":[{"id":"c","title":"C","command":"c","find":[".c/bin"],"platforms":["linux"]}]}`
	if string(got) != want || e.API != 2 {
		t.Errorf("api %d, parts %s", e.API, got)
	}
}

// A plugin leaves the list only when retired.json says so, and its name is not given away.
func TestAPluginThatIsGone(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(file, text string) {
		t.Helper()
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	add := func(name string) {
		write("plugins/"+name+"/plugin.json", `{"api": 2, "name": "`+name+`", "version": "1.0.0", "skills": ["use"]}`)
		write("plugins/"+name+"/store.json", "{}")
		write("plugins/"+name+"/icon.png", "x")
	}
	add("old")
	if err := run(); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile("index.json")
	if err := os.RemoveAll("plugins/old"); err != nil {
		t.Fatal(err)
	}
	add("new")
	if err := run(); err == nil || !strings.Contains(err.Error(), "plugins/old is not there") {
		t.Errorf("a folder that is lost: %v", err)
	}
	if now, _ := os.ReadFile("index.json"); string(now) != string(before) {
		t.Errorf("the list changed: %s", now)
	}
	write("retired.json", `{"old": "new takes its place"}`)
	for range 2 { // the second time the list has it no more
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	if now, _ := os.ReadFile("index.json"); strings.Contains(string(now), `"old"`) || !strings.Contains(string(now), `"new"`) {
		t.Errorf("the list: %s", now)
	}
	add("old")
	if err := run(); err == nil || !strings.Contains(err.Error(), "choose another name") {
		t.Errorf("the name of a plugin that is gone: %v", err)
	}
}

// A new version that needs a later agenticc and one system leaves the earlier ones to those
// who had them: agenticc takes the platforms of the entry for a version that names none.
func TestAnEarlierVersionStaysWhereItRan(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("plugins", "demo")
	write := func(version, agenticc, platforms string) {
		t.Helper()
		for file, text := range map[string]string{
			"plugin.json": `{"api": 2, ` + agenticc + `"name": "demo", "version": "` + version + `", "skills": ["use"]}`,
			"store.json":  `{"author": "a"` + platforms + `}`, "icon.png": "x",
		} {
			if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644)); err != nil {
				t.Fatal(err)
			}
		}
	}
	list := func() (entry, error) {
		t.Helper()
		err := run()
		var now index
		raw, _ := os.ReadFile("index.json")
		if json.Unmarshal(raw, &now) != nil || len(now.Plugins) != 1 {
			t.Fatalf("%v: %s", err, raw)
		}
		return now.Plugins[0], err
	}
	write("1.9.0", "", "")
	first, err := list()
	if err != nil {
		t.Fatal(err)
	}
	write("1.10.0", `"agenticc": "0.9.7", `, `, "platforms": ["linux"]`)
	now, err := list()
	if err != nil || now.Version != "1.10.0" || now.Agenticc != "0.9.7" || !slices.Equal(now.Platforms, []string{"linux"}) || len(now.Versions) != 1 {
		t.Fatalf("%v: %+v", err, now)
	}
	if old := now.Versions[0]; old.Version != "1.9.0" || old.SHA256 != first.SHA256 || old.Source != first.Source || old.API != 2 || old.Agenticc != "" || !slices.Equal(old.Platforms, systems) {
		t.Errorf("the earlier version: %+v", old)
	}
	// The platforms of a published version stay, in any order.
	write("1.10.0", `"agenticc": "0.9.7", `, `, "platforms": ["darwin"]`)
	if still, err := list(); err == nil || !strings.Contains(err.Error(), "raise the version") || !slices.Equal(still.Platforms, []string{"linux"}) {
		t.Errorf("%v: %v", err, still.Platforms)
	}
	write("1.9.1", "", "")
	if _, err := list(); err == nil || !strings.Contains(err.Error(), "1.9.1 is not above the published 1.10.0") {
		t.Error(err)
	}
}

// agenticc refuses a whole list that is too long, and one without a list of plugins.
func TestTheListHoldsTheLimits(t *testing.T) {
	for name, tc := range map[string]struct {
		list index
		want string
	}{
		"few":      {index{Plugins: []entry{{Name: "a"}}}, ""},
		"too many": {index{Plugins: make([]entry, maxEntries+1)}, "2001 plugins"},
		"too long": {index{Plugins: []entry{{Name: "a"}, {Name: "b", Parts: &parts{Connections: []json.RawMessage{json.RawMessage(`"` + strings.Repeat("x", maxIndex) + `"`)}}}}}, "the largest entry is b"},
	} {
		raw, err := tc.list.list()
		if (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) || len(raw) > maxIndex {
			t.Errorf("%s: %d bytes, %v", name, len(raw), err)
		}
	}
	t.Chdir(t.TempDir())
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile("index.json"); !strings.Contains(string(raw), `"plugins": []`) {
		t.Errorf("without plugins: %s", raw)
	}
}

// What agenticc would refuse of an archive is not packed.
func TestPackHoldsTheLimits(t *testing.T) {
	for file, tc := range map[string]struct {
		size int64
		want string
	}{
		"data/a.txt":         {1, ""},
		"plugin.wasm":        {maxModule + 1, "plugin.wasm has"},
		"tool.wasm":          {maxModule + 1, "tool.wasm has"},
		"other.wasm":         {maxModule + 1, "other.wasm has"},
		"data/big":           {maxUnpacked + 1, "more than the"},
		"data/.hidden/a.txt": {1, "not hidden"},
		"screenshots/a.js":   {1, "names screenshots/a.js"},
	} {
		path, module, script := filepath.Join(t.TempDir(), file), "", ""
		switch file {
		case "plugin.wasm", "tool.wasm":
			module = file
		case "other.wasm":
			module = "./" + file
		case "screenshots/a.js":
			script = file
		}
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, nil, 0o644), os.Truncate(path, tc.size)); err != nil {
			t.Fatal(err)
		}
		_, err := pack(strings.TrimSuffix(path, string(filepath.Separator)+filepath.FromSlash(file)), module, script)
		if (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", file, err)
		}
	}
}
