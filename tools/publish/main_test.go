package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	order := []string{"0.9.0", "1.0.0-beta.1", "1.0.0-beta.2", "1.0.0", "1.2.0", "1.10.0"}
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
		now, err := digest(dir, src)
		if err != nil || now == last {
			t.Errorf("%s: %v, the digest does not see it", file, err)
		}
		last = now
	}
	write(filepath.Join(src, "main_test.go"), "x")
	if now, _ := digest(dir, src); now != last {
		t.Error("a test asks for a new version")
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
