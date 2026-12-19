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
    var t7 *_goml_ref_int = ref__int(value_1)
    a = t7
    var c *_goml_ref_int
    var value int = 1
    var t6 *_goml_ref_int = ref__int(value)
    c = t6
    var t0 bool = ptr_eq__int(a, a)
    var t4 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t4)
    var t1 bool = ptr_eq__int(a, c)
    var t2 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
