package main

import (
	"fmt"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type declaration struct {
	Underlying                                *bridge
	Methods                                   map[string]bridge
	Kind, Binding, Path, Name, Integer, Owner string
	Arity                                     int
	Struct                                    bool
	Type                                      bridge
}

type bridge struct {
	Tag, Name, Direction string
	ImportPath           string   `json:"import_path"`
	Arguments            []bridge `json:"type_arguments"`
	Element, Key         *bridge
	Length               int64
	Signature            struct{ Parameters, Results []bridge }
}

func (l *loader) lookup(path, name string) (types.Object, error) {
	if path == "" {
		if t := types.Universe.Lookup(name); t != nil {
			return t, nil
		}
		return nil, fmt.Errorf("unknown predeclared Go name %s", name)
	}
	p, err := l.load(path)
	if err != nil {
		return nil, err
	}
	if p != l.host && !token.IsExported(name) {
		return nil, fmt.Errorf("inaccessible Go object %s.%s", path, name)
	}
	obj := p.Scope().Lookup(name)
	if obj == nil {
		return nil, fmt.Errorf("missing Go object %s.%s", path, name)
	}
	return obj, nil
}

func (l *loader) tuple(args []bridge, params *types.TypeParamList) (*types.Tuple, error) {
	var vars []*types.Var
	for i := range args {
		t, err := l.resolve(&args[i], params)
		if err != nil {
			return nil, err
		}
		vars = append(vars, types.NewVar(token.NoPos, nil, "", t))
	}
	return types.NewTuple(vars...), nil
}

func (l *loader) resolve(b *bridge, params *types.TypeParamList) (types.Type, error) {
	if b == nil {
		return nil, fmt.Errorf("missing Go type metadata")
	}
	switch b.Tag {
	case "named":
		if b.ImportPath == "$parameter" {
			index, err := strconv.Atoi(strings.TrimPrefix(b.Name, "T"))
			if err != nil || index < 0 || index >= params.Len() {
				return nil, fmt.Errorf("unknown generic parameter %s", b.Name)
			}
			return params.At(index), nil
		}
		obj, err := l.lookup(b.ImportPath, b.Name)
		if err != nil {
			return nil, err
		}
		t, ok := obj.(*types.TypeName)
		if !ok || typeParams(t.Type()).Len() != len(b.Arguments) {
			return nil, fmt.Errorf("invalid Go type or arity %s.%s", b.ImportPath, b.Name)
		}
		if len(b.Arguments) == 0 {
			return t.Type(), nil
		}
		var args []types.Type
		for i := range b.Arguments {
			a, err := l.resolve(&b.Arguments[i], params)
			if err != nil {
				return nil, err
			}
			args = append(args, a)
		}
		return types.Instantiate(nil, t.Type(), args, true)
	case "pointer", "slice", "array", "map", "channel":
		elem, err := l.resolve(b.Element, params)
		if err != nil {
			return nil, err
		}
		switch b.Tag {
		case "pointer":
			return types.NewPointer(elem), nil
		case "slice":
			return types.NewSlice(elem), nil
		case "array":
			return types.NewArray(elem, b.Length), nil
		case "channel":
			dir, ok := map[string]types.ChanDir{"both": types.SendRecv, "send": types.SendOnly, "receive": types.RecvOnly}[b.Direction]
			if !ok {
				return nil, fmt.Errorf("invalid Go channel direction %s", b.Direction)
			}
			return types.NewChan(dir, elem), nil
		default:
			key, err := l.resolve(b.Key, params)
			if err != nil {
				return nil, err
			}
			if !types.Comparable(key) {
				return nil, fmt.Errorf("invalid Go map key %s", key)
			}
			return types.NewMap(key, elem), nil
		}
	case "function":
		in, err := l.tuple(b.Signature.Parameters, params)
		if err != nil {
			return nil, err
		}
		out, err := l.tuple(b.Signature.Results, params)
		if err != nil {
			return nil, err
		}
		return types.NewSignatureType(nil, nil, nil, in, out, false), nil
	default:
		obj, ok := types.Universe.Lookup(b.Tag).(*types.TypeName)
		if !ok {
			return nil, fmt.Errorf("unsupported Go type metadata %q", b.Tag)
		}
		return obj.Type(), nil
	}
}

func (l *loader) verify(d declaration) error {
	var actual types.Type
	var params *types.TypeParamList
	switch d.Kind {
	case "type", "field":
		name := d.Name
		if d.Kind == "field" {
			name = d.Owner
		}
		obj, err := l.lookup(d.Path, name)
		if err != nil {
			return err
		}
		if _, ok := obj.(*types.TypeName); !ok {
			return fmt.Errorf("%s is not a Go type", obj)
		}
		params = typeParams(obj.Type())
		if d.Kind == "type" {
			if d.Struct {
				if _, ok := obj.Type().Underlying().(*types.Struct); !ok {
					return fmt.Errorf("expected a Go struct, found %s", obj.Type().Underlying())
				}
			}
			if params.Len() != d.Arity {
				return fmt.Errorf("Go type requires %d type arguments, declared %d", params.Len(), d.Arity)
			}
			if d.Underlying != nil {
				expected, err := l.resolve(d.Underlying, params)
				if err != nil {
					return err
				}
				if !types.Identical(obj.Type().Underlying(), expected) {
					return fmt.Errorf("Go underlying type mismatch, declared %s, found %s", expected, obj.Type().Underlying())
				}
			}
			if d.Integer != "" {
				b, ok := obj.Type().Underlying().(*types.Basic)
				if !ok || basic[b.Kind()] != d.Integer {
					return fmt.Errorf("expected %s underlying type, found %s", d.Integer, obj.Type().Underlying())
				}
			}
			return nil
		}
		field, _, _ := types.LookupFieldOrMethod(obj.Type(), false, l.host, d.Name)
		v, ok := field.(*types.Var)
		if !ok || !v.IsField() {
			return fmt.Errorf("no accessible Go field %s.%s", d.Owner, d.Name)
		}
		actual = v.Type()
	case "function":
		p, err := l.load(d.Path)
		if err != nil {
			return err
		}
		if !token.IsExported(d.Name) && p != l.host {
			return fmt.Errorf("inaccessible Go function %s", d.Name)
		}
		sig, err := function(p, d.Name)
		if err != nil {
			return err
		}
		actual = sig
	case "interface":
		raw, err := l.resolve(&d.Type, nil)
		if err != nil {
			return err
		}
		iface, ok := raw.Underlying().(*types.Interface)
		if !ok || !iface.IsMethodSet() {
			return fmt.Errorf("expected a basic Go interface, found %s", raw)
		}
		if iface.NumMethods() != len(d.Methods) {
			return fmt.Errorf("expected %d Go interface methods, found %d", len(d.Methods), iface.NumMethods())
		}
		for method := range iface.Methods() {
			sig, ok := d.Methods[method.Name()]
			if !method.Exported() || !ok {
				return fmt.Errorf("missing Go interface method %s", method.Name())
			}
			expected, err := l.resolve(&sig, nil)
			if err != nil {
				return err
			}
			if !types.Identical(method.Type(), expected) {
				return fmt.Errorf("Go interface method %s: expected %s, found %s", method.Name(), expected, method.Type())
			}
		}
		return nil
	case "method":
		if len(d.Type.Signature.Parameters) == 0 {
			return fmt.Errorf("missing receiver")
		}
		recv, err := l.resolve(&d.Type.Signature.Parameters[0], nil)
		if err != nil {
			return err
		}
		method := types.NewMethodSet(recv).Lookup(l.host, d.Name)
		if method == nil {
			return fmt.Errorf("no accessible Go method %s.%s", recv, d.Name)
		}
		actual = method.Type()
		d.Type.Signature.Parameters = d.Type.Signature.Parameters[1:]
	case "constant":
		obj, err := l.lookup(d.Path, d.Name)
		if err != nil {
			return err
		}
		c, ok := obj.(*types.Const)
		if !ok {
			return fmt.Errorf("expected Go constant, found %s", obj)
		}
		actual, err = constantType(c)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported Go binding %q", d.Kind)
	}
	expected, err := l.resolve(&d.Type, params)
	if err != nil {
		return err
	}
	if !types.Identical(actual, expected) {
		return fmt.Errorf("Go signature mismatch, declared %s, found %s", expected, actual)
	}
	return nil
}
