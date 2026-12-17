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
