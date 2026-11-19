package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// relatedSource returns the files of entry's package, besides entry itself,
// that hold a declaration entry reaches: the functions, types, variables and
// constants its declarations name, then the ones those name, and so on. A
// page's View code panel lists them after its chosen files, so a helper the
// page calls (a modal form, a details schema, a shared column) is always shown
// without anyone keeping a list. Generated files (*_iridium.go, *_templ.go)
// are left out; a method counts as reached when its receiver type is.
func relatedSource(source fs.FS, entry string) []string {
	if !strings.HasSuffix(entry, ".go") {
		return nil
	}
	dir := path.Dir(entry)
	files, err := fs.Glob(source, dir+"/*.go")
	if err != nil {
		return nil
	}
	type decl struct {
		file  string
		names map[string]bool // the package-level names its body mentions
	}
	decls := map[string][]decl{} // keyed by declared name; methods by receiver type
	var seeds []string
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_iridium.go") || strings.HasSuffix(file, "_templ.go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		src, err := fs.ReadFile(source, file)
		if err != nil {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		record := func(name string, node ast.Node) {
			d := decl{file: file, names: map[string]bool{}}
			ast.Inspect(node, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					d.names[id.Name] = true
				}
				return true
			})
			decls[name] = append(decls[name], d)
			if file == entry {
				seeds = append(seeds, name)
			}
		}
		for _, node := range parsed.Decls {
			switch node := node.(type) {
			case *ast.FuncDecl:
				name := node.Name.Name
				if node.Recv != nil && len(node.Recv.List) > 0 {
					name = receiverType(node.Recv.List[0].Type)
				}
				record(name, node)
			case *ast.GenDecl:
				for _, spec := range node.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						record(spec.Name.Name, spec)
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							record(name.Name, spec)
						}
					}
				}
			}
		}
	}
	reached := map[string]bool{}
	for queue := seeds; len(queue) > 0; {
		name := queue[0]
		queue = queue[1:]
		if reached[name] {
			continue
		}
		reached[name] = true
		for _, d := range decls[name] {
			for mention := range d.names {
				if _, ok := decls[mention]; ok && !reached[mention] {
					queue = append(queue, mention)
				}
			}
		}
	}
	found := map[string]bool{}
	for name := range reached {
		for _, d := range decls[name] {
			if d.file != entry {
				found[d.file] = true
			}
		}
	}
	related := make([]string, 0, len(found))
	for file := range found {
		related = append(related, file)
	}
	sort.Strings(related)
	return related
}

func receiverType(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}
