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
    var t0 string = "" + "{{"
    var t1 bool = t0 == "{{"
    var t14 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t14)
    var t2 string = "" + "}}"
    var t3 bool = t2 == "}}"
    var t12 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t12)
    var t4 string = "" + "{{"
    var t5 bool = t4 == "{{"
    var t10 string = _goml_ToString_bool_to_string(t5)
    _goml_runtime_core_string_println(t10)
    var t6 string = "" + "}}"
    var t7 bool = t6 == "}}"
    var t8 string = _goml_ToString_bool_to_string(t7)
    _goml_runtime_core_string_println(t8)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
