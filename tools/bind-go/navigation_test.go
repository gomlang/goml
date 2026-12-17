package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBindingNavigation(t *testing.T) {
	dir := t.TempDir()
	src := "package host\ntype item struct { count int }\nfunc (i *item) add() { i.count++ }\nfunc read(i *item) int { return i.count }\nfunc sample(i *item) int { return read(i) }\nfunc shadow(read int) int { return read }\n"
	for name, data := range map[string]string{
		"go.mod":        "module example.com/host\n\ngo 1.26\n",
		"state.go":      src,
		"state_test.go": "package host\ntype testHandle struct { counter int }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	sub := filepath.Join(dir, "_goml")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	loc, err := navigate(sub, "example.com/host", "testHandle", "counter", "")
	if err != nil || len(loc) != 1 || loc[0].Path != filepath.Join(dir, "state_test.go") {
		t.Fatalf("test-only field: %v %v", loc, err)
	}
	for _, name := range []string{"count", "add"} {
		loc, err := navigate(dir, "example.com/host", "item", name, "")
		if err != nil || len(loc) != 1 || loc[0].Start != strings.Index(src, name) {
			t.Fatalf("definition %s: %v %v", name, loc, err)
		}
	}
	hits, err := navigate(dir, "example.com/host", "", "read", "readState")
	if err != nil || len(hits) != 2 || hits[0].Start != strings.Index(src, "read(") || hits[1].Start != strings.Index(src, "read(i)") {
		t.Fatalf("rename locations: %v %v", hits, err)
	}
	for _, name := range []string{"sample", "i", "Exported", "for"} {
		if _, err := navigate(dir, "example.com/host", "", "read", name); err == nil {
			t.Fatalf("accepted unsafe rename to %q", name)
		}
	}
}
