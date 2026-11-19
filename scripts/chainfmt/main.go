// Command chainfmt puts each call of a method chain on its own line, the
// demo's house style:
//
//	Table(d).
//		Columns(
//			TextColumn("Name").
//				Searchable(),
//		)
//
// It finds a call made on the result of another call, x.A().B(), where B
// starts on the line A's call ends, and breaks the line after the dot. With
// -l it lists offending lines and changes nothing (exit status 1 if any).
// Generated files (*_iridium.go, *_templ.go) are skipped.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	list := flag.Bool("l", false, "list chained calls on one line; change nothing")
	flag.Parse()
	found := 0
	for _, root := range flag.Args() {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				name := d.Name()
				if path != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "dist") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_iridium.go") || strings.HasSuffix(path, "_templ.go") {
				return nil
			}
			n, err := fix(path, *list)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			found += n
			return nil
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if *list && found > 0 {
		os.Exit(1)
	}
}

// fix rewrites one file until no chained call shares a line with the call
// before it, and returns how many breaks it made (or would make with list).
func fix(path string, list bool) (int, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	total := 0
	for {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			return 0, err
		}
		dots := breaks(fset, file)
		if len(dots) == 0 {
			break
		}
		if list {
			for _, offset := range dots {
				line := bytes.Count(src[:offset], []byte("\n")) + 1
				fmt.Printf("%s:%d: %s\n", path, line, strings.TrimSpace(lineAt(src, offset)))
			}
			return len(dots), nil
		}
		total += len(dots)
		sort.Sort(sort.Reverse(sort.IntSlice(dots)))
		for _, offset := range dots {
			// The dot sits just before the method name; break the line after it.
			src = append(src[:offset:offset], append([]byte("\n"), src[offset:]...)...)
		}
		if src, err = format.Source(src); err != nil {
			return 0, fmt.Errorf("%s: %w", path, err)
		}
	}
	if total > 0 {
		return total, os.WriteFile(path, src, 0o644)
	}
	return 0, nil
}

// breaks returns the offsets of the method names that start on the line the
// previous call of their chain ends.
func breaks(fset *token.FileSet, file *ast.File) []int {
	std := map[string]bool{}
	for _, spec := range file.Imports {
		path := strings.Trim(spec.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		std[name] = !strings.Contains(strings.SplitN(path, "/", 2)[0], ".")
	}
	inner := map[*ast.CallExpr]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if prev := link(call); prev != nil {
				inner[prev] = true
			}
		}
		return true
	})
	var dots []int
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || inner[call] || link(call) == nil {
			return true
		}
		chain := []*ast.CallExpr{call}
		for prev := link(call); prev != nil; prev = link(prev) {
			chain = append(chain, prev)
		}
		if value(chain, std) {
			return true
		}
		for _, c := range chain[:len(chain)-1] {
			sel := c.Fun.(*ast.SelectorExpr)
			if fset.Position(link(c).Rparen).Line == fset.Position(sel.Sel.Pos()).Line {
				dots = append(dots, fset.Position(sel.Sel.Pos()).Offset)
			}
		}
		return true
	})
	return dots
}

// link returns the call whose result call is a method call on, or nil.
func link(call *ast.CallExpr) *ast.CallExpr {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	prev, _ := ast.Unparen(sel.X).(*ast.CallExpr)
	return prev
}

// accessors are methods that read a value rather than build one.
var accessors = map[string]bool{
	"Format": true, "Local": true, "UTC": true, "Unix": true, "UnixNano": true, "UnixMilli": true,
	"Milliseconds": true, "Seconds": true, "Minutes": true, "Hours": true, "Truncate": true,
	"Add": true, "AddDate": true, "Sub": true, "Before": true, "After": true, "Equal": true,
	"IsZero": true, "Year": true, "Month": true, "Day": true, "Weekday": true, "String": true,
	"Error": true, "Context": true, "Err": true, "Done": true, "Value": true, "Bytes": true, "Len": true,
	"Round": true, "Get": true, "Set": true, "Del": true, "Render": true, "Identity": true,
}

// value reports whether a chain reads a value (time.Now().Format,
// w.Header().Set) rather than building something: every method after its
// first call is a value accessor, or it is two calls and the first is to the
// standard library.
func value(chain []*ast.CallExpr, std map[string]bool) bool {
	all := true
	for _, c := range chain[:len(chain)-1] {
		all = all && accessors[c.Fun.(*ast.SelectorExpr).Sel.Name]
	}
	if all || len(chain) > 2 {
		return all
	}
	if sel, ok := chain[1].Fun.(*ast.SelectorExpr); ok {
		if pkg, ok := sel.X.(*ast.Ident); ok && std[pkg.Name] {
			return true
		}
	}
	return false
}

func lineAt(src []byte, offset int) string {
	start := bytes.LastIndexByte(src[:offset], '\n') + 1
	end := bytes.IndexByte(src[offset:], '\n')
	if end < 0 {
		return string(src[start:])
	}
	return string(src[start : offset+end])
}
