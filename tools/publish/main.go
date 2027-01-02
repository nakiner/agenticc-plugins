// Publish packs the plugins of this repository and writes index.json, the list
// agenticc reads. A version that is in the list already is never packed again.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type image struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// release is one published version, with what it takes to run it.
type release struct {
	Version   string   `json:"version"`
	API       int      `json:"api"`
	Agenticc  string   `json:"agenticc,omitempty"`  // the least version of agenticc
	Platforms []string `json:"platforms,omitempty"` // none is all
	Source    string   `json:"source"`
	SHA256    string   `json:"sha256"`
	Size      int      `json:"size"`
	Date      string   `json:"date"`
	Changes   string   `json:"changes,omitempty"`
	Content   string   `json:"content"` // digest of what the archive was made from
}

type entry struct {
	Name        string   `json:"name"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Author      string   `json:"author,omitempty"`
	Category    string   `json:"category,omitempty"`
	Homepage    string   `json:"homepage,omitempty"`
	Needs       string   `json:"needs,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Parts       *parts   `json:"parts,omitempty"`
	Icon        *image   `json:"icon,omitempty"`
	Screenshots []image  `json:"screenshots,omitempty"`
	release
	Versions []release `json:"versions,omitempty"` // earlier ones, newest first
}

// parts is as much of plugin.json as tells where the plugin works, in the window, in
// the terminal or for the model, and which connections it gives. agenticc offers a plugin by
// them before it is installed: so those of connections are there whole, as in plugin.json.
type parts struct {
	UI          []named           `json:"ui,omitempty"`
	Actions     []named           `json:"actions,omitempty"`
	Commands    []string          `json:"commands,omitempty"`
	Speech      *struct{}         `json:"speech,omitempty"`
	Tools       []named           `json:"tools,omitempty"`
	MCP         []server          `json:"mcp,omitempty"`
	Skills      []string          `json:"skills,omitempty"`
	Connections []json.RawMessage `json:"connections,omitempty"`
	Programs    []program         `json:"programs,omitempty"`
}

type server struct {
	Name      string   `json:"name"`
	Platforms []string `json:"platforms,omitempty"`
}

// program is what agenticc finds a program by that the plugin's script speaks to.
type program struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Command   string   `json:"command"`
	Find      []string `json:"find,omitempty"`
	Platforms []string `json:"platforms,omitempty"`
	// When: it is another way to run what has its name, and is not in the list.
	When *struct{} `json:"when,omitempty"`
}

type named struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Place string `json:"place,omitempty"`
}

type index struct{ Plugins []entry }

var (
	signing    = flag.Bool("sign", false, "only sign index.json with the key in PLUGIN_STORE_KEY")
	repo       = flag.String("repo", "nakiner/agenticc-plugins", "GitHub repository")
	commit     = flag.String("commit", "main", "the commit whose files the list names")
	nameRE     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	versionRE  = regexp.MustCompile(`^[0-9]{1,18}\.[0-9]{1,18}\.[0-9]{1,18}(-[0-9A-Za-z.]+)?$`)
	leastRE    = regexp.MustCompile(`^[0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9}$`)
	systems    = []string{"darwin", "linux", "windows"}
	imageLimit = 256 << 10
)

const contract = 2 // the api of plugin.json

// What agenticc takes of an archive. tools/check looks at the folder before the module of
// "build" is there, so what is packed is measured here.
const (
	maxFiles    = 256
	maxModule   = 32 << 20
	maxUnpacked = 64 << 20
	maxArchive  = 40 << 20
	maxIndex    = 1 << 20
	maxEntries  = 2000
)

func main() {
	log.SetFlags(0)
	flag.Parse()
	do := run
	if *signing {
		do = sign
	}
	if err := do(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var (
		old  index
		last document
	)
	next := index{Plugins: []entry{}} // agenticc refuses null
	retired := map[string]string{}
	if err := read("retired.json", &retired); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	raw, err := os.ReadFile("index.json")
	if err == nil {
		if err = json.Unmarshal(raw, &last); err == nil {
			err = errors.Join(last.verify(), json.Unmarshal(last.Plugins, &old.Plugins))
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if err != nil {
		return fmt.Errorf("index.json: %w", err)
	}
	if err := errors.Join(os.RemoveAll("dist"), os.MkdirAll("dist", 0o755)); err != nil {
		return err
	}
	folders, err := filepath.Glob("plugins/*/plugin.json")
	if err != nil {
		return err
	}
	if err := old.gone(folders, retired); err != nil {
		return err
	}
	for _, file := range folders {
		dir := filepath.Dir(file)
		var before entry
		if i := slices.IndexFunc(old.Plugins, func(e entry) bool { return e.Name == filepath.Base(dir) }); i >= 0 {
			before = old.Plugins[i]
		}
		e, err := plugin(dir, before)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		next.Plugins = append(next.Plugins, e)
	}
	list, err := next.list()
	if err != nil {
		return err
	}
	if bytes.Equal(list, last.Plugins) {
		return nil
	}
	raw = document{Plugins: list}.text()
	return os.WriteFile("index.json", raw, 0o644)
}

// gone holds what is no longer in the list to retired.json, which has a sentence for each name.
// Whoever has such a plugin keeps it, without updates. Were a folder lost by mistake, all its
// versions would leave the list; were its name given to another plugin, those people would get
// that one as an update.
func (x index) gone(folders []string, retired map[string]string) error {
	for _, file := range folders {
		if name := filepath.Base(filepath.Dir(file)); retired[name] != "" {
			return fmt.Errorf("plugins/%s: the name is in retired.json, and who still has that plugin would get this one as its update: choose another name", name)
		}
	}
	for _, e := range x.Plugins {
		if slices.Contains(folders, filepath.Join("plugins", e.Name, "plugin.json")) {
			continue
		}
		if retired[e.Name] == "" {
			return fmt.Errorf("plugins/%s is not there, and the list has the plugin: bring the folder back, or say in retired.json what takes its place, and all its versions leave the list", e.Name)
		}
		fmt.Printf("gone: %s %s, by retired.json\n", e.Name, e.Version)
	}
	return nil
}

// list is the value of "plugins". agenticc refuses the whole list past these limits.
func (x index) list() ([]byte, error) {
	if len(x.Plugins) > maxEntries {
		return nil, fmt.Errorf("index.json: %d plugins, and agenticc takes %d", len(x.Plugins), maxEntries)
	}
	raw, err := json.MarshalIndent(x.Plugins, "  ", "  ")
	if err != nil {
		return nil, err
	}
	if len(raw) > maxIndex-200 { // the rest is for the signature and the braces
		largest := slices.MaxFunc(x.Plugins, func(a, b entry) int { return a.weight() - b.weight() })
		return nil, fmt.Errorf("index.json: %d bytes, and agenticc takes %d with the signature. Connections are in it whole: shorten those with long texts in files; the largest entry is %s with about %d bytes",
			len(raw), maxIndex, largest.Name, largest.weight())
	}
	return raw, nil
}

func (e entry) weight() int {
	raw, _ := json.Marshal(e)
	return len(raw)
}

func plugin(dir string, before entry) (entry, error) {
	var man struct {
		API                                             int
		Agenticc, Name, Version, Title, About, Homepage string
		Permissions                                     []string
		Code                                            struct{ WASM, JS string }
		parts
	}
	var store struct {
		Category, Author, Needs, Changes, Build string
		Platforms                               []string
	}
	if err := errors.Join(read(filepath.Join(dir, "plugin.json"), &man), read(filepath.Join(dir, "store.json"), &store)); err != nil {
		return entry{}, err
	}
	if man.API != contract || man.Name != filepath.Base(dir) || !nameRE.MatchString(man.Name) || !versionRE.MatchString(man.Version) {
		return entry{}, errors.New(`plugin.json needs "api": 2, the folder's name and a version like 1.2.0`)
	}
	if man.Agenticc != "" && !leastRE.MatchString(man.Agenticc) {
		return entry{}, fmt.Errorf("plugin.json: agenticc: %q must be a version such as 0.9.7", man.Agenticc)
	}
	man.Programs = slices.DeleteFunc(man.Programs, func(p program) bool { return p.When != nil })
	e := entry{Name: man.Name, Title: man.Title, Description: man.About, Author: store.Author, Category: store.Category,
		Homepage: man.Homepage, Needs: store.Needs, Permissions: man.Permissions, Parts: &man.parts}
	if e.Homepage == "" {
		e.Homepage = "https://github.com/" + *repo + "/tree/main/" + filepath.ToSlash(dir)
	}
	if err := images(&e, before, dir); err != nil {
		return entry{}, err
	}
	if store.Build != "" && !filepath.IsLocal(man.Code.WASM) {
		return entry{}, errors.New("store.json: build makes the module that plugin.json names in code.wasm, and there is none")
	}
	content, err := digest(dir, man.Code.WASM, store.Build)
	if err != nil {
		return entry{}, err
	}
	if before.Version == man.Version {
		if before.Content != content {
			return entry{}, fmt.Errorf("version %s is published already and its files changed: raise the version (or revert index.json, if only your own trial run listed it)", man.Version)
		}
		if !slices.Equal(slices.Sorted(slices.Values(before.Platforms)), slices.Sorted(slices.Values(store.Platforms))) {
			return entry{}, fmt.Errorf("version %s is published already with the platforms %q, and store.json has %q: raise the version", man.Version, before.Platforms, store.Platforms)
		}
		if before.Changes != store.Changes {
			fmt.Printf("kept: %s %s is published already, so its changes in the list stay as they were\n", man.Name, man.Version)
		}
		e.release, e.Versions = before.release, earlier(before.Versions, before.Platforms, before.Platforms)
		e.API, e.Agenticc = man.API, man.Agenticc
		return e, nil
	}
	if before.Version != "" && !newer(man.Version, before.Version) {
		return entry{}, fmt.Errorf("version %s is not above the published %s: raise the version", man.Version, before.Version)
	}
	if store.Build != "" {
		if !filepath.IsLocal(store.Build) {
			return entry{}, errors.New("store.json: build has to be a folder of this repository")
		}
		module := filepath.Join(dir, filepath.FromSlash(man.Code.WASM))
		defer os.Remove(module)
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", module, "./"+store.Build)
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			return entry{}, fmt.Errorf("build: %w\n%s", err, out)
		}
	}
	packed, err := pack(dir, man.Code.WASM, man.Code.JS)
	if err != nil {
		return entry{}, err
	}
	tag := man.Name + "-v" + man.Version
	if err := os.WriteFile(filepath.Join("dist", tag+".tar.gz"), packed, 0o644); err != nil {
		return entry{}, err
	}
	e.release = release{Version: man.Version, API: man.API, Agenticc: man.Agenticc, Platforms: store.Platforms, SHA256: sum(packed), Size: len(packed), Changes: store.Changes, Content: content,
		Source: "https://github.com/" + *repo + "/releases/download/" + tag + "/" + tag + ".tar.gz", Date: time.Now().UTC().Format(time.DateOnly)}
	if before.Version != "" {
		e.Versions = earlier(append([]release{before.release}, before.Versions...), before.Platforms, store.Platforms)
	}
	fmt.Println("new:", man.Name, man.Version)
	return e, nil
}

// earlier keeps each earlier version for whom it was. agenticc takes the platforms of the
// entry for a version that names none, and its own api for one without: so both are said.
// was are the platforms of the entry up to now, and now those of the new one.
func earlier(versions []release, was, now []string) []release {
	versions = slices.Clone(versions)
	for i := range versions {
		v := &versions[i]
		if v.API == 0 {
			v.API = contract
		}
		if len(v.Platforms) == 0 {
			v.Platforms = was
		}
		if len(v.Platforms) == 0 && len(now) > 0 {
			v.Platforms = systems
		}
	}
	return versions
}

// newer compares two versions of the form versionRE allows as agenticc does: number by
// number, 1.0.0-beta before 1.0.0, and two tags as text.
func newer(a, b string) bool {
	numbersA, tagA := numbers(a)
	numbersB, tagB := numbers(b)
	if order := slices.Compare(numbersA, numbersB); order != 0 {
		return order > 0
	}
	return tagB != "" && (tagA == "" || tagA > tagB)
}

func numbers(version string) (list []uint64, tag string) {
	text, tag, _ := strings.Cut(version, "-")
	for part := range strings.SplitSeq(text, ".") {
		number, _ := strconv.ParseUint(part, 10, 64) // versionRE leaves only what fits
		list = append(list, number)
	}
	return list, tag
}

func read(file string, to any) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, to); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(file), err)
	}
	return nil
}

func sum(raw []byte) string {
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// images lists icon.png and screenshots/*.png, which only the store shows.
// images names the pictures at the commit that brought them, so that a list read
// yesterday still finds the bytes whose digest it holds.
func images(e *entry, before entry, dir string) error {
	shots, _ := filepath.Glob(filepath.Join(dir, "screenshots", "*.png"))
	if len(shots) > 4 {
		return errors.New("more than four screenshots")
	}
	for i, file := range append([]string{filepath.Join(dir, "icon.png")}, shots...) {
		raw, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if len(raw) > imageLimit {
			return fmt.Errorf("%s is larger than 256 KiB", file)
		}
		img := image{URL: "https://raw.githubusercontent.com/" + *repo + "/" + *commit + "/" + filepath.ToSlash(file), SHA256: sum(raw)}
		known := before.Screenshots
		if before.Icon != nil {
			known = append([]image{*before.Icon}, known...)
		}
		same := func(old image) bool {
			return old.SHA256 == img.SHA256 && strings.HasSuffix(old.URL, filepath.ToSlash(file)) && !strings.Contains(old.URL, "/main/")
		}
		if i := slices.IndexFunc(known, same); i >= 0 {
			img = known[i]
		}
		if i == 0 {
			e.Icon = &img
		} else {
			e.Screenshots = append(e.Screenshots, img)
		}
	}
	return nil
}

// files are the plugin's own: not what is only for the store.
func files(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(dir, file)
		switch {
		case err != nil:
			return err
		case d.IsDir() && rel == "screenshots":
			return fs.SkipDir
		case rel == "." || rel == "store.json" || rel == "icon.png":
			return nil
		case !d.IsDir() && !d.Type().IsRegular() || strings.HasPrefix(d.Name(), "."):
			return fmt.Errorf("%s: only ordinary files that are not hidden", rel)
		case d.IsDir():
			return nil
		}
		out = append(out, file)
		return nil
	})
	return out, err
}

// digest sums up what the archive is made from. module is code.wasm, which is not there yet
// when build makes it.
func digest(dir, module, build string) (string, error) {
	list, err := files(dir)
	if err != nil {
		return "", err
	}
	if build != "" {
		list = slices.DeleteFunc(list, func(f string) bool { return f == filepath.Join(dir, filepath.FromSlash(module)) })
		err := filepath.WalkDir(build, func(file string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() && !strings.HasSuffix(file, "_test.go") {
				list = append(list, file)
			}
			return err
		})
		if err != nil {
			return "", err
		}
		used, err := packages(build)
		if err != nil {
			return "", err
		}
		list = append(list, used...)
	}
	var lines strings.Builder
	for _, file := range list {
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		fmt.Fprint(&lines, sum(raw), " ", filepath.ToSlash(file))
		if runs(file) { // only then, so that the plugins that are published keep their digest
			fmt.Fprint(&lines, " runs")
		}
		fmt.Fprintln(&lines)
	}
	return sum([]byte(lines.String())), nil
}

// runs says whether the file is one to start, which the archive keeps.
func runs(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode()&0o111 != 0
}

// packages are the Go files of this repository that the module in build uses from outside
// its folder, such as sdk: a change there is a change of the plugin too.
func packages(build string) (files []string, err error) {
	if !filepath.IsLocal(build) {
		return nil, nil
	}
	here, err := filepath.Abs(".")
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.Dir}}{{end}}", "./"+filepath.ToSlash(build))
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		if failed, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w\n%s", err, failed.Stderr)
		}
		return nil, fmt.Errorf("store.json: build: %w", err)
	}
	for dir := range strings.Lines(string(out)) {
		rel, err := filepath.Rel(here, strings.TrimSpace(dir))
		inside, outside := filepath.Rel(build, rel)
		if err != nil || strings.TrimSpace(dir) == "" || !filepath.IsLocal(rel) || outside == nil && filepath.IsLocal(inside) {
			continue
		}
		found, err := filepath.Glob(filepath.Join(rel, "*.go"))
		if err != nil {
			return nil, err
		}
		files = append(files, slices.DeleteFunc(found, func(f string) bool { return strings.HasSuffix(f, "_test.go") })...)
	}
	return files, nil
}

// pack makes the archive. module and script are those that plugin.json names, or "".
func pack(dir, module, script string) ([]byte, error) {
	list, err := files(dir)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{module, script} {
		if name != "" && !slices.Contains(list, filepath.Join(dir, filepath.FromSlash(name))) {
			return nil, fmt.Errorf("plugin.json names %s, and it is not there or only for the store (screenshots/, store.json, icon.png)", name)
		}
	}
	if len(list) > maxFiles {
		return nil, fmt.Errorf("%d files, and agenticc takes %d", len(list), maxFiles)
	}
	var out bytes.Buffer
	zipped := gzip.NewWriter(&out)
	archive := tar.NewWriter(zipped)
	unpacked := int64(0)
	for _, file := range list {
		info, err := os.Stat(file)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(dir, file)
		if rel == filepath.Clean(filepath.FromSlash(module)) && info.Size() > maxModule {
			return nil, fmt.Errorf("%s has %d bytes, and agenticc takes %d", rel, info.Size(), maxModule)
		}
		if unpacked += info.Size(); unpacked > maxUnpacked {
			return nil, fmt.Errorf("the files have more than the %d bytes agenticc unpacks", maxUnpacked)
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		mode := int64(0o644)
		if runs(file) {
			mode = 0o755
		}
		if err := archive.WriteHeader(&tar.Header{Name: filepath.ToSlash(rel), Mode: mode, Size: int64(len(raw)), Format: tar.FormatPAX}); err != nil {
			return nil, err
		}
		if _, err := archive.Write(raw); err != nil {
			return nil, err
		}
	}
	if err := errors.Join(archive.Close(), zipped.Close()); err != nil {
		return nil, err
	}
	if out.Len() > maxArchive {
		return nil, fmt.Errorf("the archive has %d bytes, and agenticc takes %d", out.Len(), maxArchive)
	}
	return out.Bytes(), nil
}
