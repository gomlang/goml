package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type sourceRange struct {
	Path       string
	Start, End int
}

func runNavigation(args []string) bool {
	if len(args) == 0 || args[0] != "--navigate" {
		return false
	}
	if len(args) != 6 {
		fmt.Fprintln(os.Stderr, "invalid navigation arguments")
		os.Exit(1)
	}
	hits, err := navigate(args[1], args[2], args[3], args[4], args[5])
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(hits)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}

func receiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.IndexExpr:
		return receiverName(t.X)
	case *ast.IndexListExpr:
		return receiverName(t.X)
	}
	return ""
}

func findDeclaration(f *ast.File, owner, name string) *ast.Ident {
	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			recv := ""
			if decl.Recv != nil && len(decl.Recv.List) > 0 {
				recv = receiverName(decl.Recv.List[0].Type)
			}
			if recv == owner && decl.Name.Name == name {
				return decl.Name
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if owner == "" && s.Name.Name == name {
						return s.Name
					}
					if owner != s.Name.Name {
						continue
					}
					var fields *ast.FieldList
					switch t := s.Type.(type) {
					case *ast.StructType:
						fields = t.Fields
					case *ast.InterfaceType:
						fields = t.Methods
					}
					if fields == nil {
						continue
					}
					for _, field := range fields.List {
						for _, id := range field.Names {
							if id.Name == name {
								return id
							}
						}
					}
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if owner == "" && id.Name == name {
							return id
						}
					}
				}
			}
		}
	}
	return nil
}

func navigate(dir, pkg, owner, name, replacement string) ([]sourceRange, error) {
	if !token.IsIdentifier(name) || name == "_" || owner != "" && !token.IsIdentifier(owner) {
		return nil, fmt.Errorf("invalid Go symbol")
	}
	l, err := newLoader(request{Directory: dir})
	if err != nil {
		return nil, err
	}
	item, err := l.list(pkg, false)
	if err != nil {
		return nil, err
	}
	if item.ImportPath != pkg {
		return nil, fmt.Errorf("expected package %s", pkg)
	}
	rename := replacement != ""
	root, err := filepath.EvalSymlinks(item.Dir)
	if err != nil {
		return nil, err
	}
	doc, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, doc)
	local := err == nil && filepath.IsLocal(rel)
	if rename {
		if owner != "" || ast.IsExported(name) || !token.IsIdentifier(replacement) || ast.IsExported(replacement) || replacement == "_" || replacement == "init" || replacement == "main" {
			return nil, fmt.Errorf("only private package-level Go bindings can be renamed")
		}
		if !local {
			return nil, fmt.Errorf("rename requires a GoML source in the host package directory tree")
		}
	}
	toRange := func(id *ast.Ident) sourceRange {
		p := l.files.PositionFor(id.Pos(), false)
		return sourceRange{p.Filename, p.Offset, p.Offset + len(name)}
	}
	var found *ast.Ident
	var files []*ast.File
	generated := map[string]bool{}
	names := append(slices.Clone(item.GoFiles), item.CgoFiles...)
	if local {
		names = append(names, item.TestGoFiles...)
	}
	for _, file := range names {
		path := filepath.Join(item.Dir, file)
		f, err := parser.ParseFile(l.files, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if f.Name.Name != item.Name {
			continue
		}
		files = append(files, f)
		generated[path] = ast.IsGenerated(f)
		if id := findDeclaration(f, owner, name); id != nil {
			if !rename {
				return []sourceRange{toRange(id)}, nil
			}
			if generated[path] || found != nil || strings.HasSuffix(file, "_test.go") {
				return nil, fmt.Errorf("cannot rename generated or ambiguous declaration")
			}
			found = id
		}
	}
	if found == nil {
		return nil, fmt.Errorf("Go declaration not found")
	}
	info := types.Info{Defs: make(map[*ast.Ident]types.Object), Uses: make(map[*ast.Ident]types.Object), Scopes: make(map[ast.Node]*types.Scope)}
	config := types.Config{Importer: l.importer}
	checked, err := config.Check(pkg, l.files, files, &info)
	if err != nil {
		return nil, err
	}
	obj := info.Defs[found]
	if obj == nil || checked.Scope().Lookup(replacement) != nil || types.Universe.Lookup(replacement) != nil {
		return nil, fmt.Errorf("unresolved symbol or conflicting Go name")
	}
	hits := []sourceRange{toRange(found)}
	found.Name = replacement
	for id, used := range info.Uses {
		if used != obj {
			continue
		}
		pos := toRange(id)
		id.Name = replacement
		if generated[pos.Path] {
			continue
		}
		if scope := checked.Scope().Innermost(id.Pos()); scope != nil {
			if _, other := scope.LookupParent(replacement, id.Pos()); other != nil {
				return nil, fmt.Errorf("Go reference would be shadowed at %s", l.files.Position(id.Pos()))
			}
		}
		hits = append(hits, pos)
	}
	if _, err := config.Check(pkg, l.files, files, nil); err != nil {
		return nil, fmt.Errorf("Go rename failed validation: %w", err)
	}
	slices.SortFunc(hits, func(a, b sourceRange) int {
		if a.Path != b.Path {
			return strings.Compare(a.Path, b.Path)
		}
		return a.Start - b.Start
	})
	return hits, nil
}
