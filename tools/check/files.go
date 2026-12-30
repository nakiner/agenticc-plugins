package main

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
		if system != "darwin" && system != "linux" && system != "windows" {
			probs = append(probs, fmt.Sprintf("store.json: platforms: %q is not one of darwin, linux, windows", system))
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

	count := 0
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
		case d.IsDir() || rel == "store.json" || rel == "icon.png":
			return nil
		case !d.Type().IsRegular() || strings.HasPrefix(d.Name(), "."):
			probs = append(probs, rel+": only ordinary non-hidden files are allowed")
			return nil
		}
		count++
		if isTemplate && (strings.HasSuffix(rel, ".go") || rel == "jsconfig.json") {
			return nil
		}
		if !allowedArchivePath(rel, m) {
			probs = append(probs, rel+": not allowed in a plugin archive")
		}
		return nil
	})
	if count > maxFiles {
		probs = append(probs, fmt.Sprintf("archive: has %d files, limit is %d", count, maxFiles))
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
