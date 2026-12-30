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

// release is one published version.
type release struct {
	Version string `json:"version"`
	Source  string `json:"source"`
	SHA256  string `json:"sha256"`
	Size    int    `json:"size"`
	Date    string `json:"date"`
	Changes string `json:"changes,omitempty"`
	Content string `json:"content"` // digest of what the archive was made from
}

type entry struct {
	Name        string   `json:"name"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Author      string   `json:"author,omitempty"`
	Category    string   `json:"category,omitempty"`
	Platforms   []string `json:"platforms,omitempty"`
	Homepage    string   `json:"homepage,omitempty"`
	Needs       string   `json:"needs,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	API         int      `json:"api"`
	Parts       *parts   `json:"parts,omitempty"`
	Icon        *image   `json:"icon,omitempty"`
	Screenshots []image  `json:"screenshots,omitempty"`
	release
	Versions []release `json:"versions,omitempty"` // earlier ones, newest first
}

// parts is as much of plugin.json as tells where the plugin works: in the
// window, in the terminal or for the model.
type parts struct {
	UI       []named   `json:"ui,omitempty"`
	Actions  []named   `json:"actions,omitempty"`
	Commands []string  `json:"commands,omitempty"`
	Speech   *struct{} `json:"speech,omitempty"`
	Tools    []named   `json:"tools,omitempty"`
	MCP      []named   `json:"mcp,omitempty"`
	Skills   []string  `json:"skills,omitempty"`
}

type named struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Place string `json:"place,omitempty"`
}

type index struct {
	Plugins []entry `json:"plugins"`
}

var (
	repo       = flag.String("repo", "nakiner/agenticc-plugins", "GitHub repository")
	commit     = flag.String("commit", "main", "the commit whose files the list names")
	nameRE     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	versionRE  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$`)
	imageLimit = 256 << 10
)

func main() {
	log.SetFlags(0)
	flag.Parse()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var old, next index
	raw, err := os.ReadFile("index.json")
	if err == nil {
		err = json.Unmarshal(raw, &old)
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
	raw, err = json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("index.json", append(raw, '\n'), 0o644)
}

func plugin(dir string, before entry) (entry, error) {
	var man struct {
		API                                   int
		Name, Version, Title, About, Homepage string
		Permissions                           []string
		parts
	}
	var store struct {
		Category, Author, Needs, Changes, Build string
		Platforms                               []string
	}
	if err := errors.Join(read(filepath.Join(dir, "plugin.json"), &man), read(filepath.Join(dir, "store.json"), &store)); err != nil {
		return entry{}, err
	}
	if man.API != 2 || man.Name != filepath.Base(dir) || !nameRE.MatchString(man.Name) || !versionRE.MatchString(man.Version) {
		return entry{}, errors.New(`plugin.json needs "api": 2, the folder's name and a version like 1.2.0`)
	}
	e := entry{Name: man.Name, Title: man.Title, Description: man.About, Author: store.Author, Category: store.Category,
		Platforms: store.Platforms, Homepage: man.Homepage, Needs: store.Needs, Permissions: man.Permissions, API: man.API, Parts: &man.parts}
	if e.Homepage == "" {
		e.Homepage = "https://github.com/" + *repo + "/tree/main/" + filepath.ToSlash(dir)
	}
	if err := images(&e, before, dir); err != nil {
		return entry{}, err
	}
	content, err := digest(dir, store.Build)
	if err != nil {
		return entry{}, err
	}
	if before.Version == man.Version {
		if before.Content != content {
			return entry{}, fmt.Errorf("version %s is published already and its files changed: raise the version (or revert index.json, if only your own trial run listed it)", man.Version)
		}
		e.release, e.Versions = before.release, before.Versions
		return e, nil
	}
	if before.Version != "" && !newer(man.Version, before.Version) {
		return entry{}, fmt.Errorf("version %s is not above the published %s: raise the version", man.Version, before.Version)
	}
	if store.Build != "" {
		if !filepath.IsLocal(store.Build) {
			return entry{}, errors.New("store.json: build has to be a folder of this repository")
		}
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", filepath.Join(dir, "plugin.wasm"), "./"+store.Build)
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			return entry{}, fmt.Errorf("build: %w\n%s", err, out)
		}
	}
	packed, err := pack(dir)
	if err != nil {
		return entry{}, err
	}
	tag := man.Name + "-v" + man.Version
	if err := os.WriteFile(filepath.Join("dist", tag+".tar.gz"), packed, 0o644); err != nil {
		return entry{}, err
	}
	e.release = release{Version: man.Version, SHA256: sum(packed), Size: len(packed), Changes: store.Changes, Content: content,
		Source: "https://github.com/" + *repo + "/releases/download/" + tag + "/" + tag + ".tar.gz", Date: time.Now().UTC().Format(time.DateOnly)}
	if before.Version != "" {
		e.Versions = append([]release{before.release}, before.Versions...)
	}
	fmt.Println("new:", man.Name, man.Version)
	return e, nil
}

// newer compares two versions of the form versionRE allows; 1.0.0-beta is before 1.0.0.
func newer(a, b string) bool {
	numbers, tagA, _ := strings.Cut(a, "-")
	others, tagB, _ := strings.Cut(b, "-")
	other := strings.Split(others, ".")
	for i, text := range strings.Split(numbers, ".") {
		x, _ := strconv.Atoi(text)
		y, _ := strconv.Atoi(other[i])
		if x != y {
			return x > y
		}
	}
	return tagB != "" && (tagA == "" || tagA > tagB)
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
		case d.IsDir() || rel == "store.json" || rel == "icon.png":
			return nil
		case !d.Type().IsRegular() || strings.HasPrefix(d.Name(), "."):
			return fmt.Errorf("%s: only ordinary files", rel)
		}
		out = append(out, file)
		return nil
	})
	return out, err
}

func digest(dir, build string) (string, error) {
	list, err := files(dir)
	if err != nil {
		return "", err
	}
	if build != "" {
		list = slices.DeleteFunc(list, func(f string) bool { return filepath.Base(f) == "plugin.wasm" })
		err := filepath.WalkDir(build, func(file string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() && !strings.HasSuffix(file, "_test.go") {
				list = append(list, file)
			}
			return err
		})
		if err != nil {
			return "", err
		}
	}
	var lines strings.Builder
	for _, file := range list {
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		fmt.Fprintln(&lines, sum(raw), filepath.ToSlash(file))
	}
	return sum([]byte(lines.String())), nil
}

func pack(dir string) ([]byte, error) {
	list, err := files(dir)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	zipped := gzip.NewWriter(&out)
	archive := tar.NewWriter(zipped)
	for _, file := range list {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(file)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(dir, file)
		mode := int64(0o644)
		if info.Mode()&0o111 != 0 {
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
	return out.Bytes(), nil
}
