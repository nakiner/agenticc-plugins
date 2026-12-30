package main

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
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
	}{{"category", store.Category, 64}, {"author", store.Author, 120}, {"needs", store.Needs, 200}, {"changes", store.Changes, 1000}} {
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

	if m.Code.WASM != "" && validRelPath(m.Code.WASM) {
		probs = append(probs, checkBlob(dir, m.Code.WASM, wasmLimit, wasmMagic, "a WebAssembly module", isTemplate || store.Build != "")...)
	}
	if m.Code.JS != "" && validRelPath(m.Code.JS) {
		probs = append(probs, checkJS(dir, m.Code.JS)...)
	}

	for _, ref := range []struct {
		names []string
		tmpl  string
	}{
		{m.Skills, "skills/%s/SKILL.md"},
		{m.Commands, "commands/%s.md"},
		{m.Agents, "agents/%s.md"},
	} {
		for _, n := range ref.names {
			if rel := fmt.Sprintf(ref.tmpl, n); pluginNameRE.MatchString(n) {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
					probs = append(probs, rel+": missing")
				}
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

func checkJS(dir, rel string) []string {
	probs := checkBlob(dir, rel, jsLimit, nil, "", false)
	if len(probs) > 0 {
		return probs
	}
	if node, err := exec.LookPath("node"); err == nil {
		if out, err := exec.Command(node, "--check", filepath.Join(dir, filepath.FromSlash(rel))).CombinedOutput(); err != nil {
			line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
			probs = append(probs, fmt.Sprintf("%s: syntax error: %s", rel, line))
		}
	}
	return probs
}
