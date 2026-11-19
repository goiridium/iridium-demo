package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDemoChains keeps the demo's Go, which its View code panels show, at one
// chained call per line. Run `go run ./scripts/chainfmt <paths>` to fix it.
func TestDemoChains(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, dir := range []string{"iridium", "database", "uploads", "."} {
		var files []string
		if dir == "." {
			files, _ = filepath.Glob(filepath.Join(root, "*.go"))
		} else {
			filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					files = append(files, path)
				}
				return nil
			})
		}
		for _, path := range files {
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_iridium.go") ||
				strings.HasSuffix(path, "_templ.go") || strings.HasSuffix(path, "_test.go") ||
				strings.HasSuffix(path, "serve_wasm.go") {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, offset := range breaks(fset, file) {
				t.Errorf("%s: a chained call shares a line with the call before it", fset.File(file.Pos()).Position(fset.File(file.Pos()).Pos(offset)))
			}
		}
	}
}

func TestBreaks(t *testing.T) {
	src := `package p

import "time"

func f() {
	Table(d).Columns(TextColumn("Name").Searchable())
	_ = time.Now().Format("15:04")
	_ = x.At.Local().Format("15:04")
	w.Header().Set("A", "b")
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(breaks(fset, file)); got != 2 {
		t.Fatalf("breaks = %d, want 2 (Columns and Searchable)", got)
	}
}
