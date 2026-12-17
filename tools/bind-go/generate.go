package main

import (
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type generator struct {
	aliases map[*types.TypeName]*types.TypeName
	*loader
	names   map[*types.TypeName]string
	used    map[string]bool
	views   map[*types.TypeName]selection
	decls   map[string]string
	files   map[string]map[string]string
	current *section
	owners  map[*types.TypeName]*section
}

func (g *generator) selectOutput(s *section) {
	g.current = s
	g.decls = g.files[s.output]
	if g.decls == nil {
		g.decls = map[string]string{}
		g.files[s.output] = g.decls
	}
}

func goMLName(s string) bool {
	if s == "_" || !token.IsIdentifier(s) {
		return false
	}
	for _, c := range s {
		if c > unicode.MaxASCII {
			return false
		}
	}
	switch s {
	case "as", "break", "const", "continue", "defer", "dyn", "else", "enum", "extern", "false", "fn", "for", "go", "if", "impl", "in", "let", "loop", "match", "mut", "package", "pub", "return", "select", "self", "static", "struct", "trait", "true", "type", "use", "while", "where", "bool", "string", "char", "isize", "usize", "i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64", "f32", "f64":
		return false
	}
	return true
}

func snake(s string) string {
	var b strings.Builder
	for i, c := range s {
		if unicode.IsUpper(c) && i > 0 && s[i-1] != '_' && (!unicode.IsUpper(rune(s[i-1])) || i+1 < len(s) && unicode.IsLower(rune(s[i+1]))) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}

func (g *generator) fresh(name string) string {
	if !goMLName(name) {
		name = "go_" + name
	}
	base := name
	for i := 2; g.used[name]; i++ {
		name = fmt.Sprintf("%s_%d", base, i)
	}
	g.used[name] = true
	return name
}

func attr(kind string, local bool) string {
	if local {
		return "go_local_" + kind
	}
	return "go_" + kind
}

var basic = map[types.BasicKind]string{
	types.Bool: "bool", types.String: "ffi::String", types.Int: "isize", types.Int8: "i8", types.Int16: "i16", types.Int32: "i32", types.Int64: "i64",
	types.Uint: "usize", types.Uint8: "u8", types.Uint16: "u16", types.Uint32: "u32", types.Uint64: "u64", types.Float32: "f32", types.Float64: "f64",
}

func (g *generator) name(obj *types.TypeName) (string, error) {
	if name, ok := g.names[obj]; ok {
		return name, nil
	}
	if obj.Pkg() == nil {
		if obj.Name() == "error" {
			return "ffi::Error", nil
		}
		return "", fmt.Errorf("unsupported predeclared type %s", obj.Name())
	}
	if !obj.Exported() && obj.Pkg() != g.host {
		return "", fmt.Errorf("inaccessible Go type %s", obj)
	}
	name := obj.Name()
	if !obj.Exported() {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	if g.used[name] {
		name = strings.ToUpper(obj.Pkg().Name()[:1]) + obj.Pkg().Name()[1:] + name
	}
	name = g.fresh(name)
	g.names[obj] = name
	if g.owners[obj] == nil {
		g.owners[obj] = g.current
	}
	return name, nil
}

func namedOrigin(obj *types.TypeName) *types.TypeName {
	if obj == nil || typeParams(obj.Type()).Len() != 0 {
		return nil
	}
	if base, ok := types.Unalias(obj.Type()).(*types.Named); ok && base.TypeArgs().Len() == 0 {
		return base.Obj()
	}
	return nil
}

func (g *generator) selectedName(obj *types.TypeName) *types.TypeName {
	if _, ok := g.views[obj]; ok {
		return obj
	}
	if preferred := g.aliases[namedOrigin(obj)]; preferred != nil {
		return preferred
	}
	return obj
}

func (g *generator) typeText(t types.Type, readonly bool) (string, error) {
	var kind string
	var elem types.Type
	switch v := t.(type) {
	case *types.Basic:
		if v.Kind() == types.String {
			return g.current.text, nil
		}
		if s := basic[v.Kind()]; s != "" {
			return s, nil
		}
	case *types.Alias:
		if v.Obj().Pkg() == nil {
			return g.typeText(types.Unalias(v), readonly)
		}
		return g.applied(g.selectedName(v.Origin().Obj()), v.TypeArgs())
	case *types.Named:
		return g.applied(g.selectedName(v.Origin().Obj()), v.TypeArgs())
	case *types.TypeParam:
		return v.Obj().Name(), nil
	case *types.Pointer:
		if member, ok := v.Elem().(interface{ Obj() *types.TypeName }); ok {
			if alias := g.views[g.selectedName(member.Obj())].PointerAlias; alias != "" {
				return alias, nil
			}
		}
		kind, elem = "ffi::Ptr", v.Elem()
	case *types.Slice:
		kind, elem = "ffi::RawSlice", v.Elem()
		if readonly {
			kind = "Slice"
		}
	case *types.Array:
		inner, err := g.typeText(v.Elem(), false)
		return fmt.Sprintf("[%s; %d]", inner, v.Len()), err
	case *types.Map:
		key, err := g.typeText(v.Key(), false)
		if err != nil {
			return "", err
		}
		value, err := g.typeText(v.Elem(), false)
		return "ffi::RawMap[" + key + ", " + value + "]", err
	case *types.Chan:
		kind, elem = map[types.ChanDir]string{types.SendRecv: "Channel", types.SendOnly: "Sender", types.RecvOnly: "Receiver"}[v.Dir()], v.Elem()
	case *types.Signature:
		sig, err := g.signature(v, "", "")
		return "ffi::Func[" + sig + "]", err
	}
	if kind != "" {
		inner, err := g.typeText(elem, kind == "Slice")
		return kind + "[" + inner + "]", err
	}
	return "", fmt.Errorf("unsupported Go type %s", t)
}

func (g *generator) applied(obj *types.TypeName, args *types.TypeList) (string, error) {
	name, err := g.name(obj)
	if err != nil || args.Len() == 0 {
		return name, err
	}
	var texts []string
	for t := range args.Types() {
		s, err := g.typeText(t, false)
		if err != nil {
			return "", err
		}
		texts = append(texts, s)
	}
	return name + "[" + strings.Join(texts, ", ") + "]", nil
}

func (g *generator) signature(sig *types.Signature, name, receiver string) (string, error) {
	if sig.Variadic() || sig.TypeParams().Len() > 0 {
		return "", fmt.Errorf("expected monomorphic non-variadic signature, got %s", sig)
	}
	overrides, explicit := g.current.slices[name]
	if explicit {
		g.current.usedSlices[name] = true
	}
	index := 0
	parameterType := func(t types.Type) (string, error) {
		if slice, ok := t.(*types.Slice); ok && name != "" {
			kind := g.current.slice
			if explicit && index < len(overrides) {
				kind = overrides[index]
			}
			index++
			elem, err := g.typeText(slice.Elem(), kind == "Slice")
			return kind + "[" + elem + "]", err
		}
		return g.typeText(t, false)
	}
	var params, results []string
	if receiver != "" {
		params = append(params, receiver)
	}
	for v := range sig.Params().Variables() {
		s, err := parameterType(v.Type())
		if err != nil {
			return "", err
		}
		if name != "" {
			s = fmt.Sprintf("arg%d: %s", len(params), s)
		}
		params = append(params, s)
	}
	for v := range sig.Results().Variables() {
		s, err := parameterType(v.Type())
		if err != nil {
			return "", err
		}
		results = append(results, s)
	}
	if explicit && index != len(overrides) {
		return "", fmt.Errorf("expected %d slice views for %s, found %d", index, name, len(overrides))
	}
	ret := strings.Join(results, ", ")
	if len(results) != 1 {
		ret = "(" + ret + ")"
	}
	return "(" + strings.Join(params, ", ") + ") -> " + ret, nil
}

func typeParams(t types.Type) *types.TypeParamList {
	switch v := t.(type) {
	case *types.Named:
		return v.TypeParams()
	case *types.Alias:
		return v.TypeParams()
	}
	return nil
}

func (g *generator) declareType(obj *types.TypeName) error {
	view := g.views[obj]
	name := g.names[obj]
	var generics []string
	for param := range typeParams(obj.Type()).TypeParams() {
		generics = append(generics, param.Obj().Name())
	}
	if len(generics) > 0 {
		name += "[" + strings.Join(generics, ", ") + "]"
	}
	var fields []string
	local := !obj.Exported()
	want := map[string]bool{}
	for _, field := range view.Fields {
		want[field] = false
	}
	for _, field := range view.Mutable {
		want[field] = true
	}
	if st, ok := obj.Type().Underlying().(*types.Struct); ok && view.all {
		for f := range st.Fields() {
			if f.Name() != "_" && (f.Exported() || obj.Pkg() == g.host) {
				want[f.Name()] = false
			}
		}
	}
	for _, field := range slices.Sorted(maps.Keys(want)) {
		if !goMLName(field) {
			return fmt.Errorf("Go field %s is not a GoML identifier", field)
		}
		x, index, _ := types.LookupFieldOrMethod(obj.Type(), false, g.host, field)
		v, ok := x.(*types.Var)
		if !ok || !v.IsField() {
			return fmt.Errorf("no accessible Go field %s.%s", obj.Name(), field)
		}
		if view.Construct && len(index) != 1 {
			return fmt.Errorf("cannot construct %s with promoted field %s", obj.Name(), field)
		}
		local = local || !v.Exported()
		ty, err := g.typeText(v.Type(), !want[field])
		if err != nil {
			return fmt.Errorf("%s.%s: %w", obj.Name(), field, err)
		}
		prefix := ""
		if want[field] {
			prefix = "mut "
		}
		fields = append(fields, "    "+prefix+field+": "+ty+",")
	}
	visibility := ""
	if view.Public {
		visibility = "pub "
	}
	if alias := view.PointerAlias; alias != "" {
		if len(generics) > 0 {
			return fmt.Errorf("%s: pointer-alias requires a non-generic type", obj.Name())
		}
		g.decls[alias] = visibility + "type " + alias + " = ffi::Ptr[" + name + "];"
	}
	head := fmt.Sprintf("#[%s(%q, %q)]\n", attr("type", local), obj.Pkg().Path(), obj.Name())
	if view.Construct {
		if len(generics) > 0 || len(fields) == 0 {
			return fmt.Errorf("%s: construct requires a non-generic struct with selected fields", obj.Name())
		}
		head += "#[go_construct]\n"
	}
	head += visibility + "extern "
	if len(fields) > 0 {
		g.decls[name] = head + "struct " + name + " {\n" + strings.Join(fields, "\n") + "\n}"
	} else if view.Opaque {
		g.decls[name] = head + "type " + name + ";"
	} else {
		underlying := ""
		switch u := obj.Type().Underlying().(type) {
		case *types.Basic:
			if u.Kind() == types.String && len(generics) == 0 {
				underlying = g.current.text
			} else if u.Info()&types.IsInteger != 0 {
				underlying = basic[u.Kind()]
			}
		case *types.Slice, *types.Map:
			if len(generics) == 0 {
				var err error
				underlying, err = g.typeText(u, true)
				if err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
			}
		}
		if underlying != "" {
			underlying = ": " + underlying
		}
		g.decls[name] = head + "type " + name + underlying + ";"
	}
	if len(view.Methods) == 0 {
		if len(view.Instances) > 0 {
			return fmt.Errorf("%s: instances require a method selection", obj.Name())
		}
		return nil
	}
	if len(view.Instances) == 0 {
		if len(generics) > 0 {
			return fmt.Errorf("Go methods of %s require concrete receiver arguments in instances", obj.Name())
		}
		return g.methods(obj, obj.Type(), view.Methods)
	}
	var receivers []types.Type
	for _, args := range view.Instances {
		applied, err := concreteApplication(obj.Pkg(), obj.Name(), args)
		if err != nil {
			return err
		}
		for _, recv := range receivers {
			if types.Identical(recv, applied) {
				return fmt.Errorf("duplicate receiver %s", applied)
			}
		}
		receivers = append(receivers, applied)
		if err := g.methods(obj, applied, view.Methods); err != nil {
			return err
		}
	}
	return nil
}

func (g *generator) methods(obj *types.TypeName, receiver types.Type, selection memberNames) error {
	available := map[string]*types.Selection{}
	for _, t := range []types.Type{types.NewPointer(receiver), receiver} {
		for method := range types.NewMethodSet(t).Methods() {
			f := method.Obj()
			if f.Exported() || f.Pkg() == g.host {
				available[f.Name()] = method
			}
		}
	}
	if alias, all := selection["*"]; all {
		if len(selection) != 1 || alias != "" {
			return fmt.Errorf("%s: '*' cannot be combined with named Go methods", obj.Name())
		}
		selection = memberNames{}
		for name := range available {
			selection[name] = ""
		}
	}
	groups := map[string][]string{}
	for _, m := range slices.Sorted(maps.Keys(selection)) {
		chosen := available[m]
		if chosen == nil {
			return fmt.Errorf("no accessible Go method %s.%s", obj.Name(), m)
		}
		delete(available, m)
		recv, err := g.typeText(chosen.Recv(), false)
		if err != nil {
			return err
		}
		param := "self"
		if !goMLName(m) || selection[m] != "" {
			param = "receiver: " + recv
		}
		s, err := g.signature(chosen.Type().(*types.Signature), obj.Name()+"."+m, param)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", obj.Name(), m, err)
		}
		if param == "self" {
			groups[recv] = append(groups[recv], "    fn "+m+s+";")
		} else {
			fn := selection[m]
			if fn == "" {
				fn = g.fresh(snake(g.names[obj]) + "_" + snake(m))
			} else if len(g.views[obj].Instances) > 1 {
				return fmt.Errorf("method %s.%s has multiple instances and cannot share the name %s", obj.Name(), m, fn)
			}
			g.decls[fn] = fmt.Sprintf("#[%s(%q)]\nextern fn %s%s;", attr("method", !chosen.Obj().Exported()), m, fn, s)
		}
	}
	for recv, methods := range groups {
		g.decls[g.names[obj]+"::"+recv] = "extern impl " + recv + " {\n" + strings.Join(methods, "\n") + "\n}"
	}
	return nil
}

func function(pkg *types.Package, name string) (*types.Signature, error) {
	base, params, generic := strings.Cut(name, "[")
	fn, ok := pkg.Scope().Lookup(base).(*types.Func)
	if !ok {
		return nil, fmt.Errorf("no Go function %s.%s", pkg.Path(), base)
	}
	sig := fn.Signature()
	if !generic {
		return sig, nil
	}
	if !strings.HasSuffix(params, "]") {
		return nil, fmt.Errorf("invalid Go generic application %s", name)
	}
	t, err := concreteApplication(pkg, base, strings.TrimSuffix(params, "]"))
	if err != nil {
		return nil, err
	}
	applied, ok := t.(*types.Signature)
	if !ok || applied.TypeParams().Len() != 0 {
		return nil, fmt.Errorf("expected concrete Go function %s", name)
	}
	return applied, nil
}

func concreteApplication(pkg *types.Package, base, params string) (types.Type, error) {
	for _, argument := range strings.Split(params, ",") {
		p := strings.TrimSpace(argument)
		for strings.HasPrefix(p, "*") || strings.HasPrefix(p, "[]") {
			if p[0] == '*' {
				p = p[1:]
			} else {
				p = p[2:]
			}
		}
		if _, ok := types.Universe.Lookup(p).(*types.TypeName); !ok {
			return nil, fmt.Errorf("expected a predeclared Go type argument, got %q", argument)
		}
	}
	value, err := types.Eval(token.NewFileSet(), pkg, token.NoPos, base+"["+params+"]")
	if err != nil {
		return nil, err
	}
	return value.Type, nil
}

func constantType(c *types.Const) (types.Type, error) {
	t := types.Unalias(types.Default(c.Type()))
	b, ok := t.Underlying().(*types.Basic)
	if !ok || basic[b.Kind()] == "" || t != b && b.Info()&types.IsInteger == 0 {
		return nil, fmt.Errorf("unsupported Go constant %s", c)
	}
	if c.Type() == types.Typ[types.UntypedInt] {
		if _, ok := constant.Int64Val(c.Val()); !ok {
			if _, ok := constant.Uint64Val(c.Val()); ok {
				return types.Typ[types.Uint64], nil
			}
			return nil, fmt.Errorf("Go constant %s does not fit a 64-bit integer", c.Name())
		}
	}
	if b.Kind() == types.Float64 {
		if v, _ := constant.Float64Val(c.Val()); math.IsInf(v, 0) {
			return nil, fmt.Errorf("Go constant %s overflows float64", c.Name())
		}
	}
	if b.Kind() == types.String && !utf8.ValidString(constant.StringVal(c.Val())) {
		return nil, fmt.Errorf("Go constant %s contains invalid UTF-8", c.Name())
	}
	return t, nil
}

func generate(l *loader, target *group) (map[string][]byte, error) {
	if !goMLName(target.packageName) {
		return nil, fmt.Errorf("invalid GoML package name %q", target.packageName)
	}
	g := generator{loader: l, names: map[*types.TypeName]string{}, used: map[string]bool{"String": true, "Slice": true, "MutSlice": true, "Channel": true, "Receiver": true, "Sender": true, "Vec": true, "Option": true, "Result": true}, views: map[*types.TypeName]selection{}, owners: map[*types.TypeName]*section{}, files: map[string]map[string]string{}}
	for _, s := range target.sections {
		if err := g.prepare(s); err != nil {
			return nil, fmt.Errorf("bindings.%s: %w", s.key, err)
		}
	}
	g.aliases = map[*types.TypeName]*types.TypeName{}
	for obj := range g.views {
		if base := namedOrigin(obj); base != nil {
			if _, ok := g.aliases[base]; ok {
				g.aliases[base] = nil
			} else {
				g.aliases[base] = obj
			}
		}
	}
	objs := slices.Collect(maps.Keys(g.views))
	slices.SortFunc(objs, func(a, b *types.TypeName) int {
		return strings.Compare(a.Pkg().Path()+"."+a.Name(), b.Pkg().Path()+"."+b.Name())
	})
	for _, obj := range objs {
		if _, err := g.name(obj); err != nil {
			return nil, err
		}
	}
	for _, s := range target.sections {
		if err := g.selectPackage(s); err != nil {
			return nil, fmt.Errorf("bindings.%s: %w", s.key, err)
		}
	}
	done := map[*types.TypeName]bool{}
	for len(done) != len(g.names) {
		todo := slices.Collect(maps.Keys(g.names))
		slices.SortFunc(todo, func(a, b *types.TypeName) int { return strings.Compare(g.names[a], g.names[b]) })
		for _, obj := range todo {
			if !done[obj] {
				g.selectOutput(g.owners[obj])
				if err := g.declareType(obj); err != nil {
					return nil, fmt.Errorf("bindings.%s: %w", g.current.key, err)
				}
				done[obj] = true
			}
		}
	}
	for _, s := range target.sections {
		for _, name := range slices.Sorted(maps.Keys(s.slices)) {
			if !s.usedSlices[name] {
				return nil, fmt.Errorf("bindings.%s.slices.%s: not a selected function or method", s.key, name)
			}
		}
	}
	files := map[string][]byte{}
	for path, decls := range g.files {
		var items []string
		for _, name := range slices.Sorted(maps.Keys(decls)) {
			items = append(items, decls[name])
		}
		out := strings.Join(items, "\n\n")
		if strings.Contains(out, "ffi::") {
			out = "use std::ffi;\n\n" + out
		}
		files[path] = []byte(generatedHeader + "package " + target.packageName + ";\n\n" + out + "\n")
	}
	return files, nil
}
