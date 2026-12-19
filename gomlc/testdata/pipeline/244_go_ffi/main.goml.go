package main

import (
    _goml_import_strings "strings"
    _goml_import_runtime "runtime"
)

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

func _goml_ffi_strings_ToUpper(arg0 string) string {
    return _goml_import_strings.ToUpper(arg0)
}

func _goml_ffi_strings_Cut(arg0 string, arg1 string) _goml_Tuple3_string_string_bool {
    var result0 string
    var result1 string
    var result2 bool
    result0, result1, result2 = _goml_import_strings.Cut(arg0, arg1)
    return _goml_Tuple3_string_string_bool{
        _0: result0,
        _1: result1,
        _2: result2,
    }
}

func _goml_ffi_runtime_Gosched() struct{} {
    _goml_import_runtime.Gosched()
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_Tuple3_string_string_bool struct {
    _0 string
    _1 string
    _2 bool
}

type _goml_FloatNatural struct {
    words *_goml_vec_uint32
}

type _goml_ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator _goml_FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type _goml_Ordering uint8

func main0() struct{} {
    var t0 string = _goml_ffi_strings_ToUpper("goml")
    var t12 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t12)
    var t1 _goml_Tuple3_string_string_bool = _goml_ffi_strings_Cut("left:right", ":")
    var t2 string = t1._0
    var t3 string = t1._1
    var t4 bool = t1._2
    var t10 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t10)
    var t8 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t8)
    var t6 string = _goml_ToString_bool_to_string(t4)
    _goml_runtime_core_string_println(t6)
    _goml_ffi_runtime_Gosched()
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
