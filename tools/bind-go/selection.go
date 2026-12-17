package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

type memberNames map[string]string

func (names *memberNames) UnmarshalJSON(data []byte) error {
	var array []string
	if err := json.Unmarshal(data, &array); err == nil {
		*names = make(memberNames)
		for _, key := range array {
			if _, exists := (*names)[key]; exists {
				return fmt.Errorf("duplicate selection %s", key)
			}
			(*names)[key] = ""
		}
		return nil
	}
	if err := json.Unmarshal(data, (*map[string]string)(names)); err != nil {
		return fmt.Errorf("expected array of names or table mapping Go names to GoML names")
	}
	return nil
}

type selection struct {
	Name                       string
	PointerAlias               string `json:"pointer-alias"`
	Public, Construct, Opaque  bool
	Fields, Mutable, Instances []string
	Methods                    memberNames
	MethodNames                memberNames `json:"method-names"`
	all                        bool
}

type section struct {
	key, output, slice, text string
	pkg                      *types.Package
	functions, constants     memberNames
	slices                   map[string][]string
	usedSlices               map[string]bool
	views                    map[*types.TypeName]selection
}

type group struct {
	packageName string
	sections    []*section
}

func loadGroups(l *loader, q request) (map[string]*group, error) {
	groups := map[string]*group{}
	for _, key := range slices.Sorted(maps.Keys(q.Bindings)) {
		spec := q.Bindings[key]
		s := &section{key: key, output: q.Output, slice: "ffi::RawSlice", text: "ffi::String", views: map[*types.TypeName]selection{}}
		var pkg, name string
		for _, param := range []struct {
			key    string
			target *string
		}{
			{"package", &pkg}, {"output", &s.output}, {"package-name", &name}, {"slice", &s.slice}, {"string", &s.text},
		} {
			if raw, ok := spec[param.key]; ok {
				if err := json.Unmarshal(raw, param.target); err != nil || *param.target == "" {
					return nil, fmt.Errorf("bindings.%s.%s: expected nonempty string", key, param.key)
				}
			}
		}
		if _, ok := spec["output"]; ok && !filepath.IsLocal(s.output) {
			return nil, fmt.Errorf("bindings.%s.output: expected module-relative path", key)
		}
		s.output = filepath.Clean(s.output)
		if filepath.Ext(s.output) != ".goml" {
			return nil, fmt.Errorf("bindings.%s.output: expected a .goml file", key)
		}
		if s.text != "ffi::String" && s.text != "string" {
			return nil, fmt.Errorf("bindings.%s.string: expected string or ffi::String", key)
		}
		switch s.slice {
		case "Slice", "MutSlice", "ffi::RawSlice":
		default:
			return nil, fmt.Errorf("bindings.%s.slice: expected Slice, MutSlice or ffi::RawSlice", key)
		}
		dir := filepath.Dir(s.output)
		g := groups[dir]
		if g == nil {
			g = &group{packageName: q.PackageName}
			groups[dir] = g
		}
		if name != "" {
			if g.packageName != "" && g.packageName != name {
				return nil, fmt.Errorf("conflicting GoML package names %q and %q in %s", g.packageName, name, dir)
			}
			g.packageName = name
		}
		p, err := l.load(pkg)
		if err != nil {
			return nil, fmt.Errorf("bindings.%s: %w", key, err)
		}
		s.pkg = p
		if err := s.read(l, spec); err != nil {
			return nil, fmt.Errorf("bindings.%s: %w", key, err)
		}
		g.sections = append(g.sections, s)
	}
	if len(groups) == 0 {
		return nil, fmt.Errorf("select at least one binding")
	}
	return groups, nil
}

func (s *section) read(l *loader, spec map[string]json.RawMessage) error {
	for _, key := range slices.Sorted(maps.Keys(spec)) {
		var names memberNames
		switch key {
		case "package", "output", "package-name", "slice", "string":
			continue
		case "slices":
			if err := json.Unmarshal(spec[key], &s.slices); err != nil {
				return fmt.Errorf("slices: expected a table of slice view lists")
			}
			s.usedSlices = map[string]bool{}
			for name, views := range s.slices {
				for _, view := range views {
					switch view {
					case "Slice", "MutSlice", "ffi::RawSlice":
					default:
						return fmt.Errorf("slices.%s: expected Slice, MutSlice or ffi::RawSlice", name)
					}
				}
			}
			continue
		case "types", "functions", "constants":
			if err := json.Unmarshal(spec[key], &names); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		default:
			names = memberNames{key: ""}
		}
		for _, name := range slices.Sorted(maps.Keys(names)) {
			if name == "" || (!token.IsExported(name) && s.pkg != l.host) {
				return fmt.Errorf("inaccessible Go symbol %s.%s", s.pkg.Path(), name)
			}
			switch key {
			case "functions":
				s.functions = names
			case "constants":
				s.constants = names
			default:
				obj, ok := s.pkg.Scope().Lookup(name).(*types.TypeName)
				if !ok {
					return fmt.Errorf("no Go type %s.%s", s.pkg.Path(), name)
				}
				v := selection{all: key == "types", Name: names[name]}
				if !v.all {
					dec := json.NewDecoder(bytes.NewReader(spec[key]))
					dec.DisallowUnknownFields()
					if err := dec.Decode(&v); err != nil {
						return fmt.Errorf("%s: %w", name, err)
					}
				}
				if v.Opaque && (len(v.Fields)+len(v.Mutable) > 0 || v.Construct) {
					return fmt.Errorf("%s: opaque cannot be combined with selected fields or construct", name)
				}
				if len(v.MethodNames) > 0 {
					if v.Methods == nil {
						v.Methods = memberNames{}
					}
					for method, alias := range v.MethodNames {
						if _, exists := v.Methods[method]; exists {
							return fmt.Errorf("duplicate method %s.%s", name, method)
						}
						v.Methods[method] = alias
					}
				}
				if _, exists := s.views[obj]; exists {
					return fmt.Errorf("duplicate selection for %s", name)
				}
				s.views[obj] = v
			}
		}
	}
	if len(s.functions)+len(s.constants)+len(s.views) == 0 {
		return fmt.Errorf("select at least one type, function or constant")
	}
	return nil
}

func (g *generator) reserve(name string) error {
	if name == "" {
		return nil
	}
	if !goMLName(name) {
		return fmt.Errorf("invalid GoML binding name %q", name)
	}
	if g.used[name] {
		return fmt.Errorf("duplicate GoML binding name %q", name)
	}
	g.used[name] = true
	return nil
}

func (g *generator) prepare(s *section) error {
	typesToBind := slices.Collect(maps.Keys(s.views))
	slices.SortFunc(typesToBind, func(a, b *types.TypeName) int { return strings.Compare(a.Name(), b.Name()) })
	aliases := []memberNames{s.functions, s.constants}
	for _, obj := range typesToBind {
		v := s.views[obj]
		if _, exists := g.views[obj]; exists {
			return fmt.Errorf("duplicate selection for %s.%s", s.pkg.Path(), obj.Name())
		}
		if err := g.reserve(v.Name); err != nil {
			return err
		}
		if err := g.reserve(v.PointerAlias); err != nil {
			return err
		}
		if v.Name != "" {
			g.names[obj] = v.Name
		}
		g.views[obj] = v
		g.owners[obj] = s
		aliases = append(aliases, v.Methods)
	}
	for _, members := range aliases {
		for _, name := range slices.Sorted(maps.Keys(members)) {
			if err := g.reserve(members[name]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *generator) selectPackage(s *section) error {
	g.selectOutput(s)
	for _, name := range slices.Sorted(maps.Keys(s.functions)) {
		sig, err := function(s.pkg, name)
		if err != nil {
			return err
		}
		text, err := g.signature(sig, name, "")
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fn := s.functions[name]
		if fn == "" {
			base, _, _ := strings.Cut(name, "[")
			fn = g.fresh(snake(base))
		}
		g.decls[fn] = fmt.Sprintf("#[%s(%q, %q)]\nextern fn %s%s;", attr("ffi", !token.IsExported(name)), s.pkg.Path(), name, fn, text)
	}
	for _, name := range slices.Sorted(maps.Keys(s.constants)) {
		c, ok := s.pkg.Scope().Lookup(name).(*types.Const)
		if !ok {
			return fmt.Errorf("no Go constant %s.%s", s.pkg.Path(), name)
		}
		ty, err := constantType(c)
		if err != nil {
			return err
		}
		t, err := g.typeText(ty, false)
		if err != nil {
			return err
		}
		if ty == types.Typ[types.String] {
			t = "string"
		}
		id := s.constants[name]
		if id == "" {
			id = g.fresh(name)
		}
		g.decls[id] = fmt.Sprintf("#[%s(%q, %q)]\nextern const %s: %s;", attr("const", !c.Exported()), s.pkg.Path(), name, id, t)
	}
	return nil
}
