package main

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

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ptr_eq__int(a *_goml_ref_int, b *_goml_ref_int) bool {
    return a == b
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
    var a *_goml_ref_int
    var value_1 int = 1
    a = ref__int(value_1)
    var c *_goml_ref_int
    var value int = 1
    c = ref__int(value)
    var t0 bool = ptr_eq__int(a, a)
    var t4 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t4)
    var t1 bool = ptr_eq__int(a, c)
    var t2 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func main() {
    main0()
}
