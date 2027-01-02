// Package tinyasr tests the committed module of the plugin tinyasr and what its
// plugin.json says of it. The module itself is written in Rust.
package tinyasr

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const plugin = "../../plugins/tinyasr/"

// Each language is in the settings and downloads its own model, in both lists by the same name.
func TestTheManifestHasTheLanguagesOfTheModule(t *testing.T) {
	raw, err := os.ReadFile(plugin + "plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Settings []struct{ Options []string }
		Files    []struct {
			Name, URL string
			When      struct{ Values []string }
		}
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile("src/languages.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	models := map[string][]string{"silero_vad.onnx.gz": nil, "tinylid.bin.gz": nil}
	for line := range strings.Lines(string(table)) {
		f := strings.Split(strings.TrimSpace(line), "\t")
		names = append(names, f[0])
		models[f[2]] = append(models[f[2]], f[0])
	}
	if !slices.Equal(m.Settings[0].Options, names) {
		t.Errorf("options %q, languages.tsv has %q", m.Settings[0].Options, names)
	}
	for _, f := range m.Files {
		if want, ok := models[f.Name]; !ok || !slices.Equal(f.When.Values, want) {
			t.Errorf("%s is wanted by %q, languages.tsv has %q", f.Name, f.When.Values, want)
		}
		if !strings.HasSuffix(f.URL, "/"+f.Name) || strings.Contains(f.URL, "/main/") {
			t.Errorf("%s comes from %s", f.Name, f.URL)
		}
		delete(models, f.Name)
	}
	if len(models) > 0 {
		t.Errorf("plugin.json has no files %v", models)
	}
}

const run = `const {WASI} = require("node:wasi"), fs = require("node:fs");
const [module, files, recordings] = process.argv.slice(1);
const wasi = new WASI({version: "preview1", preopens: {"/files": files, "/in": recordings}});
wasi.start(new WebAssembly.Instance(new WebAssembly.Module(fs.readFileSync(module)), wasi.getImportObject()));`

// answers runs the module in Node.js and returns what it says to each event.
func answers(t *testing.T, files string, events ...string) []string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs node")
	}
	cmd := exec.Command(node, "--no-warnings", "-e", run, "--", plugin+"tinyasr.wasm", files, "testdata")
	cmd.Stdin = strings.NewReader(strings.Join(events, "\n") + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	all := strings.Split(string(out), `{"do":"end"}`+"\n")
	if len(all) != len(events)+1 || all[len(events)] != "" {
		t.Fatalf("%d events, answers %q", len(events), all)
	}
	return all[:len(events)]
}

func audio(file, language string, ticked ...string) string {
	list, _ := json.Marshal(ticked)
	return fmt.Sprintf(`{"event": "audio", "file": "/in/%s", "language": %q, "settings": {"languages": %s}}`, file, language, list)
}

func TestWhatIsMissingIsSaid(t *testing.T) {
	events := []string{`{"event": "start"}`, audio("en.wav", "auto", "English", "Greek"), audio("en.wav", "fr", "English"),
		audio("en.wav", "auto"), audio("README.md", "auto", "English"), audio("none.wav", "auto", "English"), `{"event": "command", "action": "transcribe", "args": {"file": {"path": "/in/ru.wav"}}}`}
	want := []string{"", "not downloaded for: English, Greek. Tick", "not downloaded for: French. Tick", "no language is chosen", "not a WAV file", "cannot be read", "no language is chosen"}
	for i, got := range answers(t, t.TempDir(), events...) {
		if (got == "") != (want[i] == "") || got != "" && (!strings.HasPrefix(got, `{"do":"done","error":"`) || !strings.Contains(got, want[i])) {
			t.Errorf("%s: %q, want %q", events[i], got, want[i])
		}
	}
}

// With the files for English and Russian, as Hugging Face has them, in the folder TINYASR_FILES, and none for German.
func TestRecognizes(t *testing.T) {
	files, err := filepath.Abs(os.Getenv("TINYASR_FILES"))
	if err != nil || os.Getenv("TINYASR_FILES") == "" {
		t.Skip("needs TINYASR_FILES")
	}
	// What it hears; the speaker says "телевидению".
	const english, russian = "This is an important way to distinguish between some verbs and objects.", "В репортажах по телевизию сообщается о белом дыме, идущем от завода."
	both := []string{"English", "Russian"}
	got := answers(t, files, audio("en.wav", "auto", both...), audio("ru.wav", "auto", both...), audio("ru.wav", "ru", "English"),
		`{"event": "command", "action": "transcribe", "args": {"file": {"path": "/in/en.wav"}}, "settings": {"languages": ["English"]}}`)
	for i, want := range []string{`"do":"text","text":"` + english, `"do":"text","text":"` + russian, `"do":"text","text":"` + russian, `"do":"done","text":"` + english} {
		if got[i] != "{"+want+"\"}\n" {
			t.Errorf("%d: %s, want %s", i, got[i], want)
		}
	}

	three := append(both, "German")
	words := strings.Replace(audio("ru.wav", "auto", both...), `"settings": {`, `"settings": {"words": ["телевидению"], `, 1)
	got = answers(t, files, audio("de.wav", "auto", both...), audio("de.wav", "auto", three...), audio("en.wav", "auto", three...), audio("ru.wav", "auto", three...), words)
	for i, want := range []string{"sounds like none of the languages chosen in Settings, Plugins, tinyasr: English, Russian", "sounds like German, and the model is not downloaded for: German. Tick",
		english, russian, "по телевидению сообщается"} {
		if !strings.Contains(got[i], want) {
			t.Errorf("%d: %s, want %s", i, got[i], want)
		}
	}
}
