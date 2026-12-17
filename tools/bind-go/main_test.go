package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) request {
	t.Helper()
	root := t.TempDir()
	for file, contents := range map[string]string{
		"go.mod": "module example.com/host\n\ngo 1.26\n",
		"host.go": `package host
type ID int32
const Start ID = 7
const Language = "Go"
const Max = 1<<64-1
const BadEncoding = "\xff"
const TooLarge = 1<<64
type Value struct { ID ID; args []*Value; pending bool }
func (v *Value) set(x *Value){ v.args[0]=x }
func (v Value) Count()int{return len(v.args)}
func (v Value) match()bool{return v.pending}
func Echo[T any](x T)T{return x}
type Box[T ~int32 | ~int64] struct { Data T }
func (b Box[T]) Get()T{return b.Data}
func (b *Box[T]) Set(v T){b.Data=v}
func Call(){Generated()}
`,
		"generated.go": "package host\ntype ID bool\n",
	} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	q := request{Host: "example.com/host", Directory: root, GoOutput: "generated.go", PackageName: "client", Output: filepath.Join(root, "bindings.goml")}
	if err := json.Unmarshal([]byte(`{"api":{"package":"example.com/host","Value":{"fields":["ID"],"mutable":["args"],"methods":["*"]},"constants":["Start"],"functions":["Echo[[]int32]"]}}`), &q.Bindings); err != nil {
		t.Fatal(err)
	}
	return q
}

func TestGenerateCheckAndProtect(t *testing.T) {
	q := fixture(t)
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(q.Output)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"extern type ID: i32;", "extern const Start: ID;", "extern struct Value", "mut args: ffi::RawSlice[ffi::Ptr[Value]],", `extern impl ffi::Ptr[Value]`, `fn set(self, arg1: ffi::Ptr[Value])`, `extern impl Value`, `fn Count(self) -> isize;`, `#[go_local_method("match")]`, `extern fn echo(arg0: ffi::RawSlice[i32]) -> ffi::RawSlice[i32];`} {
		if !strings.Contains(string(data), fragment) {
			t.Errorf("missing %s:\n%s", fragment, data)
		}
	}
	if strings.Contains(string(data), "pending") {
		t.Fatal("field outside allowlist")
	}
	q.Check = true
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(q.Output, []byte(`#[go_type("x","T")] extern type T;`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(q); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("expected stale output diagnostic, got %v", err)
	}
	q.Check = false
	if err := run(q); err == nil || !strings.Contains(err.Error(), "overwrite") {
		t.Fatalf("handwritten output was not protected: %v", err)
	}
}

func TestBindConstantValues(t *testing.T) {
	q := fixture(t)
	spec := q.Bindings["api"]
	spec["constants"] = json.RawMessage(`["Language","Max"]`)
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(q.Output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "extern const Language: string;") || !strings.Contains(string(data), "extern const Max: u64;") {
		t.Fatal(string(data))
	}
	for _, name := range []string{"BadEncoding", "TooLarge"} {
		spec["constants"], _ = json.Marshal([]string{name})
		if err := run(q); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("missing value diagnostic for %s: %v", name, err)
		}
	}
}

func TestGenericReceiverInstances(t *testing.T) {
	q := fixture(t)
	api := q.Bindings["api"]
	api["Box"] = json.RawMessage(`{"fields":["Data"],"methods":["*"],"instances":["int32","int64"]}`)
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(q.Output)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"extern struct Box[T]", "Data: T", "extern impl Box[i32]", "fn Get(self) -> i32", "extern impl ffi::Ptr[Box[i64]]", "fn Set(self, arg1: i64)"} {
		if !strings.Contains(string(data), part) {
			t.Fatalf("missing %q in %s", part, data)
		}
	}
	for _, instances := range []string{`["uint32"]`, `["int32","rune"]`, `[]`} {
		api["Box"] = json.RawMessage(`{"methods":["Get"],"instances":` + instances + `}`)
		if err := run(q); err == nil {
			t.Errorf("invalid instances %s", instances)
		}
	}
}

func TestUnusedBindings(t *testing.T) {
	q := fixture(t)
	l, err := newLoader(q)
	if err != nil {
		t.Fatal(err)
	}
	var decls []declaration
	if err := json.Unmarshal([]byte(`[
        {"kind":"method","name":"set","type":{"tag":"function","signature":{"parameters":[{"tag":"pointer","element":{"tag":"named","import_path":"example.com/host","name":"Value"}},{"tag":"pointer","element":{"tag":"named","import_path":"example.com/host","name":"Value"}}]}}},
        {"kind":"field","path":"example.com/host","owner":"Value","name":"ID","type":{"tag":"named","import_path":"example.com/host","name":"ID"}},
        {"kind":"constant","path":"example.com/host","name":"Start","type":{"tag":"named","import_path":"example.com/host","name":"ID"}},
        {"kind":"function","path":"example.com/host","name":"Echo[[]int32]","type":{"tag":"function","signature":{"parameters":[{"tag":"slice","element":{"tag":"int32"}}],"results":[{"tag":"slice","element":{"tag":"int32"}}]}}}
    ]`), &decls); err != nil {
		t.Fatal(err)
	}
	for _, d := range decls {
		if err := l.verify(d); err != nil {
			t.Fatal(err)
		}
		d.Type = bridge{Tag: "int32"}
		if err := l.verify(d); err == nil {
			t.Fatalf("accepted invalid %s", d.Name)
		}
	}
}

func TestVerifyReportsIndependentBindingErrors(t *testing.T) {
	q := fixture(t)
	q.Verify = []declaration{
		{Kind: "field", Path: q.Host, Owner: "Value", Binding: "host::Value", Name: "Removed"},
		{Kind: "type", Path: q.Host, Binding: "host::Number", Name: "ID", Integer: "u8"},
	}
	err := run(q)
	if err == nil || !strings.Contains(err.Error(), "host::Value (Removed)") || !strings.Contains(err.Error(), "host::Number (ID)") {
		t.Fatalf("expected diagnostics for both unused declarations, got %v", err)
	}
}

func TestMultipleBindingFiles(t *testing.T) {
	q := fixture(t)
	t.Chdir(q.Directory)
	q.Bindings = nil
	if err := json.Unmarshal([]byte(`{
	"api":{"package":"example.com/host","output":"ir/api.goml","functions":{"Echo[[]int32]":"echo_words"},"slice":"Slice","slices":{"Echo[[]int32]":["Slice","MutSlice"]},"constants":{"Start":"First"}},
	"data":{"package":"example.com/host","output":"ir/data.goml","ID":{"name":"Identifier"},"Value":{"name":"ValueData","pointer-alias":"Value","public":true,"construct":true,"fields":["ID","args"],"methods":{"set":"set_arg","Count":""}}},
	"more":{"package":"example.com/host","output":"ir/api.goml","constants":["Language"]},
	"other":{"package":"example.com/host","output":"pkg/types.goml","ID":{"name":"Value"}}
	}`), &q.Bindings); err != nil {
		t.Fatal(err)
	}
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	for path, fragments := range map[string][]string{
		"ir/data.goml":   {"pub extern struct ValueData", "pub type Value = ffi::Ptr[ValueData];", "#[go_construct]", "ID: Identifier,", "args: Slice[Value]", "extern fn set_arg(receiver: Value, arg1: Value)", "fn Count(self)"},
		"ir/api.goml":    {"extern const First: Identifier;", "extern const Language: string;", "extern fn echo_words(arg0: Slice[i32]) -> MutSlice[i32]"},
		"pkg/types.goml": {"extern type Value: i32;"},
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range fragments {
			if !strings.Contains(string(data), part) {
				t.Fatalf("missing %q in %s", part, data)
			}
		}
		if path == "ir/api.goml" && strings.Contains(string(data), "extern type Identifier") {
			t.Fatal("duplicate shared type")
		}
	}
	q.Check = true
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	altered := generatedHeader + "package client;"
	if err := os.WriteFile("ir/api.goml", []byte(altered), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("pkg/types.goml", []byte("package unrelated;"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(q); err == nil || !strings.Contains(err.Error(), "ir/api.goml") || !strings.Contains(err.Error(), "pkg/types.goml") {
		t.Fatalf("missing stale output diagnostics: %v", err)
	}
	q.Check = false
	if err := run(q); err == nil || !strings.Contains(err.Error(), "overwrite") {
		t.Fatalf("unprotected output: %v", err)
	}
	data, err := os.ReadFile("ir/api.goml")
	if err != nil || string(data) != altered {
		t.Fatalf("earlier output was changed: %s, %v", data, err)
	}
}

func TestInvalidBindingSelections(t *testing.T) {
	q := fixture(t)
	t.Chdir(q.Directory)
	for _, test := range []struct{ spec, message string }{
		{`"output":"../misplaced.goml","types":["ID"]`, "module-relative"},
		{`"Value":{"name":"Bad","pointer-alias":"Bad"}`, "duplicate GoML"},
		{`"Value":{"name":"match"}`, "invalid GoML"},
		{`"Value":{"construct":true}`, "non-generic struct"},
		{`"functions":["Echo[[]int32]"],"slices":{"Echo[[]int32]":["Slice"]}`, "expected 2 slice views"},
		{`"functions":["Echo[[]int32]"],"slices":{"Typo":["Slice"]}`, "not a selected"},
	} {
		q.Bindings = nil
		if err := json.Unmarshal([]byte(`{"api":{"package":"example.com/host",`+test.spec+`}}`), &q.Bindings); err != nil {
			t.Fatal(err)
		}
		if err := run(q); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("expected %q for %s, got %v", test.message, test.spec, err)
		}
	}
}

func TestNamedContainerBindings(t *testing.T) {
	q := fixture(t)
	if err := os.WriteFile(filepath.Join(q.Directory, "containers.go"), []byte("package host\ntype Values []*Value\ntype Table map[ID]*Value\ntype Text string\n"), 0644); err != nil {
		t.Fatal(err)
	}
	q.Bindings["api"]["types"] = json.RawMessage(`["Values","Table","Text"]`)
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(q.Output)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"extern type Values: Slice[ffi::Ptr[Value]];", "extern type Table: ffi::RawMap[ID, ffi::Ptr[Value]];", "extern type Text: ffi::String;"} {
		if !strings.Contains(string(data), s) {
			t.Errorf("missing %s: %s", s, data)
		}
	}
	l, err := newLoader(q)
	if err != nil {
		t.Fatal(err)
	}
	var decls []declaration
	if err := json.Unmarshal([]byte(`[
	{"kind":"type","path":"example.com/host","name":"Values","underlying":{"tag":"slice","element":{"tag":"pointer","element":{"tag":"named","name":"Value","import_path":"example.com/host"}}}},
	{"kind":"type","path":"example.com/host","name":"Table","underlying":{"tag":"map","key":{"tag":"named","name":"ID","import_path":"example.com/host"},"element":{"tag":"pointer","element":{"tag":"named","name":"Value","import_path":"example.com/host"}}}},
	{"kind":"type","path":"example.com/host","name":"Text","underlying":{"tag":"string"}}
	]`), &decls); err != nil {
		t.Fatal(err)
	}
	for _, d := range decls {
		if err := l.verify(d); err != nil {
			t.Fatal(err)
		}
		d.Underlying = &bridge{Tag: "bool"}
		if err := l.verify(d); err == nil || !strings.Contains(err.Error(), "underlying type mismatch") {
			t.Fatalf("missing type diagnostic: %v", err)
		}
	}
}

func TestSliceAndStringViews(t *testing.T) {
	q := fixture(t)
	file := filepath.Join(q.Directory, "view.go")
	if err := os.WriteFile(file, []byte("package host\ntype Words map[string]int\ntype Row struct {Text string; Data [][]string}\nfunc Read(r Row) [][]string{return r.Data}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	q.Bindings = nil
	if err := json.Unmarshal([]byte(`{"api":{"package":"example.com/host","Words":{"opaque":true},"Row":{"fields":["Text","Data"]},"functions":["Read"],"slice":"Slice","string":"string"}}`), &q.Bindings); err != nil {
		t.Fatal(err)
	}
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(q.Output)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"extern type Words;", "Text: string,", "Data: Slice[Slice[string]],", "extern fn read(arg0: Row) -> Slice[Slice[string]];"} {
		if !strings.Contains(string(data), part) {
			t.Errorf("missing %q in %s", part, data)
		}
	}
}

func TestBindingOutputsIgnoreAndProtectBuildScripts(t *testing.T) {
	q := fixture(t)
	t.Chdir(q.Directory)
	q.PackageName = ""
	q.Output = "binding.goml"
	q.BuildScript = "build.goml"
	for path, contents := range map[string]string{"build.goml": "package main;", "model.goml": "package library;", "binding.goml": generatedHeader + "package previous;"} {
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(q); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(q.Output)
	if err != nil || !strings.Contains(string(data), "package library;") {
		t.Fatalf("inferred incorrect package: %s, %v", data, err)
	}
	q.Output = "./build.goml"
	if err := run(q); err == nil || !strings.Contains(err.Error(), "build.script") {
		t.Fatalf("expected build script protection: %v", err)
	}
}

func TestBindingOutputRejectsSymlink(t *testing.T) {
	q := fixture(t)
	t.Chdir(q.Directory)
	dir := t.TempDir()
	if err := os.Symlink(dir, "pkg"); err != nil {
		t.Fatal(err)
	}
	q.Bindings["api"]["output"] = json.RawMessage(`"pkg/api.goml"`)
	if err := run(q); err == nil || !strings.Contains(err.Error(), "regular directory") {
		t.Fatalf("expected directory diagnostic, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "api.goml")); !os.IsNotExist(err) {
		t.Fatalf("unexpected output: %v", err)
	}
}

func TestSelectedAliasCoversOriginalName(t *testing.T) {
	q := fixture(t)
	if err := os.WriteFile(filepath.Join(q.Directory, "alias.go"), []byte("package host\ntype item struct { Next *item }\ntype Visible = item\nfunc (v *item) Link(x *item)*item{return v.Next}\nfunc Root(v *item)*Visible{return v}"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"item", "Visible"} {
		q.Bindings = nil
		if err := json.Unmarshal([]byte(`{"api":{"package":"example.com/host","functions":["Root"],"`+name+`":{"name":"NodeData","pointer-alias":"Node","fields":["Next"],"methods":["Link"]}}}`), &q.Bindings); err != nil {
			t.Fatal(err)
		}
		if err := run(q); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(q.Output)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"Next: Node,", "extern impl Node", "fn Link(self, arg1: Node) -> Node;", "fn root(arg0: Node) -> Node;"} {
			if !strings.Contains(string(data), part) {
				t.Errorf("missing %q in %s", part, data)
			}
		}
	}
}
