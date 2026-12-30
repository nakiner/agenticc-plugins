package main

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"image/png"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	wasmLimit  = 32 << 20
	jsLimit    = 1 << 20
	imageLimit = 256 << 10
	iconSide   = 256
	maxFiles   = 256
	maxEntries = 1024 // with the folders
	maxShots   = 4
)

var (
	wasmMagic = []byte("\x00asm")
	pngMagic  = []byte("\x89PNG\r\n\x1a\n")
)

type storeMeta struct {
	Category  string   `json:"category"`
	Author    string   `json:"author"`
	Needs     string   `json:"needs"`
	Changes   string   `json:"changes"`
	Build     string   `json:"build"`
	Platforms []string `json:"platforms"`
}

func checkDir(dir string) []string {
	var probs []string
	isTemplate := filepath.Base(filepath.Dir(filepath.Clean(dir))) == "templates"

	manRaw, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return []string{"plugin.json: missing or unreadable"}
	}
	m, mProbs := parseManifest(manRaw)
	probs = append(probs, mProbs...)

	var store storeMeta
	if raw, err := os.ReadFile(filepath.Join(dir, "store.json")); err != nil {
		probs = append(probs, "store.json: missing or unreadable")
	} else if err := json.Unmarshal(raw, &store, json.RejectUnknownMembers(true)); err != nil {
		probs = append(probs, "store.json: "+formatJSONErr(err))
	}
	// agenticc refuses the whole list for one text past these.
	for _, field := range []struct {
		name, text string
		limit      int
		optional   bool
	}{{"category", store.Category, 64, false}, {"author", store.Author, 120, false}, {"needs", store.Needs, 200, true}, {"changes", store.Changes, 1000, false}} {
		if !field.optional && strings.TrimSpace(field.text) == "" {
			probs = append(probs, "store.json: "+field.name+": is missing")
		}
		if len(field.text) > field.limit || strings.ContainsFunc(strings.ReplaceAll(field.text, "\n", ""), unicode.IsControl) {
			probs = append(probs, fmt.Sprintf("store.json: %s: up to %d bytes without control characters", field.name, field.limit))
		}
	}
	for _, system := range store.Platforms {
		if !slices.Contains(systems, system) {
			probs = append(probs, fmt.Sprintf("store.json: platforms: %q is not one of %s", system, strings.Join(systems, ", ")))
		}
	}
	if store.Build != "" && !filepath.IsLocal(store.Build) {
		probs = append(probs, "store.json: build: a folder of this repository")
	}

	probs = append(probs, checkImages(dir, !isTemplate)...)
	if m.API == 0 {
		return probs
	}
	if full, err := filepath.Abs(dir); err == nil && !isTemplate && m.Name != "" && filepath.Base(full) != m.Name {
		probs = append(probs, fmt.Sprintf("plugin.json: name: %q must be the folder's name, %q", m.Name, filepath.Base(full)))
	}

	if m.Code.WASM != "" && validRelPath(m.Code.WASM) {
		probs = append(probs, checkBlob(dir, m.Code.WASM, wasmLimit, wasmMagic, "a WebAssembly module", isTemplate || store.Build != "")...)
	}
	if m.Code.JS != "" && validRelPath(m.Code.JS) {
		probs = append(probs, checkJS(dir, m.Code.JS)...)
	}

	for _, ref := range []struct {
		names []string
		kind  string
	}{{m.Skills, "skill"}, {m.Commands, "command"}, {m.Agents, "agent"}} {
		for _, n := range ref.names {
			if pluginNameRE.MatchString(n) {
				probs = append(probs, checkText(dir, ref.kind, n)...)
			}
		}
	}

	var files []string
	entries, folded := 0, map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			probs = append(probs, fmt.Sprintf("%s: %v", path, err))
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		switch {
		case rel == ".":
			return nil
		case d.IsDir() && rel == "screenshots":
			return fs.SkipDir
		case d.IsDir():
			entries++
			return nil
		case rel == "store.json" || rel == "icon.png":
			return nil
		case !d.Type().IsRegular() || strings.HasPrefix(d.Name(), "."):
			probs = append(probs, rel+": only ordinary non-hidden files are allowed")
			return nil
		}
		if isTemplate && (strings.HasSuffix(rel, ".go") || rel == "jsconfig.json") {
			return nil
		}
		entries++
		files = append(files, rel)
		if !allowedArchivePath(rel, m) {
			probs = append(probs, rel+": not allowed in a plugin archive")
		} else if !validRelPath(rel) {
			probs = append(probs, rel+": hidden, or not a name Windows can have")
		}
		if other, twice := folded[strings.ToLower(rel)]; twice {
			probs = append(probs, fmt.Sprintf("%s: differs from %s only in case", rel, other))
		}
		folded[strings.ToLower(rel)] = rel
		return nil
	})
	if len(files) > maxFiles || entries > maxEntries {
		probs = append(probs, fmt.Sprintf("archive: has %d files and %d entries with the folders, the limits are %d and %d", len(files), entries, maxFiles, maxEntries))
	}
	return append(probs, m.missingFiles(files)...)
}

// ownFileRE finds the files of the plugin that a command names, not one whose name a
// shell completes.
var ownFileRE = regexp.MustCompile(`\$\{plugin\}["']?/([^\s"'` + "`" + `:,;&|<>()$*?\[{\\]+)([$*?\[{\\]?)`)

// missingFiles names each field whose ${plugin}/… is not in the plugin; checkDir looks for
// the code, the skills, the commands and the agents itself.
func (m manifest) missingFiles(files []string) (probs []string) {
	named := func(field, value string) { // a file or a folder
		for _, use := range ownFileRE.FindAllStringSubmatch(value, -1) {
			name := strings.TrimSuffix(use[1], "/")
			inFolder := func(file string) bool { // or the name goes on after a space
				return file == name || strings.HasPrefix(file, name+"/") || strings.HasPrefix(file, name+" ")
			}
			if use[2] == "" && !slices.ContainsFunc(files, inFolder) {
				probs = append(probs, fmt.Sprintf("plugin.json: %s: the plugin has no file %s", field, name))
			}
		}
	}
	for i, h := range m.Hooks {
		named(fmt.Sprintf("hooks[%d].command", i), h.Command)
	}
	for i, s := range m.MCP {
		f := fmt.Sprintf("mcp[%d].", i)
		named(f+"command", s.Command)
		for j, a := range s.Args {
			named(fmt.Sprintf("%sargs[%d]", f, j), a)
		}
		for _, k := range slices.Sorted(maps.Keys(s.Env)) {
			named(f+"env."+k, s.Env[k])
		}
	}
	return probs
}

func allowedArchivePath(name string, m manifest) bool {
	if name == "plugin.json" || name == m.Code.WASM || name == m.Code.JS {
		return true
	}
	for _, p := range []string{"bin/", "hooks/", "skills/", "commands/", "agents/", "data/"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	if strings.Contains(name, "/") {
		return false
	}
	stem := strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(name), ".md"), ".txt")
	return slices.Contains([]string{"readme", "license", "licence", "notice", "copying", "changelog"}, stem)
}

func checkImages(dir string, requireIcon bool) []string {
	probs := checkBlob(dir, "icon.png", imageLimit, pngMagic, "a real PNG file", !requireIcon)
	if raw, err := os.ReadFile(filepath.Join(dir, "icon.png")); err == nil && len(probs) == 0 {
		if size, err := png.DecodeConfig(bytes.NewReader(raw)); err != nil {
			probs = append(probs, "icon.png: must be a real PNG file")
		} else if size.Width != iconSide || size.Height != iconSide {
			probs = append(probs, fmt.Sprintf("icon.png: must be %d×%d pixels, not %d×%d", iconSide, iconSide, size.Width, size.Height))
		}
	}
	entries, err := os.ReadDir(filepath.Join(dir, "screenshots"))
	if err != nil {
		return probs
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		rel := "screenshots/" + e.Name()
		if !strings.HasSuffix(e.Name(), ".png") {
			probs = append(probs, rel+": must be a .png file")
			continue
		}
		n++
		probs = append(probs, checkBlob(dir, rel, imageLimit, pngMagic, "a real PNG file", false)...)
	}
	if n > maxShots {
		probs = append(probs, fmt.Sprintf("screenshots: has %d images, limit is %d", n, maxShots))
	}
	return probs
}

func checkBlob(dir, rel string, limit int, magic []byte, kind string, allowMissing bool) []string {
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		if allowMissing {
			return nil
		}
		return []string{rel + ": missing"}
	}
	var probs []string
	if len(raw) > limit {
		probs = append(probs, fmt.Sprintf("%s: larger than %d bytes (%d)", rel, limit, len(raw)))
	}
	if len(magic) > 0 && !bytes.HasPrefix(raw, magic) {
		probs = append(probs, rel+": must be "+kind)
	}
	return probs
}

// parseJS reads a file as agenticc does, as a classic script: node --check would
// take it for a module and let import, export, await and return outside a function pass.
const parseJS = `const [file] = process.argv.slice(1);
try { new (require("vm").Script)(require("fs").readFileSync(file, "utf8"), {filename: "line"}); }
catch (e) { console.log((/^line:\d+/.exec(e.stack) || [""])[0].replace(":", " ") + ": " + e.message); process.exit(1); }`

func checkJS(dir, rel string) []string {
	probs := checkBlob(dir, rel, jsLimit, nil, "", false)
	if len(probs) > 0 {
		return probs
	}
	if node, err := exec.LookPath("node"); err == nil {
		if out, err := exec.Command(node, "-e", parseJS, "--", filepath.Join(dir, filepath.FromSlash(rel))).CombinedOutput(); err != nil {
			probs = append(probs, fmt.Sprintf("%s: syntax error: %s", rel, strings.TrimSpace(string(out))))
		}
	}
	return probs
}
