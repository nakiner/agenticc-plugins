// Check validates agenticc plugin folders against the manifest, file, image,
// store, and script rules.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func main() {
	dirs := os.Args[1:]
	if len(dirs) == 0 {
		for _, pattern := range []string{"plugins/*", "templates/*"} {
			matches, err := filepath.Glob(pattern)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", pattern, err)
				os.Exit(1)
			}
			for _, m := range matches {
				if info, err := os.Stat(m); err == nil && info.IsDir() {
					dirs = append(dirs, m)
				}
			}
		}
		slices.Sort(dirs)
	}
	if len(dirs) == 0 {
		fmt.Fprintln(os.Stderr, "no plugin folders found")
		os.Exit(1)
	}
	failed := false
	for _, dir := range dirs {
		problems := checkDir(dir)
		for _, p := range problems {
			fmt.Printf("%s: %s\n", filepath.ToSlash(dir), p)
		}
		if raw, err := os.ReadFile(filepath.Join(dir, "plugin.json")); err == nil {
			m, _ := parseManifest(raw)
			for _, note := range m.notes() {
				fmt.Fprintf(os.Stderr, "%s: note: %s\n", filepath.ToSlash(dir), note)
			}
		}
		if len(problems) > 0 {
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
