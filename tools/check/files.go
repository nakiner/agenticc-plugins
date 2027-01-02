package main

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	wasmLimit  = 32 << 20
	jsLimit    = 1 << 20
	imageLimit = 256 << 10
	iconSide   = 256
	maxFiles   = 256
	maxEntries = 1024 // with the folders
	maxUnpack  = 64 << 20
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
	// agenticc refuses the whole list for one text past these. What plugin.json may have in
	// its texts is checked with it.
	for _, field := range []struct {
		name, text string
		limit      int
		optional   bool
		unfit      func(rune) bool
	}{
		{"store.json: category", store.Category, 64, false, reorders},
		{"store.json: author", store.Author, 120, false, reorders},
		{"store.json: needs", store.Needs, 200, true, reorders},
		{"store.json: changes", store.Changes, 1000, false, reordersLines},
		{"plugin.json: title", m.Title, 120, true, nil},
		{"plugin.json: homepage", m.Homepage, 512, true, nil},
	} {
		if !field.optional && strings.TrimSpace(field.text) == "" {
			probs = append(probs, field.name+": is missing")
		}
		if len(field.text) > field.limit {
			probs = append(probs, fmt.Sprintf("%s: the store takes up to %d bytes, this has %d", field.name, field.limit, len(field.text)))
		}
		if field.unfit != nil && strings.ContainsFunc(field.text, field.unfit) {
			probs = append(probs, field.name+": must have no control characters and none that change the direction of text; only changes may have several lines")
		}
	}
	for i, system := range store.Platforms {
		if !slices.Contains(systems, system) || slices.Contains(store.Platforms[:i], system) {
			probs = append(probs, fmt.Sprintf("store.json: platforms: %q is there twice or not one of %s", system, strings.Join(systems, ", ")))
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

	if what := m.needsWanted(); what != "" && (!leastRE.MatchString(m.Agenticc) || newer(wantedVersion, m.Agenticc)) {
		probs = append(probs, fmt.Sprintf("plugin.json: agenticc: write %q or later: an older agenticc does not know %s", wantedVersion, what))
	} else if what := m.needsFormat(); what != "" && (!leastRE.MatchString(m.Agenticc) || newer(formatVersion, m.Agenticc)) {
		probs = append(probs, fmt.Sprintf("plugin.json: agenticc: write %q or later: an older agenticc runs a plugin with %s wrongly", formatVersion, what))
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
	entries, size, same := 0, int64(0), map[string]string{}
	// once is for folders too: data/A/x and data/a/y are in one folder on macOS and Windows.
	once := func(rel string) {
		key := fold(rel)
		if other, twice := same[key]; twice {
			probs = append(probs, fmt.Sprintf("%s: differs from %s only in case or in how an accent is written", rel, other))
		}
		same[key] = rel
	}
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
			once(rel)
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
		once(rel)
		if info, err := d.Info(); err == nil {
			size += info.Size()
		}
		return nil
	})
	for _, code := range [][2]string{{"code.js", m.Code.JS}, {"code.wasm", m.Code.WASM}} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(code[1]))); err == nil && validRelPath(code[1]) && !slices.Contains(files, code[1]) {
			probs = append(probs, fmt.Sprintf("plugin.json: %s: %s is not packed, for screenshots/, store.json and icon.png are only for the store: move it", code[0], code[1]))
		}
	}
	if size > maxUnpack {
		probs = append(probs, fmt.Sprintf("archive: unpacks to %d bytes, the limit is %d", size, maxUnpack))
	}
	if len(files) > maxFiles || entries > maxEntries {
		probs = append(probs, fmt.Sprintf("archive: has %d files and %d entries with the folders, the limits are %d and %d", len(files), entries, maxFiles, maxEntries))
	}
	return append(probs, m.missingFiles(files)...)
}

// formatVersion is the least agenticc that knows the format these documents describe.
const formatVersion = "0.9.7"

// wantedVersion is the least agenticc that knows what needsWanted names.
const wantedVersion = "0.9.9"

// needsWanted names what came with wantedVersion, or "".
func (m manifest) needsWanted() string {
	if m.WebSearch != "" {
		return "web_search"
	}
	for i, f := range m.Files {
		if f.When != nil {
			return fmt.Sprintf("files[%d].when", i)
		}
	}
	for i, s := range m.Settings {
		if s.Kind == "list" && len(s.Options) > 0 {
			return fmt.Sprintf("options of a list (settings[%d])", i)
		}
	}
	if len(m.Files) > 16 {
		return "more than 16 files"
	}
	return ""
}

// needsFormat names what an older agenticc takes too and then runs wrongly, or ""
// (docs/manifest.md, "When to write agenticc").
func (m manifest) needsFormat() string {
	for i, s := range m.MCP {
		if len(s.PassEnv)+len(s.Platforms) > 0 {
			return fmt.Sprintf("pass_env or platforms (mcp[%d])", i)
		}
	}
	for i, s := range m.Settings {
		if s.Kind == "number" && (s.Min != nil || s.Max != nil) {
			return fmt.Sprintf("min or max of a number (settings[%d])", i)
		}
	}
	switch {
	case m.Code.JS != "":
		return "a script"
	case m.Speech != nil:
		return "speech"
	case len(m.Connections)+len(m.Programs) > 0:
		return "connections"
	case len(m.Actions)+len(m.UI) > 0:
		return "a module that answers events"
	}
	return ""
}

// newer compares two versions of three numbers.
func newer(a, b string) bool {
	numbers := func(version string) (list []int) {
		for part := range strings.SplitSeq(version, ".") {
			n, _ := strconv.Atoi(part) // leastRE leaves only what fits
			list = append(list, n)
		}
		return list
	}
	return slices.Compare(numbers(a), numbers(b)) > 0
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

// filledCorners tells a rounded tile drawn on a colour: its four corners are that colour, and
// the middle of its upper edge is another. An icon that fills the whole square has none.
func filledCorners(icon image.Image) bool {
	const last = iconSide - 1
	corner := icon.At(0, 0)
	_, _, _, alpha := corner.RGBA()
	return alpha != 0 && corner == icon.At(last, 0) && corner == icon.At(0, last) && corner == icon.At(last, last) && corner != icon.At(iconSide/2, 0)
}

func checkImages(dir string, requireIcon bool) []string {
	probs := checkBlob(dir, "icon.png", imageLimit, pngMagic, "a real PNG file", !requireIcon)
	if raw, err := os.ReadFile(filepath.Join(dir, "icon.png")); err == nil && len(probs) == 0 {
		if size, err := png.DecodeConfig(bytes.NewReader(raw)); err != nil {
			probs = append(probs, "icon.png: must be a real PNG file")
		} else if size.Width != iconSide || size.Height != iconSide {
			probs = append(probs, fmt.Sprintf("icon.png: must be %d×%d pixels, not %d×%d", iconSide, iconSide, size.Width, size.Height))
		} else if icon, err := png.Decode(bytes.NewReader(raw)); err != nil {
			probs = append(probs, "icon.png: must be a real PNG file")
		} else if filledCorners(icon) {
			probs = append(probs, "icon.png: the corners outside the rounded tile must be transparent")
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
